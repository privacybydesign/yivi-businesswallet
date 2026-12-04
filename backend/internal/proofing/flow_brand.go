package proofing

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

// FlowBrandStore keeps the brand each flow's requests wear by default, in
// identity_proofing_flow_settings. A flow without one wears the org's
// branding.
type FlowBrandStore struct {
	db    database.DB
	audit audit.Recorder
}

func NewFlowBrandStore(db database.DB, recorder audit.Recorder) *FlowBrandStore {
	return &FlowBrandStore{db: db, audit: recorder}
}

// Get returns the flow's brand, nil for none.
func (s *FlowBrandStore) Get(ctx context.Context, orgID uuid.UUID, flowID string) (*uuid.UUID, error) {
	return getFlowBrand(ctx, s.db, orgID, flowID)
}

func getFlowBrand(ctx context.Context, q database.Querier, orgID uuid.UUID, flowID string) (*uuid.UUID, error) {
	var brandID *uuid.UUID
	err := q.QueryRow(ctx, `SELECT brand_id FROM identity_proofing_flow_settings
		WHERE organization_id = $1 AND flow_id = $2`, orgID, flowID).Scan(&brandID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("proofing: read brand flow %s: %w", flowID, err)
	}
	return brandID, nil
}

// Save sets the flow's brand, nil for none, and audits
// identity_proofing.flow_brand_configured with before and after. Setting what
// it already has changes and audits nothing.
func (s *FlowBrandStore) Save(ctx context.Context, orgID uuid.UUID, flowID string, brandID *uuid.UUID) error {
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		before, err := getFlowBrand(ctx, q, orgID, flowID)
		if err != nil {
			return err
		}
		if sameBrandID(before, brandID) {
			return nil
		}
		if _, err := q.Exec(ctx, `INSERT INTO identity_proofing_flow_settings (organization_id, flow_id, brand_id)
			VALUES ($1, $2, $3)
			ON CONFLICT (organization_id, flow_id) DO UPDATE SET brand_id = EXCLUDED.brand_id, updated_at = now()`,
			orgID, flowID, brandID); err != nil {
			return fmt.Errorf("proofing: save brand flow %s: %w", flowID, err)
		}
		return s.audit.Record(ctx, q, audit.IdentityProofingFlowBrandConfigured,
			audit.Target{Type: audit.TargetIdentityProofingFlow, ID: flowID, OrgID: &orgID},
			audit.Updated(brandAuditFields(before), brandAuditFields(brandID)))
	})
}

// All returns each of the org's flows that has a brand, with it.
func (s *FlowBrandStore) All(ctx context.Context, orgID uuid.UUID) (map[string]uuid.UUID, error) {
	rows, err := s.db.Query(ctx, `SELECT flow_id, brand_id FROM identity_proofing_flow_settings
		WHERE organization_id = $1 AND brand_id IS NOT NULL`, orgID)
	if err != nil {
		return nil, fmt.Errorf("proofing: list flow brands org %s: %w", orgID, err)
	}
	defer rows.Close()
	out := map[string]uuid.UUID{}
	for rows.Next() {
		var flowID string
		var brandID uuid.UUID
		if err := rows.Scan(&flowID, &brandID); err != nil {
			return nil, fmt.Errorf("proofing: scan flow brand: %w", err)
		}
		out[flowID] = brandID
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("proofing: list flow brands org %s: %w", orgID, err)
	}
	return out, nil
}

func sameBrandID(a, b *uuid.UUID) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

func brandAuditFields(brandID *uuid.UUID) map[string]any {
	if brandID == nil {
		return map[string]any{"brandId": nil}
	}
	return map[string]any{"brandId": brandID.String()}
}

type flowBrandStore interface {
	Get(ctx context.Context, orgID uuid.UUID, flowID string) (*uuid.UUID, error)
	All(ctx context.Context, orgID uuid.UUID) (map[string]uuid.UUID, error)
	Save(ctx context.Context, orgID uuid.UUID, flowID string, brandID *uuid.UUID) error
}

// FlowBrand returns the brand one of the org's flows wears by default, nil
// for none.
func (s *Service) FlowBrand(ctx context.Context, org Org, flowID string) (*uuid.UUID, error) {
	if err := s.orgHasFlow(ctx, org, flowID); err != nil {
		return nil, err
	}
	return s.flowDefaultBrand(ctx, org.ID, flowID)
}

// SaveFlowBrand sets the brand one of the org's flows wears by default: one of
// the org's brands, or nil for the org's branding. A data request flow wears
// the org's.
func (s *Service) SaveFlowBrand(ctx context.Context, org Org, flowID string, brandID *uuid.UUID) error {
	if s.flowBrands == nil {
		return errors.New("proofing: no flow brand store configured")
	}
	if err := s.orgHasFlow(ctx, org, flowID); err != nil {
		return err
	}
	if err := s.refuseDataRequestFlow(ctx, org, flowID); err != nil {
		return err
	}
	if err := s.sendBrand(ctx, org, brandID); err != nil {
		return err
	}
	return s.flowBrands.Save(ctx, org.ID, flowID, brandID)
}

// allFlowBrands is each of the org's flows that has a brand, with it; none
// without a store.
func (s *Service) allFlowBrands(ctx context.Context, orgID uuid.UUID) (map[string]uuid.UUID, error) {
	if s.flowBrands == nil {
		return nil, nil
	}
	return s.flowBrands.All(ctx, orgID)
}

// requestBrandID is the brand a new request wears: the one it names, else for
// an external person its flow's default; a member's none.
func (s *Service) requestBrandID(ctx context.Context, orgID uuid.UUID, in NewRequest, flowID string) (*uuid.UUID, error) {
	if in.BrandID != nil || !in.external() {
		return in.BrandID, nil
	}
	return s.flowDefaultBrand(ctx, orgID, flowID)
}

// flowDefaultBrand is the brand a flow's requests wear unless they name
// another; nil for none or without a store.
func (s *Service) flowDefaultBrand(ctx context.Context, orgID uuid.UUID, flowID string) (*uuid.UUID, error) {
	if s.flowBrands == nil {
		return nil, nil
	}
	return s.flowBrands.Get(ctx, orgID, flowID)
}

// flowBrandBody is a flow's brand as the wallet and the API read and set it:
// a brand's id, or null for the org's branding.
type flowBrandBody struct {
	BrandID *uuid.UUID `json:"brandId"`
}

func (h *Handler) getFlowBrand(w http.ResponseWriter, r *http.Request) error {
	brandID, err := h.service.FlowBrand(r.Context(), orgFromRequest(r), r.PathValue("flowID"))
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, flowBrandBody{BrandID: brandID})
	return nil
}

func (h *Handler) saveFlowBrand(w http.ResponseWriter, r *http.Request) error {
	var body flowBrandBody
	if err := decode(r, &body); err != nil {
		return err
	}
	if err := h.service.SaveFlowBrand(r.Context(), orgFromRequest(r), r.PathValue("flowID"), body.BrandID); err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, body)
	return nil
}
