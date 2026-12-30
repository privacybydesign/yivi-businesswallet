package proofing

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/bits"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/crypto"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/email"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

// RequestStore persists proofing requests. The engine session token is sealed
// with the same deployment key as the org's API key.
type RequestStore struct {
	db database.DB
	// locks is where advisoryLock's long-held transactions run; db unless
	// UseLockPool set a pool of their own.
	locks  database.DB
	audit  audit.Recorder
	cipher *crypto.Cipher
}

func NewRequestStore(db database.DB, recorder audit.Recorder, cipher *crypto.Cipher) *RequestStore {
	return &RequestStore{db: db, locks: db, audit: recorder, cipher: cipher}
}

// UseLockPool moves the locks held across a whole operation onto locks. Their
// holder does its work on db, so sharing one pool lets enough holders starve
// each other of the second connection they all wait for.
func (s *RequestStore) UseLockPool(locks database.DB) {
	s.locks = locks
}

// requestColumns is the SELECT list scanRequest reads, over requestFrom.
const requestColumns = `r.id, r.organization_id, r.requested_by,
	COALESCE(NULLIF(TRIM(COALESCE(u.given_names, '') || ' ' || COALESCE(u.last_name, '')), ''), u.email, ''),
	r.subject_name, r.subject_email, r.flow_id, r.flow_name, r.status, r.link_expires_at,
	COALESCE(r.assurance_level, ''), COALESCE(r.eidas_level, ''), COALESCE(r.error_code, ''),
	r.created_at, r.updated_at, r.completed_at, r.checked_at,
	r.ips_session_id, r.ips_session_token_ciphertext, r.ips_session_expires_at, r.ips_session_ended_at,
	COALESCE(r.ips_session_ttl_seconds, 0), r.subject_user_id, COALESCE(r.flow_version, 0),
	r.subject_kind, r.proofed_name_ciphertext, st.data_retention_days, st.legal_retention_months,
	r.api_key_id, COALESCE(k.name, ''), COALESCE(r.method, ''), string_to_array(COALESCE(r.yivi_transaction_id, ''), ' '), r.yivi_browser_hash,
	COALESCE(r.required_assurance_level, ''), r.link_token_hash IS NOT NULL,
	r.cancelled_at, COALESCE(r.cancelled_by, ''), r.purged_at, COALESCE(r.redirect_url, ''), COALESCE(r.language, ''), r.diplomas,
	(SELECT min(d.created_at) FROM identity_proofing_request_diplomas d WHERE d.request_id = r.id),
	r.expects_subject, r.expected_birth_date_ciphertext, r.flow_kind, r.data_export_until, r.data_matches_kept,
	r.data_matches_held, r.data_held_until, r.retention_override_seconds, r.address, r.address_ciphertext, r.address_added_at,
	` + stepReviewColumns + `,
	r.employment, r.employment_ciphertext, r.employment_added_at, COALESCE(r.review_reason, ''), r.check_review_reasons,
	r.document_scan, COALESCE(r.document_scan_transaction_id, ''), r.document_scanned_at, ` + purgeAtColumn + `,
	` + sealChecksColumn + `, r.test, r.brand_id`

// inOrgMode keeps a request r to the mode its org is in now: a test org sees
// only its test requests, a live org only its real ones.
const inOrgMode = `r.test = (SELECT o.test_mode FROM organizations o WHERE o.id = r.organization_id)`

// purgeAtColumn is when a request is purged: purge_at, which every write to
// its inputs stores (refreshPurgeAt), shown only once it settled. NULL while
// it runs or awaits review. One whose session never got attached
// (CreateRequest failed between the two writes) settles when its link would
// have lapsed.
const purgeAtColumn = `CASE WHEN r.cancelled_at IS NULL AND r.ips_session_ended_at IS NULL
		AND r.status IN ('pending', 'in_progress') AND COALESCE(r.ips_session_expires_at, r.link_expires_at) > now()
		THEN NULL ELSE r.purge_at END`

// effectiveStatusColumn is Request.EffectiveStatus in SQL, at the database's
// now(): what a list narrowed by status matches, so that its cap counts only
// the requests that read in that status, and an unfinished one whose link or
// session lapsed is not taken for a running one.
// TestRequestListByEffectiveStatus holds the two to each other.
const effectiveStatusColumn = `CASE
		WHEN r.cancelled_at IS NOT NULL THEN 'cancelled'
		WHEN r.link_token_hash IS NOT NULL AND r.ips_session_id IS NULL AND r.purged_at IS NULL
			AND r.status = 'pending' AND r.link_expires_at > now() THEN r.status
		WHEN r.status IN ('pending', 'in_progress') AND NOT COALESCE(r.ips_session_id IS NOT NULL
			AND r.ips_session_ended_at IS NULL AND r.ips_session_expires_at > now(), false) THEN 'expired'
		WHEN r.status = 'needs_review' AND r.ips_session_id IS NOT NULL
			AND r.ips_session_ended_at IS NOT NULL THEN 'expired'
		ELSE r.status END`

// dataRequestReviewMonths is how long a data request may wait in review: GDPR
// Art. 12(3)'s month to answer, a calendar month from when the person was proven
// (completed_at): 16 Oct to 16 Nov, 31 Jan to the end of February. Its purge
// comes up then (lapseReview), the "Answer by" the Reviews page shows.
const dataRequestReviewMonths = 1

// settledAt is when an external request ended, for what is counted from it:
// cancelled, its session ended, decided, or else its running session's or
// unstarted link's cap.
const settledAt = `COALESCE(r.cancelled_at, r.ips_session_ended_at,
			CASE WHEN r.status IN ('approved', 'rejected')
				OR (r.status = 'needs_review' AND r.flow_kind = 'identity') THEN r.completed_at END,
			CASE WHEN r.status IN ('pending', 'in_progress') THEN r.ips_session_expires_at END,
			CASE WHEN r.status = 'pending' AND r.ips_session_id IS NULL THEN r.link_expires_at END)`

// legalHeld is an external identity check its org's legal retention holds: an
// approved one, which proved who the person is. An unstarted, expired,
// cancelled or rejected check proved nobody, so the law keeps nothing of it.
const legalHeld = `r.subject_kind = 'external' AND r.flow_kind = 'identity' AND r.status = 'approved'`

// legalHeldUntil is when an external identity check the legal retention holds
// (legalHeld) may be erased: that long after it ended. NULL for any other
// request, one already purged, and an org with no legal retention.
const legalHeldUntil = `CASE WHEN ` + legalHeld + ` AND r.purged_at IS NULL
		THEN ` + settledAt + ` + make_interval(months => st.legal_retention_months) END`

// setPurgeAt stores purge_at on the requests r its WHERE (appended, over $1)
// selects; $2 is dataRequestReviewMonths, $3 proofedNameRetention in seconds
// and $4 defaultDataRetentionDays. It is the one rule for when a request is
// purged, so ListPurgeDue reads an index instead of computing it for every
// unpurged row:
//   - its retention (its flow's override, else for an external person's the
//     org's data_retention_days, or defaultDataRetentionDays in an org that
//     saved no settings, else proofedNameRetention: a member's) after it
//     settled (settledAt), and for an approved external identity check
//     (legalHeld) never before the org's legal retention has passed. The
//     later of two moments, not of two intervals: PostgreSQL compares a month
//     to 30 days. A cap is stored before it passes; the purge asks
//     purge_at <= now(), which holds only after the cap anyway, since a
//     retention is never zero. An identity review counts as settled when it
//     went there: undecided, it is kept no longer than a decided one, the
//     most its subject was told.
//   - a data request in review: dataRequestReviewMonths after it went there,
//     counted on the calendar in UTC, so the day does not hang on the
//     database session's time zone.
//   - an approved erasure: when it was decided. Its decision purges it at
//     once; this is the retry when that purge failed.
//
// The org's retention is read in the statement: OrgSettingsStore.Save (and
// its SaveSession and SaveLegalRetention wrappers) sets it again for the
// org's requests (refreshOrgPurgeAt).
const setPurgeAt = `UPDATE identity_proofing_requests r SET purge_at = LEAST(
		GREATEST(` + settledAt + `
			+ COALESCE(make_interval(secs => r.retention_override_seconds),
				CASE WHEN r.subject_kind = 'external' THEN make_interval(days => COALESCE((
					SELECT st.data_retention_days FROM identity_proofing_settings st
					WHERE st.organization_id = r.organization_id), $4)) END,
				make_interval(secs => $3)),
			CASE WHEN ` + legalHeld + ` THEN ` + settledAt + `
				+ (SELECT make_interval(months => st.legal_retention_months) FROM identity_proofing_settings st
					WHERE st.organization_id = r.organization_id) END),
		CASE WHEN r.status = 'needs_review' AND r.flow_kind IN ('data_access', 'data_erasure')
			THEN (r.completed_at AT TIME ZONE 'UTC' + make_interval(months => $2)) AT TIME ZONE 'UTC' END,
		CASE WHEN r.status = 'approved' AND r.flow_kind = 'data_erasure' THEN r.completed_at END)
	WHERE `

// refreshPurgeAt stores purge_at (setPurgeAt) for requests ids. Every write to
// one of its inputs (status, cancelled_at, ips_session_ended_at, completed_at,
// ips_session_expires_at, ips_session_id, link_expires_at, flow_kind,
// retention_override_seconds) calls it on the same q, after the write, so the
// two commit together.
func refreshPurgeAt(ctx context.Context, q database.Querier, ids ...uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	if _, err := q.Exec(ctx, setPurgeAt+`r.id = ANY($1)`, ids, dataRequestReviewMonths, proofedNameRetention.Seconds(),
		defaultDataRetentionDays); err != nil {
		return fmt.Errorf("proofing: set purge time requests %v: %w", ids, err)
	}
	return nil
}

// refreshOrgPurgeAt stores purge_at again for every unpurged external request
// of org id: its retention or its legal retention changed, which a flow's own
// retention does not escape. The caller holds the org's settings
// (lockSettings, settingsLockWrite), which a request insert waits on
// (settingsLockCreate), so no request is created against the old retention
// while this runs and stays stale. It locks the rows in id order before it
// writes them, so it never deadlocks another statement that does too.
func refreshOrgPurgeAt(ctx context.Context, q database.Querier, id uuid.UUID) error {
	if _, err := q.Exec(ctx, `SELECT id FROM identity_proofing_requests
		WHERE organization_id = $1 AND subject_kind = 'external' AND purged_at IS NULL
		ORDER BY id FOR NO KEY UPDATE`, id); err != nil {
		return fmt.Errorf("proofing: lock requests org %s: %w", id, err)
	}
	if _, err := q.Exec(ctx, setPurgeAt+`r.organization_id = $1 AND r.subject_kind = 'external' AND r.purged_at IS NULL`,
		id, dataRequestReviewMonths, proofedNameRetention.Seconds(), defaultDataRetentionDays); err != nil {
		return fmt.Errorf("proofing: set purge time org %s: %w", id, err)
	}
	return nil
}

