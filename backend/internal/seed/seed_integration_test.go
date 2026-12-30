//go:build integration

package seed_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/registryprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/seed"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

// TestEnsureYiviOrganizationSeedsAndIsIdempotent covers the staging org seed: the
// Yivi organisation is present after one run with its team as admins, its three
// attestation schemas and its issuer settings; re-running does not duplicate any
// of it; and it pulls in none of the faker members or audit activity the full dev
// seed creates.
func TestEnsureYiviOrganizationSeedsAndIsIdempotent(t *testing.T) {
	pool, dsn := testdb.Fresh(t)
	ctx := context.Background()

	first, err := seed.EnsureYiviOrganization(ctx, dsn)
	if err != nil {
		t.Fatalf("first EnsureYiviOrganization: %v", err)
	}
	if first.Slug != "yivi" {
		t.Fatalf("slug = %q, want %q", first.Slug, "yivi")
	}
	if first.Name != "Yivi B.V." {
		t.Fatalf("name = %q, want %q", first.Name, "Yivi B.V.")
	}

	// Re-run: the staging deploy runs the seed every time, so this must be safe.
	second, err := seed.EnsureYiviOrganization(ctx, dsn)
	if err != nil {
		t.Fatalf("second EnsureYiviOrganization: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("re-run created a new org: %s != %s", second.ID, first.ID)
	}

	// No duplicate org, address or representative rows: the ebcore address of
	// its KVK number alone.
	assertCount(t, ctx, pool, 1, "SELECT count(*) FROM organizations")
	assertCount(t, ctx, pool, 1, "SELECT count(*) FROM qerds_addresses WHERE organization_id = $1", first.ID)
	assertCount(t, ctx, pool, 1, "SELECT count(*) FROM wallet_representations WHERE organization_id = $1", first.ID)

	// The five Yivi team members are admins of the org, with real names (not the
	// generic platform-admin placeholder) — and not duplicated on re-run.
	assertCount(t, ctx, pool, 5, "SELECT count(*) FROM memberships WHERE organization_id = $1 AND role = 'admin'", first.ID)
	assertCount(t, ctx, pool, 1,
		"SELECT count(*) FROM users u JOIN memberships m ON m.user_id = u.id WHERE m.organization_id = $1 AND u.email = 'd.mulder@yivi.app' AND u.given_names = 'Dibran' AND u.last_name = 'Mulder'",
		first.ID)

	// Yivi's attestation catalogue: the three schemas plus one issuer settings row.
	assertCount(t, ctx, pool, 3, "SELECT count(*) FROM attestation_schemas WHERE organization_id = $1", first.ID)
	assertCount(t, ctx, pool, 1, "SELECT count(*) FROM org_issuer_settings WHERE organization_id = $1", first.ID)

	// The org seed must not drag in the full dev demo data: only the five real
	// team members exist (no faker members), and the only audit history is the
	// attestation catalogue provisioning (schema/template creation) — none of the
	// invitation/membership churn the full dev seed fabricates.
	assertCount(t, ctx, pool, 5, "SELECT count(*) FROM memberships")
	assertCount(t, ctx, pool, 0, "SELECT count(*) FROM users WHERE email LIKE '%@example.test'")
	assertCount(t, ctx, pool, 0,
		"SELECT count(*) FROM audit_events WHERE action NOT IN ('attestation.schema_created', 'attestation.template_created')")
}

// TestEnsureKVKRegisterOrganizationSeedsAndIsIdempotent covers the staging seed of
// the KVK register participant (the authentic source): the org is present with its
// nl.kvk.registration schema and issuer settings after one run, re-running does not
// duplicate any of it, and it has no representative of its own.
func TestEnsureKVKRegisterOrganizationSeedsAndIsIdempotent(t *testing.T) {
	pool, dsn := testdb.Fresh(t)
	ctx := context.Background()

	first, err := seed.EnsureKVKRegisterOrganization(ctx, dsn)
	if err != nil {
		t.Fatalf("first EnsureKVKRegisterOrganization: %v", err)
	}
	if first.Slug != registryprovider.RegisterSlug {
		t.Fatalf("slug = %q, want %q", first.Slug, registryprovider.RegisterSlug)
	}
	if first.KVKNumber != registryprovider.RegisterKVKNumber {
		t.Fatalf("kvk number = %q, want %q", first.KVKNumber, registryprovider.RegisterKVKNumber)
	}

	second, err := seed.EnsureKVKRegisterOrganization(ctx, dsn)
	if err != nil {
		t.Fatalf("second EnsureKVKRegisterOrganization: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("re-run created a new org: %s != %s", second.ID, first.ID)
	}

	assertCount(t, ctx, pool, 1, "SELECT count(*) FROM organizations")
	// The register is the authentic source, not a consultable company: no representative.
	assertCount(t, ctx, pool, 0, "SELECT count(*) FROM wallet_representations WHERE organization_id = $1", first.ID)
	// Its nl.kvk.registration schema and issuer settings, not duplicated on re-run.
	assertCount(t, ctx, pool, 1, "SELECT count(*) FROM attestation_schemas WHERE organization_id = $1", first.ID)
	assertCount(t, ctx, pool, 1, "SELECT count(*) FROM org_issuer_settings WHERE organization_id = $1", first.ID)
}

// TestEnsureYiviOrganizationHasItsEbcoreAddress pins the seeded Yivi org's QERDS
// address: the ebcore id of its KVK number, alone.
func TestEnsureYiviOrganizationHasItsEbcoreAddress(t *testing.T) {
	pool, dsn := testdb.Fresh(t)
	ctx := context.Background()

	org, err := seed.EnsureYiviOrganization(ctx, dsn)
	if err != nil {
		t.Fatalf("EnsureYiviOrganization: %v", err)
	}
	want := "ebcore:iso6523:0106:" + org.KVKNumber
	var addr string
	if err := pool.QueryRow(ctx,
		"SELECT string_agg(address, ',') FROM qerds_addresses WHERE organization_id = $1", org.ID).Scan(&addr); err != nil {
		t.Fatal(err)
	}
	if addr != want || org.DigitalAddress != want {
		t.Fatalf("qerds addresses %q, org address %q; want %s alone", addr, org.DigitalAddress, want)
	}
}

// TestEnsureOrgMovesAPreEbcoreAddressInPlace: an org whose slug address
// outlived the ebcore migration gets the ebcore id on re-seed, on the same
// address row, and the contacts that pointed at the old address follow it.
func TestEnsureOrgMovesAPreEbcoreAddressInPlace(t *testing.T) {
	pool, dsn := testdb.Fresh(t)
	ctx := context.Background()

	kvk, err := seed.EnsureKVKRegisterOrganization(ctx, dsn)
	if err != nil {
		t.Fatalf("EnsureKVKRegisterOrganization: %v", err)
	}
	yivi, err := seed.EnsureYiviOrganization(ctx, dsn)
	if err != nil {
		t.Fatalf("EnsureYiviOrganization: %v", err)
	}
	const legacy = "kvk@qerds.localhost"
	var addressID string
	if err := pool.QueryRow(ctx, `UPDATE qerds_addresses SET address = $2 WHERE organization_id = $1 RETURNING id`,
		kvk.ID, legacy).Scan(&addressID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE organizations SET digital_address = $2 WHERE id = $1`, kvk.ID, legacy); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO qerds_contacts (organization_id, name, address) VALUES ($1, 'KVK', $2)`,
		yivi.ID, legacy); err != nil {
		t.Fatal(err)
	}

	again, err := seed.EnsureKVKRegisterOrganization(ctx, dsn)
	if err != nil {
		t.Fatalf("re-seed over a pre-ebcore address: %v", err)
	}

	want := "ebcore:iso6523:0106:" + kvk.KVKNumber
	if again.DigitalAddress != want {
		t.Errorf("org address = %q, want %q", again.DigitalAddress, want)
	}
	var id, addr string
	if err := pool.QueryRow(ctx, `SELECT id, string_agg(address, ',') OVER () FROM qerds_addresses WHERE organization_id = $1`,
		kvk.ID).Scan(&id, &addr); err != nil {
		t.Fatal(err)
	}
	if addr != want || id != addressID {
		t.Errorf("qerds address %s %q, want row %s renamed to %q alone", id, addr, addressID, want)
	}
	assertCount(t, ctx, pool, 1, "SELECT count(*) FROM qerds_contacts WHERE organization_id = $1 AND address = $2", yivi.ID, want)
	assertCount(t, ctx, pool, 0, "SELECT count(*) FROM qerds_contacts WHERE address = $1", legacy)
}

// TestEnsurePartnerOrganizationsSeedsNijmegenApvAttestation covers the staging
// partner seed (`seed -partners`): Gemeente Nijmegen must come out of it with
// its APV standplaatsvergunning schema/template and issuer settings (issue
// #245), re-running must not duplicate any of it, and no other partner org
// picks up an attestation catalogue it never asked for.
func TestEnsurePartnerOrganizationsSeedsNijmegenApvAttestation(t *testing.T) {
	pool, dsn := testdb.Fresh(t)
	ctx := context.Background()

	if err := seed.EnsurePartnerOrganizations(ctx, dsn); err != nil {
		t.Fatalf("first EnsurePartnerOrganizations: %v", err)
	}
	// Re-run: the staging deploy runs the seed every time, so this must be safe.
	if err := seed.EnsurePartnerOrganizations(ctx, dsn); err != nil {
		t.Fatalf("second EnsurePartnerOrganizations: %v", err)
	}

	var nijmegenID string
	if err := pool.QueryRow(ctx, "SELECT id FROM organizations WHERE slug = 'nijmegen'").Scan(&nijmegenID); err != nil {
		t.Fatalf("query nijmegen org: %v", err)
	}

	assertCount(t, ctx, pool, 1, "SELECT count(*) FROM attestation_schemas WHERE organization_id = $1", nijmegenID)
	assertCount(t, ctx, pool, 1, "SELECT count(*) FROM attestation_templates WHERE organization_id = $1", nijmegenID)
	assertCount(t, ctx, pool, 1, "SELECT count(*) FROM verification_templates WHERE organization_id = $1", nijmegenID)
	assertCount(t, ctx, pool, 1, "SELECT count(*) FROM org_issuer_settings WHERE organization_id = $1", nijmegenID)
	var vct string
	if err := pool.QueryRow(ctx, "SELECT vct FROM attestation_schemas WHERE organization_id = $1", nijmegenID).Scan(&vct); err != nil {
		t.Fatalf("query nijmegen schema vct: %v", err)
	}
	if vct != "nl.nijmegen.apv.standplaatsvergunning" {
		t.Fatalf("nijmegen schema vct = %q, want %q", vct, "nl.nijmegen.apv.standplaatsvergunning")
	}

	// Other partner orgs (e.g. Anoigo) get no attestation catalogue of their own.
	var anoigoID string
	if err := pool.QueryRow(ctx, "SELECT id FROM organizations WHERE slug = 'anoigo'").Scan(&anoigoID); err != nil {
		t.Fatalf("query anoigo org: %v", err)
	}
	assertCount(t, ctx, pool, 0, "SELECT count(*) FROM attestation_schemas WHERE organization_id = $1", anoigoID)
	assertCount(t, ctx, pool, 0, "SELECT count(*) FROM org_issuer_settings WHERE organization_id = $1", anoigoID)
}

// TestEnsurePartnerOrganizationsKeepsVeridsOldAddresses: ver.iD still sends to
// the two staging addresses it was given before ebcore ids, so those orgs keep
// them beside their ebcore id, which stays the default.
func TestEnsurePartnerOrganizationsKeepsVeridsOldAddresses(t *testing.T) {
	pool, dsn := testdb.Fresh(t)
	ctx := context.Background()

	for range 2 {
		if err := seed.EnsurePartnerOrganizations(ctx, dsn); err != nil {
			t.Fatalf("EnsurePartnerOrganizations: %v", err)
		}
	}

	for slug, want := range map[string]string{
		"ver-id":   "ebcore:iso6523:0106:86662236*,ver-id@qerds.staging.yivi.app",
		"nijmegen": "ebcore:iso6523:0106:09220932*,nijmegen@qerds.staging.yivi.app",
		"anoigo":   "ebcore:iso6523:0106:84991011*",
	} {
		var got string
		if err := pool.QueryRow(ctx, `
			SELECT string_agg(a.address || CASE WHEN a.is_default THEN '*' ELSE '' END, ',' ORDER BY a.address)
			FROM qerds_addresses a JOIN organizations o ON o.id = a.organization_id WHERE o.slug = $1`, slug).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s addresses = %q, want %q", slug, got, want)
		}
	}
}

func assertCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, want int, query string, args ...any) {
	t.Helper()
	var got int
	if err := pool.QueryRow(ctx, query, args...).Scan(&got); err != nil {
		t.Fatalf("count query %q: %v", query, err)
	}
	if got != want {
		t.Fatalf("count %q = %d, want %d", query, got, want)
	}
}
