package signing

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/signingprovider"
)

// Store persists per-user linked signing credentials and co-signing requests. The
// original upload and the accumulating signed document are stored on the request
// row; no key material is ever held (the QTSP owns the key), only the public
// certificate chain and produced signature.
type Store struct {
	db    database.DB
	audit audit.Recorder
}

// externalTokenBytes is the entropy behind an external signee's invitation link —
// their only credential for reaching a document they were never given an account
// for, so it matches the org-invitation token (internal/organization).
const externalTokenBytes = 32

func NewStore(db database.DB, recorder audit.Recorder) *Store {
	return &Store{db: db, audit: recorder}
}

// subject names whose signing credential a store call is about: an internal member
// (a row in users) or an external signee (an e-mail address with no users row).
// Exactly one of the two is set, which is what the signing_credentials CHECK
// enforces at the other end.
type subject struct {
	userID uuid.UUID // uuid.Nil for an external signee
	email  string    // "" for an internal member
}

func internalSubject(userID uuid.UUID) subject { return subject{userID: userID} }

// externalSubject keys an external signee by their address, lower-cased so the
// same person is one subject however they (or the requester) typed it.
func externalSubject(email string) subject {
	return subject{email: strings.ToLower(strings.TrimSpace(email))}
}

func (s subject) isExternal() bool { return s.userID == uuid.Nil }

// String describes the subject for an error or audit entry.
func (s subject) String() string {
	if s.isExternal() {
		return s.email
	}
	return s.userID.String()
}

// UpsertCredential caches a signer's linked signing credential (id, certificate +
// chain as PEM, key algo) and audits the link. The subject is an internal member or
// an external signee; neither shares a row with the other. providerURL is the base
// URL of the provider that holds the credential: its id means nothing to another.
func (s *Store) UpsertCredential(ctx context.Context, orgID uuid.UUID, subj subject, providerURL string, cred signingprovider.Credential) error {
	certPEM := encodeCertPEM(cred.Certificate)
	chainPEM := encodeChainPEM(cred.Chain)
	keyAlgo := strings.Join(cred.KeyAlgo, ",")

	return database.InTx(ctx, s.db, func(q database.Querier) error {
		// The two subject kinds have their own partial unique index, so each needs its
		// own conflict target; a single ON CONFLICT cannot name both.
		const upsertMember = `INSERT INTO signing_credentials
			(organization_id, user_id, credential_id, certificate_pem, chain_pem, key_algo, provider_base_url)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (organization_id, user_id) WHERE user_id IS NOT NULL DO UPDATE SET
				credential_id = EXCLUDED.credential_id, certificate_pem = EXCLUDED.certificate_pem,
				chain_pem = EXCLUDED.chain_pem, key_algo = EXCLUDED.key_algo,
				provider_base_url = EXCLUDED.provider_base_url, updated_at = now()`
		const upsertExternal = `INSERT INTO signing_credentials
			(organization_id, external_email, credential_id, certificate_pem, chain_pem, key_algo, provider_base_url)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (organization_id, lower(external_email)) WHERE user_id IS NULL DO UPDATE SET
				credential_id = EXCLUDED.credential_id, certificate_pem = EXCLUDED.certificate_pem,
				chain_pem = EXCLUDED.chain_pem, key_algo = EXCLUDED.key_algo,
				provider_base_url = EXCLUDED.provider_base_url, updated_at = now()`
		upsert, key := upsertMember, any(subj.userID)
		if subj.isExternal() {
			upsert, key = upsertExternal, subj.email
		}
		if _, err := q.Exec(ctx, upsert, orgID, key, cred.ID, certPEM, chainPEM, keyAlgo, providerURL); err != nil {
			return fmt.Errorf("signing: upsert credential org %s subject %s: %w", orgID, subj, err)
		}
		return s.audit.Record(ctx, q, audit.SigningCredentialLinked,
			audit.Target{Type: audit.TargetSigningCredential, ID: cred.ID, OrgID: &orgID},
			audit.Created(map[string]any{"credentialId": cred.ID, "keyAlgo": keyAlgo}))
	})
}