// HeldUntil is when the org's legal retention lets its request id be erased
// (legalHeldUntil); nil when it holds nothing of it.
func (s *RequestStore) HeldUntil(ctx context.Context, orgID, id uuid.UUID) (*time.Time, error) {
	var until *time.Time
	err := s.db.QueryRow(ctx, `SELECT `+legalHeldUntil+` FROM identity_proofing_requests r
		LEFT JOIN identity_proofing_settings st ON st.organization_id = r.organization_id
		WHERE r.id = $1 AND r.organization_id = $2`, id, orgID).Scan(&until)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrRequestNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("proofing: legal hold request %s: %w", id, err)
	}
	return until, nil
}

// IdentitySessions lists the engine sessions of the org's unpurged external
// identity checks, grouped by the retention override each was sent with (0 for
// none).
func (s *RequestStore) IdentitySessions(ctx context.Context, orgID uuid.UUID) (map[time.Duration][]string, error) {
	rows, err := s.db.Query(ctx, `SELECT COALESCE(retention_override_seconds, 0), array_agg(ips_session_id)
		FROM identity_proofing_requests
		WHERE organization_id = $1 AND subject_kind = 'external' AND flow_kind = 'identity'
			AND purged_at IS NULL AND ips_session_id IS NOT NULL
		GROUP BY 1`, orgID)
	if err != nil {
		return nil, fmt.Errorf("proofing: list identity sessions org %s: %w", orgID, err)
	}
	defer rows.Close()
	out := map[time.Duration][]string{}
	for rows.Next() {
		var seconds int
		var ids []string
		if err := rows.Scan(&seconds, &ids); err != nil {
			return nil, fmt.Errorf("proofing: scan identity sessions org %s: %w", orgID, err)
		}
		out[time.Duration(seconds)*time.Second] = ids
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("proofing: list identity sessions org %s: %w", orgID, err)
	}
	return out, nil
}

// requestFrom joins a request to its sender and its org's settings.
const requestFrom = ` FROM identity_proofing_requests r
	LEFT JOIN users u ON u.id = r.requested_by
	LEFT JOIN identity_proofing_settings st ON st.organization_id = r.organization_id
	LEFT JOIN identity_proofing_api_keys k ON k.id = r.api_key_id`

func (s *RequestStore) scanRequest(row pgx.Row) (Request, error) {
	var r Request
	var sessionID *string
	var tokenCT []byte
	var sessionExpiresAt, sessionEndedAt *time.Time
	var sessionTTLSeconds int
	var nameCT, birthDateCT, addressCT, employmentCT []byte
	var sealChecksJSON []byte
	var retentionDays, legalMonths, overrideSeconds, heldSessions *int
	var heldUntil *time.Time
	if err := row.Scan(&r.ID, &r.OrganizationID, &r.RequestedBy, &r.RequestedByName,
		&r.SubjectName, &r.SubjectEmail, &r.FlowID, &r.FlowName, &r.Status, &r.LinkExpiresAt,
		&r.AssuranceLevel, &r.EIDASLevel, &r.ErrorCode, &r.CreatedAt, &r.UpdatedAt, &r.CompletedAt, &r.CheckedAt,
		&sessionID, &tokenCT, &sessionExpiresAt, &sessionEndedAt, &sessionTTLSeconds, &r.SubjectUserID, &r.FlowVersion,
		&r.SubjectKind, &nameCT, &retentionDays, &legalMonths, &r.APIKeyID, &r.APIKeyName, &r.Method, &r.yiviTransactions, &r.yiviBrowser,
		&r.RequiredAssuranceLevel, &r.Hosted, &r.CancelledAt, &r.CancelledBy, &r.PurgedAt, &r.RedirectURL, &r.Language,
		&r.Diplomas, &r.DiplomasAddedAt, &r.ExpectsSubject, &birthDateCT, &r.FlowKind, &r.DataExportUntil, &r.DataMatchesKept,
		&heldSessions, &heldUntil, &overrideSeconds,
		&r.Address, &addressCT, &r.AddressAddedAt, &r.AddressReview, &r.AddressReviewedAt, &r.EmploymentReview, &r.EmploymentReviewedAt, &r.DiplomasReview, &r.DiplomasReviewedAt, &r.StepReviewDueAt, &r.IdentityReviewedAt, &r.Employment, &employmentCT, &r.EmploymentAddedAt, &r.ReviewReason, &r.CheckReviewReasons,
		&r.DocumentScan, &r.documentScanTransactionID, &r.DocumentScannedAt, &r.PurgeAt,
		&sealChecksJSON, &r.Test, &r.BrandID); err != nil {
		return Request{}, err
	}
	if err := readSealChecks(&r, sealChecksJSON); err != nil {
		return Request{}, err
	}
	r.NameRetention, r.RetentionOverride = nameRetention(r.External(), retentionDays, overrideSeconds)
	// A name is personal data of the check, kept as long as the law says once
	// it is approved (RecordOutcome).
	if legalMonths != nil && r.External() && r.FlowKind == FlowIdentity {
		r.legalNameRetention = LegalRetention{Months: *legalMonths}.longest()
	}
	if heldSessions != nil && heldUntil != nil {
		r.DataHold = &DataHold{Sessions: *heldSessions, Until: *heldUntil}
	}
	var err error
	if r.ProofedName, err = s.openSealed(r.ID, "proofed name", nameCT); err != nil {
		return Request{}, err
	}
	if r.expectedBirthDate, err = s.openSealed(r.ID, "expected birth date", birthDateCT); err != nil {
		return Request{}, err
	}
	if err := s.openSubjectDetails(&r, addressCT, employmentCT); err != nil {
		return Request{}, err
	}
	if sessionID != nil {
		if s.cipher == nil {
			return Request{}, ErrNoEncryptionKey
		}
		token, err := s.cipher.Decrypt(tokenCT)
		if err != nil {
			return Request{}, &unreadableRequestError{id: r.ID, err: fmt.Errorf("proofing: decrypt session token request %s: %w", r.ID, err)}
		}
		r.session = &ipsSession{
			ID: *sessionID, Token: string(token), EndedAt: sessionEndedAt,
			TTL: time.Duration(sessionTTLSeconds) * time.Second,
		}
		if sessionExpiresAt != nil {
			r.session.ExpiresAt = *sessionExpiresAt
		}
	}
	return r, nil
}

// openSubjectDetails decrypts the subject's address and employment statement
// into r, each where the request holds one.
func (s *RequestStore) openSubjectDetails(r *Request, addressCT, employmentCT []byte) error {
	if addressCT != nil {
		addr, err := s.decryptAddress(r.ID, addressCT)
		if err != nil {
			return err
		}
		r.SubjectAddress = addr
	}
	if employmentCT != nil {
		emp, err := s.decryptEmployment(r.ID, employmentCT)
		if err != nil {
			return err
		}
		r.SubjectEmployment = emp
	}
	return nil
}

// nameRetention is how long a request's proofed name is kept, and the flow's
// override of the retention, zero when the flow sets none: the wallet's own
// retention for a member's request, the org's for an external person's
// (retentionDays, the default for an org without settings), and the override
// (overrideSeconds) over either.
func nameRetention(external bool, retentionDays, overrideSeconds *int) (keep, override time.Duration) {
	keep = proofedNameRetention
	if external {
		days := defaultDataRetentionDays
		if retentionDays != nil {
			days = *retentionDays
		}
		keep = SessionSettings{DataRetentionDays: days}.DataRetention()
	}
	if overrideSeconds != nil {
		override = time.Duration(*overrideSeconds) * time.Second
		keep = override
	}
	return keep, override
}

// openSealed opens what, a sealed field of request id; a field not set opens
// to "".
func (s *RequestStore) openSealed(id uuid.UUID, what string, ciphertext []byte) (string, error) {
	if ciphertext == nil {
		return "", nil
	}
	if s.cipher == nil {
		return "", ErrNoEncryptionKey
	}
	plain, err := s.cipher.Decrypt(ciphertext)
	if err != nil {
		return "", &unreadableRequestError{id: id, err: fmt.Errorf("proofing: decrypt %s request %s: %w", what, id, err)}
	}
	return string(plain), nil
}

// unreadableRequestError is a request row whose sealed fields do not open: a
// failure of that row, not of the read it is in.
type unreadableRequestError struct {
	id  uuid.UUID
	err error
}

func (e *unreadableRequestError) Error() string { return e.err.Error() }
func (e *unreadableRequestError) Unwrap() error { return e.err }

// NewStoredRequest is a request about to be stored. Its the engine session is already
// created and is attached right after (AttachSession).
type NewStoredRequest struct {
	ID    uuid.UUID
	OrgID uuid.UUID
	// RequestedBy is the member who sent it, APIKeyID the key that created
	// it; exactly one is set.
	RequestedBy   *uuid.UUID
	APIKeyID      *uuid.UUID
	Subject       Subject
	Flow          proofingprovider.Flow
	LinkExpiresAt time.Time
	// Method is the app the session was created for; the engine's later report of
	// the app the subject used replaces it.
	Method  proofingprovider.Method
	Channel Channel
	// LinkTokenHash is set for a hosted request: the SHA-256 of its link's token.
	LinkTokenHash []byte
	// RedirectURL and Language are a hosted request's; empty for none.
	RedirectURL string
	Language    email.Locale
	// Diplomas is the flow's DiplomaMode at send; empty is off.
	Diplomas DiplomaMode
	// Address is the flow's AddressMode at send; empty is off.
	Address AddressMode
	// Employment is the flow's EmploymentMode at send; empty is off.
	Employment EmploymentMode
	// ReferencePhoto is a hosted request's reference photo, held sealed until
	// its subject starts the session (ReferencePhoto); nil for none.
	ReferencePhoto *proofingprovider.Image
	// FlowKind is the flow's kind at send; empty is FlowIdentity.
	FlowKind FlowKind
	// BrandID is the brand the request wears; nil for none.
	BrandID *uuid.UUID
}

