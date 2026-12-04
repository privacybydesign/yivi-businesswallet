//go:build integration

package attestation_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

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

// TestIssuedToOrganizationClaimedOnceRedeemed: the issuer's ledger shows an offer
// to another organization as offered until that organization's wallet redeems it.
func TestIssuedToOrganizationClaimedOnceRedeemed(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	_, tmpl := rulebookTemplate(t, ctx, e, "vat-id")
	rb, _ := rulebook.Get("vat-id")

	result, err := e.service.Issue(ctx, e.orgID, &e.actorID, "Caesar", attestation.IssueInput{
		TemplateID: tmpl.ID,
		Recipient:  attestation.Recipient{Kind: attestation.RecipientOrganization, Ref: "supplier@qerds.example"},
		Attributes: rb.Sample(),
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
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

// platformOrg adds an organization on this platform at its ebcore address, with
// the given representatives as (kind, given name, family name, authority).
func platformOrg(t *testing.T, ctx context.Context, e env, name, kvk string, reps ...[4]string) string {
	t.Helper()
	address := "ebcore:iso6523:0106:" + kvk
	var id uuid.UUID
	if err := e.pool.QueryRow(ctx, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`, name, "org-"+kvk, kvk, "NLNHR."+kvk, address).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO qerds_addresses (organization_id, address, is_default) VALUES ($1, $2, true)`, id, address); err != nil {
		t.Fatal(err)
	}
	for _, r := range reps {
		if _, err := e.pool.Exec(ctx, `INSERT INTO wallet_representations (organization_id, kind, given_names, family_name, date_of_birth, authority)
			VALUES ($1, $2, $3, $4, CASE WHEN $2 = 'bestuurder' THEN DATE '1980-01-01' END, $5)`, id, r[0], r[1], r[2], r[3]); err != nil {
			t.Fatal(err)
		}
	}
	return address
}

// addContact puts an address in the issuing organization's address book.
func addContact(t *testing.T, ctx context.Context, e env, address string) {
	t.Helper()
	if _, err := e.pool.Exec(ctx, `INSERT INTO qerds_contacts (organization_id, name, address) VALUES ($1, 'Contact', $2)`, e.orgID, address); err != nil {
		t.Fatal(err)
	}
}

// TestRulebookRecipientReadsTheRegister: an organization on this platform that
// the issuer has in its address book is known by its own data and its
// register-stated board members, without their date of birth.
func TestRulebookRecipientReadsTheRegister(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	address := platformOrg(t, ctx, e, "Supplier B.V.", "12345678",
		[4]string{"bestuurder", "Jan", "Jansen", "sole"}, [4]string{"gevolmachtigde", "Piet", "Pieters", "beperkt"})
	addContact(t, ctx, e, address)

	got, err := e.store.RulebookRecipient(ctx, e.orgID, "EBCORE:iso6523:0106:12345678")
	if err != nil {
		t.Fatalf("RulebookRecipient: %v", err)
	}
	want := rulebook.Recipient{
		LegalName: "Supplier B.V.", EUID: "NLNHR.12345678", Confirmed: true, Active: true,
		Representatives: []rulebook.Representative{{FullName: "Jan Jansen", Authority: "sole"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("platform recipient = %+v, want %+v", got, want)
	}
}

// TestRulebookRecipientOfADeclaredCompanyIsUnconfirmed: a company no register
// confirmed has only an "overig" representative and gets no register facts.
func TestRulebookRecipientOfADeclaredCompanyIsUnconfirmed(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	address := platformOrg(t, ctx, e, "Declared B.V.", "11112222", [4]string{"overig", "Self", "Stated", "sole"})
	addContact(t, ctx, e, address)

	got, err := e.store.RulebookRecipient(ctx, e.orgID, address)
	if err != nil || got.Confirmed || len(got.Representatives) != 0 {
		t.Errorf("declared company = %+v, %v, want unconfirmed without representatives", got, err)
	}
}

// TestRulebookRecipientNeedsTheAddressBook: another organization on this
// platform that the issuer has not added is not read at all.
func TestRulebookRecipientNeedsTheAddressBook(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	address := platformOrg(t, ctx, e, "Other B.V.", "33334444", [4]string{"bestuurder", "Ann", "Other", "sole"})

	got, err := e.store.RulebookRecipient(ctx, e.orgID, address)
	if err != nil || !reflect.DeepEqual(got, rulebook.Recipient{}) {
		t.Errorf("organization outside the address book = %+v, %v, want nothing", got, err)
	}
}

// TestRulebookRecipientFallsBackToTheAddressBook: any other address is known
// only by the issuing organization's address book entry, or not at all.
func TestRulebookRecipientFallsBackToTheAddressBook(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	if _, err := e.pool.Exec(ctx, `INSERT INTO qerds_contacts (organization_id, name, address, legal_name, euid)
		VALUES ($1, 'Elsewhere', 'ebcore:iso6523:0106:87654321', 'Elsewhere B.V.', 'NLNHR.87654321')`, e.orgID); err != nil {
		t.Fatal(err)
	}
	got, err := e.store.RulebookRecipient(ctx, e.orgID, "ebcore:iso6523:0106:87654321")
	if err != nil || got.Confirmed || got.LegalName != "Elsewhere B.V." || got.EUID != "NLNHR.87654321" {
		t.Errorf("address book recipient = %+v, %v", got, err)
	}

	if got, err := e.store.RulebookRecipient(ctx, e.orgID, "ebcore:iso6523:0106:00000000"); err != nil || !reflect.DeepEqual(got, rulebook.Recipient{}) {
		t.Errorf("unknown address = %+v, %v, want nothing", got, err)
	}
}
