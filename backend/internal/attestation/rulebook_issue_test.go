package attestation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation/rulebook"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/openid4vciissuer"
)

// rulebookStore is fakeStore with a EUCC template.
type rulebookStore struct{ fakeStore }

func (s *rulebookStore) GetTemplateDetail(context.Context, uuid.UUID, uuid.UUID) (TemplateDetail, error) {
	return TemplateDetail{
		SchemaRulebook: "eucc", SubjectType: SubjectOrganization,
		ValiditySeconds: seconds(time.Hour), IssuerEUID: "NLNHR.12345678",
	}, nil
}

// claimsIssuer keeps the claims it is asked to issue, then fails the offer so
// the issuance stops before delivery, which needs a QERDS sender.
type claimsIssuer struct {
	fakeIssuer
	claims map[string]any
}

var errStopAfterOffer = errors.New("stop after offer")

func (i *claimsIssuer) CreateOffer(_ context.Context, req openid4vciissuer.OfferRequest) (openid4vciissuer.Offer, error) {
	i.claims = req.Claims
	return openid4vciissuer.Offer{}, errStopAfterOffer
}

func TestIssueRulebookSetsTheIssuerClaims(t *testing.T) {
	issuer := &claimsIssuer{}
	svc := NewService(&rulebookStore{}, issuer, fakeInstances{}, nil, nil, nil, nil, nil, "http://app.test")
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
	got := issuer.claims
	if got["issuing_authority"] != "Acme B.V." || got["issuing_authority_id"] != "NLNHR.12345678" || got["issuing_country"] != "NL" {
		t.Errorf("issuer claims = %v / %v / %v, want the issuing org", got["issuing_authority"], got["issuing_authority_id"], got["issuing_country"])
	}
	if _, ok := got["trust_anchor"]; ok {
		t.Error("the trust anchor the form sent was kept")
	}
}