// Create stores a new request and audits identity_proofing.requested in the same
// transaction.
func (s *RequestStore) Create(ctx context.Context, in NewStoredRequest) (Request, error) {
	// The expected birth date is personal data the sender typed: sealed, and
	// never audited (the audit records only that a person was expected).
	var photoCT []byte
	var photoMime *string
	if in.ReferencePhoto != nil {
		var err error
		if photoCT, err = s.encryptText("reference photo org "+in.OrgID.String(), in.ReferencePhoto.Base64); err != nil {
			return Request{}, err
		}
		photoMime = &in.ReferencePhoto.MimeType
	}

	var birthDateCT []byte
	if in.Subject.BirthDate != "" {
		var err error
		if birthDateCT, err = s.encryptText("expected birth date org "+in.OrgID.String(), in.Subject.BirthDate); err != nil {
			return Request{}, err
		}
	}

	err := database.InTx(ctx, s.db, func(q database.Querier) error {
		// Before the row: a retention change in flight finishes first, and the
		// next waits for this insert (lockSettings' lock order).
		if in.Subject.Kind == SubjectExternal {
			if err := lockSettings(ctx, q, in.OrgID, settingsLockCreate); err != nil {
				return err
			}
		}

		const insert = `INSERT INTO identity_proofing_requests
			(id, organization_id, requested_by, subject_user_id, subject_kind, subject_name, subject_email,
			 flow_id, flow_name, flow_version, link_expires_at, api_key_id, method, required_assurance_level,
			 link_token_hash, redirect_url, language, diplomas, expects_subject, expected_birth_date_ciphertext,
			 reference_photo_ciphertext, reference_photo_mime, flow_kind, retention_override_seconds, address, employment,
			 document_scan, brand_id, test)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NULLIF($13, ''), NULLIF($14, ''),
				$15, NULLIF($16, ''), NULLIF($17, ''), COALESCE(NULLIF($18, ''), 'off'),
				$19, $20, $21, $22, COALESCE(NULLIF($23, ''), 'identity'), NULLIF($24, 0), COALESCE(NULLIF($25, ''), 'off'),
				COALESCE(NULLIF($26, ''), 'off'), $27, $28, (SELECT test_mode FROM organizations WHERE id = $2))`
		if _, err := q.Exec(ctx, insert, in.ID, in.OrgID, in.RequestedBy, in.Subject.UserID, string(in.Subject.Kind),
			in.Subject.Name, in.Subject.Email, in.Flow.ID, in.Flow.Name, in.Flow.Version, in.LinkExpiresAt,
			in.APIKeyID, string(in.Method), in.Flow.RequiredAssuranceLevel, in.LinkTokenHash,
			in.RedirectURL, string(in.Language), string(in.Diplomas), birthDateCT != nil, birthDateCT,
			photoCT, photoMime, string(in.FlowKind), in.Flow.RetentionOverrideSeconds, string(in.Address),
			string(in.Employment), takesDocumentPhoto(in.Flow), in.BrandID); err != nil {
			return fmt.Errorf("proofing: create request org %s: %w", in.OrgID, err)
		}

		if err := refreshPurgeAt(ctx, q, in.ID); err != nil {
			return err
		}

		// A hosted link lapses unstarted at link_expires_at: wake the deadline job.
		if in.LinkTokenHash != nil {
			if err := database.Notify(ctx, q, SessionChannel); err != nil {
				return err
			}
		}

		return s.audit.Record(ctx, q, audit.IdentityProofingRequested,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: in.ID.String(), OrgID: &in.OrgID},
			audit.Created(in.auditFields()))
	})
	if err != nil {
		return Request{}, err
	}
	return s.get(ctx, in.ID)
}

// encryptText seals one text column of a request; what names it and its owner.
func (s *RequestStore) encryptText(what, plain string) ([]byte, error) {
	if s.cipher == nil {
		return nil, ErrNoEncryptionKey
	}
	sealed, err := s.cipher.Encrypt([]byte(plain))
	if err != nil {
		return nil, fmt.Errorf("proofing: encrypt %s: %w", what, err)
	}
	return sealed, nil
}

// auditFields is what identity_proofing.requested records of in: whether it
// expects a subject and holds a reference photo, never the values.
func (in NewStoredRequest) auditFields() map[string]any {
	fields := withAuditSubject(map[string]any{
		"flowId": in.Flow.ID, "flowName": in.Flow.Name, "flowVersion": in.Flow.Version,
		"channel": string(in.Channel),
	}, in.Subject.Name, in.Subject.Email)
	if in.Diplomas.asked() {
		fields["diplomas"] = string(in.Diplomas)
	}
	if in.Address.asked() {
		fields["address"] = string(in.Address)
	}
	if in.Employment.asked() {
		fields["employment"] = string(in.Employment)
	}
	if takesDocumentPhoto(in.Flow) {
		fields["documentScan"] = true
	}
	if in.BrandID != nil {
		fields["brandId"] = in.BrandID.String()
	}
	if in.Subject.BirthDate != "" {
		fields["expectsSubject"] = true
	}
	if in.ReferencePhoto != nil {
		fields["referencePhoto"] = true
	}
	fields = withMethod(fields, in.Method)
	for key, id := range map[string]*uuid.UUID{"subjectUserId": in.Subject.UserID, "apiKeyId": in.APIKeyID} {
		if id != nil {
			fields[key] = id.String()
		}
	}
	if in.Subject.Kind == SubjectExternal {
		fields["external"] = true
	}
	return fields
}

// ReferencePhoto is the reference photo a hosted request holds until its
// subject starts it; nil when it holds none. Read only at start, never with
// the request, so a list read decrypts no photo.
func (s *RequestStore) ReferencePhoto(ctx context.Context, req Request) (*proofingprovider.Image, error) {
	var photoCT []byte
	var mime *string
	err := s.db.QueryRow(ctx, `SELECT reference_photo_ciphertext, reference_photo_mime
		FROM identity_proofing_requests WHERE id = $1`, req.ID).Scan(&photoCT, &mime)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrRequestNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("proofing: read reference photo request %s: %w", req.ID, err)
	}
	if photoCT == nil || mime == nil {
		return nil, nil
	}
	if s.cipher == nil {
		return nil, ErrNoEncryptionKey
	}
	photo, err := s.cipher.Decrypt(photoCT)
	if err != nil {
		return nil, fmt.Errorf("proofing: decrypt reference photo request %s: %w", req.ID, err)
	}
	return &proofingprovider.Image{MimeType: *mime, Base64: string(photo)}, nil
}

// liveSessionWhere is a request whose the engine session is attached, not seen to
// end, and still waiting on the subject (a review has no deadline).
const liveSessionWhere = `r.ips_session_id IS NOT NULL AND r.ips_session_ended_at IS NULL
	AND r.status IN ('pending', 'in_progress')`

// ListDue leases and returns up to limit requests, across every org, whose
// session's cap has passed without the wallet seeing it end: the deadline job's
// work list. A leased request is not offered again for deadlineRetry, so
// replicas running the job never re-check the same session at once.
func (s *RequestStore) ListDue(ctx context.Context, now time.Time, limit int) ([]Request, error) {
	query := `WITH due AS (
			SELECT r.id FROM identity_proofing_requests r
			WHERE ` + liveSessionWhere + ` AND r.ips_session_expires_at <= $1
				AND (r.ips_reconcile_leased_until IS NULL OR r.ips_reconcile_leased_until <= $1)
			ORDER BY r.ips_session_expires_at LIMIT $2 FOR UPDATE SKIP LOCKED
		), leased AS (
			UPDATE identity_proofing_requests l SET ips_reconcile_leased_until = $1 + make_interval(secs => $3)
			FROM due WHERE l.id = due.id RETURNING l.id
		)
		SELECT ` + requestColumns + requestFrom + `
		WHERE r.id IN (SELECT id FROM leased)
		ORDER BY r.ips_session_expires_at`
	rows, err := s.db.Query(ctx, query, now, limit, deadlineRetry.Seconds())
	if err != nil {
		return nil, fmt.Errorf("proofing: list due requests: %w", err)
	}
	defer rows.Close()
	out := []Request{}
	for rows.Next() {
		req, err := s.scanRequest(rows)
		// A row whose seal does not open cannot be reconciled: logged and
		// skipped, as ListPurgeDue does, so it does not fail the rows leased
		// with it. Its lease brings it back, logged again.
		var bad *unreadableRequestError
		if errors.As(err, &bad) {
			slog.ErrorContext(ctx, "identity proofing: cannot open request at its deadline",
				slog.String("request_id", bad.id.String()), slog.Any("error", bad.err))
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("proofing: scan due request: %w", err)
		}
		out = append(out, req)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("proofing: list due requests: %w", err)
	}
	return out, nil
}

