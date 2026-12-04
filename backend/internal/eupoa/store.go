package eupoa

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation"
)

const rulebookID = attestation.RulebookEUPoA

var ErrMandateNotFound = errors.New("eupoa: mandate not found")

type Store struct{ db *pgxpool.Pool }

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

// IssueContext is everything about a mandate an EU-PoA is built from, read in one round trip.
type IssueContext struct {
	Mandate         Mandate
	MandateActive   bool
	GrantorUserID   *uuid.UUID
	GrantorName     string
	GrantorDOB      string // KVK representation first, then the membership's verified DOB
	GranteeUserID   uuid.UUID
	GranteeName     string
	GranteeEmail    string
	GranteeDOB      string
	GranteeMember   bool
	GranteeVerified bool
	TemplateID      *uuid.UUID
}

func (s *Store) IssueContext(ctx context.Context, orgID, mandateID uuid.UUID) (IssueContext, error) {
	const query = `
		SELECT m.valid_from, m.valid_until,
		       m.revoked_at IS NULL AND m.valid_from <= now() AND (m.valid_until IS NULL OR m.valid_until > now()),
		       m.grantor_user_id, COALESCE(gu.given_names || ' ' || gu.last_name, ''),
		       COALESCE(to_char(COALESCE(
		           (SELECT r.date_of_birth FROM wallet_representations r
		            WHERE r.organization_id = m.organization_id AND r.claimed_by_user_id = m.grantor_user_id
		              AND r.kind = 'bestuurder' AND r.revoked_at IS NULL AND r.date_of_birth IS NOT NULL
		            ORDER BY r.created_at LIMIT 1),
		           gm.date_of_birth), 'YYYY-MM-DD'), ''),
		       m.grantee_user_id, eu.given_names || ' ' || eu.last_name, eu.email,
		       COALESCE(to_char(em.date_of_birth, 'YYYY-MM-DD'), ''),
		       em.user_id IS NOT NULL, em.identity_verified_at IS NOT NULL,
		       (SELECT t.id FROM attestation_templates t JOIN attestation_schemas sc ON sc.id = t.schema_id
		        WHERE t.organization_id = m.organization_id AND sc.rulebook = $3 AND t.status = 'active'
		        ORDER BY t.created_at LIMIT 1)
		FROM mandates m
		LEFT JOIN users gu ON gu.id = m.grantor_user_id
		LEFT JOIN memberships gm ON gm.organization_id = m.organization_id AND gm.user_id = m.grantor_user_id
		JOIN users eu ON eu.id = m.grantee_user_id
		LEFT JOIN memberships em ON em.organization_id = m.organization_id AND em.user_id = m.grantee_user_id
		WHERE m.organization_id = $1 AND m.id = $2`
	var (
		ic         IssueContext
		validUntil *time.Time
	)
	err := s.db.QueryRow(ctx, query, orgID, mandateID, rulebookID).Scan(
		&ic.Mandate.ValidFrom, &validUntil, &ic.MandateActive,
		&ic.GrantorUserID, &ic.GrantorName, &ic.GrantorDOB,
		&ic.GranteeUserID, &ic.GranteeName, &ic.GranteeEmail, &ic.GranteeDOB,
		&ic.GranteeMember, &ic.GranteeVerified, &ic.TemplateID)
	if errors.Is(err, pgx.ErrNoRows) {
		return IssueContext{}, ErrMandateNotFound
	}
	if err != nil {
		return IssueContext{}, fmt.Errorf("eupoa: issue context for mandate %s: %w", mandateID, err)
	}
	ic.Mandate.ValidUntil = validUntil
	return ic, nil
}
