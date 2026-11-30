//go:build integration

package migrate_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/migrate"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

// flowBrandingToBrandsVersion is
// 20261127150000_move_identity_proofing_flow_branding_to_brands.sql.
const flowBrandingToBrandsVersion int64 = 20261127150000

// TestUpMovesFlowBrandingToBrands gives a flow its own branding (no name of
// its own, a logo) and an external and a member request on it, then checks the
// branding became a brand named as the org's branding signs, the flow's
// default brand, worn by the external request only.
func TestUpMovesFlowBrandingToBrands(t *testing.T) {
	ctx := context.Background()
	dsn := testdb.Bare(t)
	if err := migrate.UpTo(ctx, dsn, flowBrandingToBrandsVersion-1); err != nil {
		t.Fatalf("migrate up to before the move: %v", err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	var orgID string
	seedScan(t, conn, &orgID, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
		VALUES ('acme', 'acme', 'acme', 'acme', 'acme@qerds.test') RETURNING id`)
	if _, err := conn.Exec(ctx, `INSERT INTO identity_proofing_settings (organization_id, display_name)
		VALUES ($1, 'Acme Identity') ON CONFLICT (organization_id) DO UPDATE SET display_name = EXCLUDED.display_name`,
		orgID); err != nil {
		t.Fatalf("seed settings: %v", err)
	}
	logo := []byte("\x89PNG flow")
	if _, err := conn.Exec(ctx, `INSERT INTO identity_proofing_flow_branding
			(organization_id, flow_id, primary_color, logo_bytes, logo_content_type)
		VALUES ($1, 'f', '#22337A', $2, 'image/png')`, orgID, logo); err != nil {
		t.Fatalf("seed flow branding: %v", err)
	}
	request := func(kind string) string {
		t.Helper()
		var id string
		seedScan(t, conn, &id, `INSERT INTO identity_proofing_requests
				(organization_id, subject_kind, subject_name, subject_email, flow_id, flow_name, link_expires_at)
			VALUES ($1, $2, 'Anna', 'anna@example.org', 'f', 'F', now()) RETURNING id`, orgID, kind)
		return id
	}
	external, member := request("external"), request("member")

	if err := migrate.UpTo(ctx, dsn, flowBrandingToBrandsVersion); err != nil {
		t.Fatalf("migrate up through the move: %v", err)
	}

	var brandID, name, color string
	var gotLogo []byte
	if err := conn.QueryRow(ctx, `SELECT id::text, display_name, primary_color, logo_bytes
		FROM identity_proofing_brands WHERE organization_id = $1`, orgID).Scan(&brandID, &name, &color, &gotLogo); err != nil {
		t.Fatalf("read moved brand: %v", err)
	}
	if name != "Acme Identity" || color != "#22337A" || !bytes.Equal(gotLogo, logo) {
		t.Errorf("brand = %q %q %q; want the org's name, the flow's colour and logo", name, color, gotLogo)
	}
	var flowBrand *string
	seedScan(t, conn, &flowBrand, `SELECT brand_id::text FROM identity_proofing_flow_settings
		WHERE organization_id = $1 AND flow_id = 'f'`, orgID)
	if flowBrand == nil || *flowBrand != brandID {
		t.Errorf("flow brand = %v, want %s", flowBrand, brandID)
	}
	for id, want := range map[string]*string{external: &brandID, member: nil} {
		var got *string
		seedScan(t, conn, &got, `SELECT brand_id::text FROM identity_proofing_requests WHERE id = $1`, id)
		if (got == nil) != (want == nil) || (got != nil && *got != *want) {
			t.Errorf("request %s brand = %v, want %v", id, got, want)
		}
	}
	var table *string
	seedScan(t, conn, &table, `SELECT to_regclass('identity_proofing_flow_branding')::text`)
	if table != nil {
		t.Errorf("identity_proofing_flow_branding still exists")
	}
}