// GetCredential returns the credential a subject linked at the provider with base
// URL providerURL, or ErrNoCredential if none. One linked at another provider does
// not count: after the organisation changes provider its signers link again.
func (s *Store) GetCredential(ctx context.Context, orgID uuid.UUID, subj subject, providerURL string) (signingprovider.Credential, error) {
	const selectMember = `SELECT credential_id, certificate_pem, chain_pem, key_algo
		FROM signing_credentials WHERE organization_id = $1 AND user_id = $2 AND provider_base_url = $3`
	const selectExternal = `SELECT credential_id, certificate_pem, chain_pem, key_algo
		FROM signing_credentials WHERE organization_id = $1 AND user_id IS NULL AND lower(external_email) = $2
			AND provider_base_url = $3`
	query, key := selectMember, any(subj.userID)
	if subj.isExternal() {
		query, key = selectExternal, subj.email
	}
	var credID, certPEM, chainPEM, keyAlgo string
	err := s.db.QueryRow(ctx, query, orgID, key, providerURL).Scan(&credID, &certPEM, &chainPEM, &keyAlgo)
	if errors.Is(err, pgx.ErrNoRows) {
		return signingprovider.Credential{}, ErrNoCredential
	}
	if err != nil {
		return signingprovider.Credential{}, fmt.Errorf("signing: get credential org %s subject %s: %w", orgID, subj, err)
	}
	chain, err := decodeChainPEM(chainPEM)
	if err != nil {
		return signingprovider.Credential{}, err
	}
	if len(chain) == 0 {
		return signingprovider.Credential{}, fmt.Errorf("signing: stored credential %s has no certificate", credID)
	}
	return signingprovider.Credential{ID: credID, Certificate: chain[0], Chain: chain, KeyAlgo: splitAlgo(keyAlgo)}, nil
}

// CreateRequest records a new co-signing request (awaiting signatures), its signer
// rows, and audits it. signers must be non-empty and their orders set (1-based). It
// returns the request id and the persisted signer rows — the caller needs their row
// ids to invite the external signees, who have no user id to be addressed by.
func (s *Store) CreateRequest(ctx context.Context, orgID, createdBy uuid.UUID, filename string, pdf []byte, mode string, signers []SignerInput, rec RecipientInput) (uuid.UUID, []Signer, error) {
	return s.CreateRequestFrom(ctx, orgID, MemberOrigin(createdBy), NewRequest{
		Filename: filename, PDF: pdf, Mode: mode, Signers: signers, Recipient: rec,
	})
}

// NewRequest is what a co-signing request is created with.
type NewRequest struct {
	Filename  string
	PDF       []byte
	Mode      string
	Signers   []SignerInput
	Recipient RecipientInput
}

// CreateRequestFrom is CreateRequest for either origin: a member in the wallet, or
// the organisation's own software with an API key.
func (s *Store) CreateRequestFrom(ctx context.Context, orgID uuid.UUID, origin Origin, in NewRequest) (uuid.UUID, []Signer, error) {
	id := uuid.New()
	created := make([]Signer, 0, len(in.Signers))
	err := database.InTx(ctx, s.db, func(q database.Querier) error {
		const insert = `INSERT INTO signing_requests
			(id, organization_id, created_by, status, filename, original_document, signing_mode,
			 recipient_channel, recipient_address, recipient_name, message, delivery_status,
			 created_via, api_key_id, notify_signers, return_url)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`
		deliveryStatus := DeliveryNotRequested
		if in.Recipient.Channel != ChannelNone {
			deliveryStatus = DeliveryPending
		}
		if _, err := q.Exec(ctx, insert, id, orgID, origin.createdBy, StatusAwaitingSignatures, in.Filename, in.PDF, in.Mode,
			in.Recipient.Channel, in.Recipient.Address, in.Recipient.Name, in.Recipient.Message, deliveryStatus,
			origin.via(), origin.apiKeyID, origin.notifySigners, origin.returnURL); err != nil {
			return fmt.Errorf("signing: create request org %s: %w", orgID, err)
		}
		const insertSigner = `INSERT INTO signing_request_signers
			(request_id, user_id, external_email, external_name, sign_order, status)
			VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`
		const insertPlacement = `INSERT INTO signing_signer_placements
			(signer_id, kind, page, x, y, width, height) VALUES ($1,$2,$3,$4,$5,$6,$7)`
		external, placements := 0, 0
		for _, sg := range in.Signers {
			var userID *uuid.UUID
			email, name := "", ""
			if sg.Kind == KindExternal {
				email, name = sg.Email, sg.Name
				external++
			} else {
				userID = &sg.UserID
			}
			row := Signer{
				Kind: sg.Kind, UserID: userID, Email: email, Name: name,
				Order: sg.Order, Status: SignerPending, Placements: sg.Placements,
			}
			if err := q.QueryRow(ctx, insertSigner, id, userID, email, name, sg.Order, SignerPending).
				Scan(&row.ID); err != nil {
				return fmt.Errorf("signing: create request signer: %w", err)
			}
			for _, p := range sg.Placements {
				if _, err := q.Exec(ctx, insertPlacement, row.ID, p.Kind, p.Page, p.X, p.Y, p.Width, p.Height); err != nil {
					return fmt.Errorf("signing: create signer placement: %w", err)
				}
				placements++
			}
			created = append(created, row)
		}
		return s.audit.Record(ctx, q, audit.SigningRequested,
			audit.Target{Type: audit.TargetSigningRequest, ID: id.String(), OrgID: &orgID},
			audit.Created(map[string]any{
				"filename": in.Filename, "mode": in.Mode, "signers": len(in.Signers),
				"externalSigners": external, "recipientChannel": in.Recipient.Channel,
				"placements": placements, "createdVia": origin.via(),
			}))
	})
	if err != nil {
		return uuid.Nil, nil, err
	}
	return id, created, nil
}

