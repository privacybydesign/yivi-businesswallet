//go:build integration

package attestation_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation/rulebook"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/eudiholder"
)

func rulebookTemplate(t *testing.T, ctx context.Context, e env, id string) (attestation.Schema, attestation.Template) {
	t.Helper()
	in, err := attestation.SchemaFromRulebook(id, "")
	if err != nil {
		t.Fatalf("SchemaFromRulebook: %v", err)
	}
	schema, err := e.store.CreateSchema(ctx, e.orgID, in)
	if err != nil {
		t.Fatalf("CreateSchema: %v", err)
	}
	tmpl, err := e.store.CreateTemplate(ctx, e.orgID, attestation.Template{SchemaID: schema.ID, Name: in.DisplayName})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}
	return schema, tmpl
}

// TestRulebookSchemaRoundTrip: an imported rulebook schema keeps its rulebook,
// and a second import of the same rulebook is refused on the vct.
func TestRulebookSchemaRoundTrip(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	schema, tmpl := rulebookTemplate(t, ctx, e, "eucc")
	if tmpl.Rulebook != "eucc" {
		t.Errorf("template rulebook = %q, want eucc", tmpl.Rulebook)
	}

	got, err := e.store.GetSchema(ctx, e.orgID, schema.ID)
	if err != nil {
		t.Fatalf("GetSchema: %v", err)
	}
	if got.Rulebook != "eucc" || got.VCT != "uri:eu.eudi.eucc.1" {
		t.Errorf("stored schema rulebook=%q vct=%q", got.Rulebook, got.VCT)
	}

	again, _ := attestation.SchemaFromRulebook("eucc", "")
	if _, err := e.store.CreateSchema(ctx, e.orgID, again); !errors.Is(err, attestation.ErrSchemaVctTaken) {
		t.Errorf("second import err = %v, want ErrSchemaVctTaken", err)
	}
}

