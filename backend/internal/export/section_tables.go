package export

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
)

// tableRead is one table exported as a JSON array of rows. Columns is an
// explicit allowlist, never *, so a secret column added later stays out until
// someone decides otherwise. Where scopes the rows to the org as $1.
type tableRead struct {
	file    string
	count   string
	columns string
	from    string
	where   string
	orderBy string
}

// TablesWriter fills a section with whole tables the org owns, for data that
// has no domain read returning all of it.
type TablesWriter struct {
	key    string
	db     database.DB
	tables []tableRead
}

func (w *TablesWriter) Key() string { return w.key }

func (w *TablesWriter) Write(ctx context.Context, orgID uuid.UUID, s *SectionBundle) error {
	for _, t := range w.tables {
		query := `SELECT count(*), coalesce(json_agg(r), '[]'::json) FROM (SELECT ` + t.columns +
			` FROM ` + t.from + ` WHERE ` + t.where + ` ORDER BY ` + t.orderBy + `) r`
		var (
			n    int
			rows []byte
		)
		// json_agg renders timestamps in the session's zone; the bundle is UTC.
		err := database.InTx(ctx, w.db, func(q database.Querier) error {
			if _, err := q.Exec(ctx, `SET LOCAL TimeZone = 'UTC'`); err != nil {
				return err
			}
			return q.QueryRow(ctx, query, orgID).Scan(&n, &rows)
		})
		if err != nil {
			return fmt.Errorf("export: reading %s: %w", t.file, err)
		}
		s.Count(t.count, n)
		if err := s.AddBytes(t.file, jsonMediaType, append(rows, '\n')); err != nil {
			return err
		}
	}
	return nil
}

const byOrg = "organization_id = $1"

// orgTables reads one org-scoped table per line: file | table | order by |
// columns. The count key is the file name in camelCase.
func orgTables(spec string) []tableRead {
	var tables []tableRead
	for line := range strings.Lines(spec) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, "|")
		if len(f) != 4 {
			panic("export: malformed table line: " + line)
		}
		file := strings.TrimSpace(f[0])
		tables = append(tables, tableRead{
			file: file, count: countKey(file), from: strings.TrimSpace(f[1]), where: byOrg,
			orderBy: strings.TrimSpace(f[2]), columns: strings.TrimSpace(f[3]),
		})
	}
	return tables
}

// countKey turns "request-templates.json" into "requestTemplates".
func countKey(file string) string {
	parts := strings.Split(strings.TrimSuffix(file, ".json"), "-")
	for i := 1; i < len(parts); i++ {
		parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
	}
	return strings.Join(parts, "")
}

// extended runs a section's own writer, then table reads that add to the same
// section: columns the domain reads leave out.
type extended struct {
	SectionWriter
	tables *TablesWriter
}

func (e extended) Write(ctx context.Context, orgID uuid.UUID, s *SectionBundle) error {
	if err := e.SectionWriter.Write(ctx, orgID, s); err != nil {
		return err
	}
	return e.tables.Write(ctx, orgID, s)
}

// WithTables adds tables to w's section.
func WithTables(w SectionWriter, tables *TablesWriter) SectionWriter {
	return extended{SectionWriter: w, tables: tables}
}

// NewAttestationTables adds what the attestation reads leave out: chained EAAs,
// the qualified timestamp, the keys' public certificates, template links and
// schema logos.
func NewAttestationTables(db database.DB) *TablesWriter {
	return &TablesWriter{key: SectionAttestations, db: db, tables: orgTables(`
issued-links.json     | issued_attestations   | created_at | id, linked_attestation_id, qualified_timestamp
key-certificates.json | attestation_keys      | created_at | id, certificate_pem, valid_from, valid_until
template-links.json   | attestation_templates | created_at | id, linked_schema_ids
held-dates.json       | held_attestations     | created_at | id, created_at, updated_at
offer-dates.json      | credential_offers     | created_at | id, created_at, updated_at
onboarding-dates.json | org_onboarding_attestations | created_at | id, template_id, created_at
schema-logos.json     | attestation_schemas   | created_at | id, logo_content_type, translate(encode(logo_bytes, 'base64'), E'\n', '') AS logo_base64
`)}
}

// NewQerdsTables adds when each piece of evidence was verified and when each
// address was provisioned.
func NewQerdsTables(db database.DB) *TablesWriter {
	return &TablesWriter{key: SectionQerds, db: db, tables: append([]tableRead{{
		file: "evidence-verification.json", count: "evidenceVerification",
		from: "qerds_evidence e JOIN qerds_messages m ON m.id = e.message_id", where: "m.organization_id = $1", orderBy: "e.created_at",
		columns: "e.id, e.message_id, e.verified_at, e.created_at",
	}}, orgTables(`
address-provisioning.json | qerds_addresses | created_at | id, provisioned_at
`)...)}
}

// NewAuditTables adds the request id each event was written under.
func NewAuditTables(db database.DB) *TablesWriter {
	return &TablesWriter{key: SectionAuditRecords, db: db, tables: orgTables(`
event-requests.json | audit_events | occurred_at, id | id, request_id
`)}
}