// GetLatestDocument returns the current document to sign next: the accumulating
// signed_document if a prior signer has signed, else the original upload, plus the
// filename. Scoped by org.
func (s *Store) GetLatestDocument(ctx context.Context, orgID, id uuid.UUID) ([]byte, string, error) {
	const query = `SELECT filename, COALESCE(signed_document, original_document)
		FROM signing_requests WHERE id=$1 AND organization_id=$2`
	var filename string
	var doc []byte
	err := s.db.QueryRow(ctx, query, id, orgID).Scan(&filename, &doc)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("signing: get latest document %s: %w", id, err)
	}
	if len(doc) == 0 {
		return nil, "", ErrInvalidPDF
	}
	return doc, filename, nil
}

// RecordSignature persists the new signed document, marks the acting signer signed,
// audits signing.signed, and reports whether every signer has now signed. signerID
// is the signer row's own id, so it addresses an internal member and an external
// signee alike. An external signee's invitation token is deliberately left in place:
// the ceremony returns them to that link, and it is where they see that their
// signature landed and can re-read what they signed until it expires. What stops it
// being replayed is their signer status, not deleting the row's token.
func (s *Store) RecordSignature(ctx context.Context, orgID, id, signerID uuid.UUID, signed []byte) (bool, error) {
	var allSigned bool
	err := database.InTx(ctx, s.db, func(q database.Querier) error {
		const updateDoc = `UPDATE signing_requests SET signed_document=$2, updated_at=now() WHERE id=$1`
		if _, err := q.Exec(ctx, updateDoc, id, signed); err != nil {
			return fmt.Errorf("signing: record signed document %s: %w", id, err)
		}
		const markSigner = `UPDATE signing_request_signers SET status=$3, signed_at=now()
			WHERE request_id=$1 AND id=$2`
		tag, err := q.Exec(ctx, markSigner, id, signerID, SignerSigned)
		if err != nil {
			return fmt.Errorf("signing: mark signer signed %s: %w", id, err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotSigner
		}
		const remaining = `SELECT count(*) FROM signing_request_signers
			WHERE request_id=$1 AND status <> $2`
		var pending int
		if err := q.QueryRow(ctx, remaining, id, SignerSigned).Scan(&pending); err != nil {
			return fmt.Errorf("signing: count remaining signers %s: %w", id, err)
		}
		allSigned = pending == 0
		return s.audit.Record(ctx, q, audit.SigningSigned,
			audit.Target{Type: audit.TargetSigningRequest, ID: id.String(), OrgID: &orgID},
			audit.Updated(map[string]any{"signer": signerID.String(), "status": SignerPending},
				map[string]any{"signer": signerID.String(), "status": SignerSigned}))
	})
	return allSigned, err
}

// IssueExternalToken mints an external signee's one-time invitation token, storing
// only its hash plus an ExternalInviteTTL expiry, and returns the raw token for the
// invitation mail. Issuing again replaces the previous token, so a link is only live
// while that signee is actually being asked.
func (s *Store) IssueExternalToken(ctx context.Context, requestID, signerID uuid.UUID) (string, error) {
	raw, hash, err := newExternalToken()
	if err != nil {
		return "", err
	}
	const update = `UPDATE signing_request_signers
		SET invite_token_hash=$3, invite_expires_at=$4
		WHERE request_id=$1 AND id=$2 AND user_id IS NULL`
	tag, err := s.db.Exec(ctx, update, requestID, signerID, hash[:], time.Now().Add(ExternalInviteTTL))
	if err != nil {
		return "", fmt.Errorf("signing: issue external token %s: %w", signerID, err)
	}
	if tag.RowsAffected() == 0 {
		return "", ErrNotSigner
	}
	return raw, nil
}

// externalInvite is an external signee's stored invitation: the hash of their
// link's token and when it expires. Both are nil before the first link is issued.
type externalInvite struct {
	hash    []byte
	expires *time.Time
}

// externalInviteOf reads the signee's current invitation, so a link that was
// replaced for a mail that then could not be sent can be put back.
func (s *Store) externalInviteOf(ctx context.Context, requestID, signerID uuid.UUID) (externalInvite, error) {
	const query = `SELECT invite_token_hash, invite_expires_at FROM signing_request_signers
		WHERE request_id=$1 AND id=$2 AND user_id IS NULL`
	var inv externalInvite
	err := s.db.QueryRow(ctx, query, requestID, signerID).Scan(&inv.hash, &inv.expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return externalInvite{}, ErrNotSigner
	}
	if err != nil {
		return externalInvite{}, fmt.Errorf("signing: read external invite %s: %w", signerID, err)
	}
	return inv, nil
}

// restoreExternalInvite puts a signee's earlier invitation back.
func (s *Store) restoreExternalInvite(ctx context.Context, requestID, signerID uuid.UUID, inv externalInvite) error {
	const update = `UPDATE signing_request_signers
		SET invite_token_hash=$3, invite_expires_at=$4
		WHERE request_id=$1 AND id=$2 AND user_id IS NULL`
	if _, err := s.db.Exec(ctx, update, requestID, signerID, inv.hash, inv.expires); err != nil {
		return fmt.Errorf("signing: restore external invite %s: %w", signerID, err)
	}
	return nil
}

// externalSigner is an external signee resolved from their invitation token: which
// org and request they were invited to, and which signer row they are.
type externalSigner struct {
	OrgID     uuid.UUID
	RequestID uuid.UUID
	SignerID  uuid.UUID
	Email     string
	Name      string
}

// SignerByToken resolves an external signee's invitation token to their signer row,
// or ErrInvalidToken when the token is unknown, spent or expired. The token is
// looked up by hash — the raw value only ever exists in the invitation mail.
func (s *Store) SignerByToken(ctx context.Context, rawToken string) (externalSigner, error) {
	if strings.TrimSpace(rawToken) == "" {
		return externalSigner{}, ErrInvalidToken
	}
	hash := hashExternalToken(rawToken)
	const query = `SELECT r.organization_id, sg.request_id, sg.id, sg.external_email, sg.external_name
		FROM signing_request_signers sg
		JOIN signing_requests r ON r.id = sg.request_id
		WHERE sg.invite_token_hash = $1 AND sg.invite_expires_at > now()`
	var out externalSigner
	err := s.db.QueryRow(ctx, query, hash[:]).
		Scan(&out.OrgID, &out.RequestID, &out.SignerID, &out.Email, &out.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return externalSigner{}, ErrInvalidToken
	}
	if err != nil {
		return externalSigner{}, fmt.Errorf("signing: resolve signing link: %w", err)
	}
	return out, nil
}

// CompleteRequest marks the request completed (all signers signed) and audits it.
func (s *Store) CompleteRequest(ctx context.Context, orgID, id uuid.UUID) error {
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		// Only a request still awaiting signatures completes, so one a decline
		// ended is not brought back and none is completed, or audited, twice.
		const update = `UPDATE signing_requests SET status=$2, updated_at=now() WHERE id=$1 AND status=$3`
		tag, err := q.Exec(ctx, update, id, StatusCompleted, StatusAwaitingSignatures)
		if err != nil {
			return fmt.Errorf("signing: complete request %s: %w", id, err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		return s.audit.Record(ctx, q, audit.SigningCompleted,
			audit.Target{Type: audit.TargetSigningRequest, ID: id.String(), OrgID: &orgID},
			audit.Updated(map[string]any{"status": StatusAwaitingSignatures}, map[string]any{"status": StatusCompleted}))
	})
}

// SetDelivery updates the delivery status (and redaction-safe error) after a
// completed request's document is dispatched to the recipient; audits a delivery.
func (s *Store) SetDelivery(ctx context.Context, orgID, id uuid.UUID, status, reason string) error {
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		const update = `UPDATE signing_requests SET delivery_status=$2, delivery_error=$3, updated_at=now() WHERE id=$1`
		if _, err := q.Exec(ctx, update, id, status, reason); err != nil {
			return fmt.Errorf("signing: set delivery %s: %w", id, err)
		}
		if status != DeliveryDelivered {
			return nil
		}
		return s.audit.Record(ctx, q, audit.SigningDelivered,
			audit.Target{Type: audit.TargetSigningRequest, ID: id.String(), OrgID: &orgID},
			audit.Updated(map[string]any{"deliveryStatus": DeliveryPending}, map[string]any{"deliveryStatus": DeliveryDelivered}))
	})
}

