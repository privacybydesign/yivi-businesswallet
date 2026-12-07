package rulebook

import (
	"testing"
	"time"
)

func fieldByKey(fields []Field, key string) (Field, bool) {
	for _, f := range fields {
		if f.Key == key {
			return f, true
		}
	}
	return Field{}, false
}

func TestFormHidesProtocolAndIssuerSetClaims(t *testing.T) {
	for _, e := range All() {
		for _, f := range e.Form() {
			if _, protocol := protocolClaims[f.Key]; protocol {
				t.Errorf("%s: form shows protocol claim %q", e.ID, f.Key)
			}
			if _, set := issuerSetClaims[f.Key]; set {
				t.Errorf("%s: form shows issuer-set claim %q", e.ID, f.Key)
			}
		}
	}
}

func TestFormEUCCRepresentativeIsRepeatableWithVariants(t *testing.T) {
	e, _ := Get("eucc")
	f, ok := fieldByKey(e.Form(), "legal_representative")
	if !ok || f.Type != TypeArray || !f.Required || f.MinItems != 1 || f.Item == nil {
		t.Fatalf("legal_representative = %+v, want a required array with minItems 1", f)
	}
	if len(f.Item.Variants) != 2 || f.Item.Variants[0].Key != "natural_person" || f.Item.Variants[1].Key != "legal_person" {
		t.Fatalf("item variants = %+v, want natural_person and legal_person", f.Item.Variants)
	}
	rule, _ := fieldByKey(f.Item.Variants[0].Fields, "signatory_rule")
	if !rule.Required || len(rule.Enum) != 2 {
		t.Errorf("signatory_rule = %+v, want a required enum of two", rule)
	}
	dob, _ := fieldByKey(f.Item.Variants[0].Fields, "date_of_birth")
	if dob.Type != TypeDate {
		t.Errorf("date_of_birth type = %q, want date", dob.Type)
	}
}

func TestFormVATEconomicOperatorVariantsComeFromOneOfRequired(t *testing.T) {
	e, _ := Get("vat-id")
	unit, _ := fieldByKey(e.Form(), "administrative_unit")
	op, ok := fieldByKey(unit.Fields, "economic_operator")
	if !ok {
		t.Fatal("no economic_operator field")
	}
	if len(op.Variants) != 2 || op.Variants[0].Key != "legal_person" || op.Variants[1].Key != "natural_person" {
		t.Fatalf("variants = %+v, want legal_person and natural_person", op.Variants)
	}
	if len(op.Fields) != 0 {
		t.Errorf("fields outside the variants = %+v, want none", op.Fields)
	}
	if _, ok := fieldByKey(op.Variants[0].Fields, "legal_person"); !ok {
		t.Errorf("legal_person variant = %+v, want the legal_person object", op.Variants[0].Fields)
	}
}

func TestFormKeepsSchemaConstraints(t *testing.T) {
	e, _ := Get("lei")
	lei, _ := fieldByKey(e.Form(), "lei")
	if lei.Pattern == "" || !lei.Required {
		t.Errorf("lei = %+v, want required with a pattern", lei)
	}
	renewal, _ := fieldByKey(e.Form(), "lei_renewal_date")
	if renewal.Type != TypeDateTime {
		t.Errorf("lei_renewal_date type = %q, want datetime", renewal.Type)
	}
	ubo, _ := Get("ubo")
	list, _ := fieldByKey(ubo.Form(), "ubo")
	just, _ := fieldByKey(list.Item.Fields, "justification")
	pct, _ := fieldByKey(just.Fields, "ownership_percentage")
	if pct.Type != TypeNumber || pct.Minimum == nil || *pct.Minimum != 0 || pct.Maximum == nil || *pct.Maximum != 100 {
		t.Errorf("ownership_percentage = %+v, want a number from 0 to 100", pct)
	}
}

func TestIssuerClaimsComeFromTheIssuingOrg(t *testing.T) {
	org := IssuerOrg{Name: "Acme B.V.", EUID: "NLNHR.12345678"}
	e, _ := Get("eucc")
	got := e.IssuerClaims(org)
	want := map[string]any{"issuing_authority": "Acme B.V.", "issuing_authority_id": "NLNHR.12345678", "issuing_country": "NL"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("eucc %s = %v, want %v", k, got[k], v)
		}
	}
	vat, _ := Get("vat-id")
	issuer, _ := vat.IssuerClaims(org)["issuer"].(map[string]any)
	if issuer["authentic_source_country"] != "NL" || issuer["vat_id_authentic_source"] != "Acme B.V." {
		t.Errorf("vat-id issuer = %v", issuer)
	}
}

func TestIssuerClaimsLeaveOutWhatTheOrgLacks(t *testing.T) {
	e, _ := Get("eucc")
	got := e.IssuerClaims(IssuerOrg{Name: "Acme B.V."})
	if _, ok := got["issuing_country"]; ok {
		t.Errorf("issuing_country without an EUID = %v, want unset", got["issuing_country"])
	}
	if _, ok := got["issuing_authority_id"]; ok {
		t.Errorf("issuing_authority_id without an EUID = %v, want unset", got["issuing_authority_id"])
	}
}

