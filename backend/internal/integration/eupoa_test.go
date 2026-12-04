//go:build integration

package integration

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/eupoa"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
)

// euPoaOrg sets up a director and a verified member holding a full mandate from
// them, with the EU-PoA rulebook imported, and issues two EU-PoAs over HTTP.
// The first is marked claimed, so a test sees both a revoke and a cancel.
func euPoaOrg(t *testing.T) (env *testEnv, mandateID, member uuid.UUID, claimed, offered uuid.UUID) {
	t.Helper()
	env = setup(t)
	ctx := context.Background()
	orgID := env.createOrg("Acme", "acme")
	me := env.login("boss@example.test")
	env.addMembership(me.ID, orgID, organization.RoleAdmin)
	env.claimRepresentation(orgID, me.ID)
	member = env.createUserNamed("maria@example.test", "Maria", "Schmidt")
	env.addMembership(member, orgID, organization.RoleMember)
	if _, err := env.pool.Exec(ctx, `UPDATE memberships SET identity_verified_at = now(), date_of_birth = '1985-07-10' WHERE user_id = $1`, member); err != nil {
		t.Fatalf("verify member: %v", err)
	}

	var schema attestation.Schema
	post(t, env, "/api/v1/orgs/acme/attestations/rulebooks/eu-poa/import", `{}`, http.StatusCreated, &schema)
	post(t, env, "/api/v1/orgs/acme/attestations/templates", `{"schemaId":"`+schema.ID.String()+`","name":"EU-PoA"}`, http.StatusCreated, nil)
	var granted organization.Mandate
	post(t, env, "/api/v1/orgs/acme/mandates", `{"type":"full","granteeUserId":"`+member.String()+`","scope":"organization"}`, http.StatusCreated, &granted)

	person := `{"dateOfBirth":"1980-03-22","placeOfBirth":"Utrecht","documentKind":"passport","documentNumber":"NZ1","fullAddress":"Herengracht 1"}`
	body := `{"principal":` + person + `,"attorney":` + person + `,
		"company":{"legalForm":"B.V.","registerName":"KVK","registerLocation":"Utrecht","registeredOffice":"Keizersgracht 2","jurisdiction":"NL"},
		"powers":["` + eupoa.Powers[0] + `","` + eupoa.Powers[1] + `"],"substitution":"not_allowed",
		"validUntil":"` + time.Now().AddDate(0, 6, 0).Format(time.DateOnly) + `","signingPlace":"Amsterdam","applicableLaw":"NL","deliveryMethod":"qr"}`
	var out eupoa.IssueOutcome
	post(t, env, "/api/v1/orgs/acme/mandates/"+granted.ID.String()+"/eu-poa", body, http.StatusCreated, &out)
	if len(out.Issued) != 2 {
		t.Fatalf("issued %d EU-PoAs, want 2", len(out.Issued))
	}
	claimed, offered = out.Issued[0].ID, out.Issued[1].ID
	if _, err := env.pool.Exec(ctx, `UPDATE issued_attestations SET status = 'claimed' WHERE id = $1`, claimed); err != nil {
		t.Fatalf("claim: %v", err)
	}
	return env, granted.ID, member, claimed, offered
}

func post(t *testing.T, env *testEnv, path, body string, want int, out any) {
	t.Helper()
	resp := env.do(http.MethodPost, path, jsonBody(body))
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != want {
		t.Fatalf("POST %s = %d, want %d", path, resp.StatusCode, want)
	}
	if out != nil {
		decode(t, resp, out)
	}
}

func issuedStatus(t *testing.T, env *testEnv, id uuid.UUID) (string, string) {
	t.Helper()
	var status, reason string
	if err := env.pool.QueryRow(context.Background(),
		`SELECT status, COALESCE(revocation_reason, '') FROM issued_attestations WHERE id = $1`, id).Scan(&status, &reason); err != nil {
		t.Fatalf("read status: %v", err)
	}
	return status, reason
}

func TestRevokingAMandateWithdrawsItsEUPoAsAtOnce(t *testing.T) {
	env, mandateID, _, claimed, offered := euPoaOrg(t)
	post(t, env, "/api/v1/orgs/acme/mandates/"+mandateID.String()+"/revoke", ``, http.StatusOK, nil)

	if s, r := issuedStatus(t, env, claimed); s != attestation.StatusRevoked || r != eupoa.ReasonPrivilegeWithdrawn {
		t.Errorf("claimed EU-PoA = %s/%s, want revoked/%s", s, r, eupoa.ReasonPrivilegeWithdrawn)
	}
	// This router's stub issuer reports every offer redeemed, so the row still
	// marked offered is revoked too; an unredeemed one is cancelled (eupoa tests).
	if s, r := issuedStatus(t, env, offered); s != attestation.StatusRevoked || r != eupoa.ReasonPrivilegeWithdrawn {
		t.Errorf("offered EU-PoA = %s/%s, want revoked/%s", s, r, eupoa.ReasonPrivilegeWithdrawn)
	}
}

func TestRemovingTheAttorneyWithdrawsTheirEUPoAsAtOnce(t *testing.T) {
	env, _, member, claimed, _ := euPoaOrg(t)
	resp := env.do(http.MethodDelete, "/api/v1/orgs/acme/members/"+member.String(), nil)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE member = %d, want 204", resp.StatusCode)
	}
	if s, r := issuedStatus(t, env, claimed); s != attestation.StatusRevoked || r != eupoa.ReasonEmploymentTerminated {
		t.Fatalf("EU-PoA = %s/%s, want revoked/%s", s, r, eupoa.ReasonEmploymentTerminated)
	}
}

func TestGenericIssueRefusesEUPoA(t *testing.T) {
	env := setup(t)
	orgID := env.createOrg("Acme", "acme")
	me := env.login("boss@example.test")
	env.addMembership(me.ID, orgID, organization.RoleAdmin)
	var schema attestation.Schema
	post(t, env, "/api/v1/orgs/acme/attestations/rulebooks/eu-poa/import", `{}`, http.StatusCreated, &schema)
	var tmpl attestation.Template
	post(t, env, "/api/v1/orgs/acme/attestations/templates", `{"schemaId":"`+schema.ID.String()+`","name":"EU-PoA"}`, http.StatusCreated, &tmpl)

	resp := env.do(http.MethodPost, "/api/v1/orgs/acme/attestations", jsonBody(
		`{"templateId":"`+tmpl.ID.String()+`","recipient":{"kind":"external","ref":"maria@example.test"},"attributes":{}}`))
	defer func() { _ = resp.Body.Close() }()
	var body struct {
		Code string `json:"code"`
	}
	decode(t, resp, &body)
	if resp.StatusCode != http.StatusConflict || body.Code != "mandate_required" {
		t.Fatalf("POST attestations = %d %q, want 409 mandate_required", resp.StatusCode, body.Code)
	}
}
