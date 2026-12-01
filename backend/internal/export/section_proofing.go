package export

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
)

type proofingExporter interface {
	ExportRequests(ctx context.Context, orgID uuid.UUID, fn func(id uuid.UUID, request, result []byte, unavailable bool) error) error
}

// IdentityProofingWriter exports the org's identity proofing: every request as
// the wallet shows it to an admin, the results the wallet still holds, and the
// flows, reviews and settings around them. What is already erased is not
// carried: a purged request is listed with its erasure date only.
type IdentityProofingWriter struct {
	proofing proofingExporter
	tables   sectionPart
}

func NewIdentityProofingWriter(proofing proofingExporter, tables sectionPart) *IdentityProofingWriter {
	return &IdentityProofingWriter{proofing: proofing, tables: tables}
}

func (w *IdentityProofingWriter) Key() string { return SectionIdentityProofing }

func (w *IdentityProofingWriter) Write(ctx context.Context, orgID uuid.UUID, s *SectionBundle) error {
	requests := []json.RawMessage{}
	results := 0
	err := w.proofing.ExportRequests(ctx, orgID, func(id uuid.UUID, request, result []byte, unavailable bool) error {
		requests = append(requests, request)
		name := "results/" + id.String() + ".json"
		if unavailable {
			s.Omit(name, ReasonUnavailable, 0, nil)
			return nil
		}
		if result == nil {
			return nil
		}
		results++
		return s.AddBytes(name, jsonMediaType, result)
	})
	if err != nil {
		return err
	}
	s.Count("requests", len(requests))
	s.Count("results", results)
	if err := s.AddJSON("requests.json", requests); err != nil {
		return err
	}
	return w.tables.Write(ctx, orgID, s)
}

// NewIdentityProofingTables reads what surrounds the requests. Link tokens,
// grants, the webhook URL and secrets (a URL can carry a token, and a failed
// delivery's error quotes it), the encrypted uploads waiting for a seal check
// and which of our staff paused proofing stay out; the engine's own session
// state does too, the result carries the identity.
func NewIdentityProofingTables(db database.DB) *TablesWriter {
	return &TablesWriter{key: SectionIdentityProofing, db: db, tables: []tableRead{
		{
			file: "sessions.json", count: "sessions", from: "identity_proofing_sessions", where: byOrg, orderBy: "created_at",
			columns: "id, status, expires_at, completed_at, retention_override_seconds, created_at, updated_at",
		},
		{
			file: "review-items.json", count: "reviewItems", from: "identity_proofing_review_items", where: byOrg, orderBy: "created_at",
			columns: "id, request_id, kind, state, due_at, decided_by, decided_at, reason, error_code, created_at",
		},
		{
			file: "diplomas.json", count: "diplomas", from: "identity_proofing_request_diplomas", where: byOrg, orderBy: "created_at",
			columns: "id, request_id, document_type, qualification, profiles, institution, place_of_issue, date_awarded, nlqf_level, eqf_level, document_number, signed_at, created_at",
		},
		{
			file: "matches.json", count: "matches", from: "identity_proofing_request_matches", where: byOrg, orderBy: "request_id",
			columns: "request_id, matched_request_id, level, approved",
		},
		{
			file: "match-checks.json", count: "matchChecks", from: "identity_proofing_request_match_checks", where: byOrg, orderBy: "request_id",
			columns: "request_id, candidate_request_id, level",
		},
		{
			file: "unchecked-documents.json", count: "uncheckedDocuments", from: "identity_proofing_request_unchecked_documents", where: byOrg, orderBy: "created_at",
			columns: "id, request_id, kind, file_name, file_sha256, outcome, checked_at, created_at",
		},
		{
			file: "flow-versions.json", count: "flowVersions", from: "identity_proofing_flow_versions", where: byOrg, orderBy: "flow_id, version",
			columns: "flow_id, version, definition, active, created_at",
		},
		{
			file: "flow-settings.json", count: "flowSettings", from: "identity_proofing_flow_settings", where: byOrg, orderBy: "created_at",
			columns: "flow_id, kind, standard, is_default, member_allowed, hosted_enabled, hosted_locales, hosted_completion, hosted_return_url, hosted_follow_up, diplomas, address, employment, brand_id, created_at, updated_at",
		},
		{
			file: "brands.json", count: "brands", from: "identity_proofing_brands", where: byOrg, orderBy: "created_at",
			columns: "id, display_name, support_contact, privacy_url, primary_color, header_color, text_color, surface_color, link_color, font_family, logo_content_type, translate(encode(logo_bytes, 'base64'), E'\\n', '') AS logo_base64, created_at, updated_at",
		},
		{
			file: "settings.json", count: "settings", from: "identity_proofing_settings", where: byOrg, orderBy: "created_at",
			columns: "session_ttl_seconds, data_retention_days, erasure_handling, legal_retention_months, legal_retention_reason_en, legal_retention_reason_nl, engine_retention_stale, display_name, support_contact, privacy_url, primary_color, secondary_color, text_color, surface_color, border_color, link_color, success_color, warning_color, error_color, topbar_color, font_family, hide_powered_by, show_theme, allowed_redirect_origins, logo_content_type, translate(encode(logo_bytes, 'base64'), E'\\n', '') AS logo_base64, created_at, updated_at",
		},
		{
			file: "webhook.json", count: "webhook", from: "identity_proofing_webhooks", where: byOrg, orderBy: "created_at",
			columns: "events, secret_last4, created_at, updated_at",
		},
		{
			file: "webhook-deliveries.json", count: "webhookDeliveries", from: "identity_proofing_webhook_deliveries", where: byOrg, orderBy: "created_at",
			columns: "id, event, request_id, payload, status, attempts, first_attempt_at, last_attempt_at, last_status_code, delivered_at, created_at",
		},
		{
			file: "pauses.json", count: "pauses", from: "identity_proofing_org_pauses", where: byOrg, orderBy: "updated_at",
			columns: "platform_paused_at, updated_at",
		},
	}}
}
