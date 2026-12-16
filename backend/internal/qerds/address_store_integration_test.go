//go:build integration

package qerds_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/qerds"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

func seedOrg(t *testing.T, ctx context.Context, pool *pgxpool.Pool, slug string) uuid.UUID {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
		VALUES ($1, $2, $3, $4, $5)`, slug, slug, "kvk-"+slug, "NLNHR."+slug, slug+"@qerds.localhost"); err != nil {
		t.Fatalf("create org %q: %v", slug, err)
	}
	org, err := organization.NewStore(pool, audit.NopRecorder{}).GetBySlug(ctx, slug)
	if err != nil {
		t.Fatalf("get org %q: %v", slug, err)
	}
	return org.ID
}

// TestProvisionAddressCrossOrgCollision is the store-level defence for
// namespace ownership: the global uniqueness constraint stops a second org from
// provisioning an address another org already holds, surfaced as ErrAddressTaken.
func TestProvisionAddressCrossOrgCollision(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()
	acme := seedOrg(t, ctx, pool, "acme")
	other := seedOrg(t, ctx, pool, "other")

	store := qerds.NewStore(pool, audit.NopRecorder{})

	if _, err := store.ProvisionAddress(ctx, acme, "acme@qerds.localhost", true, ""); err != nil {
		t.Fatalf("provision for acme: %v", err)
	}
	if _, err := store.ProvisionAddress(ctx, other, "acme@qerds.localhost", true, ""); !errors.Is(err, qerds.ErrAddressTaken) {
		t.Fatalf("cross-org collision err = %v, want ErrAddressTaken", err)
	}
}