// StalledDelivery names a completed request whose delivery never finished.
type StalledDelivery struct {
	OrgID     uuid.UUID
	RequestID uuid.UUID
}

// stalledDeliveryBatch caps one redelivery pass.
const stalledDeliveryBatch = 50

// ListStalledDeliveries returns completed requests still pending delivery
// after olderThan: their delivery goroutine died with its process.
func (s *Store) ListStalledDeliveries(ctx context.Context, olderThan time.Duration) ([]StalledDelivery, error) {
	const q = `SELECT organization_id, id FROM signing_requests
		WHERE status = $1 AND delivery_status = $2 AND updated_at < now() - make_interval(secs => $3)
		ORDER BY updated_at LIMIT $4`
	rows, err := s.db.Query(ctx, q, StatusCompleted, DeliveryPending, olderThan.Seconds(), stalledDeliveryBatch)
	if err != nil {
		return nil, fmt.Errorf("signing: list stalled deliveries: %w", err)
	}
	defer rows.Close()
	var out []StalledDelivery
	for rows.Next() {
		var d StalledDelivery
		if err := rows.Scan(&d.OrgID, &d.RequestID); err != nil {
			return nil, fmt.Errorf("signing: scan stalled delivery: %w", err)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("signing: stalled deliveries rows: %w", err)
	}
	return out, nil
}

// MarkSignerFailed marks one signer's attempt failed with a redaction-safe reason
// and audits it. It deliberately does NOT touch the request status: an error (or
// timeout) on one signer must leave the request awaiting_signatures and retryable,
// not brick a co-signing request that may already carry other qualified signatures.
// A failed signer is offered the document again (see ListPendingForUser), and a
// successful retry flips them to signed. signerID is the signer row's own id, so it
// addresses an internal member and an external signee alike.
func (s *Store) MarkSignerFailed(ctx context.Context, orgID, id, signerID uuid.UUID, reason string) error {
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		// A signature that already landed stands: a late error must not undo it.
		const markSigner = `UPDATE signing_request_signers SET status=$3 WHERE request_id=$1 AND id=$2 AND status <> $4`
		tag, err := q.Exec(ctx, markSigner, id, signerID, SignerFailed, SignerSigned)
		if err != nil {
			return fmt.Errorf("signing: mark signer failed %s: %w", id, err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		return s.audit.Record(ctx, q, audit.SigningFailed,
			audit.Target{Type: audit.TargetSigningRequest, ID: id.String(), OrgID: &orgID},
			audit.Updated(
				map[string]any{"signer": signerID.String(), "status": SignerPending},
				map[string]any{"signer": signerID.String(), "status": SignerFailed, "error": reason}))
	})
}

// DeclineSigner marks one signer declined with their optional reason and ends the
// whole request: incremental PAdES cannot produce a document a selected signer
// refused, so a single decline is terminal rather than leaving the request
// half-signed. Both updates are guarded so a race loses cleanly rather than
// double-processing: a signer already marked signed reports ErrAlreadySigned, and
// a request no longer awaiting_signatures (already declined, or completed by a
// signature that landed first) reports ErrInvalidRequest. The reason is
// deliberately NOT part of the audit metadata — it is free text a person wrote,
// shown only in the app and in the requester's mail (see notifications.go's
// data-minimisation note). signerID is the signer row's own id, so it addresses
// an internal member and an external signee alike.
func (s *Store) DeclineSigner(ctx context.Context, orgID, id, signerID uuid.UUID, reason string) error {
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		const markSigner = `UPDATE signing_request_signers
			SET status=$3, declined_at=now(), decline_reason=$4
			WHERE request_id=$1 AND id=$2 AND status <> $5`
		tag, err := q.Exec(ctx, markSigner, id, signerID, SignerDeclined, reason, SignerSigned)
		if err != nil {
			return fmt.Errorf("signing: decline signer %s: %w", id, err)
		}
		if tag.RowsAffected() == 0 {
			return ErrAlreadySigned
		}
		const markRequest = `UPDATE signing_requests SET status=$2, updated_at=now()
			WHERE id=$1 AND status=$3`
		tag, err = q.Exec(ctx, markRequest, id, StatusDeclined, StatusAwaitingSignatures)
		if err != nil {
			return fmt.Errorf("signing: decline request %s: %w", id, err)
		}
		if tag.RowsAffected() == 0 {
			return ErrInvalidRequest
		}
		return s.audit.Record(ctx, q, audit.SigningDeclined,
			audit.Target{Type: audit.TargetSigningRequest, ID: id.String(), OrgID: &orgID},
			audit.Updated(map[string]any{"status": StatusAwaitingSignatures},
				map[string]any{"status": StatusDeclined, "signer": signerID.String()}))
	})
}

