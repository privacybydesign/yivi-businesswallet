package export

import (
	"context"
	"fmt"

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

// NewPresentationsWriter exports the wallet's OpenID4VP interactions: what
// verifiers asked of the org, what the org asked of others and what it got.
// Nonces, state and the signed request objects are protocol handles, left out.
func NewPresentationsWriter(db database.DB) *TablesWriter {
	return &TablesWriter{key: SectionPresentations, db: db, tables: []tableRead{
		{
			file: "inbound.json", count: "inbound", from: "openid4vp_transactions", where: byOrg, orderBy: "created_at",
			columns: "id, client_id, verifier_identity, dcql_query, response_mode, status, user_id, source_message_id, created_at, expires_at, consumed_at",
		},
		{
			file: "outbound.json", count: "outbound", from: "openid4vp_outbound_requests", where: byOrg, orderBy: "created_at",
			columns: "id, created_by, sender_address, recipient_address, qerds_message_id, client_id, credentials, status, failure_reason, disclosed, request_fetched_at, created_at, expires_at, responded_at",
		},
		{
			file: "request-templates.json", count: "requestTemplates", from: "credential_request_templates", where: byOrg, orderBy: "created_at",
			columns: "id, name, credentials, created_by, created_at",
		},
	}}
}

// NewPostGuardWriter exports the log of files the org sent with PostGuard. The
// Cryptify handle that fetches the encrypted file is left out.
func NewPostGuardWriter(db database.DB) *TablesWriter {
	return &TablesWriter{key: SectionPostGuard, db: db, tables: []tableRead{{
		file: "sent-files.json", count: "sentFiles", from: "postguard_sent_files", where: byOrg, orderBy: "created_at",
		columns: "id, sender_user_id, file_name, size_bytes, recipients, expires_after, status, created_at",
	}}}
}

// NewSettingsWriter exports how the org set the wallet up. Passwords, client
// secrets and webhook URLs are credentials, left out; logos travel as base64.
func NewSettingsWriter(db database.DB) *TablesWriter {
	return &TablesWriter{key: SectionSettings, db: db, tables: []tableRead{
		{
			file: "theme.json", count: "theme", from: "org_theme_settings", where: byOrg, orderBy: "created_at",
			columns: "primary_color, accent_color, text_color, surface_color, border_color, link_color, success_color, warning_color, error_color, sidebar_color, topbar_color, font_family, logo_content_type, translate(encode(logo_bytes, 'base64'), E'\\n', '') AS logo_base64, created_at, updated_at",
		},
		{
			file: "email.json", count: "email", from: "org_email_settings", where: byOrg, orderBy: "created_at",
			columns: "host, port, username, from_name, from_address, enabled, auth_mechanism, tenant_id, client_id, created_at, updated_at",
		},
		{
			file: "email-templates.json", count: "emailTemplates", from: "org_email_templates", where: byOrg, orderBy: "kind, locale",
			columns: "kind, locale, subject, preheader, blocks, created_at, updated_at",
		},
		{
			file: "identity.json", count: "identity", from: "org_identity_settings", where: byOrg, orderBy: "created_at",
			columns: "employee_interval_months, external_interval_months, reminder_days_before, overdue_reminder_interval_days, overdue_reminder_max_count, credential_max_age_days, overdue_consequence, created_at, updated_at",
		},
		{
			file: "issuer.json", count: "issuer", from: "org_issuer_settings", where: byOrg, orderBy: "created_at",
			columns: "instance_name, display_name, enabled, logo_content_type, translate(encode(logo_bytes, 'base64'), E'\\n', '') AS logo_base64, created_at, updated_at",
		},
		{
			file: "notifications.json", count: "notifications", from: "org_notification_settings", where: byOrg, orderBy: "created_at",
			columns: "subscriptions, created_at, updated_at",
		},
		{
			file: "screening.json", count: "screening", from: "org_screening_settings", where: byOrg, orderBy: "created_at",
			columns: "required_for, required_codes, max_age_at_upload_days, employee_recheck_interval_months, external_recheck_interval_months, recheck_anchor, reminder_days_before, overdue_reminder_interval_days, overdue_reminder_max_count, overdue_consequence, accept_yivi_credential, created_at, updated_at",
		},
		{
			file: "provisioning.json", count: "provisioning", from: "org_provisioning_settings", where: byOrg, orderBy: "created_at",
			columns: "source, enabled, tenant_id, client_id, group_id, admin_groups, last_run_at, last_run_status, last_run_error, created_at, updated_at",
		},
		{
			file: "signing-provider.json", count: "signingProvider", from: "org_csc_settings", where: byOrg, orderBy: "created_at",
			columns: "provider_kind, base_url, client_id, enabled, created_at, updated_at",
		},
		{
			file: "slack.json", count: "slack", from: "org_slack_settings", where: byOrg, orderBy: "created_at",
			columns: "enabled, created_at, updated_at",
		},
		{
			file: "teams.json", count: "teams", from: "org_teams_settings", where: byOrg, orderBy: "created_at",
			columns: "enabled, created_at, updated_at",
		},
		{
			file: "postguard.json", count: "postguard", from: "postguard_org_settings", where: byOrg, orderBy: "created_at",
			columns: "notification_delivery, created_at, updated_at",
		},
	}}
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
			columns: "s.id, s.request_id, s.user_id, s.external_email, s.external_name, s.sign_order, s.status, s.signed_at, s.declined_at, s.decline_reason",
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
// and dates; the wallet never stores the PDF) and the HR-sync links.
func NewOwnerTables(db database.DB) *TablesWriter {
	return &TablesWriter{key: SectionOwnerIdentification, db: db, tables: []tableRead{
		{
			file: "wallet-units.json", count: "walletUnits", from: "wallet_units", where: byOrg, orderBy: "created_at",
			columns: "id, status, revoked_reason, revoked_at, created_at",
		},
		{
			file: "wallet-unit-attestations.json", count: "walletUnitAttestations",
			from: "wallet_unit_attestations a JOIN wallet_units u ON u.id = a.wallet_unit_id", where: "u.organization_id = $1", orderBy: "a.issued_at",
			columns: "a.id, a.wallet_unit_id, a.kind, a.status_index, a.issued_at, a.expires_at, a.status_expires_at",
		},
		{
			file: "screenings.json", count: "screenings", from: "member_screenings", where: byOrg, orderBy: "checked_at",
			columns: "id, user_id, method, result, checked_at, vog_issue_date, valid_until, covered_codes, missing_codes, checked_by, checked_by_user_id, gaav_response_code",
		},
		{
			file: "provisioned-members.json", count: "provisionedMembers", from: "provisioned_members", where: byOrg, orderBy: "created_at",
			columns: "source, external_id, email, created_at",
		},
		{
			file: "provisioned-departments.json", count: "provisionedDepartments", from: "provisioned_departments", where: byOrg, orderBy: "created_at",
			columns: "source, external_id, department_id, created_at",
		},
	}}
}