func TestCompleteOverridesWhatTheIssuerControls(t *testing.T) {
	e, _ := Get("eucc")
	claims := e.Sample()
	claims["issuing_authority"] = "Someone Else"
	claims["vct"] = "urn:forged"
	claims["trust_anchor"] = "https://forged.example"
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

	out := e.Complete(claims, IssuerOrg{Name: "Acme B.V.", EUID: "NLNHR.12345678"}, now)

	if out["issuing_authority"] != "Acme B.V." {
		t.Errorf("issuing_authority = %v, want the issuing org", out["issuing_authority"])
	}
	if out["issuance_date"] != "2026-12-04T10:00:00Z" {
		t.Errorf("issuance_date = %v, want now", out["issuance_date"])
	}
	for _, k := range []string{"vct", "trust_anchor"} {
		if _, ok := out[k]; ok {
			t.Errorf("%s survived Complete", k)
		}
	}
	if claims["issuing_authority"] != "Someone Else" {
		t.Error("Complete changed its input")
	}
	if err := e.ValidateClaims(out); err != nil {
		t.Errorf("completed sample: %v", err)
	}
}

func TestClaimsValidationNoLongerNeedsIssuerSetClaims(t *testing.T) {
	e, _ := Get("vat-id")
	claims := e.Sample()
	delete(claims, "trust_anchor")
	if err := e.ValidateClaims(claims); err != nil {
		t.Errorf("vat-id without trust_anchor: %v", err)
	}
}

// TestPayloadPassesWithoutATrustAnchor: no one gives us a trust anchor yet, so
// a credential the issuer signed must not fail its rulebook on that alone.
func TestPayloadPassesWithoutATrustAnchor(t *testing.T) {
	e, _ := Get("vat-id")
	payload := e.Sample()
	delete(payload, "trust_anchor")
	payload["vct"] = e.VCT
	payload["iss"] = "https://issuer.example"
	payload["iat"] = 1767135600
	payload["exp"] = 1798671600
	if err := e.ValidatePayload(payload); err != nil {
		t.Errorf("vat-id payload without trust_anchor: %v", err)
	}
}

func TestRecipientClaimsFromTheRegister(t *testing.T) {
	e, _ := Get("eucc")
	got := e.RecipientClaims(Recipient{
		Name: "Supplier", LegalName: "Supplier B.V.", EUID: "NLNHR.12345678", Confirmed: true, Active: true,
		Representatives: []Representative{
			{FullName: "Jan Jansen", Authority: "sole"},
			{FullName: "Piet Pieters", Authority: "jointly"},
			{FullName: "Zonder Regel", Authority: "beperkt"},
		},
	})
	want := map[string]any{
		"legal_person_name": "Supplier B.V.", "legal_person_id": "NLNHR.12345678",
		"registration_member_state": "NL", "legal_person_status": "active",
		"authentic_source_id": "NLNHR", "authentic_source_name": "Kamer van Koophandel",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %v, want %v", k, got[k], v)
		}
	}
	reps, _ := got["legal_representative"].([]any)
	if len(reps) != 2 {
		t.Fatalf("legal_representative = %v, want the two board members with a signatory rule", got["legal_representative"])
	}
	first, _ := reps[0].(map[string]any)
	if first["full_name"] != "Jan Jansen" || first["signatory_rule"] != "alone" || first["date_of_birth"] != nil {
		t.Errorf("first representative = %v", first)
	}
	if second, _ := reps[1].(map[string]any); second["signatory_rule"] != "joint" {
		t.Errorf("second representative = %v, want joint", second)
	}
}

func TestRecipientClaimsFromTheAddressBookTakeNoRegisterFacts(t *testing.T) {
	e, _ := Get("eucc")
	got := e.RecipientClaims(Recipient{Name: "Supplier", EUID: "NLNHR.12345678"})
	if got["legal_person_name"] != "Supplier" || got["legal_person_id"] != "NLNHR.12345678" {
		t.Errorf("claims = %v, want the address book name and EUID", got)
	}
	for _, k := range []string{"authentic_source_id", "authentic_source_name", "legal_person_status", "legal_representative"} {
		if _, ok := got[k]; ok {
			t.Errorf("%s set from an unconfirmed address book entry", k)
		}
	}
}

func TestIssuerSetsTheLegalCategoryWhereTheRulebookAllowsEAA(t *testing.T) {
	for id, want := range map[string]any{"eucc": "EAA", "lei": "EAA", "ubo": "EAA", "vat-id": nil} {
		e, _ := Get(id)
		if got := e.IssuerClaims(IssuerOrg{Name: "Acme"})["attestation_legal_category"]; got != want {
			t.Errorf("%s attestation_legal_category = %v, want %v", id, got, want)
		}
	}
}