// MarkReminded records that the signers were just sent a reminder and audits it
// once for the request. The audit entry carries how many were reminded, not who:
// an external signee's address is not the organisation's to publish.
func (s *Store) MarkReminded(ctx context.Context, orgID, id uuid.UUID, signerIDs []uuid.UUID) error {
	if len(signerIDs) == 0 {
		return nil
	}
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		const update = `UPDATE signing_request_signers SET last_reminded_at=now()
			WHERE request_id=$1 AND id = ANY($2)`
		if _, err := q.Exec(ctx, update, id, signerIDs); err != nil {
			return fmt.Errorf("signing: mark signers reminded %s: %w", id, err)
		}
		return s.audit.Record(ctx, q, audit.SigningReminded,
			audit.Target{Type: audit.TargetSigningRequest, ID: id.String(), OrgID: &orgID},
			audit.Created(map[string]any{"signers": len(signerIDs)}))
	})
}

// GetRequest returns a request's metadata (no document bytes) plus its signer rows
// (without names — the service enriches those from the member directory). Scoped by
// org; caller-level authorization (creator/signer/admin) is enforced above.
func (s *Store) GetRequest(ctx context.Context, orgID, id uuid.UUID) (Request, error) {
	const query = `SELECT ` + requestColumns + ` FROM signing_requests r WHERE r.id=$1 AND r.organization_id=$2`
	req, updatedAt, err := scanRequest(s.db.QueryRow(ctx, query, id, orgID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Request{}, ErrNotFound
	}
	if err != nil {
		return Request{}, fmt.Errorf("signing: get request %s: %w", id, err)
	}
	if req.Status == StatusCompleted {
		req.CompletedAt = &updatedAt
	}
	signers, err := s.getSigners(ctx, id)
	if err != nil {
		return Request{}, err
	}
	req.Signers = signers
	return req, nil
}

// getSigners loads one request's signer rows ordered by sign_order. It goes through
// signersFor so a single request and a page of them read the same columns and derive
// a signer's kind the same way.
func (s *Store) getSigners(ctx context.Context, id uuid.UUID) ([]Signer, error) {
	byRequest, err := s.signersFor(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, err
	}
	return byRequest[id], nil
}

// GetSignedDocument returns the final signed PDF + filename, or ErrNotCompleted.
func (s *Store) GetSignedDocument(ctx context.Context, orgID, id uuid.UUID) ([]byte, string, error) {
	const query = `SELECT status, filename, signed_document
		FROM signing_requests WHERE id=$1 AND organization_id=$2`
	var status, filename string
	var doc []byte
	err := s.db.QueryRow(ctx, query, id, orgID).Scan(&status, &filename, &doc)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("signing: get signed document %s: %w", id, err)
	}
	if status != StatusCompleted || len(doc) == 0 {
		return nil, "", ErrNotCompleted
	}
	return doc, filename, nil
}