// ListWithoutReviewReasons returns up to limit requests, across every org, that
// wait in the engine's review without its reasons: from before they were kept.
func (s *RequestStore) ListWithoutReviewReasons(ctx context.Context, limit int) ([]Request, error) {
	rows, err := s.db.Query(ctx, `SELECT `+requestColumns+requestFrom+`
		WHERE `+openReviewWhere+` AND r.ips_session_id IS NOT NULL AND r.check_review_reasons IS NULL
		ORDER BY r.completed_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("proofing: list requests without review reasons: %w", err)
	}
	defer rows.Close()
	out := []Request{}
	for rows.Next() {
		req, err := s.scanRequest(rows)
		// Logged and skipped, as in ListDue.
		var bad *unreadableRequestError
		if errors.As(err, &bad) {
			slog.ErrorContext(ctx, "identity proofing: cannot open request without review reasons",
				slog.String("request_id", bad.id.String()), slog.Any("error", bad.err))
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("proofing: scan request without review reasons: %w", err)
		}
		out = append(out, req)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("proofing: list requests without review reasons: %w", err)
	}
	return out, nil
}

// FillReviewReasons keeps reasons for a request still waiting without any; an
// empty list too, so it is not asked for again.
func (s *RequestStore) FillReviewReasons(ctx context.Context, req Request, reasons []proofingprovider.ReviewReason) error {
	if reasons == nil {
		reasons = []proofingprovider.ReviewReason{}
	}
	if _, err := s.db.Exec(ctx, `UPDATE identity_proofing_requests r SET check_review_reasons = $2
		WHERE r.id = $1 AND `+openReviewWhere+` AND r.check_review_reasons IS NULL`, req.ID, reasons); err != nil {
		return fmt.Errorf("proofing: fill review reasons request %s: %w", req.ID, err)
	}
	return nil
}

// openLinkWhere is a hosted request whose link was never started and is not
// yet seen to lapse.
const openLinkWhere = `r.link_token_hash IS NOT NULL AND r.ips_session_id IS NULL
	AND r.ips_session_ended_at IS NULL AND r.status = 'pending'`

// LapseLinks ends up to limit hosted requests whose link lapsed unstarted, as
// EndSession ends a session: audited identity_proofing.session_ended and sent
// as session.expired, in one transaction. Rows another replica is ending are
// skipped. It reports how many it ended.
func (s *RequestStore) LapseLinks(ctx context.Context, now time.Time, limit int) (int, error) {
	ended := 0
	err := database.InTx(ctx, s.db, func(q database.Querier) error {
		// Ended first, read after: one statement's read would see the rows
		// before its own update, sealed birth date still on them, and a row
		// whose seal no longer opens would fail every batch it heads.
		idRows, err := q.Query(ctx, `WITH lapsed AS (
				SELECT r.id FROM identity_proofing_requests r
				WHERE `+openLinkWhere+` AND r.link_expires_at <= $1
				ORDER BY r.link_expires_at LIMIT $2 FOR UPDATE SKIP LOCKED
			)
			UPDATE identity_proofing_requests e SET ips_session_ended_at = now(),
				reference_photo_ciphertext = NULL, reference_photo_mime = NULL,
				expected_birth_date_ciphertext = NULL, updated_at = now()
			FROM lapsed WHERE e.id = lapsed.id RETURNING e.id`, now, limit)
		if err != nil {
			return fmt.Errorf("proofing: lapse links: %w", err)
		}
		endedIDs, err := pgx.CollectRows(idRows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return fmt.Errorf("proofing: lapse links: %w", err)
		}
		rows, err := q.Query(ctx, `SELECT `+requestColumns+requestFrom+` WHERE r.id = ANY($1)`, endedIDs)
		if err != nil {
			return fmt.Errorf("proofing: lapse links: %w", err)
		}
		reqs, err := s.collectRequests(rows)
		if err != nil {
			return fmt.Errorf("proofing: lapse links: %w", err)
		}
		if err := refreshPurgeAt(ctx, q, endedIDs...); err != nil {
			return err
		}
		for _, req := range reqs {
			if err := s.recordLinkLapsed(ctx, q, req); err != nil {
				return err
			}
		}
		ended = len(reqs)
		return nil
	})
	return ended, err
}

// collectRequests scans every row of rows and closes them.
func (s *RequestStore) collectRequests(rows pgx.Rows) ([]Request, error) {
	defer rows.Close()
	var reqs []Request
	for rows.Next() {
		req, err := s.scanRequest(rows)
		if err != nil {
			return nil, err
		}
		reqs = append(reqs, req)
	}
	return reqs, rows.Err()
}

// recordLinkLapsed audits and sends the end of req, whose link lapsed unstarted.
func (s *RequestStore) recordLinkLapsed(ctx context.Context, q database.Querier, req Request) error {
	if err := s.audit.Record(ctx, q, audit.IdentityProofingSessionEnded,
		audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
		audit.Updated(
			req.auditFields(map[string]any{"status": string(req.Status)}),
			req.auditFields(map[string]any{"status": string(StatusExpired), "reason": "link_lapsed"}))); err != nil {
		return err
	}
	return enqueueRequestWebhook(ctx, q, req, EventSessionExpired, sessionEventData(req, StatusExpired))
}

// NextDeadline is the earliest session cap or open link's lapse after now;
// zero when there is none.
func (s *RequestStore) NextDeadline(ctx context.Context, now time.Time) (time.Time, error) {
	var next *time.Time
	if err := s.db.QueryRow(ctx, `SELECT least(
			(SELECT min(r.ips_session_expires_at) FROM identity_proofing_requests r
				WHERE `+liveSessionWhere+` AND r.ips_session_expires_at > $1),
			(SELECT min(r.link_expires_at) FROM identity_proofing_requests r
				WHERE `+openLinkWhere+` AND r.link_expires_at > $1))`, now).Scan(&next); err != nil {
		return time.Time{}, fmt.Errorf("proofing: next session deadline: %w", err)
	}
	if next == nil {
		return time.Time{}, nil
	}
	return *next, nil
}

// RecordReviewDecision audits identity_proofing.review_decided: a member's
// decision on a request under review, by the actor in ctx, with its reason.
// The outcome itself lands as any other (RecordOutcome), once the engine settled it.
func (s *RequestStore) RecordReviewDecision(ctx context.Context, req Request, decided Status, reason, errorCode, apiReviewer string) error {
	fields := map[string]any{"decision": string(decided), "reason": reason}
	if errorCode != "" {
		fields["errorCode"] = errorCode
	}
	if apiReviewer != "" {
		fields[auditReviewerKey] = apiReviewer
	}
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		if ok, err := lockUnpurged(ctx, q, req.ID); err != nil || !ok {
			return cmp.Or(err, ErrNotUnderReview)
		}
		return s.audit.Record(ctx, q, audit.IdentityProofingReviewDecided,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Created(req.auditFields(fields)))
	})
}

// reviewLockKey namespaces LockReview's advisory lock.
const reviewLockKey = "identity_proofing_review:"

// LockReview holds a lock on deciding request id's review until release is
// called, across replicas: a transaction-scoped advisory lock, which the
// decision's own writes on other connections never wait for. A second
// decision waits, then finds the request decided.
func (s *RequestStore) LockReview(ctx context.Context, id uuid.UUID) (func(), error) {
	release, _, err := advisoryLock(ctx, s.locks, reviewLockKey, id, true)
	return release, err
}

// advisoryLock takes the transaction-scoped advisory lock named key and id,
// across replicas, until release is called. With wait it waits for the
// lock; without, a lock held elsewhere is reported as not taken (ok false,
// nothing to release).
func advisoryLock(ctx context.Context, db database.DB, key string, id uuid.UUID, wait bool) (release func(), ok bool, err error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("proofing: lock %s%s: %w", key, id, err)
	}
	ok = true
	if wait {
		_, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, key+id.String())
	} else {
		err = tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(hashtextextended($1, 0))`, key+id.String()).Scan(&ok)
	}
	if err != nil || !ok {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			err = errors.Join(err, rbErr)
		}
		if err != nil {
			return nil, false, fmt.Errorf("proofing: lock %s%s: %w", key, id, err)
		}
		return nil, false, nil
	}
	return func() {
		if err := tx.Rollback(context.WithoutCancel(ctx)); err != nil {
			slog.WarnContext(ctx, "identity proofing: release lock", slog.String("lock", key+id.String()), slog.Any("error", err))
		}
	}, true, nil
}

// deviceEventActions are the audit actions of the engine's device events, by
// the engine's name for them (proofingengine.DeviceEvent).
var deviceEventActions = map[string]string{
	"device_claimed":        audit.IdentityProofingDeviceClaimed,
	"device_handed_over":    audit.IdentityProofingDeviceHandedOver,
	"handover_issued":       audit.IdentityProofingHandoverIssued,
	"handover_claim_failed": audit.IdentityProofingHandoverClaimFailed,
	"access_denied":         audit.IdentityProofingAccessDenied,
}

// RecordDeviceEvent audits one of a session's device events on its request:
// which device took part, never who. A session no request of the org holds
// (an unknown or another org's) records nothing, nor does an erased request.
func (s *RequestStore) RecordDeviceEvent(ctx context.Context, tenantID, sessionID, event string, details map[string]any) error {
	action, ok := deviceEventActions[event]
	if !ok {
		return fmt.Errorf("proofing: unknown device event %q", event)
	}
	orgID, err := uuid.Parse(tenantID)
	if err != nil {
		return fmt.Errorf("proofing: device event for tenant %q: %w", tenantID, err)
	}
	req, err := s.GetBySession(ctx, sessionID)
	if errors.Is(err, ErrRequestNotFound) || err == nil && req.OrganizationID != orgID {
		return nil
	}
	if err != nil {
		return err
	}
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		if ok, err := lockUnpurged(ctx, q, req.ID); err != nil || !ok {
			return err
		}
		return s.audit.Record(ctx, q, action,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Created(details))
	})
}

// lockUnpurged locks request id's row for the rest of q's transaction and
// reports whether it still holds personal data. A write that would put some
// back (an audit snapshot naming the subject, a diploma) runs only then;
// Purge, which updates the same row, waits for it.
func lockUnpurged(ctx context.Context, q database.Querier, id uuid.UUID) (bool, error) {
	var purgedAt *time.Time
	err := q.QueryRow(ctx, `SELECT purged_at FROM identity_proofing_requests WHERE id = $1 FOR UPDATE`, id).Scan(&purgedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("proofing: lock request %s: %w", id, err)
	}
	return purgedAt == nil, nil
}

// GetByLinkToken returns the hosted request whose link token hashes to hash.
func (s *RequestStore) GetByLinkToken(ctx context.Context, hash []byte) (Request, error) {
	req, err := s.scanRequest(s.db.QueryRow(ctx, `SELECT `+requestColumns+requestFrom+`
		WHERE r.link_token_hash = $1`, hash))
	if errors.Is(err, pgx.ErrNoRows) {
		return Request{}, ErrRequestNotFound
	}
	if err != nil {
		return Request{}, fmt.Errorf("proofing: request by link: %w", err)
	}
	return req, nil
}

