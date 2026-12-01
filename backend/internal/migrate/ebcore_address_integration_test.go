//go:build integration

package migrate_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/migrate"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

// ebcoreAddressVersion is 20261130160000_give_orgs_their_ebcore_address.sql.
const ebcoreAddressVersion int64 = 20261130160000

// TestUpGivesOrgsTheirEbcoreAddress takes an org with two slug addresses and a
// contact at each, then checks the org holds its ebcore id alone and one
// contact moved to it.
func TestUpGivesOrgsTheirEbcoreAddress(t *testing.T) {
	ctx := context.Background()
	dsn := testdb.Bare(t)
	if err := migrate.UpTo(ctx, dsn, ebcoreAddressVersion-1); err != nil {
		t.Fatalf("migrate up to before: %v", err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	org := func(slug, kvk string) string {
		t.Helper()
		var id string
		seedScan(t, conn, &id, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
			VALUES ($1, $1, $2, 'NLNHR.' || $2, $1 || '@qerds.localhost') RETURNING id`, slug, kvk)
		if _, err := conn.Exec(ctx, `INSERT INTO qerds_addresses (organization_id, address, is_default)
			VALUES ($1, $2 || '@qerds.localhost', true), ($1, $2 || '.sales@qerds.localhost', false)`, id, slug); err != nil {
			t.Fatalf("seed addresses: %v", err)
		}
		return id
	}
	acme := org("acme", "12345678")
	other := org("other", "87654321")
	// Two contacts at two addresses of acme both point at its one id afterwards.
	if _, err := conn.Exec(ctx, `INSERT INTO qerds_contacts (organization_id, name, address)
		VALUES ($1, 'Acme', 'acme.sales@qerds.localhost'), ($1, 'Acme main', 'acme@qerds.localhost')`, other); err != nil {
		t.Fatalf("seed contact: %v", err)
	}

	if err := migrate.UpTo(ctx, dsn, ebcoreAddressVersion); err != nil {
		t.Fatalf("migrate up: %v", err)
	}

	const want = "ebcore:iso6523:0106:12345678"
	var addresses, digital string
	seedScan(t, conn, &addresses, `SELECT string_agg(address || CASE WHEN is_default THEN ' (default)' ELSE '' END, ', ')
		FROM qerds_addresses WHERE organization_id = $1`, acme)
	seedScan(t, conn, &digital, `SELECT digital_address FROM organizations WHERE id = $1`, acme)
	if addresses != want+" (default)" || digital != want {
		t.Errorf("addresses %q, org address %q; want %s alone", addresses, digital, want)
	}
	var contacts string
	seedScan(t, conn, &contacts, `SELECT string_agg(address, ', ') FROM qerds_contacts WHERE organization_id = $1`, other)
	if contacts != want {
		t.Errorf("contacts = %q, want one, moved to %s", contacts, want)
	}
}
