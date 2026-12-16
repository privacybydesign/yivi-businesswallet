package attestation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
)

// Credential-offer lifecycle: an inbound QERDS offer waits as pending until an
// admin accepts it (redeemed into the org's holder engine) or declines it. Both
// decisions are terminal — a declined offer is not re-queued when the message is
// re-delivered, because the org already said no.
//
// Accepting passes through accepting: redeeming is a call to the issuer, and the
// offer has to be claimed before it, not after, or two admins pressing Accept at
// the same moment both redeem. See ClaimOffer.
const (
	OfferPending   = "pending"
	OfferAccepting = "accepting"
	OfferAccepted  = "accepted"
	OfferDeclined  = "declined"
	// OfferFailed is an offer the issuer refused to redeem: its code was used or
	// expired. Terminal like declined.
	OfferFailed = "failed"
)

// CredentialOffer is an OpenID4VCI credential offer that arrived over QERDS and
// is waiting for an organization to accept or decline it.
//
// The offer deeplink itself is NOT part of the JSON: it is a bearer token, so
// serving it to the console would hand any member a credential the org has not
// accepted. Accepting replays it server-side instead.
type CredentialOffer struct {
	ID              uuid.UUID `json:"id"`
	OrganizationID  uuid.UUID `json:"organizationId"`
	SourceMessageID uuid.UUID `json:"sourceMessageId"`
	SenderOrgName   string    `json:"senderOrgName"`
	SenderAddress   string    `json:"senderAddress"`
	FromParty       string    `json:"fromParty"`
	CredentialName  string    `json:"credentialName"`
	// Offer is the openid-credential-offer:// deeplink. See the type comment for
	// why it stays out of the API response.
	Offer      string     `json:"-"`
	Status     string     `json:"status"`
	DecidedAt  *time.Time `json:"decidedAt,omitempty"`
	ReceivedAt time.Time  `json:"receivedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// OfferInput records a newly received credential offer in the queue.
type OfferInput struct {
	SourceMessageID uuid.UUID
	SenderOrgName   string
	SenderAddress   string
	FromParty       string
	CredentialName  string
	Offer           string
}

const offerColumns = `id, organization_id, source_message_id, sender_org_name, sender_address,
	from_party, credential_name, credential_offer, status, decided_at, received_at, created_at`

func scanOffer(row rowScanner) (CredentialOffer, error) {
	var o CredentialOffer
	if err := row.Scan(&o.ID, &o.OrganizationID, &o.SourceMessageID, &o.SenderOrgName, &o.SenderAddress,
		&o.FromParty, &o.CredentialName, &o.Offer, &o.Status, &o.DecidedAt, &o.ReceivedAt, &o.CreatedAt); err != nil {
		return CredentialOffer{}, err
	}
	return o, nil
}

// RecordOffer queues an inbound credential offer for a decision. It is idempotent
// on the source QERDS message: a re-delivered message resolves to the row already
// queued — recorded is false and the offer comes back in whatever state the
// organization left it, so a decision already made is never resurrected as
// pending.
func (s *Store) RecordOffer(ctx context.Context, orgID uuid.UUID, in OfferInput) (CredentialOffer, bool, error) {
	const insert = `INSERT INTO credential_offers
		(organization_id, source_message_id, sender_org_name, sender_address, from_party,
		 credential_name, credential_offer, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (organization_id, source_message_id) DO NOTHING
		RETURNING ` + offerColumns
	o, err := scanOffer(s.db.QueryRow(ctx, insert, orgID, in.SourceMessageID, in.SenderOrgName,
		in.SenderAddress, in.FromParty, in.CredentialName, in.Offer, OfferPending))
	if err == nil {
		return o, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return CredentialOffer{}, false, fmt.Errorf("attestation: record offer org %s: %w", orgID, err)
	}

	// DO NOTHING returns no row, so the already-queued one is read back here
	// rather than handed to the caller as a zero value it could mistake for an
	// offer (the same contract qerds.Store.CreateInbound honours on a re-delivery).
	const existing = `SELECT ` + offerColumns + ` FROM credential_offers
		WHERE organization_id = $1 AND source_message_id = $2`
	o, err = scanOffer(s.db.QueryRow(ctx, existing, orgID, in.SourceMessageID))
	if err != nil {
		return CredentialOffer{}, false, fmt.Errorf("attestation: read queued offer for message %s org %s: %w",
			in.SourceMessageID, orgID, err)
	}
	return o, false, nil
}

// ListPendingOffers returns the offers an organization still has to decide on,
// newest first. Decided offers are not listed: an accepted one is visible as a
// held credential, a declined one only in the audit log.
func (s *Store) ListPendingOffers(ctx context.Context, orgID uuid.UUID) ([]CredentialOffer, error) {
	return s.listOffers(ctx, `WHERE organization_id = $1 AND status = $2`, orgID, OfferPending)
}

// ListOffers returns every offer the organization received, decided ones
// included, newest first.
func (s *Store) ListOffers(ctx context.Context, orgID uuid.UUID) ([]CredentialOffer, error) {
	return s.listOffers(ctx, `WHERE organization_id = $1`, orgID)
}

func (s *Store) listOffers(ctx context.Context, where string, args ...any) ([]CredentialOffer, error) {
	query := `SELECT ` + offerColumns + ` FROM credential_offers ` + where + ` ORDER BY received_at DESC`
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("attestation: list offers org %v: %w", args[0], err)
	}
	defer rows.Close()

	offers := []CredentialOffer{}
	for rows.Next() {
		o, err := scanOffer(rows)
		if err != nil {
			return nil, fmt.Errorf("attestation: list offers scan: %w", err)
		}
		offers = append(offers, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("attestation: list offers rows: %w", err)
	}
	return offers, nil
}

// GetOfferBySourceMessage returns the offer queued from a QERDS message,
// whatever its status — pending, accepting, accepted, declined or failed. Unlike
// ListPendingOffers, this is not filtered to pending: it backs the QERDS message
// screen's "what became of this offer" annotation (see qerds.Handler.offers),
// which has to say so for a decided offer too, not just link a pending one.
func (s *Store) GetOfferBySourceMessage(ctx context.Context, orgID, messageID uuid.UUID) (CredentialOffer, error) {
	const query = `SELECT ` + offerColumns + ` FROM credential_offers
		WHERE organization_id = $1 AND source_message_id = $2`
	o, err := scanOffer(s.db.QueryRow(ctx, query, orgID, messageID))
	if errors.Is(err, pgx.ErrNoRows) {
		return CredentialOffer{}, ErrOfferNotFound
	}
	if err != nil {
		return CredentialOffer{}, fmt.Errorf("attestation: get offer for message %s org %s: %w", messageID, orgID, err)
	}
	return o, nil
}

// ClaimOffer takes a pending offer for redemption, returning it (deeplink
// included) as it moves to accepting. The transition is one guarded UPDATE, so
// Postgres decides the winner: of any number of concurrent accepts exactly one
// gets the row, and every other one — like an accept of an offer that is absent,
// already claimed or already decided — gets ErrOfferNotFound, which to the
// console reads as "there is nothing here to act on".
//
// Claiming before redeeming rather than after is the whole point. A plain read
// would let both callers reach the issuer, and only the one that won the later
// status guard would get a held_attestations row — leaving the loser's credential
// in the org's holder engine with nothing in the wallet to show or delete it.
func (s *Store) ClaimOffer(ctx context.Context, orgID, id uuid.UUID) (CredentialOffer, error) {
	const claim = `UPDATE credential_offers SET status = $3, updated_at = now()
		WHERE id = $1 AND organization_id = $2 AND status = $4
		RETURNING ` + offerColumns
	o, err := scanOffer(s.db.QueryRow(ctx, claim, id, orgID, OfferAccepting, OfferPending))
	if errors.Is(err, pgx.ErrNoRows) {
		return CredentialOffer{}, ErrOfferNotFound
	}
	if err != nil {
		return CredentialOffer{}, fmt.Errorf("attestation: claim offer %s org %s: %w", id, orgID, err)
	}
	return o, nil
}

// ReleaseOffer puts a claimed offer back in the queue, for a redemption that
// ended without a credential: nothing was held, so the offer is pending again and
// the admin can accept once the issuer is reachable. Only a claim is releasable —
// an offer already accepted or declined is ErrOfferNotFound, so a late release
// cannot reopen a settled decision.
func (s *Store) ReleaseOffer(ctx context.Context, orgID, id uuid.UUID) error {
	const release = `UPDATE credential_offers SET status = $3, updated_at = now()
		WHERE id = $1 AND organization_id = $2 AND status = $4`
	tag, err := s.db.Exec(ctx, release, id, orgID, OfferPending, OfferAccepting)
	if err != nil {
		return fmt.Errorf("attestation: release offer %s org %s: %w", id, orgID, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrOfferNotFound
	}
	return nil
}

// FailOffer closes a claimed offer the issuer will no longer redeem, and audits,
// in one tx. Like ReleaseOffer it only takes a claim.
func (s *Store) FailOffer(ctx context.Context, orgID, id uuid.UUID) error {
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		const update = `UPDATE credential_offers SET status = $3, decided_at = now(), updated_at = now()
			WHERE id = $1 AND organization_id = $2 AND status = $4
			RETURNING ` + offerColumns
		offer, err := scanOffer(q.QueryRow(ctx, update, id, orgID, OfferFailed, OfferAccepting))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrOfferNotFound
		}
		if err != nil {
			return fmt.Errorf("attestation: fail offer %s org %s: %w", id, orgID, err)
		}
		return s.audit.Record(ctx, q, audit.AttestationOfferFailed,
			audit.Target{Type: audit.TargetCredentialOffer, ID: offer.ID.String(), OrgID: &orgID},
			audit.Updated(nil, map[string]any{
				"status": offer.Status, "sender": offer.SenderOrgName,
				"credentialName": offer.CredentialName,
			}))
	})
}

// AcceptOffer settles a claimed offer as accepted and indexes the credential the
// caller redeemed from it, in one tx — so an accepted offer and the held row it
// produced can never disagree. It guards on accepting, not pending: only the
// caller that won ClaimOffer holds the claim, and releasing it is the only way
// back to pending.
func (s *Store) AcceptOffer(ctx context.Context, orgID, id uuid.UUID, in HeldInput) (HeldAttestation, error) {
	var out HeldAttestation
	err := database.InTx(ctx, s.db, func(q database.Querier) error {
		const update = `UPDATE credential_offers SET status = $3, decided_at = now(), updated_at = now()
			WHERE id = $1 AND organization_id = $2 AND status = $4
			RETURNING ` + offerColumns
		offer, err := scanOffer(q.QueryRow(ctx, update, id, orgID, OfferAccepted, OfferAccepting))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrOfferNotFound
		}
		if err != nil {
			return fmt.Errorf("attestation: accept offer %s org %s: %w", id, orgID, err)
		}

		const insert = `INSERT INTO held_attestations
			(organization_id, credential_ref, vct, issuer, source, source_message_id)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING ` + heldColumns
		out, err = scanHeld(q.QueryRow(ctx, insert,
			orgID, in.CredentialRef, in.VCT, in.Issuer, in.Source, in.SourceMessageID))
		if err != nil {
			return fmt.Errorf("attestation: record held for offer %s org %s: %w", id, orgID, err)
		}

		if err := s.audit.Record(ctx, q, audit.AttestationOfferAccepted,
			audit.Target{Type: audit.TargetCredentialOffer, ID: offer.ID.String(), OrgID: &orgID},
			audit.Updated(nil, map[string]any{
				"status": offer.Status, "sender": offer.SenderOrgName,
				"credentialName": offer.CredentialName, "vct": out.VCT,
			})); err != nil {
			return err
		}
		// The held credential's own trail starts here, so its history reads from
		// one target.
		return s.audit.Record(ctx, q, audit.AttestationHeldReceived,
			audit.Target{Type: audit.TargetHeldAttestation, ID: out.ID.String(), OrgID: &orgID},
			audit.Created(map[string]any{
				"vct": out.VCT, "source": out.Source, "sender": offer.SenderOrgName, "offerId": offer.ID.String(),
			}))
	})
	return out, err
}

// DeclineOffer marks a pending offer declined and audits, in one tx. Nothing is
// redeemed, so the credential never enters the wallet. Returns ErrOfferNotFound
// when the offer is absent or already decided.
func (s *Store) DeclineOffer(ctx context.Context, orgID, id uuid.UUID) (CredentialOffer, error) {
	var offer CredentialOffer
	err := database.InTx(ctx, s.db, func(q database.Querier) error {
		const update = `UPDATE credential_offers SET status = $3, decided_at = now(), updated_at = now()
			WHERE id = $1 AND organization_id = $2 AND status = $4
			RETURNING ` + offerColumns
		var err error
		offer, err = scanOffer(q.QueryRow(ctx, update, id, orgID, OfferDeclined, OfferPending))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrOfferNotFound
		}
		if err != nil {
			return fmt.Errorf("attestation: decline offer %s org %s: %w", id, orgID, err)
		}
		return s.audit.Record(ctx, q, audit.AttestationOfferDeclined,
			audit.Target{Type: audit.TargetCredentialOffer, ID: offer.ID.String(), OrgID: &orgID},
			audit.Updated(nil, map[string]any{
				"status": offer.Status, "sender": offer.SenderOrgName,
				"credentialName": offer.CredentialName,
			}))
	})
	return offer, err
}
