package eupoa

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation"
)

// Revocation reasons, rb-poa-pox §8.17.
const (
	ReasonPrivilegeWithdrawn    = "PRIVILEGE_WITHDRAWN"
	ReasonEmploymentTerminated  = "EMPLOYMENT_TERMINATED"
	ReasonOrganizationDissolved = "ORGANIZATION_DISSOLVED"
)

// DefaultReconcileInterval is how often expiry and org revocation are caught;
// a mandate revoke or member removal reconciles at once through the hook.
const DefaultReconcileInterval = time.Minute

type revoker interface {
	Status(ctx context.Context, orgID, id uuid.UUID) (attestation.Issued, error)
	Revoke(ctx context.Context, orgID, id uuid.UUID, in attestation.RevokeInput) (attestation.Issued, error)
	Cancel(ctx context.Context, orgID, id uuid.UUID) (attestation.Issued, error)
}

// Ended is an offered or claimed EU-PoA whose basis is gone.
type Ended struct {
	IssuedID uuid.UUID
	OrgID    uuid.UUID
	OrgName  string
	Status   string
	Reason   string
}

// EndedBasis lists the EU-PoAs to withdraw, in one org or (orgID nil) all of them.
// An org that is only suspended keeps them: a status-list revocation is final.
func (s *Store) EndedBasis(ctx context.Context, orgID *uuid.UUID) ([]Ended, error) {
	const query = `
		WITH basis AS (
			SELECT ia.id, ia.organization_id, o.name, ia.status,
			       o.status = 'revoked' AS org_ended,
			       NOT EXISTS (SELECT 1 FROM memberships ms
			                   WHERE ms.organization_id = m.organization_id AND ms.user_id = m.grantee_user_id) AS left_org,
			       m.revoked_at IS NOT NULL OR (m.valid_until IS NOT NULL AND m.valid_until <= now())
			         OR (ia.attributes->>'validity_period_valid_until')::date < current_date AS withdrawn
			FROM issued_attestations ia
			JOIN mandates m ON m.id = ia.mandate_id
			JOIN organizations o ON o.id = ia.organization_id
			WHERE ia.status IN ('offered', 'claimed') AND ($1::uuid IS NULL OR ia.organization_id = $1)
		)
		SELECT id, organization_id, name, status,
		       CASE WHEN org_ended THEN $2 WHEN left_org THEN $3 ELSE $4 END
		FROM basis WHERE org_ended OR left_org OR withdrawn`
	rows, err := s.db.Query(ctx, query, orgID, ReasonOrganizationDissolved, ReasonEmploymentTerminated, ReasonPrivilegeWithdrawn)
	if err != nil {
		return nil, fmt.Errorf("eupoa: ended basis: %w", err)
	}
	defer rows.Close()
	var out []Ended
	for rows.Next() {
		var e Ended
		if err := rows.Scan(&e.IssuedID, &e.OrgID, &e.OrgName, &e.Status, &e.Reason); err != nil {
			return nil, fmt.Errorf("eupoa: ended basis scan: %w", err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("eupoa: ended basis rows: %w", err)
	}
	return out, nil
}

func (s *Service) ReconcileOrg(ctx context.Context, orgID uuid.UUID) error {
	return s.reconcile(ctx, &orgID)
}

func (s *Service) ReconcileAll(ctx context.Context) error { return s.reconcile(ctx, nil) }

// BasisEnded is the organization hook: it reconciles at once and only logs, so a
// failure never fails the mandate revoke or member removal that triggered it.
func (s *Service) BasisEnded(ctx context.Context, orgID uuid.UUID) {
	if err := s.ReconcileOrg(ctx, orgID); err != nil {
		slog.ErrorContext(ctx, "eupoa: reconcile after the basis ended", slog.String("org", orgID.String()), slog.String("error", err.Error()))
	}
}

// reconcile withdraws each EU-PoA whose basis ended: revoke a claimed one, cancel an
// offered one. One failure does not stop the rest; the next run retries it.
func (s *Service) reconcile(ctx context.Context, orgID *uuid.UUID) error {
	ended, err := s.store.EndedBasis(ctx, orgID)
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range ended {
		status := e.Status
		if status == attestation.StatusOffered {
			// A member's claim is only recorded when a page polls; the issuer knows
			// whether the offer was redeemed, and a redeemed one must be revoked.
			current, err := s.revoker.Status(ctx, e.OrgID, e.IssuedID)
			if err != nil {
				errs = append(errs, fmt.Errorf("eupoa: status of %s: %w", e.IssuedID, err))
				continue
			}
			status = current.Status
		}
		if status == attestation.StatusClaimed {
			_, err = s.revoker.Revoke(ctx, e.OrgID, e.IssuedID, attestation.RevokeInput{Reason: e.Reason, IssuerName: e.OrgName})
		} else {
			_, err = s.revoker.Cancel(ctx, e.OrgID, e.IssuedID)
		}
		// Claimed, revoked or cancelled meanwhile: nothing left to do.
		if err != nil && !errors.Is(err, attestation.ErrNotOfferable) {
			errs = append(errs, fmt.Errorf("eupoa: withdraw %s: %w", e.IssuedID, err))
		}
	}
	return errors.Join(errs...)
}
