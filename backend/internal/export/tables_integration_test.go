//go:build integration

package export_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/export"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

// The table writers name their columns in SQL, so only a real schema proves
// them: every one runs here against the migrated database, and only this org's
// rows may come back.
func TestTableWritersReadTheRealSchema(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()
	orgID := makeOrg(t, pool, "caesar")
	other := makeOrg(t, pool, "other")
	// A logo long enough that base64 would wrap, in both orgs.
	logo := bytes.Repeat([]byte{0x89, 0x50, 0x4e, 0x47}, 40)
	seedTables(t, pool, orgID, "caesar", logo)
	seedTables(t, pool, other, "other-org-marker", logo)

	writers := []export.SectionWriter{
		export.NewPresentationsWriter(pool),
		export.NewSigningWriter(pool),
		export.NewPostGuardWriter(pool),
		export.NewSettingsWriter(pool),
		export.NewOwnerTables(pool),
		export.NewIdentityProofingTables(pool),
		export.NewAttestationTables(pool),
		export.NewQerdsTables(pool),
		export.NewAuditTables(pool),
	}
	sections := []string{export.SectionIdentityProofing, export.SectionOwnerIdentification, export.SectionPresentations, export.SectionSigning, export.SectionPostGuard, export.SectionSettings, export.SectionAttestations, export.SectionQerds, export.SectionAuditRecords}
	archive, err := export.NewService(export.NewStore(pool, audit.NewDBRecorder()), writers).
		Export(ctx, export.Organization{ID: orgID, Slug: "caesar"}, sections)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	defer func() { _ = archive.Close() }()
	files := readBundle(t, archive.Reader())

	assertNoLeaks(t, files, "hook-secret", "cipher-secret", "smtp-password-secret", "slack-webhook-secret", "cryptify-handle-secret", "verifier-transaction-secret", "wallet-link-secret", "other-org-marker")
	for name, data := range files {
		if !strings.HasSuffix(name, ".json") || name == "manifest.json" {
			continue
		}
		var rows []map[string]any
		if err := json.Unmarshal(data, &rows); err != nil {
			t.Errorf("%s is not a JSON array of rows: %v", name, err)
		}
	}

	var theme []map[string]any
	if err := json.Unmarshal(files["settings/theme.json"], &theme); err != nil || len(theme) != 1 {
		t.Fatalf("theme rows = %v (%v), want only this org's theme", theme, err)
	}
	if theme[0]["primary_color"] != "#123456" || theme[0]["logo_base64"] != base64.StdEncoding.EncodeToString(logo) {
		t.Errorf("theme = %v, want this org's colour and its logo in one base64 line", theme[0])
	}
	var reps []map[string]any
	if err := json.Unmarshal(files["owner-identification/representations-history.json"], &reps); err != nil || len(reps) != 1 ||
		reps[0]["revoked_at"] == nil || reps[0]["date_of_birth"] != "1970-01-02" {
		t.Errorf("representations = %v (%v), want this org's revoked representation with its date of birth", reps, err)
	}
	var avatars []map[string]any
	if err := json.Unmarshal(files["owner-identification/avatars.json"], &avatars); err != nil || len(avatars) != 1 ||
		avatars[0]["avatar_base64"] != base64.StdEncoding.EncodeToString(logo) {
		t.Errorf("avatars = %v (%v), want this org's member's photo", avatars, err)
	}
	if created, _ := theme[0]["created_at"].(string); !strings.HasSuffix(created, "+00:00") && !strings.HasSuffix(created, "Z") {
		t.Errorf("created_at = %q, want UTC", created)
	}
}

func assertNoLeaks(t *testing.T, files map[string][]byte, leaks ...string) {
	t.Helper()
	for _, leak := range leaks {
		for name, data := range files {
			if bytes.Contains(data, []byte(leak)) {
				t.Errorf("%s carries %q", name, leak)
			}
		}
	}
}

// seedTables fills the org's rows with marker in them and secrets in the
// columns the writers leave out.
func seedTables(t *testing.T, pool *pgxpool.Pool, orgID uuid.UUID, marker string, logo []byte) {
	t.Helper()
	ctx := context.Background()
	avatar := logo
	if marker != "caesar" {
		avatar = []byte(marker)
	}
	if _, err := pool.Exec(ctx, `WITH u AS (INSERT INTO users (email, given_names, last_name, avatar_bytes, avatar_content_type)
		VALUES ($2, 'Sam', 'Smith', $3, 'image/png') RETURNING id)
		INSERT INTO memberships (user_id, organization_id, role, date_of_birth) SELECT id, $1, 'member', '1980-05-06' FROM u`,
		orgID, marker+"@example.org", avatar); err != nil {
		t.Fatalf("seed member: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_theme_settings (organization_id, primary_color, logo_bytes, logo_content_type) VALUES ($1, '#123456', $2, 'image/png')`, orgID, logo); err != nil {
		t.Fatalf("seed theme: %v", err)
	}
	for _, stmt := range []string{
		`INSERT INTO identity_proofing_webhooks (organization_id, url, events, secret_ciphertext, secret_last4)
			VALUES ($1, 'https://hooks.example/x?token=hook-secret-` + marker + `', '{session.verified}', 'cipher-secret'::bytea, 'abcd')`,
		`INSERT INTO identity_proofing_webhook_deliveries (organization_id, event, payload, endpoint_url, last_error)
			VALUES ($1, 'session.verified', '{"marker":"` + marker + `"}', 'https://hooks.example/x?token=hook-secret-` + marker + `', 'Post "https://hooks.example/x?token=hook-secret-` + marker + `": refused')`,
		`INSERT INTO org_email_settings (organization_id, host, port, from_address, password_ciphertext)
			VALUES ($1, 'smtp.` + marker + `.example', 587, 'noreply@` + marker + `.example', 'smtp-password-secret'::bytea)`,
		`INSERT INTO org_slack_settings (organization_id, webhook_url_ciphertext, enabled) VALUES ($1, 'slack-webhook-secret'::bytea, true)`,
		`INSERT INTO wallet_representations (organization_id, kind, given_names, family_name, date_of_birth, authority, revoked_at)
			VALUES ($1, 'bestuurder', '` + marker + `', 'Rep', '1970-01-02', 'sole', now())`,
		`INSERT INTO postguard_sent_files (organization_id, file_name, size_bytes, recipients, cryptify_uuid)
			VALUES ($1, 'contract-` + marker + `.pdf', 10, '{a@example.org}', 'cryptify-handle-secret')`,
		`INSERT INTO verification_sessions (organization_id, template_name, vct, transaction_id, wallet_link, expires_at)
			VALUES ($1, 'permit-` + marker + `', 'nl.example.permit', 'verifier-transaction-secret', 'openid4vp://wallet-link-secret', now() + interval '1 hour')`,
	} {
		if _, err := pool.Exec(ctx, stmt, orgID); err != nil {
			t.Fatalf("seed %.60s: %v", stmt, err)
		}
	}
}

// readBundle unzips the bundle into its files by name.
func readBundle(t *testing.T, r io.Reader) map[string][]byte {
	t.Helper()
	body, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	files := make(map[string][]byte, len(zr.File))
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[f.Name] = data
	}
	return files
}
