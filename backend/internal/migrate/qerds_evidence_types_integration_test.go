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

// qerdsEvidenceTypesVersion is 20261202120000_rename_qerds_evidence_types.sql.
const qerdsEvidenceTypesVersion int64 = 20261202120000

// TestUpRelabelsQerdsEvidenceToCS15 seeds the four old labels and one it does not
// know, then checks Up relabels the four, leaves the fifth and every raw_evidence
// byte alone, and Down restores the old labels.
func TestUpRelabelsQerdsEvidenceToCS15(t *testing.T) {
	ctx := context.Background()
	dsn := testdb.Bare(t)
	if err := migrate.UpTo(ctx, dsn, qerdsEvidenceTypesVersion-1); err != nil {
		t.Fatalf("migrate up to before: %v", err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	var org, msg string
	seedScan(t, conn, &org, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
		VALUES ('acme', 'acme', '12345678', 'NLNHR.12345678', 'ebcore:iso6523:0106:12345678') RETURNING id`)
	seedScan(t, conn, &msg, `INSERT INTO qerds_messages (organization_id, direction, sender_address, recipient_address, subject, status)
		VALUES ($1, 'outbound', 'a', 'b', 's', 'delivered') RETURNING id`, org)

	old := []string{"submission-acceptance", "relay", "delivery", "non-delivery", "custom"}
	for _, label := range old {
		if _, err := conn.Exec(ctx, `INSERT INTO qerds_evidence (message_id, evidence_type, provider_ref, qualified_timestamp, raw_evidence)
			VALUES ($1, $2, 'ref', now(), convert_to('raw ' || $2, 'UTF8'))`, msg, label); err != nil {
			t.Fatalf("seed evidence %q: %v", label, err)
		}
	}

	if err := migrate.UpTo(ctx, dsn, qerdsEvidenceTypesVersion); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	checkEvidenceLabels(t, conn, map[string]string{
		"submission-acceptance": "submission_accepted",
		"relay":                 "relay_accepted",
		"delivery":              "delivery_confirmed",
		"non-delivery":          "delivery_failed",
		"custom":                "custom",
	})

	if err := migrate.Down(ctx, dsn); err != nil {
		t.Fatalf("migrate down: %v", err)
	}
	identity := map[string]string{}
	for _, label := range old {
		identity[label] = label
	}
	checkEvidenceLabels(t, conn, identity)
}

// checkEvidenceLabels checks each row, keyed by the label it was seeded with,
// carries the wanted label, and that no row is missing.
func checkEvidenceLabels(t *testing.T, conn *pgx.Conn, want map[string]string) {
	t.Helper()
	rows, err := conn.Query(context.Background(), `SELECT evidence_type, raw_evidence FROM qerds_evidence`)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var label string
		var raw []byte
		if err := rows.Scan(&label, &raw); err != nil {
			t.Fatalf("scan: %v", err)
		}
		from := string(bytes.TrimPrefix(raw, []byte("raw ")))
		if want[from] != label {
			t.Errorf("row seeded as %q is labelled %q, want %q", from, label, want[from])
		}
		seen++
	}
	if seen != len(want) {
		t.Errorf("rows = %d, want %d", seen, len(want))
	}
}