// NewPresentationsWriter exports the wallet's OpenID4VP interactions: what
// verifiers asked of the org, what the org asked of others and what it got.
// Nonces, state, verifier transaction ids, wallet links and the signed request
// objects are protocol handles, left out.
func NewPresentationsWriter(db database.DB) *TablesWriter {
	return &TablesWriter{key: SectionPresentations, db: db, tables: orgTables(`
inbound.json           | openid4vp_transactions       | created_at | id, client_id, verifier_identity, dcql_query, response_mode, status, user_id, source_message_id, created_at, expires_at, consumed_at
outbound.json          | openid4vp_outbound_requests  | created_at | id, created_by, sender_address, recipient_address, qerds_message_id, client_id, credentials, status, failure_reason, disclosed, request_fetched_at, created_at, expires_at, responded_at
request-templates.json | credential_request_templates | created_at | id, name, credentials, created_by, created_at
verification-templates.json | verification_templates | created_at | id, name, vct, claims, purpose, created_at, updated_at
verifications.json     | verification_sessions        | created_at | id, template_id, template_name, vct, status, started_by_user_id, claims, checks, valid, completed_at, expires_at, created_at
`)}
}

// NewPostGuardWriter exports the log of files the org sent with PostGuard. The
// Cryptify handle that fetches the encrypted file is left out.
func NewPostGuardWriter(db database.DB) *TablesWriter {
	return &TablesWriter{key: SectionPostGuard, db: db, tables: orgTables(`
sent-files.json | postguard_sent_files | created_at | id, sender_user_id, file_name, size_bytes, recipients, expires_after, status, created_at
`)}
}

// NewSettingsWriter exports how the org set the wallet up. Passwords, client
// secrets and webhook URLs are credentials, left out; logos travel as base64.
func NewSettingsWriter(db database.DB) *TablesWriter {
	return &TablesWriter{key: SectionSettings, db: db, tables: orgTables(`
theme.json            | org_theme_settings        | created_at   | primary_color, accent_color, text_color, surface_color, border_color, link_color, success_color, warning_color, error_color, sidebar_color, topbar_color, font_family, logo_content_type, translate(encode(logo_bytes, 'base64'), E'\n', '') AS logo_base64, created_at, updated_at
email.json            | org_email_settings        | created_at   | host, port, username, from_name, from_address, enabled, auth_mechanism, tenant_id, client_id, created_at, updated_at
email-templates.json  | org_email_templates       | kind, locale | kind, locale, subject, preheader, blocks, created_at, updated_at
identity.json         | org_identity_settings     | created_at   | employee_interval_months, external_interval_months, reminder_days_before, overdue_reminder_interval_days, overdue_reminder_max_count, credential_max_age_days, overdue_consequence, created_at, updated_at
issuer.json           | org_issuer_settings       | created_at   | instance_name, display_name, enabled, logo_content_type, translate(encode(logo_bytes, 'base64'), E'\n', '') AS logo_base64, created_at, updated_at
notifications.json    | org_notification_settings | created_at   | subscriptions, created_at, updated_at
screening.json        | org_screening_settings    | created_at   | required_for, required_codes, max_age_at_upload_days, employee_recheck_interval_months, external_recheck_interval_months, recheck_anchor, reminder_days_before, overdue_reminder_interval_days, overdue_reminder_max_count, overdue_consequence, accept_yivi_credential, created_at, updated_at
provisioning.json     | org_provisioning_settings | created_at   | source, enabled, tenant_id, client_id, group_id, admin_groups, last_run_at, last_run_status, last_run_error, created_at, updated_at
signing-provider.json | org_csc_settings          | created_at   | provider_kind, base_url, client_id, enabled, created_at, updated_at
slack.json            | org_slack_settings        | created_at   | enabled, created_at, updated_at
teams.json            | org_teams_settings        | created_at   | enabled, created_at, updated_at
postguard.json        | postguard_org_settings    | created_at   | notification_delivery, created_at, updated_at
`)}
}

// SigningWriter exports the org's signing requests, their signers and
// placements, the signing certificates, and every original and signed PDF.
type SigningWriter struct {
	tables TablesWriter
}

func NewSigningWriter(db database.DB) *SigningWriter {
	return &SigningWriter{tables: TablesWriter{key: SectionSigning, db: db, tables: []tableRead{
		{
			file: "requests.json", count: "requests", from: "signing_requests", where: byOrg, orderBy: "created_at",
			columns: "id, created_by, status, credential_id, filename, signing_mode, recipient_channel, recipient_address, recipient_name, message, delivery_status, delivery_error, error, api_key_id, created_via, notify_signers, return_url, original_document IS NOT NULL AS has_original, signed_document IS NOT NULL AS has_signed, created_at, updated_at",
		},
		{
			file: "signers.json", count: "signers", from: "signing_request_signers s JOIN signing_requests r ON r.id = s.request_id",
			where: "r.organization_id = $1", orderBy: "s.request_id, s.sign_order",
			columns: "s.id, s.request_id, s.user_id, s.external_email, s.external_name, s.sign_order, s.status, s.invite_expires_at, s.signed_at, s.declined_at, s.decline_reason",
		},
		{
			file: "placements.json", count: "placements", from: "signing_signer_placements p JOIN signing_request_signers s ON s.id = p.signer_id JOIN signing_requests r ON r.id = s.request_id",
			where: "r.organization_id = $1", orderBy: "p.signer_id, p.page",
			columns: "p.id, p.signer_id, p.kind, p.page, p.x, p.y, p.width, p.height",
		},
		{
			file: "credentials.json", count: "credentials", from: "signing_credentials", where: byOrg, orderBy: "created_at",
			columns: "id, user_id, external_email, credential_id, provider_base_url, key_algo, certificate_pem, chain_pem, created_at, updated_at",
		},
	}}}
}

