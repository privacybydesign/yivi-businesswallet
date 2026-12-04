//go:build integration

package eupoa_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/eudiholder"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/eupoa"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/openid4vciissuer"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

type nopMail struct{}

func (nopMail) SendCredentialOffer(context.Context, uuid.UUID, string, string, string, string, string) error {
	return nil
}

func (nopMail) SendCredentialRevoked(context.Context, uuid.UUID, string, string, string, string) error {
	return nil
}

type nopQerds struct{}

func (nopQerds) SendCredentialOffer(context.Context, uuid.UUID, string, string, string, string) error {
	return nil
}

func (nopQerds) SendCredentialRevoked(context.Context, uuid.UUID, string, string, string) error {
	return nil
}

type defaultInstance struct{}

func (defaultInstance) InstanceFor(context.Context, uuid.UUID) (string, error) { return "", nil }

// failingIssuer fails the nth Issue call, to test a partial issue.
type failingIssuer struct {
	next  eupoa.Issuer
	calls int
	failN int
}

func (f *failingIssuer) Issue(ctx context.Context, orgID uuid.UUID, by *uuid.UUID, orgName string, in attestation.IssueInput) (attestation.IssueResult, error) {
	f.calls++
	if f.calls == f.failN {
		return attestation.IssueResult{}, errors.New("issuer down")
	}
	return f.next.Issue(ctx, orgID, by, orgName, in)
}

type world struct {
	pool      *pgxpool.Pool
	orgs      *organization.Store
	att       *attestation.Service
	attStore  *attestation.Store
	svc       *eupoa.Service
	org       organization.Organization
	director  uuid.UUID
	member    uuid.UUID
	admin     uuid.UUID
	mandateID uuid.UUID
}

func mustExec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func newUser(t *testing.T, pool *pgxpool.Pool, email, given, last string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(context.Background(), `INSERT INTO users (email, given_names, last_name) VALUES ($1, $2, $3) RETURNING id`,
		email, given, last).Scan(&id); err != nil {
		t.Fatalf("create user: %v", err)
	}
	return id
}

// setup: a director (claimed bestuurder), a verified member holding a full
// mandate from that director, an admin without authority, and an imported
// EU-PoA rulebook with a template.
func setup(t *testing.T) world {
	t.Helper()
	return setupWith(t, openid4vciissuer.NewStubIssuer())
}

