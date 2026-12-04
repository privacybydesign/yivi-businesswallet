package attestation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation/rulebook"
)

// rulebookStore is fakeStore with a EUCC template, keeping the input an issuance stores.
type rulebookStore struct {
	fakeStore
	stored IssueInput
}

func (s *rulebookStore) GetTemplateDetail(context.Context, uuid.UUID, uuid.UUID) (TemplateDetail, error) {
	return TemplateDetail{
		SchemaRulebook: "eucc", SubjectType: SubjectOrganization,
		ValiditySeconds: seconds(time.Hour), IssuerEUID: "NLNHR.12345678",
	}, nil
}

func (s *rulebookStore) CreateOffered(_ context.Context, _ uuid.UUID, in IssueInput, _ TemplateDetail, _ *uuid.UUID, _ *time.Time, _, _ string) (Issued, error) {
	s.stored = in
	return Issued{}, nil
}

// errStopAfterOffer ends the issuance before delivery, which needs a QERDS sender.
var errStopAfterOffer = errors.New("stop after offer")

func (s *rulebookStore) SetOffer(context.Context, uuid.UUID, uuid.UUID, string, string, string) error {
	return errStopAfterOffer
}

func TestIssueRulebookSetsTheIssuerClaims(t *testing.T) {
	store := &rulebookStore{}
	svc := NewService(store, &fakeIssuer{}, fakeInstances{}, nil, nil, nil, nil, nil, "http://app.test")
	rb, _ := rulebook.Get("eucc")
	claims := rb.Sample()
	claims["issuing_authority"] = "Someone Else"

	_, err := svc.Issue(context.Background(), uuid.New(), nil, "Acme B.V.", IssueInput{
		Recipient:  Recipient{Kind: RecipientOrganization, Ref: "supplier@qerds.example"},
		Attributes: claims,
	})
	if !errors.Is(err, errStopAfterOffer) {
		t.Fatalf("Issue: %v", err)
	}
	got := store.stored.Attributes
	if got["issuing_authority"] != "Acme B.V." || got["issuing_authority_id"] != "NLNHR.12345678" || got["issuing_country"] != "NL" {
		t.Errorf("issuer claims = %v / %v / %v, want the issuing org", got["issuing_authority"], got["issuing_authority_id"], got["issuing_country"])
	}
	if _, ok := got["trust_anchor"]; ok {
		t.Error("the trust anchor the form sent was kept")
	}
}