func (w *SigningWriter) Key() string { return SectionSigning }

func (w *SigningWriter) Write(ctx context.Context, orgID uuid.UUID, s *SectionBundle) error {
	if err := w.tables.Write(ctx, orgID, s); err != nil {
		return err
	}
	rows, err := w.tables.db.Query(ctx, `SELECT id FROM signing_requests
		WHERE organization_id = $1 AND (original_document IS NOT NULL OR signed_document IS NOT NULL)
		ORDER BY created_at`, orgID)
	if err != nil {
		return fmt.Errorf("export: listing signing documents: %w", err)
	}
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("export: listing signing documents: %w", err)
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("export: listing signing documents: %w", err)
	}

	documents := 0
	for _, id := range ids {
		var original, signed []byte
		if err := w.tables.db.QueryRow(ctx, `SELECT original_document, signed_document FROM signing_requests
			WHERE organization_id = $1 AND id = $2`, orgID, id).Scan(&original, &signed); err != nil {
			return fmt.Errorf("export: reading signing documents %s: %w", id, err)
		}
		for name, pdf := range map[string][]byte{"original.pdf": original, "signed.pdf": signed} {
			if pdf == nil {
				continue
			}
			if err := s.AddBytes("documents/"+id.String()+"/"+name, "application/pdf", pdf); err != nil {
				return err
			}
			documents++
		}
	}
	s.Count("documents", documents)
	return nil
}

// NewOwnerTables reads the owner data that has no domain read returning all of
// it: the wallet unit and its attestations, the members' VOG checks (the result
// and dates; the wallet never stores the PDF), the HR-sync links, every
// representation the register listed (revoked ones too), members' details,
// profile photos and when records were created.
func NewOwnerTables(db database.DB) *TablesWriter {
	return &TablesWriter{key: SectionOwnerIdentification, db: db, tables: append(orgTables(`
wallet-units.json            | wallet_units            | created_at | id, status, revoked_reason, revoked_at, created_at
screenings.json              | member_screenings       | checked_at | id, user_id, method, result, checked_at, vog_issue_date, valid_until, covered_codes, missing_codes, checked_by, checked_by_user_id, gaav_response_code
provisioned-members.json     | provisioned_members     | created_at | source, external_id, email, created_at
provisioned-departments.json | provisioned_departments | created_at | source, external_id, department_id, created_at
representations-history.json | wallet_representations  | created_at | id, kind, given_names, family_name, date_of_birth, authority, valid_from, valid_until, claimed_by_user_id, claimed_at, revoked_at, source_message_id, created_at, updated_at
mandate-dates.json           | mandates                | created_at | id, updated_at
department-dates.json        | departments             | created_at | id, created_at, updated_at
invitation-dates.json        | invitations             | created_at | id, email, created_at
`),
		tableRead{
			file: "wallet-unit-attestations.json", count: "walletUnitAttestations",
			from: "wallet_unit_attestations a JOIN wallet_units u ON u.id = a.wallet_unit_id", where: "u.organization_id = $1", orderBy: "a.issued_at",
			columns: "a.id, a.wallet_unit_id, a.kind, a.status_index, a.issued_at, a.expires_at, a.status_expires_at",
		},
		tableRead{
			file: "member-details.json", count: "memberDetails",
			from: "memberships m JOIN users u ON u.id = m.user_id", where: "m.organization_id = $1", orderBy: "m.created_at",
			columns: "m.user_id, m.date_of_birth, m.identity_requested_by, m.identity_last_reminder_at, m.identity_reminder_count, m.vog_last_reminder_at, m.vog_reminder_count, m.created_at AS member_since, u.created_at AS account_created_at, u.updated_at AS account_updated_at",
		},
		tableRead{
			file: "organization-dates.json", count: "organizationDates", from: "organizations", where: "id = $1", orderBy: "id",
			columns: "id, created_at, updated_at",
		},
		tableRead{
			file: "avatars.json", count: "avatars",
			from: "users u JOIN memberships m ON m.user_id = u.id", where: "m.organization_id = $1 AND u.avatar_bytes IS NOT NULL", orderBy: "u.id",
			columns: "u.id AS user_id, u.avatar_content_type, translate(encode(u.avatar_bytes, 'base64'), E'\\n', '') AS avatar_base64, u.avatar_updated_at",
		},
	)}
}
