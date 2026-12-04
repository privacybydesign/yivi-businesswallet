//go:build integration

package attestation_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation"
)

func TestCreateOfferedRecordsMandateID(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	templateID := personTemplate(t, ctx, e.store, e.orgID)

	var mandateID uuid.UUID
	if err := e.pool.QueryRow(ctx, `INSERT INTO mandates (organization_id, type, grantor_user_id, grantee_user_id)
		VALUES ($1, 'full', $2, $2) RETURNING id`, e.orgID, e.actorID).Scan(&mandateID); err != nil {
		t.Fatalf("create mandate: %v", err)
	}

	in := attestation.IssueInput{
		TemplateID: templateID,
		Recipient:  attestation.Recipient{Kind: attestation.RecipientExternal, Ref: "anna@example.com"},
		Attributes: map[string]any{"email": "anna@example.com"},
		MandateID:  &mandateID,
	}
	detail, err := e.store.GetTemplateDetail(ctx, e.orgID, templateID)
	if err != nil {
		t.Fatalf("GetTemplateDetail: %v", err)
	}
	linked, err := e.store.CreateOffered(ctx, e.orgID, in, detail, &e.actorID, nil, "token-linked", "none")
	if err != nil {
		t.Fatalf("CreateOffered: %v", err)
	}
	if linked.MandateID == nil || *linked.MandateID != mandateID {
		t.Fatalf("returned MandateID = %v, want %s", linked.MandateID, mandateID)
	}
	reread, err := e.store.GetIssued(ctx, e.orgID, linked.ID)
	if err != nil {
		t.Fatalf("GetIssued: %v", err)
	}
	if reread.MandateID == nil || *reread.MandateID != mandateID {
		t.Fatalf("re-read MandateID = %v, want %s", reread.MandateID, mandateID)
	}

	in.MandateID = nil
	plain, err := e.store.CreateOffered(ctx, e.orgID, in, detail, &e.actorID, nil, "token-plain", "none")
	if err != nil {
		t.Fatalf("CreateOffered without mandate: %v", err)
	}
	if plain.MandateID != nil {
		t.Fatalf("MandateID = %v, want nil", plain.MandateID)
	}
}