// ListPendingForUser returns the awaiting-signature requests where userID still
// has to sign and it is their turn: their own signer row is not yet signed (pending
// or a failed attempt they can retry), and for sequential mode every signer with a
// lower sign_order has already signed. Newest first.
func (s *Store) ListPendingForUser(ctx context.Context, orgID, userID uuid.UUID) ([]Request, error) {
	const query = `
		SELECT ` + requestColumns + `
		FROM signing_requests r
		JOIN signing_request_signers me ON me.request_id = r.id AND me.user_id = $2
		WHERE r.organization_id = $1
			AND r.status = $3
			AND me.status <> $4
			AND (
				r.signing_mode = $5
				OR NOT EXISTS (
					SELECT 1 FROM signing_request_signers earlier
					WHERE earlier.request_id = r.id
						AND earlier.sign_order < me.sign_order
						AND earlier.status <> $4
				)
			)
		ORDER BY r.created_at DESC, r.id DESC`
	rows, err := s.db.Query(ctx, query, orgID, userID, StatusAwaitingSignatures,
		SignerSigned, ModeParallel)
	if err != nil {
		return nil, fmt.Errorf("signing: list pending for user %s: %w", userID, err)
	}
	return s.scanRequestList(ctx, rows)
}

// Page-size bounds for ListRequests. This is the single authority that clamps the
// history page size — the handler passes the raw ?limit through (0 when unset or
// unparseable) and this brings it into range.
const (
	defaultPageLimit = 25
	maxPageLimit     = 100
)

// ListRequests returns the org's signing requests, newest first, cursor-paginated.
// An empty cursor starts at the newest; the returned cursor is empty when there is
// no further page.
func (s *Store) ListRequests(ctx context.Context, orgID uuid.UUID, cursor string, limit int) ([]Request, string, error) {
	return s.listRequests(ctx, orgID, requestFilter{}, cursor, limit)
}

// ListRequestsInvolving is ListRequests narrowed to the requests a member made or
// is a signer of: what a member who is not an admin may read.
func (s *Store) ListRequestsInvolving(ctx context.Context, orgID, userID uuid.UUID, cursor string, limit int) ([]Request, string, error) {
	return s.listRequests(ctx, orgID, requestFilter{involving: &userID}, cursor, limit)
}

// ListAPIRequests is ListRequests narrowed to the requests the organisation's own
// software made with an API key, which are the ones a key may read.
func (s *Store) ListAPIRequests(ctx context.Context, orgID uuid.UUID, cursor string, limit int) ([]Request, string, error) {
	return s.listRequests(ctx, orgID, requestFilter{createdVia: CreatedViaAPI}, cursor, limit)
}