// GetBySession returns the request an engine session belongs to.
func (s *RequestStore) GetBySession(ctx context.Context, sessionID string) (Request, error) {
	req, err := s.scanRequest(s.db.QueryRow(ctx, `SELECT `+requestColumns+requestFrom+`
		WHERE r.ips_session_id = $1`, sessionID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Request{}, ErrRequestNotFound
	}
	if err != nil {
		return Request{}, fmt.Errorf("proofing: request for session %s: %w", sessionID, err)
	}
	return req, nil
}

// Get returns one of the org's requests, or ErrRequestNotFound.
func (s *RequestStore) Get(ctx context.Context, orgID, id uuid.UUID) (Request, error) {
	query := `SELECT ` + requestColumns + requestFrom + ` WHERE r.id = $1 AND r.organization_id = $2 AND ` + inOrgMode
	req, err := s.scanRequest(s.db.QueryRow(ctx, query, id, orgID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Request{}, ErrRequestNotFound
	}
	if err != nil {
		return Request{}, fmt.Errorf("proofing: get request %s: %w", id, err)
	}
	return req, nil
}

// Reread reads req again whatever mode its org is in now, so a step under way
// finishes on the request it holds; Get is for a caller looking one up.
func (s *RequestStore) Reread(ctx context.Context, req Request) (Request, error) {
	query := `SELECT ` + requestColumns + requestFrom + ` WHERE r.id = $1 AND r.organization_id = $2`
	out, err := s.scanRequest(s.db.QueryRow(ctx, query, req.ID, req.OrganizationID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Request{}, ErrRequestNotFound
	}
	if err != nil {
		return Request{}, fmt.Errorf("proofing: reread request %s: %w", req.ID, err)
	}
	return out, nil
}

// SubjectKindOf returns whether the org's request went to a member or to an
// external person, and the flow it runs, or ErrRequestNotFound.
func (s *RequestStore) SubjectKindOf(ctx context.Context, orgID, id uuid.UUID) (kind SubjectKind, flowID string, err error) {
	// The subject's page and app read it by link or session: not by the org's mode.
	err = s.db.QueryRow(ctx, `SELECT subject_kind, flow_id FROM identity_proofing_requests
		WHERE id = $1 AND organization_id = $2`, id, orgID).Scan(&kind, &flowID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrRequestNotFound
	}
	if err != nil {
		return "", "", fmt.Errorf("proofing: subject kind of request %s: %w", id, err)
	}
	return kind, flowID, nil
}

// BrandOf returns the brand the org's request wears, nil for none. Like
// SubjectKindOf, it reads by link or session, not by the org's mode.
func (s *RequestStore) BrandOf(ctx context.Context, orgID, id uuid.UUID) (*uuid.UUID, error) {
	var brandID *uuid.UUID
	err := s.db.QueryRow(ctx, `SELECT brand_id FROM identity_proofing_requests
		WHERE id = $1 AND organization_id = $2`, id, orgID).Scan(&brandID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrRequestNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("proofing: brand of request %s: %w", id, err)
	}
	return brandID, nil
}

// GetExternal returns one of the org's external requests, or ErrRequestNotFound:
// what an API key reaches.
func (s *RequestStore) GetExternal(ctx context.Context, orgID, id uuid.UUID) (Request, error) {
	query := `SELECT ` + requestColumns + requestFrom + `
		WHERE r.id = $1 AND r.organization_id = $2 AND r.subject_kind = 'external' AND ` + inOrgMode
	req, err := s.scanRequest(s.db.QueryRow(ctx, query, id, orgID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Request{}, ErrRequestNotFound
	}
	if err != nil {
		return Request{}, fmt.Errorf("proofing: get request %s: %w", id, err)
	}
	return req, nil
}

func (s *RequestStore) get(ctx context.Context, id uuid.UUID) (Request, error) {
	query := `SELECT ` + requestColumns + requestFrom + ` WHERE r.id = $1`
	req, err := s.scanRequest(s.db.QueryRow(ctx, query, id))
	if err != nil {
		return Request{}, fmt.Errorf("proofing: get request %s: %w", id, err)
	}
	return req, nil
}

// List returns the org's requests, newest first, narrowed by filter; those in
// review (filter.Status) the longest in review first, as the Reviews page
// shows them, so its cap leaves out the newest.
func (s *RequestStore) List(ctx context.Context, orgID uuid.UUID, filter RequestFilter) ([]Request, error) {
	order := `r.created_at DESC`
	if filter.Status != nil && *filter.Status == StatusNeedsReview {
		// When it went to review (completed_at), as waitingSince on the page.
		order = `COALESCE(r.completed_at, r.created_at), r.created_at`
	}
	var reviewKind, reviewState *string
	if filter.ReviewKind != nil {
		kind, state := string(*filter.ReviewKind), string(filter.reviewState())
		reviewKind, reviewState = &kind, &state
		order = reviewItemOrder(filter.reviewState(), "$11")
	}
	closed := "TRUE"
	if filter.ClosedReviews {
		closed, order = closedReview, closedReviewOrder
	}
	waiting := "TRUE"
	if filter.WaitingReviews {
		// When it went to review (completed_at), as waitingSince on the page.
		waiting, order = waitingReview, `COALESCE(r.completed_at, r.created_at), r.created_at`
	}
	query := `SELECT ` + requestColumns + requestFrom + `
		WHERE r.organization_id = $1 AND ` + inOrgMode + ` AND ($2::uuid IS NULL OR r.requested_by = $2)
			AND ($4::uuid IS NULL OR r.subject_user_id = $4)
			AND ($5::text IS NULL OR r.subject_kind = $5)
			AND ($6::text IS NULL OR r.flow_id = $6)
			AND ($7::text IS NULL OR ` + effectiveStatusColumn + ` = $7)
			AND (NOT $8::boolean OR r.flow_kind IN ($9, $10))
			AND ($11::text IS NULL OR ` + reviewItemMatches("$11", "$12") + `)
			AND ` + closed + `
			AND ` + waiting + `
		ORDER BY ` + order + ` LIMIT $3`
	rows, err := s.db.Query(ctx, query, orgID, filter.RequestedBy, maxListedRequests, filter.SubjectUserID, filter.SubjectKind,
		filter.FlowID, filter.Status, filter.DataRequests, string(FlowDataAccess), string(FlowDataErasure), reviewKind, reviewState)
	if err != nil {
		return nil, fmt.Errorf("proofing: list requests org %s: %w", orgID, err)
	}
	out, err := s.scanRequests(rows)
	if err != nil {
		return nil, fmt.Errorf("proofing: list requests org %s: %w", orgID, err)
	}
	return out, nil
}

// scanRequests reads every row of rows, and closes them.
func (s *RequestStore) scanRequests(rows pgx.Rows) ([]Request, error) {
	defer rows.Close()
	out := []Request{}
	for rows.Next() {
		req, err := s.scanRequest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, req)
	}
	return out, rows.Err()
}

// ListExternalPage returns up to limit of the org's external requests, newest
// first, after the cursor when one is given: the API's paged list.
func (s *RequestStore) ListExternalPage(ctx context.Context, orgID uuid.UUID, after *RequestCursor, limit int) ([]Request, error) {
	var afterAt *time.Time
	var afterID *uuid.UUID
	if after != nil {
		afterAt, afterID = &after.CreatedAt, &after.ID
	}
	rows, err := s.db.Query(ctx, `SELECT `+requestColumns+requestFrom+`
		WHERE r.organization_id = $1 AND r.subject_kind = 'external' AND `+inOrgMode+`
			AND ($2::timestamptz IS NULL OR (r.created_at, r.id) < ($2, $3::uuid))
		ORDER BY r.created_at DESC, r.id DESC LIMIT $4`, orgID, afterAt, afterID, limit)
	if err != nil {
		return nil, fmt.Errorf("proofing: page requests org %s: %w", orgID, err)
	}
	out, err := s.scanRequests(rows)
	if err != nil {
		return nil, fmt.Errorf("proofing: page requests org %s: %w", orgID, err)
	}
	return out, nil
}

// AttachSession stores the engine session a request was sent with, and audits
// identity_proofing.session_created in the same transaction; the flow version
// becomes the one the session pinned. It reports false, storing nothing, when
// the row already has a session or moved on.
func (s *RequestStore) AttachSession(ctx context.Context, req Request, sess proofingprovider.Session) (bool, error) {
	if s.cipher == nil {
		return false, ErrNoEncryptionKey
	}
	tokenCT, err := s.cipher.Encrypt([]byte(sess.Token))
	if err != nil {
		return false, fmt.Errorf("proofing: encrypt session token request %s: %w", req.ID, err)
	}
	attached := false
	err = database.InTx(ctx, s.db, func(q database.Querier) error {
		const update = `UPDATE identity_proofing_requests SET
				ips_session_id = $2, ips_session_token_ciphertext = $3, ips_session_expires_at = $4,
				ips_session_ttl_seconds = NULLIF($7, 0),
				flow_version = COALESCE(NULLIF($5, 0), flow_version), method = CASE WHEN $6 = '' THEN NULL ELSE $6 END,
				reference_photo_ciphertext = NULL, reference_photo_mime = NULL, updated_at = now()
			WHERE id = $1 AND ips_session_id IS NULL AND status = 'pending'
				AND purged_at IS NULL AND cancelled_at IS NULL AND ips_session_ended_at IS NULL`
		tag, err := q.Exec(ctx, update, req.ID, sess.ID, tokenCT, sess.ExpiresAt, sess.FlowVersion, string(req.Method),
			int(sess.TTL/time.Second))
		if err != nil {
			return fmt.Errorf("proofing: attach session request %s: %w", req.ID, err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		attached = true
		if err := refreshPurgeAt(ctx, q, req.ID); err != nil {
			return err
		}
		// Wakes the deadline job for this session's cap.
		if err := database.Notify(ctx, q, SessionChannel); err != nil {
			return err
		}
		if err := s.audit.Record(ctx, q, audit.IdentityProofingSessionCreated,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Created(req.auditFields(map[string]any{
				"flowId": req.FlowID, "flowVersion": sess.FlowVersion, "sessionExpiresAt": sess.ExpiresAt,
			}))); err != nil {
			return err
		}
		return enqueueRequestWebhook(ctx, q, req, EventSessionCreated,
			sessionEventData(req, StatusPending))
	})
	return attached, err
}

// maxYiviTransactions bounds how many disclosures of one request stay valid.
const maxYiviTransactions = 10

// SetYiviTransaction keeps the verifier transaction of a Yivi request's
// disclosure beside the same browser's previous ones: a page refresh must not
// undo what the subject is doing in their app. The column holds them
// space-separated, newest first. ErrYiviElsewhere while another browser's runs;
// ErrSessionOver once the request moved to another session or settled.
func (s *RequestStore) SetYiviTransaction(ctx context.Context, req Request, sessionID, transactionID string, browser []byte) error {
	const update = `UPDATE identity_proofing_requests SET
			yivi_transaction_id = array_to_string((string_to_array(concat_ws(' ', $3::text,
				CASE WHEN yivi_browser_hash IS NOT DISTINCT FROM $5 THEN yivi_transaction_id END), ' '))[1:$4::int], ' '),
			yivi_browser_hash = $5, updated_at = now()
		WHERE id = $1 AND ips_session_id = $2 AND status IN ('pending', 'in_progress') AND purged_at IS NULL
			AND (yivi_transaction_id IS NULL OR yivi_browser_hash IS NOT DISTINCT FROM $5)`
	tag, err := s.db.Exec(ctx, update, req.ID, sessionID, transactionID, maxYiviTransactions, browser)
	if err != nil {
		return fmt.Errorf("proofing: set yivi transaction request %s: %w", req.ID, err)
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	const running = `SELECT EXISTS (SELECT 1 FROM identity_proofing_requests
		WHERE id = $1 AND ips_session_id = $2 AND status IN ('pending', 'in_progress') AND purged_at IS NULL)`
	var elsewhere bool
	if err := s.db.QueryRow(ctx, running, req.ID, sessionID).Scan(&elsewhere); err != nil {
		return fmt.Errorf("proofing: read yivi session request %s: %w", req.ID, err)
	}
	if elsewhere {
		return ErrYiviElsewhere
	}
	return ErrSessionOver
}

// ClearYiviTransactions forgets the transactions req was read with, unless a
// new one was started since.
func (s *RequestStore) ClearYiviTransactions(ctx context.Context, req Request) error {
	const update = `UPDATE identity_proofing_requests SET yivi_transaction_id = NULL, updated_at = now()
		WHERE id = $1 AND yivi_transaction_id = $2`
	if _, err := s.db.Exec(ctx, update, req.ID, strings.Join(req.yiviTransactions, " ")); err != nil {
		return fmt.Errorf("proofing: clear yivi transactions request %s: %w", req.ID, err)
	}
	return nil
}

// SetDocumentScanTransaction keeps the document scan service's transaction
// the page started for the request's session, replacing a previous one (a
// retry). ErrSessionOver once the request moved to another session or
// settled. Audited identity_proofing.document_scan_started.
func (s *RequestStore) SetDocumentScanTransaction(ctx context.Context, req Request, sessionID, transactionID string) error {
	const update = `UPDATE identity_proofing_requests SET document_scan_transaction_id = $3, updated_at = now()
		WHERE id = $1 AND ips_session_id = $2 AND status IN ('pending', 'in_progress') AND purged_at IS NULL`
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		tag, err := q.Exec(ctx, update, req.ID, sessionID, transactionID)
		if err != nil {
			return fmt.Errorf("proofing: set document scan transaction request %s: %w", req.ID, err)
		}
		if tag.RowsAffected() == 0 {
			return ErrSessionOver
		}
		return s.audit.Record(ctx, q, audit.IdentityProofingDocumentScanStarted,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Created(req.auditFields(withMethod(map[string]any{"status": string(req.Status)}, req.Method))))
	})
}

// RecordDocumentScanFailed audits the request's document scan using up the
// scan service's own attempts at failure's task: which task, after how many
// attempts, and the service's code. An erased request records nothing.
func (s *RequestStore) RecordDocumentScanFailed(ctx context.Context, req Request, failure proofingprovider.DocumentScanFailure) error {
	fields := map[string]any{"task": failure.Task, "attempts": failure.Attempts}
	if failure.Code != "" {
		fields["scanCode"] = failure.Code
	}
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		if ok, err := lockUnpurged(ctx, q, req.ID); err != nil || !ok {
			return err
		}
		return s.audit.Record(ctx, q, audit.IdentityProofingDocumentScanFailed,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Created(req.auditFields(withMethod(fields, req.Method))))
	})
}

// SetMethod records the app the subject chose for the request's session, one
// that started without (proofingprovider.MethodPending). ErrSessionOver once
// the request moved to another session, settled, or has its app already.
func (s *RequestStore) SetMethod(ctx context.Context, req Request, sessionID string, method proofingprovider.Method) error {
	const update = `UPDATE identity_proofing_requests SET method = $3, updated_at = now()
		WHERE id = $1 AND ips_session_id = $2 AND method IS NULL
			AND status IN ('pending', 'in_progress') AND purged_at IS NULL`
	tag, err := s.db.Exec(ctx, update, req.ID, sessionID, string(method))
	if err != nil {
		return fmt.Errorf("proofing: set method request %s: %w", req.ID, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrSessionOver
	}
	return nil
}

// MarkDocumentScanned records that the photos of transactionID reached the
// engine for the request's session. A settled request is marked too: the
// engine decides a browser-only session on these photos, and its notice can
// settle the request before this runs. ErrSessionOver once the request moved to
// another session or started another scan meanwhile.
func (s *RequestStore) MarkDocumentScanned(ctx context.Context, req Request, sessionID, transactionID string) error {
	const update = `UPDATE identity_proofing_requests SET document_scanned_at = COALESCE(document_scanned_at, now()), updated_at = now()
		WHERE id = $1 AND ips_session_id = $2 AND document_scan_transaction_id = $3 AND purged_at IS NULL`
	tag, err := s.db.Exec(ctx, update, req.ID, sessionID, transactionID)
	if err != nil {
		return fmt.Errorf("proofing: mark document scanned request %s: %w", req.ID, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrSessionOver
	}
	return nil
}

// ExtendSession moves the stored cap of the request's session to expiresAt,
// as the engine moved it: later only, and only while the session has not
// ended, so a stale read never shortens it. purge_at follows, as it counts
// from the cap while the session runs.
func (s *RequestStore) ExtendSession(ctx context.Context, req Request, sessionID string, expiresAt time.Time) error {
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		tag, err := q.Exec(ctx, `UPDATE identity_proofing_requests
			SET ips_session_expires_at = $3, updated_at = now()
			WHERE id = $1 AND ips_session_id = $2 AND ips_session_expires_at < $3
				AND ips_session_ended_at IS NULL AND purged_at IS NULL`, req.ID, sessionID, expiresAt)
		if err != nil {
			return fmt.Errorf("proofing: extend session request %s: %w", req.ID, err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		return refreshPurgeAt(ctx, q, req.ID)
	})
}

// MarkStarted records that the subject's phone joined the session (the engine reports
// it opened), and audits identity_proofing.session_started. A no-op when the row
// already moved on, so concurrent pollers record it once, and once the request was
// cancelled or its session seen to end: a late "opened" must not follow them.
func (s *RequestStore) MarkStarted(ctx context.Context, req Request, sessionID string, method proofingprovider.Method) error {
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		const update = `UPDATE identity_proofing_requests
			SET status = 'in_progress', method = COALESCE(NULLIF($3, ''), method), updated_at = now()
			WHERE id = $1 AND ips_session_id = $2 AND status = 'pending' AND purged_at IS NULL
				AND cancelled_at IS NULL AND ips_session_ended_at IS NULL`
		tag, err := q.Exec(ctx, update, req.ID, sessionID, string(method))
		if err != nil {
			return fmt.Errorf("proofing: mark started request %s: %w", req.ID, err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		if err := refreshPurgeAt(ctx, q, req.ID); err != nil {
			return err
		}
		if err := s.audit.Record(ctx, q, audit.IdentityProofingSessionStarted,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Updated(
				req.auditFields(map[string]any{"status": string(req.Status)}),
				req.auditFields(withMethod(map[string]any{"status": string(StatusInProgress)}, method)))); err != nil {
			return err
		}
		started := req
		started.Method = methodOr(method, req.Method)
		return enqueueRequestWebhook(ctx, q, req, EventSessionStarted,
			sessionEventData(started, StatusInProgress))
	})
}

// RecordHandover audits identity_proofing.session_handover and sends
// session.handover: a running Idem session was handed a new code for another
// phone, once the one holding it left.
func (s *RequestStore) RecordHandover(ctx context.Context, req Request, expiresAt time.Time) error {
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		if ok, err := lockUnpurged(ctx, q, req.ID); err != nil || !ok {
			return err
		}
		if err := s.audit.Record(ctx, q, audit.IdentityProofingSessionHandover,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Created(req.auditFields(withMethod(map[string]any{
				"status": string(req.Status), "claimExpiresAt": expiresAt,
			}, req.Method)))); err != nil {
			return err
		}
		return enqueueRequestWebhook(ctx, q, req, EventSessionHandover,
			sessionEventData(req, req.Status))
	})
}

// withMethod adds the method a subject used to an audit snapshot, when known.
func withMethod(fields map[string]any, method proofingprovider.Method) map[string]any {
	if method != "" {
		fields["method"] = string(method)
	}
	return fields
}

// EndSession records that the request's engine session ended without an outcome
// (expired, or cancelled in the engine), which ends the request: it reads as expired
// from then on. Audited identity_proofing.session_ended with the engine's status. A
// no-op once recorded, so concurrent pollers record it once.
func (s *RequestStore) EndSession(ctx context.Context, req Request, sessionID string, ipsStatus proofingprovider.Status, method proofingprovider.Method) error {
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		const update = `UPDATE identity_proofing_requests
			SET ips_session_ended_at = now(), method = COALESCE(NULLIF($3, ''), method),
				expected_birth_date_ciphertext = NULL, updated_at = now()
			WHERE id = $1 AND ips_session_id = $2 AND ips_session_ended_at IS NULL AND purged_at IS NULL
				AND status IN ('pending', 'in_progress', 'needs_review')`
		tag, err := q.Exec(ctx, update, req.ID, sessionID, string(method))
		if err != nil {
			return fmt.Errorf("proofing: end session request %s: %w", req.ID, err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		if err := refreshPurgeAt(ctx, q, req.ID); err != nil {
			return err
		}
		if err := s.audit.Record(ctx, q, audit.IdentityProofingSessionEnded,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Updated(
				req.auditFields(map[string]any{"status": string(req.Status)}),
				req.auditFields(withMethod(map[string]any{"status": string(StatusExpired), "ipsStatus": string(ipsStatus)}, method)))); err != nil {
			return err
		}
		return enqueueRequestWebhook(ctx, q, req, EventSessionExpired,
			sessionEventData(req, StatusExpired))
	})
}

// Cancel marks a request without an outcome cancelled and its session ended,
// audited identity_proofing.session_cancelled. False when it moved on first.
//
// endSession, when set, ends the session in the engine, inside the
// transaction and under the row's lock: the engine's own change notice for
// the cancel then waits for this one and finds the session ended, instead of
// recording it expired first, so one cancel sends one final webhook. An error
// from it rolls the cancel back.
func (s *RequestStore) Cancel(ctx context.Context, req Request, endSession func(context.Context) error) (bool, error) {
	var sessionID *string
	if req.session != nil {
		sessionID = &req.session.ID
	}
	var done bool
	err := database.InTx(ctx, s.db, func(q database.Querier) error {
		const cancellable = `id = $1 AND cancelled_at IS NULL AND purged_at IS NULL AND ips_session_ended_at IS NULL
			AND status IN ('pending', 'in_progress')`
		tag, err := q.Exec(ctx, `UPDATE identity_proofing_requests
			SET cancelled_at = now(), cancelled_by = $3, ips_session_ended_at = COALESCE(ips_session_ended_at, now()),
				reference_photo_ciphertext = NULL, reference_photo_mime = NULL,
				expected_birth_date_ciphertext = NULL, updated_at = now()
			WHERE `+cancellable+` AND ips_session_id IS NOT DISTINCT FROM $2`, req.ID, sessionID, cancelledByOf(ctx))
		if err != nil {
			return fmt.Errorf("proofing: cancel request %s: %w", req.ID, err)
		}
		if done = tag.RowsAffected() == 1; !done {
			var moved bool
			if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM identity_proofing_requests
				WHERE `+cancellable+` AND ips_session_id IS DISTINCT FROM $2)`, req.ID, sessionID).Scan(&moved); err != nil {
				return fmt.Errorf("proofing: cancel request %s: %w", req.ID, err)
			}
			if moved {
				return errCancelSessionMoved
			}
			return nil
		}
		if endSession != nil {
			if err := endSession(ctx); err != nil {
				done = false
				return err
			}
		}
		if err := refreshPurgeAt(ctx, q, req.ID); err != nil {
			return err
		}
		if err := s.audit.Record(ctx, q, audit.IdentityProofingSessionCancelled,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Updated(req.auditFields(map[string]any{"status": string(req.Status)}),
				req.auditFields(map[string]any{"status": string(StatusCancelled)}))); err != nil {
			return err
		}
		data := sessionEventData(req, StatusCancelled)
		if by := cancelledByOf(ctx); by != nil {
			data["cancelledBy"] = string(*by)
		}
		return enqueueRequestWebhook(ctx, q, req, EventSessionCancelled, data)
	})
	return done, err
}

// RecordResultRead audits identity_proofing.result_read: who read a request's
// identity result, never what it said.
func (s *RequestStore) RecordResultRead(ctx context.Context, req Request) error {
	return s.audit.Record(ctx, s.db, audit.IdentityProofingResultRead,
		audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
		map[string]any{"status": string(req.Status)})
}

// Purge erases every personal detail the wallet holds of a request (the
// subject's name and e-mail address, the proofed name, the redirect and Yivi
// transaction that pointed at the subject, its diplomas, address and employment, a data request's own
// matches, the stored Idempotency-Key answers that name it, and the subject in
// its audit events) and marks it purged; its outcome stays. A match naming it
// from another data request stays: that review shows it purged. Audited
// identity_proofing.session_purged, and sends session.purged. Purging a
// purged request changes nothing. A request that got a session req does not
// hold (a hosted start attached one since req was read) is
// errPurgeSessionMoved and kept: its engine session is not erased yet.
//
// endSession, when set, erases the engine session inside the transaction and
// under the row's lock, as Cancel's does: a reconcile in between would find
// the session gone and record it expired, a stray session.expired before
// session.purged. An error from it rolls the purge back, for a retry.
func (s *RequestStore) Purge(ctx context.Context, req Request, endSession func(context.Context) error) error {
	var sessionID *string
	if req.session != nil {
		sessionID = &req.session.ID
	}
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		tag, err := q.Exec(ctx, `UPDATE identity_proofing_requests
			SET purged_at = now(), subject_name = '', subject_email = '',
				proofed_name_ciphertext = NULL, proofed_name_purge_after = NULL, expected_birth_date_ciphertext = NULL,
				reference_photo_ciphertext = NULL, reference_photo_mime = NULL, data_export_until = NULL,
				redirect_url = NULL, yivi_transaction_id = NULL, yivi_browser_hash = NULL, document_scan_transaction_id = NULL,
				identity_match_key = NULL, address_ciphertext = NULL,
				employment_ciphertext = NULL,
				registered_address_ciphertext = NULL,
				ips_session_ended_at = COALESCE(ips_session_ended_at, now()), updated_at = now()
			WHERE id = $1 AND purged_at IS NULL AND ips_session_id IS NOT DISTINCT FROM $2`, req.ID, sessionID)
		if err != nil {
			return fmt.Errorf("proofing: purge request %s: %w", req.ID, err)
		}
		if tag.RowsAffected() == 0 {
			if ok, err := lockUnpurged(ctx, q, req.ID); err != nil || ok {
				return cmp.Or(err, errPurgeSessionMoved)
			}
			return nil
		}
		if endSession != nil {
			if err := endSession(ctx); err != nil {
				return err
			}
		}
		// Kept on a purged request too: the time it was due, as shown.
		if err := refreshPurgeAt(ctx, q, req.ID); err != nil {
			return err
		}
		if err := purgeRequestRecords(ctx, q, req); err != nil {
			return err
		}
		if err := s.audit.Record(ctx, q, audit.IdentityProofingSessionPurged,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Deleted(map[string]any{"status": string(req.Status)})); err != nil {
			return err
		}
		return enqueueRequestWebhook(ctx, q, req, EventSessionPurged,
			sessionEventData(req, req.Status))
	})
}

// purgeRequestRecords erases what other tables hold of req's personal data.
func purgeRequestRecords(ctx context.Context, q database.Querier, req Request) error {
	if err := clearReviewItems(ctx, q, req.ID); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `DELETE FROM identity_proofing_request_diplomas WHERE request_id = $1`, req.ID); err != nil {
		return fmt.Errorf("proofing: purge diplomas request %s: %w", req.ID, err)
	}
	if _, err := q.Exec(ctx, `DELETE FROM identity_proofing_request_matches WHERE request_id = $1`, req.ID); err != nil {
		return fmt.Errorf("proofing: purge matches request %s: %w", req.ID, err)
	}
	if _, err := q.Exec(ctx, `DELETE FROM identity_proofing_request_match_checks WHERE request_id = $1`, req.ID); err != nil {
		return fmt.Errorf("proofing: purge match checks request %s: %w", req.ID, err)
	}
	if err := audit.StripFields(ctx, q, req.OrganizationID, audit.TargetIdentityProofingRequest,
		req.ID.String(), audit.IdentityProofingPersonalKeys); err != nil {
		return fmt.Errorf("proofing: purge audit subject request %s: %w", req.ID, err)
	}
	// A retry with one of these keys then runs as a new call: the session
	// it named is erased.
	if _, err := q.Exec(ctx, `DELETE FROM identity_proofing_idempotency_keys WHERE request_id = $1`, req.ID); err != nil {
		return fmt.Errorf("proofing: purge idempotent answers request %s: %w", req.ID, err)
	}
	if _, err := q.Exec(ctx, `UPDATE identity_proofing_webhook_deliveries SET payload = payload - $2::text[]
		WHERE request_id = $1 AND payload ?| $2::text[]`, req.ID, webhookPersonalKeys); err != nil {
		return fmt.Errorf("proofing: purge webhook diplomas, address and employment request %s: %w", req.ID, err)
	}
	return nil
}

// errCancelSessionMoved is a cancel of a request read before a session was
// attached to it: read it again, and end that session first.
var errCancelSessionMoved = errors.New("proofing: the request got a session since it was read")

// errPurgeSessionMoved is a purge of a request read before a session was
// attached to it: read it again, and erase that session first.
var errPurgeSessionMoved = errors.New("proofing: the request got a session since it was read")

// outcomeActions is the audit action each the engine outcome is recorded under.
var outcomeActions = map[Status]string{
	StatusApproved:    audit.IdentityProofingApproved,
	StatusRejected:    audit.IdentityProofingRejected,
	StatusNeedsReview: audit.IdentityProofingNeedsReview,
}

// auditFields adds whom the request is about to an audit snapshot, so every
// event on it names its subject. Both sides of an update carry it unchanged.
func (r Request) auditFields(fields map[string]any) map[string]any {
	return withAuditSubject(fields, r.SubjectName, r.SubjectEmail)
}

// withAuditSubject adds a subject's e-mail address, and name when sent with
// one, to an audit snapshot. Never the proofed name: that is not audited.
func withAuditSubject(fields map[string]any, name, email string) map[string]any {
	if name != "" {
		fields["subjectName"] = name
	}
	if email != "" {
		fields["subjectEmail"] = email
	}
	return fields
}

// Member returns one member of the org, or ErrMemberNotFound.
func (s *RequestStore) Member(ctx context.Context, orgID, userID uuid.UUID) (Member, error) {
	m, err := scanMember(s.db.QueryRow(ctx, `SELECT `+memberColumns+`
		FROM memberships m JOIN users u ON u.id = m.user_id
		WHERE m.organization_id = $1 AND m.user_id = $2`, orgID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Member{}, ErrMemberNotFound
	}
	if err != nil {
		return Member{}, fmt.Errorf("proofing: read member %s org %s: %w", userID, orgID, err)
	}
	return m, nil
}

// memberNameExpr is a member's display name: preferred name, else given names
// plus last name, else the e-mail address.
const memberNameExpr = `COALESCE(NULLIF(TRIM(COALESCE(u.preferred_name, '')), ''),
	NULLIF(TRIM(COALESCE(u.given_names, '') || ' ' || COALESCE(u.last_name, '')), ''), u.email)`

const memberColumns = `u.id, ` + memberNameExpr + `, u.email, m.role, m.member_type, COALESCE(m.external_organisation, '')`

func scanMember(row pgx.Row) (Member, error) {
	var m Member
	err := row.Scan(&m.UserID, &m.Name, &m.Email, &m.Role, &m.MemberType, &m.ExternalOrganisation)
	return m, err
}

// RecordOutcome stores an engine outcome for the session the caller read, and audits
// it as identity_proofing.approved, .rejected or .needs_review, with the engine's error
// code as the reason, in the same transaction. A non-empty res.Name is
// sealed and kept until proofedNameRetention has passed; it is never audited. A
// decision (approved, rejected) drops the expected birth date: the match is
// made. It is a no-op when the row already holds that outcome or moved to another
// session, so concurrent pollers record a decision once.
func (s *RequestStore) RecordOutcome(ctx context.Context, req Request, sessionID string, status Status, res proofingprovider.Result) error {
	action, ok := outcomeActions[status]
	if !ok {
		return fmt.Errorf("proofing: record outcome request %s: %q is not an outcome", req.ID, status)
	}
	nameCT, retainSecs, err := s.sealProofedName(req, status, res.Name)
	if err != nil {
		return err
	}
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		const update = `UPDATE identity_proofing_requests SET
				status = $3, assurance_level = NULLIF($4, ''), eidas_level = NULLIF($5, ''),
				error_code = NULLIF($6, ''), completed_at = COALESCE($7, now()), updated_at = now(),
				checked_at = COALESCE(checked_at, CASE WHEN $3 IN ('approved', 'needs_review') THEN COALESCE($7, now()) END),
				proofed_name_ciphertext = $8, proofed_name_purge_after = now() + make_interval(secs => $9),
				method = COALESCE(NULLIF($10, ''), method),
				check_review_reasons = COALESCE(NULLIF($11::jsonb, 'null'::jsonb), check_review_reasons), yivi_transaction_id = NULL,
				expected_birth_date_ciphertext = CASE WHEN $3 IN ('approved', 'rejected') THEN NULL
					ELSE expected_birth_date_ciphertext END
			WHERE id = $1 AND ips_session_id = $2 AND purged_at IS NULL
				AND status IN ('pending', 'in_progress', 'needs_review') AND status <> $3
			RETURNING checked_at`
		var checkedAt *time.Time
		err := q.QueryRow(ctx, update, req.ID, sessionID, string(status),
			res.AssuranceLevel, res.EIDASLevel, res.ErrorCode, res.CompletedAt, nameCT, retainSecs, string(res.Method), res.ReviewReasons).Scan(&checkedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("proofing: record outcome request %s: %w", req.ID, err)
		}
		if err := refreshPurgeAt(ctx, q, req.ID); err != nil {
			return err
		}
		after := outcomeAuditFields(status, res)
		if err := s.audit.Record(ctx, q, action,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Updated(req.auditFields(map[string]any{"status": string(req.Status)}), req.auditFields(after))); err != nil {
			return err
		}
		event, ok := outcomeEvents[status]
		if !ok {
			return nil
		}
		decided := req
		decided.AssuranceLevel, decided.EIDASLevel, decided.ErrorCode = res.AssuranceLevel, res.EIDASLevel, res.ErrorCode
		decided.Method = methodOr(res.Method, req.Method)
		// The steps open with the check: the event says so.
		decided.Status, decided.CheckedAt = status, checkedAt
		return enqueueRequestWebhook(ctx, q, req, event, sessionEventData(decided, status))
	})
}

// sealProofedName seals the name a session proofed for req, with retainSecs
// how long it is kept, counted from the database's now(): once the session is
// approved, at least as long as the law makes the org keep it. No name seals
// to nothing.
func (s *RequestStore) sealProofedName(req Request, status Status, name string) (nameCT []byte, retainSecs *float64, err error) {
	if name == "" {
		return nil, nil, nil
	}
	if s.cipher == nil {
		return nil, nil, ErrNoEncryptionKey
	}
	if nameCT, err = s.cipher.Encrypt([]byte(name)); err != nil {
		return nil, nil, fmt.Errorf("proofing: encrypt proofed name request %s: %w", req.ID, err)
	}
	retention := req.NameRetention
	if retention == 0 {
		retention = proofedNameRetention
	}
	if status == StatusApproved {
		retention = max(retention, req.legalNameRetention)
	}
	secs := retention.Seconds()
	return nameCT, &secs, nil
}

// outcomeAuditFields is the state a recorded outcome audits the request in:
// its status and method, and the levels and error code the session gave.
func outcomeAuditFields(status Status, res proofingprovider.Result) map[string]any {
	after := withMethod(map[string]any{"status": string(status)}, res.Method)
	for key, value := range map[string]string{
		"assuranceLevel": res.AssuranceLevel, "eidasLevel": res.EIDASLevel, "errorCode": res.ErrorCode,
	} {
		if value != "" {
			after[key] = value
		}
	}
	return after
}

// ListPurgeDue returns up to limit requests past their purge time and any
// DeferPurge wait, the longest overdue first. It reads the stored purge_at
// over its partial index (unpurged rows only), so an hourly run touches only
// what is due; refreshPurgeAt and refreshOrgPurgeAt keep it. A row whose
// sealed fields do not open is logged, deferred and left out.
func (s *RequestStore) ListPurgeDue(ctx context.Context, limit int) ([]Request, error) {
	rows, err := s.db.Query(ctx, `SELECT `+requestColumns+requestFrom+`
		WHERE r.purged_at IS NULL AND r.purge_at <= now()
			AND (r.purge_retry_after IS NULL OR r.purge_retry_after <= now())
		ORDER BY r.purge_at LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("proofing: list purge due: %w", err)
	}
	defer rows.Close()
	var out []Request
	var unreadable []*unreadableRequestError
	for rows.Next() {
		req, err := s.scanRequest(rows)
		var bad *unreadableRequestError
		if errors.As(err, &bad) {
			unreadable = append(unreadable, bad)
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("proofing: scan purge due: %w", err)
		}
		out = append(out, req)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("proofing: list purge due: %w", err)
	}
	for _, bad := range unreadable {
		slog.ErrorContext(ctx, "identity proofing: cannot open request to purge",
			slog.String("request_id", bad.id.String()), slog.Any("error", bad.err))
		if err := s.DeferPurge(ctx, bad.id); err != nil {
			return nil, err
		}
	}
	return out, nil
}

const (
	// purgeRetryBase is how long a request whose purge failed waits before
	// ListPurgeDue offers it again; the wait doubles with each further
	// failure, up to purgeRetryMax.
	purgeRetryBase = time.Hour
	purgeRetryMax  = 24 * time.Hour
)

// purgeRetryDoublings is how often purgeRetryBase doubles before it passes
// purgeRetryMax: the exponent stays bounded however often a purge fails.
var purgeRetryDoublings = bits.Len64(uint64(purgeRetryMax / purgeRetryBase))

// DeferPurge records a failed purge of request id: ListPurgeDue skips it for
// purgeRetryBase, doubled for each earlier failure, at most purgeRetryMax.
func (s *RequestStore) DeferPurge(ctx context.Context, id uuid.UUID) error {
	if _, err := s.db.Exec(ctx, `UPDATE identity_proofing_requests
		SET purge_attempts = purge_attempts + 1,
			purge_retry_after = now() + make_interval(secs => LEAST($2 * power(2, LEAST(purge_attempts, $3)), $4))
		WHERE id = $1 AND purged_at IS NULL`,
		id, purgeRetryBase.Seconds(), purgeRetryDoublings, purgeRetryMax.Seconds()); err != nil {
		return fmt.Errorf("proofing: defer purge request %s: %w", id, err)
	}
	return nil
}

// ClearExpiredProofedNames drops every proofed name past its
// proofed_name_purge_after (RecordOutcome's proofedNameRetention). It locks
// the rows in id order, as refreshOrgPurgeAt does, so the two never deadlock on
// rows of the same org.
func (s *RequestStore) ClearExpiredProofedNames(ctx context.Context) (int64, error) {
	tag, err := s.db.Exec(ctx, `WITH due AS MATERIALIZED (
			SELECT id FROM identity_proofing_requests WHERE proofed_name_purge_after <= now()
			ORDER BY id FOR NO KEY UPDATE
		)
		UPDATE identity_proofing_requests r
		SET proofed_name_ciphertext = NULL, proofed_name_purge_after = NULL, updated_at = now()
		FROM due WHERE r.id = due.id`)
	if err != nil {
		return 0, fmt.Errorf("proofing: clear expired proofed names: %w", err)
	}
	return tag.RowsAffected(), nil
}

// ListOpenReviews returns the org's requests waiting for a review decision:
// needs_review, not erased, its session not ended.
func (s *RequestStore) ListOpenReviews(ctx context.Context, orgID uuid.UUID) ([]Request, error) {
	return s.scanAll(ctx, `SELECT `+requestColumns+requestFrom+`
		WHERE r.organization_id = $1 AND `+inOrgMode+` AND `+openReviewWhere+`
		ORDER BY r.created_at`, orgID)
}

// openReviewWhere is a request r waiting for a review decision: needs_review,
// not erased, its session not ended.
const openReviewWhere = `r.status = 'needs_review' AND r.purged_at IS NULL AND r.ips_session_ended_at IS NULL`

func (s *RequestStore) scanAll(ctx context.Context, query string, args ...any) ([]Request, error) {
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("proofing: list requests: %w", err)
	}
	defer rows.Close()
	out := []Request{}
	for rows.Next() {
		req, err := s.scanRequest(rows)
		if err != nil {
			return nil, fmt.Errorf("proofing: scan request: %w", err)
		}
		out = append(out, req)
	}
	return out, rows.Err()
}

// Stats counts the external requests sent since since, per flow, by outcome;
// requestedBy narrows them to the requests one member sent. A row
// counts as cancelled when it was cancelled before an outcome, else as expired
// exactly when Request.EffectiveStatus reads it so, and as last reconciled: an outcome the engine holds but no list read picked up yet is not in
// it.
func (s *RequestStore) Stats(ctx context.Context, orgID uuid.UUID, requestedBy *uuid.UUID, since time.Time) ([]StatsRow, error) {
	const query = `SELECT r.flow_id, count(*),
			count(*) FILTER (WHERE status = $4),
			count(*) FILTER (WHERE status = $5),
			count(*) FILTER (WHERE status = $6 AND ips_session_ended_at IS NULL),
			count(*) FILTER (WHERE status NOT IN ($4, $5) AND cancelled_at IS NULL AND (ips_session_ended_at IS NOT NULL
				OR (status <> $6 AND ((ips_session_id IS NULL
						AND (link_token_hash IS NULL OR link_expires_at <= now()))
					OR (ips_session_id IS NOT NULL
						AND (ips_session_expires_at IS NULL OR ips_session_expires_at <= now())))))),
			count(*) FILTER (WHERE status NOT IN ($4, $5) AND cancelled_at IS NOT NULL)
		FROM identity_proofing_requests r
		WHERE r.organization_id = $1 AND r.subject_kind = 'external' AND ` + inOrgMode + `
			AND ($2::uuid IS NULL OR r.requested_by = $2) AND r.created_at >= $3
		GROUP BY r.flow_id
		ORDER BY r.flow_id`
	rows, err := s.db.Query(ctx, query, orgID, requestedBy, since,
		StatusApproved, StatusRejected, StatusNeedsReview)
	if err != nil {
		return nil, fmt.Errorf("proofing: stats org %s: %w", orgID, err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (StatsRow, error) {
		var r StatsRow
		err := row.Scan(&r.FlowID, &r.Sessions, &r.Approved, &r.Rejected, &r.NeedsReview, &r.Expired, &r.Cancelled)
		return r, err
	})
	if err != nil {
		return nil, fmt.Errorf("proofing: stats org %s: %w", orgID, err)
	}
	return out, nil
}

// cancelledByOf is who ctx's actor is as a canceller; nil for none.
func cancelledByOf(ctx context.Context) *CancelledBy {
	actor, ok := audit.ActorFromContext(ctx)
	var by CancelledBy
	switch {
	case !ok:
		return nil
	case actor.UserID != uuid.Nil:
		by = CancelledByMember
	case actor.Label == hostedSubjectActor.Label:
		by = CancelledBySubject
	case strings.HasPrefix(actor.Label, APIKeyActorPrefix):
		by = CancelledByAPIKey
	default:
		return nil
	}
	return &by
}
