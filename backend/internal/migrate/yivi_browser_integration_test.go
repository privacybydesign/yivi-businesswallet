//go:build integration

package migrate_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/migrate"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

// yiviBrowserVersion is 20261224120000_add_yivi_browser_to_identity_proofing_requests.sql.
const yiviBrowserVersion int64 = 20261224120000

// A disclosure started before the migration has no browser that could go on with
// it, so it is forgotten and the person can start another.
func TestUpForgetsYiviTransactionsWithoutABrowser(t *testing.T) {
	ctx := context.Background()
	dsn := testdb.Bare(t)
	if err := migrate.UpTo(ctx, dsn, yiviBrowserVersion-1); err != nil {
		t.Fatalf("migrate up to before the browser: %v", err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	var orgID string
	if err := conn.QueryRow(ctx, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
		VALUES ('Acme', 'acme', '12345678', 'NLNHR.12345678', 'acme@qerds.test') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if _, err := conn.Exec(ctx, `INSERT INTO identity_proofing_requests
		(organization_id, subject_name, subject_email, flow_id, flow_name, link_expires_at, yivi_transaction_id)
		VALUES ($1, 'Anna', 'anna@example.org', 'flow', 'Flow', now() + interval '1 hour', 'tx-1')`, orgID); err != nil {
		t.Fatalf("seed request: %v", err)
	}

	if err := migrate.UpTo(ctx, dsn, yiviBrowserVersion); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	var left int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM identity_proofing_requests WHERE yivi_transaction_id IS NOT NULL`).Scan(&left); err != nil || left != 0 {
		t.Errorf("requests with a transaction = %d, %v; want none", left, err)
	}
}