// requestFilter narrows a page of the org's requests. The zero value keeps all.
type requestFilter struct {
	// createdVia keeps only the requests made that way.
	createdVia string
	// involving keeps only the requests this member made or is a signer of.
	involving *uuid.UUID
}

// listRequests pages the org's requests that pass filter.
func (s *Store) listRequests(ctx context.Context, orgID uuid.UUID, filter requestFilter, cursor string, limit int) ([]Request, string, error) {
	if limit <= 0 || limit > maxPageLimit {
		limit = defaultPageLimit
	}
	curTime, curID, hasCursor, err := decodeCursor(cursor)
	if err != nil {
		return nil, "", err
	}
	// The first page starts above every row, so one query serves both.
	var afterTime *time.Time
	var afterID *uuid.UUID
	if hasCursor {
		afterTime, afterID = &curTime, &curID
	}
	//nolint:gosec // limit is clamped to [1,100] above.
	query := `SELECT ` + requestColumns + ` FROM signing_requests r
		WHERE r.organization_id=$1
			AND ($2::timestamptz IS NULL OR (r.created_at, r.id) < ($2, $3))
			AND ($4 = '' OR r.created_via = $4)
			AND ($5::uuid IS NULL OR r.created_by = $5 OR EXISTS (
				SELECT 1 FROM signing_request_signers sg
				WHERE sg.request_id = r.id AND sg.user_id = $5))
		ORDER BY r.created_at DESC, r.id DESC LIMIT ` + strconv.Itoa(limit+1)
	rows, err := s.db.Query(ctx, query, orgID, afterTime, afterID, filter.createdVia, filter.involving)
	if err != nil {
		return nil, "", fmt.Errorf("signing: list requests org %s: %w", orgID, err)
	}
	requests, err := s.scanRequestList(ctx, rows)
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(requests) > limit {
		last := requests[limit-1]
		next = encodeCursor(last.CreatedAt, last.ID)
		requests = requests[:limit]
	}
	return requests, next, nil
}