// setupWith builds the world on a given issuer, e.g. one that keeps offers pending.
func setupWith(t *testing.T, issuer openid4vciissuer.StubIssuer) world {
	t.Helper()
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()
	mustExec(t, pool, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
		VALUES ('FictiveCo B.V.', 'fictive', '12345678', 'NLNHR.12345678', 'fictive@qerds.localhost')`)
	orgs := organization.NewStore(pool, audit.NopRecorder{})
	org, err := orgs.GetBySlug(ctx, "fictive")
	if err != nil {
		t.Fatalf("get org: %v", err)
	}

	w := world{pool: pool, orgs: orgs, org: org}
	w.director = newUser(t, pool, "sacha@fictive.nl", "Sacha", "Novak")
	w.member = newUser(t, pool, "maria@fictive.nl", "Maria", "Schmidt")
	w.admin = newUser(t, pool, "ad@fictive.nl", "Ad", "Min")
	now := time.Now()
	mustExec(t, pool, `INSERT INTO memberships (user_id, organization_id, role, member_type, identity_verified_at, date_of_birth)
		VALUES ($1, $4, 'admin', 'employee', $5, '1975-01-01'), ($2, $4, 'member', 'employee', $5, '1985-07-10'),
		       ($3, $4, 'admin', 'employee', $5, '1990-01-01')`, w.director, w.member, w.admin, org.ID, now)
	mustExec(t, pool, `INSERT INTO wallet_representations (organization_id, kind, given_names, family_name, date_of_birth, claimed_by_user_id, claimed_at)
		VALUES ($1, 'bestuurder', 'Sacha', 'Novak', '1980-03-22', $2, now())`, org.ID, w.director)
	if err := pool.QueryRow(ctx, `INSERT INTO mandates (organization_id, type, grantor_user_id, grantee_user_id, valid_from)
		VALUES ($1, 'full', $2, $3, now() - interval '1 day') RETURNING id`, org.ID, w.director, w.member).Scan(&w.mandateID); err != nil {
		t.Fatalf("create mandate: %v", err)
	}

	w.attStore = attestation.NewStore(pool, audit.NewDBRecorder())
	schema, err := attestation.SchemaFromRulebook("eu-poa", "")
	if err != nil {
		t.Fatalf("SchemaFromRulebook: %v", err)
	}
	sc, err := w.attStore.CreateSchema(ctx, org.ID, schema)
	if err != nil {
		t.Fatalf("CreateSchema: %v", err)
	}
	if _, err := w.attStore.CreateTemplate(ctx, org.ID, attestation.Template{SchemaID: sc.ID, Name: "EU Power of Attorney"}); err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}
	w.att = attestation.NewService(w.attStore, issuer, defaultInstance{}, nopMail{}, nopQerds{}, w.attStore, w.attStore, eudiholder.NewStubHolder(), "http://app.test")
	w.svc = eupoa.NewService(eupoa.NewStore(pool), orgs, w.att, w.att)
	return w
}

func validRequest() eupoa.IssueRequest {
	person := eupoa.PersonInput{PlaceOfBirth: "Utrecht", DocumentKind: "passport", DocumentNumber: "NZ1234567", FullAddress: "Herengracht 100, Amsterdam"}
	return eupoa.IssueRequest{
		Principal: person,
		Attorney:  person,
		Company: eupoa.CompanyInput{
			LegalForm: "B.V.", RegisterName: "Kamer van Koophandel", RegisterLocation: "Utrecht",
			RegisteredOffice: "Keizersgracht 200, Amsterdam", Jurisdiction: "NL",
		},
		Powers:         []string{eupoa.Powers[0], eupoa.Powers[2]},
		Substitution:   eupoa.SubstitutionNotAllowed,
		ValidUntil:     time.Now().AddDate(0, 6, 0),
		SigningPlace:   "Amsterdam",
		ApplicableLaw:  "NL",
		DeliveryMethod: attestation.DeliveryMethodQR,
	}
}

func TestIssueTwoPowersLinksBothToTheMandate(t *testing.T) {
	w := setup(t)
	ctx := context.Background()
	out, err := w.svc.Issue(ctx, w.org, w.director, w.mandateID, validRequest())
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if len(out.Issued) != 2 || out.Failed != nil {
		t.Fatalf("issued %d, failed %+v; want 2 issued", len(out.Issued), out.Failed)
	}
	for i, iss := range out.Issued {
		checkIssuedEUPoA(t, w, iss, eupoa.Powers[[]int{0, 2}[i]])
	}

	listed, err := w.attStore.ListIssued(ctx, w.org.ID)
	if err != nil {
		t.Fatalf("ListIssued: %v", err)
	}
	if len(listed) != 2 || listed[0].MandateID == nil || *listed[0].MandateID != w.mandateID {
		t.Fatalf("ledger = %+v, want both rows carrying the mandate", listed)
	}
}

func checkIssuedEUPoA(t *testing.T, w world, iss attestation.IssueResult, power string) {
	t.Helper()
	if iss.MandateID == nil || *iss.MandateID != w.mandateID {
		t.Errorf("MandateID = %v", iss.MandateID)
	}
	if iss.RecipientUserID == nil || *iss.RecipientUserID != w.member {
		t.Errorf("recipient = %v, want the grantee", iss.RecipientUserID)
	}
	powers, _ := iss.Attributes["scope_of_representation_powers"].([]any)
	if len(powers) != 1 || powers[0] != power {
		t.Errorf("powers = %v, want [%s]", powers, power)
	}
	want := map[string]string{
		"principal_date_of_birth":     "1980-03-22",
		"attorney_full_name":          "Maria Schmidt",
		"attorney_date_of_birth":      "1985-07-10",
		"euid_reference":              "NLNHR.12345678",
		"company_statutory_full_name": "FictiveCo B.V.",
	}
	for claim, v := range want {
		if iss.Attributes[claim] != v {
			t.Errorf("%s = %v, want %s", claim, iss.Attributes[claim], v)
		}
	}
}

// blockOverdueAttorney verified the grantee 13 months ago under a 12-month policy
// that blocks on overdue, the setup the generic Issue screen already refuses.
func blockOverdueAttorney(t *testing.T, w world) {
	t.Helper()
	mustExec(t, w.pool, `UPDATE memberships SET identity_verified_at = now() - interval '13 months' WHERE user_id = $1`, w.member)
	months := 12
	if _, err := w.orgs.SaveIdentitySettings(context.Background(), w.org.ID, organization.IdentitySettingsInput{
		EmployeeIntervalMonths:      &months,
		OverdueReminderIntervalDays: 7, OverdueReminderMaxCount: 4, OverdueConsequence: organization.OverdueConsequenceBlock,
	}); err != nil {
		t.Fatalf("SaveIdentitySettings: %v", err)
	}
}

func TestIssueRefusals(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(t *testing.T, w world) uuid.UUID // returns the caller
		want    error
	}{
		{"admin without mandate authority", func(_ *testing.T, w world) uuid.UUID { return w.admin }, eupoa.ErrNoAuthority},
		{"full-mandate holder who is not the grantor", func(t *testing.T, w world) uuid.UUID {
			mustExec(t, w.pool, `INSERT INTO mandates (organization_id, type, grantor_user_id, grantee_user_id, valid_from)
				VALUES ($1, 'full', $2, $3, now() - interval '1 day')`, w.org.ID, w.director, w.admin)
			return w.admin
		}, eupoa.ErrNotGrantor},
		{"revoked mandate", func(t *testing.T, w world) uuid.UUID {
			mustExec(t, w.pool, `UPDATE mandates SET revoked_at = now() WHERE id = $1`, w.mandateID)
			return w.director
		}, eupoa.ErrMandateNotActive},
		{"grantee no longer a member", func(t *testing.T, w world) uuid.UUID {
			mustExec(t, w.pool, `DELETE FROM memberships WHERE user_id = $1`, w.member)
			return w.director
		}, eupoa.ErrAttorneyNotMember},
		{"grantee never verified", func(t *testing.T, w world) uuid.UUID {
			mustExec(t, w.pool, `UPDATE memberships SET identity_verified_at = NULL WHERE user_id = $1`, w.member)
			return w.director
		}, eupoa.ErrAttorneyNotVerified},
		{"grantee's identity re-confirmation overdue under a block policy", func(t *testing.T, w world) uuid.UUID {
			blockOverdueAttorney(t, w)
			return w.director
		}, eupoa.ErrAttorneyBlocked},
		{"no EU-PoA template", func(t *testing.T, w world) uuid.UUID {
			mustExec(t, w.pool, `DELETE FROM attestation_templates`)
			return w.director
		}, eupoa.ErrTemplateMissing},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := setup(t)
			caller := tc.prepare(t, w)
			_, err := w.svc.Issue(context.Background(), w.org, caller, w.mandateID, validRequest())
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			var n int
			_ = w.pool.QueryRow(context.Background(), `SELECT count(*) FROM issued_attestations`).Scan(&n)
			if n != 0 {
				t.Fatalf("%d attestations issued, want none", n)
			}
		})
	}
}

func TestIssueReportsTheFailedPower(t *testing.T) {
	w := setup(t)
	w.svc = eupoa.NewService(eupoa.NewStore(w.pool), w.orgs, &failingIssuer{next: w.att, failN: 2}, w.att)
	out, err := w.svc.Issue(context.Background(), w.org, w.director, w.mandateID, validRequest())
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if len(out.Issued) != 1 || len(out.Failed) != 1 || out.Failed[0].Power != eupoa.Powers[2] {
		t.Fatalf("issued %d, failed %+v; want 1 issued and the second power failed", len(out.Issued), out.Failed)
	}
}

// A failure in the middle must not drop the powers after it.
func TestIssueKeepsGoingAfterAFailedPower(t *testing.T) {
	w := setup(t)
	w.svc = eupoa.NewService(eupoa.NewStore(w.pool), w.orgs, &failingIssuer{next: w.att, failN: 2}, w.att)
	req := validRequest()
	req.Powers = []string{eupoa.Powers[0], eupoa.Powers[1], eupoa.Powers[2]}
	out, err := w.svc.Issue(context.Background(), w.org, w.director, w.mandateID, req)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if len(out.Issued) != 2 || len(out.Failed) != 1 || out.Failed[0].Power != eupoa.Powers[1] {
		t.Fatalf("issued %d, failed %+v; want the 1st and 3rd issued and the 2nd failed", len(out.Issued), out.Failed)
	}
}

func TestPrefillReadsWhatWeHold(t *testing.T) {
	w := setup(t)
	p, err := w.svc.Prefill(context.Background(), w.org, w.director, w.mandateID)
	if err != nil {
		t.Fatalf("Prefill: %v", err)
	}
	if p.Principal.FullName != "Sacha Novak" || p.Principal.DateOfBirth != "1980-03-22" ||
		p.Attorney.FullName != "Maria Schmidt" || p.Attorney.DateOfBirth != "1985-07-10" ||
		p.Company.EUID != "NLNHR.12345678" || p.Blocker != "" {
		t.Fatalf("prefill = %+v", p)
	}
}

func TestPrefillReportsABlockedAttorney(t *testing.T) {
	w := setup(t)
	blockOverdueAttorney(t, w)
	p, err := w.svc.Prefill(context.Background(), w.org, w.director, w.mandateID)
	if err != nil {
		t.Fatalf("Prefill: %v", err)
	}
	if p.Blocker != "attorney_identity_blocked" {
		t.Fatalf("blocker = %q, want attorney_identity_blocked", p.Blocker)
	}
}

// issueOne issues one EU-PoA from mandateID and returns its row id, claimed or offered.
func issueOne(t *testing.T, w world, mandateID uuid.UUID, claimed bool) uuid.UUID {
	t.Helper()
	req := validRequest()
	req.Powers = []string{eupoa.Powers[0]}
	out, err := w.svc.Issue(context.Background(), w.org, w.director, mandateID, req)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	id := out.Issued[0].ID
	status := attestation.StatusOffered
	if claimed {
		status = attestation.StatusClaimed
	}
	mustExec(t, w.pool, `UPDATE issued_attestations SET status = $2 WHERE id = $1`, id, status)
	return id
}

func statusOf(t *testing.T, w world, id uuid.UUID) (string, string) {
	t.Helper()
	var status, reason string
	if err := w.pool.QueryRow(context.Background(),
		`SELECT status, COALESCE(revocation_reason, '') FROM issued_attestations WHERE id = $1`, id).Scan(&status, &reason); err != nil {
		t.Fatalf("read status: %v", err)
	}
	return status, reason
}

func TestReconcileRevokesClaimedAndCancelsOffered(t *testing.T) {
	// The offers stay pending at the issuer, so an offered row really is unredeemed.
	w := setupWith(t, openid4vciissuer.NewStubIssuerWithClaimDelay(time.Hour))
	ctx := context.Background()
	claimed := issueOne(t, w, w.mandateID, true)
	offered := issueOne(t, w, w.mandateID, false)
	if _, err := w.orgs.RevokeMandate(ctx, w.org.ID, w.mandateID, w.director, nil, ""); err != nil {
		t.Fatalf("RevokeMandate: %v", err)
	}
	if err := w.svc.ReconcileOrg(ctx, w.org.ID); err != nil {
		t.Fatalf("ReconcileOrg: %v", err)
	}
	if s, r := statusOf(t, w, claimed); s != attestation.StatusRevoked || r != eupoa.ReasonPrivilegeWithdrawn {
		t.Errorf("claimed = %s/%s, want revoked/%s", s, r, eupoa.ReasonPrivilegeWithdrawn)
	}
	if s, _ := statusOf(t, w, offered); s != attestation.StatusCancelled {
		t.Errorf("offered = %s, want cancelled", s)
	}
}

func TestReconcileFollowsTheCascade(t *testing.T) {
	w := setup(t)
	ctx := context.Background()
	var child uuid.UUID
	if err := w.pool.QueryRow(ctx, `INSERT INTO mandates (organization_id, type, grantor_user_id, grantee_user_id, parent_mandate_id, valid_from)
		VALUES ($1, 'administrative', $2, $3, $4, now() - interval '1 hour') RETURNING id`,
		w.org.ID, w.member, w.admin, w.mandateID).Scan(&child); err != nil {
		t.Fatalf("create child: %v", err)
	}
	id := issueOne(t, w, w.mandateID, true)
	mustExec(t, w.pool, `UPDATE issued_attestations SET mandate_id = $2 WHERE id = $1`, id, child)
	if _, err := w.orgs.RevokeMandate(ctx, w.org.ID, w.mandateID, w.director, nil, ""); err != nil {
		t.Fatalf("RevokeMandate: %v", err)
	}
	if err := w.svc.ReconcileAll(ctx); err != nil {
		t.Fatalf("ReconcileAll: %v", err)
	}
	if s, _ := statusOf(t, w, id); s != attestation.StatusRevoked {
		t.Fatalf("child's EU-PoA = %s, want revoked", s)
	}
}

func TestReconcileKeepsAnEffectiveDatedRevocationUntilItsDate(t *testing.T) {
	w := setup(t)
	ctx := context.Background()
	id := issueOne(t, w, w.mandateID, true)
	future := time.Now().Add(30 * 24 * time.Hour)
	if _, err := w.orgs.RevokeMandate(ctx, w.org.ID, w.mandateID, w.director, &future, ""); err != nil {
		t.Fatalf("RevokeMandate: %v", err)
	}
	if err := w.svc.ReconcileAll(ctx); err != nil {
		t.Fatalf("ReconcileAll: %v", err)
	}
	if s, _ := statusOf(t, w, id); s != attestation.StatusClaimed {
		t.Fatalf("EU-PoA = %s, want still claimed", s)
	}
}

func TestReconcileReasons(t *testing.T) {
	cases := []struct {
		name   string
		end    func(t *testing.T, w world, id uuid.UUID)
		status string
		reason string
	}{
		{"attorney removed", func(t *testing.T, w world, _ uuid.UUID) {
			mustExec(t, w.pool, `DELETE FROM memberships WHERE user_id = $1`, w.member)
		}, attestation.StatusRevoked, eupoa.ReasonEmploymentTerminated},
		{"org revoked", func(t *testing.T, w world, _ uuid.UUID) {
			mustExec(t, w.pool, `UPDATE organizations SET status = 'revoked' WHERE id = $1`, w.org.ID)
		}, attestation.StatusRevoked, eupoa.ReasonOrganizationDissolved},
		{"org suspended", func(t *testing.T, w world, _ uuid.UUID) {
			mustExec(t, w.pool, `UPDATE organizations SET status = 'suspended' WHERE id = $1`, w.org.ID)
		}, attestation.StatusClaimed, ""},
		{"PoA validity passed", func(t *testing.T, w world, id uuid.UUID) {
			mustExec(t, w.pool, `UPDATE issued_attestations
				SET attributes = jsonb_set(attributes, '{validity_period_valid_until}', to_jsonb(to_char(current_date - 1, 'YYYY-MM-DD')))
				WHERE id = $1`, id)
		}, attestation.StatusRevoked, eupoa.ReasonPrivilegeWithdrawn},
		{"mandate expired", func(t *testing.T, w world, _ uuid.UUID) {
			mustExec(t, w.pool, `UPDATE mandates SET valid_until = now() - interval '1 minute' WHERE id = $1`, w.mandateID)
		}, attestation.StatusRevoked, eupoa.ReasonPrivilegeWithdrawn},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := setup(t)
			id := issueOne(t, w, w.mandateID, true)
			tc.end(t, w, id)
			if err := w.svc.ReconcileAll(context.Background()); err != nil {
				t.Fatalf("ReconcileAll: %v", err)
			}
			if s, r := statusOf(t, w, id); s != tc.status || r != tc.reason {
				t.Fatalf("EU-PoA = %s/%q, want %s/%q", s, r, tc.status, tc.reason)
			}
		})
	}
}

func TestReconcileSkipsOneAlreadyRevokedByHand(t *testing.T) {
	w := setup(t)
	ctx := context.Background()
	id := issueOne(t, w, w.mandateID, true)
	if _, err := w.att.Revoke(ctx, w.org.ID, id, attestation.RevokeInput{Reason: "by hand", IssuerName: w.org.Name}); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	mustExec(t, w.pool, `UPDATE mandates SET revoked_at = now() WHERE id = $1`, w.mandateID)
	if err := w.svc.ReconcileAll(ctx); err != nil {
		t.Fatalf("ReconcileAll: %v", err)
	}
	if s, r := statusOf(t, w, id); s != attestation.StatusRevoked || r != "by hand" {
		t.Fatalf("EU-PoA = %s/%s, want the hand revocation kept", s, r)
	}
	var events int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE action = 'attestation.revoked' AND target_id = $1`, id.String()).Scan(&events)
	if events != 1 {
		t.Fatalf("%d revoke audit events, want 1", events)
	}
}

// An attorney who redeemed the offer and closed the page before it polled leaves
// the row offered; the issuer knows better, so the credential must be revoked.
func TestReconcileRevokesARedeemedOfferStillMarkedOffered(t *testing.T) {
	w := setup(t)
	ctx := context.Background()
	id := issueOne(t, w, w.mandateID, false)
	mustExec(t, w.pool, `UPDATE mandates SET revoked_at = now() WHERE id = $1`, w.mandateID)
	if err := w.svc.ReconcileAll(ctx); err != nil {
		t.Fatalf("ReconcileAll: %v", err)
	}
	if s, r := statusOf(t, w, id); s != attestation.StatusRevoked || r != eupoa.ReasonPrivilegeWithdrawn {
		t.Fatalf("EU-PoA = %s/%q, want revoked/%s", s, r, eupoa.ReasonPrivilegeWithdrawn)
	}
}
