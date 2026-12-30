package export

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The export carries everything the organization holds except secrets, the
// provider's own records and data already erased. Every table is listed here,
// so a new table fails this test until someone decides where its data goes.
var tableCoverage = map[string]string{
	"organizations":            SectionOwnerIdentification,
	"departments":              SectionOwnerIdentification,
	"memberships":              SectionOwnerIdentification,
	"invitations":              SectionOwnerIdentification,
	"users":                    SectionOwnerIdentification,
	"mandates":                 SectionOwnerIdentification,
	"wallet_representations":   SectionOwnerIdentification,
	"wallet_units":             SectionOwnerIdentification,
	"wallet_unit_attestations": SectionOwnerIdentification,
	"member_screenings":        SectionOwnerIdentification,
	"provisioned_members":      SectionOwnerIdentification,
	"provisioned_departments":  SectionOwnerIdentification,

	"issued_attestations":         SectionAttestations,
	"held_attestations":           SectionAttestations,
	"attestation_schemas":         SectionAttestations,
	"attestation_templates":       SectionAttestations,
	"attestation_keys":            SectionAttestations,
	"credential_offers":           SectionAttestations,
	"org_onboarding_attestations": SectionAttestations,

	"qerds_messages":    SectionQerds,
	"qerds_evidence":    SectionQerds,
	"qerds_attachments": SectionQerds,
	"qerds_addresses":   SectionQerds,
	"qerds_contacts":    SectionQerds,

	"audit_events": SectionAuditRecords,

	"openid4vp_transactions":       SectionPresentations,
	"openid4vp_outbound_requests":  SectionPresentations,
	"credential_request_templates": SectionPresentations,
	"verification_templates":       SectionPresentations,
	"verification_sessions":        SectionPresentations,

	"signing_requests":          SectionSigning,
	"signing_request_signers":   SectionSigning,
	"signing_signer_placements": SectionSigning,
	"signing_credentials":       SectionSigning,

	"postguard_sent_files": SectionPostGuard,

	"identity_proofing_requests":                    SectionIdentityProofing,
	"identity_proofing_sessions":                    SectionIdentityProofing,
	"identity_proofing_review_items":                SectionIdentityProofing,
	"identity_proofing_request_diplomas":            SectionIdentityProofing,
	"identity_proofing_request_matches":             SectionIdentityProofing,
	"identity_proofing_request_match_checks":        SectionIdentityProofing,
	"identity_proofing_request_unchecked_documents": SectionIdentityProofing,
	"identity_proofing_flow_versions":               SectionIdentityProofing,
	"identity_proofing_flow_settings":               SectionIdentityProofing,
	"identity_proofing_brands":                      SectionIdentityProofing,
	"identity_proofing_settings":                    SectionIdentityProofing,
	"identity_proofing_webhooks":                    SectionIdentityProofing,
	"identity_proofing_webhook_deliveries":          SectionIdentityProofing,
	"identity_proofing_org_pauses":                  SectionIdentityProofing,

	"org_theme_settings":        SectionSettings,
	"org_email_settings":        SectionSettings,
	"org_email_templates":       SectionSettings,
	"org_identity_settings":     SectionSettings,
	"org_issuer_settings":       SectionSettings,
	"org_notification_settings": SectionSettings,
	"org_screening_settings":    SectionSettings,
	"org_provisioning_settings": SectionSettings,
	"org_csc_settings":          SectionSettings,
	"org_slack_settings":        SectionSettings,
	"org_teams_settings":        SectionSettings,
	"postguard_org_settings":    SectionSettings,

	// Secrets and live handles: each opens something, it is not the org's record.
	"identity_proofing_api_keys":         excludedSecret,
	"identity_proofing_review_links":     excludedSecret,
	"identity_proofing_idempotency_keys": excludedSecret,
	// A scan in progress, at most 30 minutes old: its result reaches the
	// session, which is exported.
	"identity_proofing_regula_scans":  excludedSecret,
	"postguard_api_keys":              excludedSecret,
	"postguard_org_keys":              excludedSecret,
	"org_wsca_accounts":               excludedSecret,
	"identity_reverify_tokens":        excludedSecret,
	"vog_submit_tokens":               excludedSecret,
	"sessions":                        excludedSecret,
	"presentation_sessions":           excludedSecret,
	"yivi_csc_authority":              excludedSecret,
	"yivi_csc_credentials":            excludedPersonal,
	"ebwoid_status_entries":           excludedProvider,
	"issuer_status_entries":           excludedProvider,
	"provider_listing_alerts":         excludedProvider,
	"provider_listing_notices":        excludedProvider,
	"provider_listing_state":          excludedProvider,
	"provider_suspended_wallets":      excludedProvider,
	"wallet_ceased_notices":           excludedProvider,
	"periodic_job_runs":               excludedProvider,
	"notification_outbox":             excludedProvider,
	"identity_proofing_regula_sweeps": excludedProvider,
	"stub_trusted_list":               excludedProvider,
	// The platform's own queue of identity reviews (/admin/identity-reviews),
	// decided by our staff, not by the org.
	"identity_reviews":    excludedProvider,
	"dev_bootstrap_admin": excludedProvider,
}

const (
	excludedSecret   = "excluded: a secret or live handle"
	excludedProvider = "excluded: the provider's own operational record"
	excludedPersonal = "excluded: one person's own signing key, not the org's"
)

var (
	tableDDL    = regexp.MustCompile(`(?i)(CREATE|DROP) TABLE (?:IF (?:NOT )?EXISTS )?(\w+(?:\s*,\s*\w+)*)`)
	tableRename = regexp.MustCompile(`(?i)ALTER TABLE (?:IF EXISTS )?(?:ONLY )?(\w+)\s+RENAME TO (\w+)`)
)

func TestEveryTableIsExportedOrExcludedWithAReason(t *testing.T) {
	tables := schemaTables(t)
	for _, table := range tables {
		if _, ok := tableCoverage[table]; !ok {
			t.Errorf("table %s is neither exported nor excluded: add it to tableCoverage", table)
		}
	}
	for table, where := range tableCoverage {
		if !slices.Contains(tables, table) {
			t.Errorf("tableCoverage lists %s, which no migration creates", table)
		}
		if _, isSection := sectionDirs[where]; !isSection && where != excludedSecret && where != excludedProvider && where != excludedPersonal {
			t.Errorf("table %s goes to %q, which is no section", table, where)
		}
	}
}

// schemaTables replays the migrations' Up halves in file order and returns the
// tables that exist at the end.
func schemaTables(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("../migrate/migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("reading migrations: %v (%d files)", err, len(files))
	}
	var tables []string
	for _, f := range files {
		sql, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(sql), "-- +goose Down")
		for _, m := range tableDDL.FindAllStringSubmatch(up, -1) {
			tables = applyDDL(tables, m[1], m[2])
		}
		for _, m := range tableRename.FindAllStringSubmatch(up, -1) {
			if i := slices.Index(tables, m[1]); i >= 0 {
				tables[i] = m[2]
			}
		}
	}
	return tables
}

func applyDDL(tables []string, verb, names string) []string {
	for name := range strings.SplitSeq(names, ",") {
		name = strings.TrimSpace(name)
		tables = slices.DeleteFunc(tables, func(t string) bool { return t == name })
		if strings.EqualFold(verb, "CREATE") {
			tables = append(tables, name)
		}
	}
	return tables
}