// scanRequestList scans request rows, then loads each request's signers. rows is
// closed here.
func (s *Store) scanRequestList(ctx context.Context, rows pgx.Rows) ([]Request, error) {
	var requests []Request
	for rows.Next() {
		req, updatedAt, err := scanRequest(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("signing: scan request: %w", err)
		}
		if req.Status == StatusCompleted {
			req.CompletedAt = &updatedAt
		}
		requests = append(requests, req)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	if len(requests) == 0 {
		return requests, nil
	}
	// Load all signers in one query rather than one per request (the history page
	// and the 2s To-sign poll would otherwise be N+1).
	ids := make([]uuid.UUID, len(requests))
	for i := range requests {
		ids[i] = requests[i].ID
	}
	byRequest, err := s.signersFor(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range requests {
		requests[i].Signers = byRequest[requests[i].ID]
	}
	return requests, nil
}

// signersFor loads the signer rows for many requests in one query, grouped by
// request id (ordered by sign_order within each). An internal member's name/email is
// left to the service to enrich from the member directory; an external signee carries
// their own, since there is no directory to look them up in.
func (s *Store) signersFor(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]Signer, error) {
	const query = `SELECT request_id, id, user_id, external_email, external_name, sign_order, status,
			signed_at, declined_at, decline_reason, last_reminded_at
		FROM signing_request_signers WHERE request_id = ANY($1) ORDER BY request_id, sign_order, id`
	rows, err := s.db.Query(ctx, query, ids)
	if err != nil {
		return nil, fmt.Errorf("signing: list signers for %d requests: %w", len(ids), err)
	}
	defer rows.Close()
	out := make(map[uuid.UUID][]Signer, len(ids))
	var signerIDs []uuid.UUID
	for rows.Next() {
		var requestID uuid.UUID
		var sg Signer
		var email, name string
		if err := rows.Scan(&requestID, &sg.ID, &sg.UserID, &email, &name,
			&sg.Order, &sg.Status, &sg.SignedAt, &sg.DeclinedAt, &sg.DeclineReason, &sg.LastRemindedAt); err != nil {
			return nil, fmt.Errorf("signing: scan signer: %w", err)
		}
		sg.Kind = KindInternal
		if sg.UserID == nil {
			sg.Kind, sg.Email, sg.Name = KindExternal, email, name
		}
		out[requestID] = append(out[requestID], sg)
		signerIDs = append(signerIDs, sg.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	placements, err := s.placementsFor(ctx, signerIDs)
	if err != nil {
		return nil, err
	}
	for _, signers := range out {
		for i := range signers {
			signers[i].Placements = placements[signers[i].ID]
		}
	}
	return out, nil
}

// placementsFor loads the visible-mark placements of many signers in one query,
// grouped by signer id. It is a second query rather than a join so a signer with no
// placements — every signer of a request created before placements existed — still
// reads as one row, and so the signer list is not multiplied by its placements.
func (s *Store) placementsFor(ctx context.Context, signerIDs []uuid.UUID) (map[uuid.UUID][]Placement, error) {
	if len(signerIDs) == 0 {
		return nil, nil
	}
	const query = `SELECT signer_id, kind, page, x, y, width, height
		FROM signing_signer_placements WHERE signer_id = ANY($1) ORDER BY signer_id, kind, page`
	rows, err := s.db.Query(ctx, query, signerIDs)
	if err != nil {
		return nil, fmt.Errorf("signing: list placements for %d signers: %w", len(signerIDs), err)
	}
	defer rows.Close()
	out := make(map[uuid.UUID][]Placement, len(signerIDs))
	for rows.Next() {
		var signerID uuid.UUID
		var p Placement
		if err := rows.Scan(&signerID, &p.Kind, &p.Page, &p.X, &p.Y, &p.Width, &p.Height); err != nil {
			return nil, fmt.Errorf("signing: scan placement: %w", err)
		}
		out[signerID] = append(out[signerID], p)
	}
	return out, rows.Err()
}

// scanRow is the subset of pgx.Row/pgx.Rows scanRequest reads from.
type scanRow interface {
	Scan(dest ...any) error
}

// requestColumns are a request's columns as every read selects them, from
// signing_requests aliased r, in the order scanRequest reads them.
const requestColumns = `r.id, r.status, r.filename, r.signing_mode, r.created_by, r.created_via,
	r.notify_signers, r.return_url, r.recipient_channel, r.recipient_name, r.recipient_address,
	r.message, r.delivery_status, r.delivery_error, r.error, r.created_at, r.updated_at`

// scanRequest scans one request row (requestColumns) and returns the request plus
// its updated_at (used to derive CompletedAt). A request made over the API has no
// creator: its CreatedBy stays the zero id.
func scanRequest(row scanRow) (Request, time.Time, error) {
	var r Request
	var updatedAt time.Time
	var createdBy *uuid.UUID
	err := row.Scan(&r.ID, &r.Status, &r.Filename, &r.Mode, &createdBy, &r.CreatedVia,
		&r.NotifySigners, &r.ReturnURL, &r.RecipientChannel,
		&r.RecipientName, &r.RecipientAddress, &r.Message, &r.DeliveryStatus, &r.DeliveryError,
		&r.Error, &r.CreatedAt, &updatedAt)
	if createdBy != nil {
		r.CreatedBy = *createdBy
	}
	return r, updatedAt, err
}

// encodeCursor / decodeCursor keyset-encode (created_at, id) for stable, gap-free
// pagination independent of inserts.
func encodeCursor(t time.Time, id uuid.UUID) string {
	raw := strconv.FormatInt(t.UTC().UnixNano(), 10) + "|" + id.String()
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(cursor string) (time.Time, uuid.UUID, bool, error) {
	if cursor == "" {
		return time.Time{}, uuid.Nil, false, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, uuid.Nil, false, ErrInvalidRequest
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 {
		return time.Time{}, uuid.Nil, false, ErrInvalidRequest
	}
	nanos, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return time.Time{}, uuid.Nil, false, ErrInvalidRequest
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return time.Time{}, uuid.Nil, false, ErrInvalidRequest
	}
	return time.Unix(0, nanos).UTC(), id, true, nil
}

// newExternalToken mints an external signee's invitation token: the raw value for
// the mail and the SHA-256 hash that is all the database keeps, so a leaked dump
// cannot be replayed as a signing link. Same construction as an org invitation
// (internal/organization).
func newExternalToken() (string, [sha256.Size]byte, error) {
	b := make([]byte, externalTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", [sha256.Size]byte{}, fmt.Errorf("signing: external signing token: %w", err)
	}
	raw := base64.RawURLEncoding.EncodeToString(b)
	return raw, sha256.Sum256([]byte(raw)), nil
}

func hashExternalToken(raw string) [sha256.Size]byte {
	return sha256.Sum256([]byte(raw))
}

func encodeCertPEM(cert *x509.Certificate) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw}))
}

func encodeChainPEM(chain []*x509.Certificate) string {
	var b strings.Builder
	for _, c := range chain {
		b.WriteString(encodeCertPEM(c))
	}
	return b.String()
}

func decodeChainPEM(s string) ([]*x509.Certificate, error) {
	var chain []*x509.Certificate
	rest := []byte(s)
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("signing: decode stored certificate: %w", err)
		}
		chain = append(chain, cert)
	}
	return chain, nil
}

func splitAlgo(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}
