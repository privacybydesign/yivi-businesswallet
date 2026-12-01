//go:build integration

package migrate_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/migrate"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

// kvkConfirmedVersion is 20261130160000_add_organizations_kvk_confirmed.sql.
const kvkConfirmedVersion int64 = 20261130160000

// TestUpGivesConfirmedOrgsTheirEbcoreAddress takes an org whose KVK number the
// register validated and one that was declared, then checks only the first
// is confirmed, with its ebcore address as the default.
func TestUpGivesConfirmedOrgsTheirEbcoreAddress(t *testing.T) {
	ctx := context.Background()
	dsn := testdb.Bare(t)
	if err := migrate.UpTo(ctx, dsn, kvkConfirmedVersion-1); err != nil {
		t.Fatalf("migrate up to before: %v", err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	org := func(slug, kvk, action string) string {
		t.Helper()
		var id string
		seedScan(t, conn, &id, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
			VALUES ($1, $1, $2, 'NLNHR.' || $2, $1 || '@qerds.localhost') RETURNING id`, slug, kvk)
		if _, err := conn.Exec(ctx, `INSERT INTO qerds_addresses (organization_id, address, is_default)
			VALUES ($1, $2 || '@qerds.localhost', true)`, id, slug); err != nil {
			t.Fatalf("seed address: %v", err)
		}
		if _, err := conn.Exec(ctx, `INSERT INTO audit_events (action, target_type, target_id, metadata)
			VALUES ($1, 'kvk_registration', $2, jsonb_build_object('after', jsonb_build_object('kvkNumber', $2::text)))`,
			action, kvk); err != nil {
			t.Fatalf("seed audit: %v", err)
		}
		return id
	}
	confirmed := org("acme", "12345678", "kvk.registration_validated")
	declared := org("other", "87654321", "kvk.registration_declared")

	if err := migrate.UpTo(ctx, dsn, kvkConfirmedVersion); err != nil {
		t.Fatalf("migrate up: %v", err)
	}

	for id, want := range map[string]string{confirmed: "ebcore:iso6523:0106:12345678", declared: "other@qerds.localhost"} {
		var isConfirmed bool
		seedScan(t, conn, &isConfirmed, `SELECT kvk_confirmed FROM organizations WHERE id = $1`, id)
		var defaultAddr string
		seedScan(t, conn, &defaultAddr, `SELECT address FROM qerds_addresses WHERE organization_id = $1 AND is_default`, id)
		if defaultAddr != want || isConfirmed != (id == confirmed) {
			t.Errorf("org %s: default %q, confirmed %v; want %q", id, defaultAddr, isConfirmed, want)
		}
	}
}