// TestIssueRulebookAttestationKeepsNestedClaims: issuing from a rulebook schema
// validates against the rulebook and stores the nested claims in the ledger.
func TestIssueRulebookAttestationKeepsNestedClaims(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	_, tmpl := rulebookTemplate(t, ctx, e, "eucc")
	rb, _ := rulebook.Get("eucc")
	claims := rb.Sample()

	result, err := e.service.Issue(ctx, e.orgID, &e.actorID, "Caesar", attestation.IssueInput{
		TemplateID: tmpl.ID,
		Recipient:  attestation.Recipient{Kind: attestation.RecipientOrganization, Ref: "supplier@qerds.example"},
		Attributes: claims,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	stored, err := e.store.GetIssued(ctx, e.orgID, result.ID)
	if err != nil {
		t.Fatalf("GetIssued: %v", err)
	}
	if !reflect.DeepEqual(stored.Attributes["registered_address"], claims["registered_address"]) {
		t.Errorf("registered_address = %#v, want %#v", stored.Attributes["registered_address"], claims["registered_address"])
	}
	if reps, ok := stored.Attributes["legal_representative"].([]any); !ok || len(reps) != 2 {
		t.Errorf("legal_representative = %#v", stored.Attributes["legal_representative"])
	}

	delete(claims, "legal_person_name")
	_, err = e.service.Issue(ctx, e.orgID, &e.actorID, "Caesar", attestation.IssueInput{
		TemplateID: tmpl.ID,
		Recipient:  attestation.Recipient{Kind: attestation.RecipientOrganization, Ref: "supplier@qerds.example"},
		Attributes: claims,
	})
	if !errors.Is(err, rulebook.ErrInvalidClaims) {
		t.Errorf("issue without legal_person_name err = %v, want ErrInvalidClaims", err)
	}
}

// issueRulebookSample offers a rulebook's sample credential to the supplier's wallet.
func issueRulebookSample(t *testing.T, ctx context.Context, e env, id string) attestation.IssueResult {
	t.Helper()
	_, tmpl := rulebookTemplate(t, ctx, e, id)
	rb, _ := rulebook.Get(id)
	result, err := e.service.Issue(ctx, e.orgID, &e.actorID, "Caesar", attestation.IssueInput{
		TemplateID: tmpl.ID,
		Recipient:  attestation.Recipient{Kind: attestation.RecipientOrganization, Ref: "supplier@qerds.example"},
		Attributes: rb.Sample(),
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	return result
}

// TestIssuedToOrganizationClaimedOnceRedeemed: the issuer's ledger shows an offer
// to another organization as offered until that organization's wallet redeems it.
func TestIssuedToOrganizationClaimedOnceRedeemed(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	result := issueRulebookSample(t, ctx, e, "vat-id")
	statusOf := func() string {
		t.Helper()
		list, err := e.service.ListIssued(ctx, e.orgID)
		if err != nil {
			t.Fatalf("ListIssued: %v", err)
		}
		for _, row := range list {
			if row.ID == result.ID {
				return row.Status
			}
		}
		t.Fatalf("issued %s not listed", result.ID)
		return ""
	}
	if got := statusOf(); got != attestation.StatusOffered {
		t.Fatalf("status before the recipient redeems = %q, want offered", got)
	}

	if _, err := eudiholder.NewStubHolder().Redeem(ctx, uuid.New(), result.OfferURI); err != nil {
		t.Fatalf("recipient redeem: %v", err)
	}
	if got := statusOf(); got != attestation.StatusClaimed {
		t.Fatalf("status after the recipient redeemed = %q, want claimed", got)
	}
}

// TestOrganizationSchemaStillIssuesStrings: an organization-defined schema keeps
// refusing anything but string values.
func TestOrganizationSchemaStillIssuesStrings(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	templateID := orgTemplate(t, ctx, e.store, e.orgID)
	_, err := e.service.Issue(ctx, e.orgID, &e.actorID, "Caesar", attestation.IssueInput{
		TemplateID: templateID,
		Recipient:  attestation.Recipient{Kind: attestation.RecipientOrganization, Ref: "supplier@qerds.example"},
		Attributes: map[string]any{"name": map[string]any{"nested": "x"}, attestation.IdentifierClaim: map[string]any{"euid": "NLNHR.12345678"}},
	})
	if !errors.Is(err, attestation.ErrInvalidAttribute) {
		t.Errorf("nested value on an organization schema err = %v, want ErrInvalidAttribute", err)
	}
}

// TestOnboardingRefusesRulebookTemplates: a rulebook template about a person still
// cannot join the onboarding auto-issue set, since member data cannot fill it.
func TestOnboardingRefusesRulebookTemplates(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	_, tmpl := rulebookTemplate(t, ctx, e, "eu-poa")
	_, err := e.store.SetOnboardingAttestations(ctx, e.orgID, []uuid.UUID{tmpl.ID})
	if !errors.Is(err, attestation.ErrOnboardingRulebook) {
		t.Errorf("err = %v, want ErrOnboardingRulebook", err)
	}
}

// TestEUPoARefusedWithoutMandate: an EU-PoA needs a mandate behind it (rb-eu-poa
// IR-03), so the generic issue path refuses it.
func TestEUPoARefusedWithoutMandate(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	_, tmpl := rulebookTemplate(t, ctx, e, "eu-poa")
	rb, _ := rulebook.Get("eu-poa")
	_, err := e.service.Issue(ctx, e.orgID, &e.actorID, "Caesar", attestation.IssueInput{
		TemplateID: tmpl.ID,
		Recipient:  attestation.Recipient{Kind: attestation.RecipientExternal, Ref: "maria@example.test"},
		Attributes: rb.Sample(),
	})
	if !errors.Is(err, attestation.ErrMandateRequired) {
		t.Errorf("err = %v, want ErrMandateRequired", err)
	}
}

// TestRulebookRecipientReadsOnlyTheAddressBook: an organization on this platform
// is never read through its address, also not once it is in the address book;
// only the issuer's own address book entry is.
func TestRulebookRecipientReadsOnlyTheAddressBook(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	const address = "ebcore:iso6523:0106:12345678"
	var other uuid.UUID
	if err := e.pool.QueryRow(ctx, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
		VALUES ('Other Tenant B.V.', 'other', '12345678', 'NLNHR.12345678', $1) RETURNING id`, address).Scan(&other); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO qerds_addresses (organization_id, address, is_default) VALUES ($1, $2, true)`, other, address); err != nil {
		t.Fatal(err)
	}
	if got, _, err := e.store.RulebookRecipient(ctx, e.orgID, address); err != nil || !reflect.DeepEqual(got, rulebook.Recipient{}) {
		t.Errorf("tenant outside the address book = %+v, %v, want nothing", got, err)
	}

	if _, err := e.pool.Exec(ctx, `INSERT INTO qerds_contacts (organization_id, name, address, legal_name, euid)
		VALUES ($1, 'Typed', $2, 'Typed B.V.', 'NLNHR.12345678')`, e.orgID, address); err != nil {
		t.Fatal(err)
	}
	got, _, err := e.store.RulebookRecipient(ctx, e.orgID, "EBCORE:iso6523:0106:12345678")
	want := rulebook.Recipient{Name: "Typed", LegalName: "Typed B.V.", EUID: "NLNHR.12345678"}
	if err != nil || got != want {
		t.Errorf("address book entry = %+v, %v, want %+v and nothing of the tenant", got, err, want)
	}
}

// TestRulebookRecipientFromVerifiedAnswer: the issuer's own request for the
// recipient's EBWOID, once answered, fills the name and EUID over the address
// book; another organization's request to the same address is never read.
func TestRulebookRecipientFromVerifiedAnswer(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	const address = "ebcore:iso6523:0106:12345678"
	if _, err := e.pool.Exec(ctx, `INSERT INTO qerds_contacts (organization_id, name, address, legal_name, euid)
		VALUES ($1, 'Typed', $2, 'Typed B.V.', 'NLNHR.12345678')`, e.orgID, address); err != nil {
		t.Fatal(err)
	}
	var other uuid.UUID
	if err := e.pool.QueryRow(ctx, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
		VALUES ('Other Tenant B.V.', 'other', '11111111', 'NLNHR.11111111', 'ebcore:iso6523:0106:11111111') RETURNING id`).Scan(&other); err != nil {
		t.Fatal(err)
	}
	const ebwoid = `[{"id":"q0","vct":"uri:eu.ebw.oid.1","claims":["id","name"]}]`
	outbound := func(org uuid.UUID, to, credentials, status string, disclosed *string, expiresIn, age time.Duration) {
		t.Helper()
		if _, err := e.pool.Exec(ctx, `INSERT INTO openid4vp_outbound_requests
			(organization_id, sender_address, recipient_address, client_id, nonce, state, credentials,
			 request_object, status, disclosed, created_at, expires_at, responded_at)
			VALUES ($1, 'ebcore:iso6523:0106:00000000', $2, 'x509_hash:x', 'n', 's', $3, 'jar', $4, $5,
			        now() - $6::interval, now() + $7::interval,
			        CASE WHEN $4 = 'sent' THEN NULL ELSE now() END)`,
			org, to, credentials, status, disclosed, age.String(), expiresIn.String()); err != nil {
			t.Fatal(err)
		}
	}
	get := func(to string) (rulebook.Recipient, *attestation.RecipientRequest) {
		t.Helper()
		r, req, err := e.store.RulebookRecipient(ctx, e.orgID, to)
		if err != nil {
			t.Fatal(err)
		}
		return r, req
	}
	typed := rulebook.Recipient{Name: "Typed", LegalName: "Typed B.V.", EUID: "NLNHR.12345678"}

	if r, req := get(address); r != typed || req != nil {
		t.Errorf("no request = %+v, %+v, want the address book and no request", r, req)
	}

	outbound(e.orgID, address, `[{"id":"q0","vct":"urn:other","claims":["x"]}]`, "sent", nil, time.Hour, 0)
	if _, req := get(address); req != nil {
		t.Errorf("a request for another credential = %+v, want none", req)
	}

	outbound(e.orgID, address, ebwoid, "sent", nil, time.Hour, time.Minute)
	if r, req := get(address); r != typed || req == nil || req.Status != attestation.RecipientRequestSent {
		t.Errorf("waiting = %+v, %+v, want the address book and status sent", r, req)
	}

	answer := `[{"queryId":"q0","vct":"uri:eu.ebw.oid.1","issuer":"https://kvk.example","claims":{"id":"NLNHR.87654321","name":"Verified B.V."}}]`
	outbound(e.orgID, address, ebwoid, "completed", &answer, time.Hour, 0)
	stolen := `[{"queryId":"q0","vct":"uri:eu.ebw.oid.1","issuer":"https://kvk.example","claims":{"id":"NLNHR.99999999","name":"Not Yours B.V."}}]`
	outbound(other, address, ebwoid, "completed", &stolen, time.Hour, -time.Minute)
	r, req := get(address)
	want := rulebook.Recipient{Name: "Typed", LegalName: "Verified B.V.", EUID: "NLNHR.87654321"}
	if r != want || req == nil || req.Status != attestation.RecipientRequestCompleted || req.RespondedAt == nil {
		t.Errorf("answered = %+v, %+v, want %+v from the issuer's own answer", r, req, want)
	}

	const lapsed = "ebcore:iso6523:0106:22222222"
	outbound(e.orgID, lapsed, ebwoid, "sent", nil, -time.Minute, time.Hour)
	if _, req := get(lapsed); req == nil || req.Status != attestation.RecipientRequestExpired {
		t.Errorf("unanswered past expiry = %+v, want status expired", req)
	}
}
