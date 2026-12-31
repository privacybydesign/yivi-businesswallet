package attestation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation/rulebook"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/registryprovider"
)

// The state of the issuer's newest request for a recipient's company data.
const (
	RecipientRequestSent      = "sent"
	RecipientRequestCompleted = "completed"
	RecipientRequestFailed    = "failed"
	RecipientRequestExpired   = "expired"
)

// RecipientRequest is the issuing organization's newest request to a recipient
// for its EBWOID (.ai/features/oid4vp-over-qerds.md).
type RecipientRequest struct {
	Status      string     `json:"status"`
	RespondedAt *time.Time `json:"respondedAt,omitempty"`
}

// RulebookRecipient returns what the issuing organization itself knows about
// the organization at a QERDS address: its address book entry, overridden by
// the register's name and EUID once the recipient answered the issuer's own
// request for its EBWOID. It never reads the organization behind the address,
// even one on this platform: an address book takes any address.
func (s *Store) RulebookRecipient(ctx context.Context, orgID uuid.UUID, address string) (rulebook.Recipient, *RecipientRequest, error) {
	var r rulebook.Recipient
	err := s.db.QueryRow(ctx, `
		SELECT name, COALESCE(legal_name, ''), COALESCE(euid, '')
		FROM qerds_contacts WHERE organization_id = $1 AND lower(address) = lower($2)
		ORDER BY created_at LIMIT 1`, orgID, address).Scan(&r.Name, &r.LegalName, &r.EUID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return rulebook.Recipient{}, nil, fmt.Errorf("attestation: rulebook recipient %q: %w", address, err)
	}

	var (
		req       RecipientRequest
		disclosed []byte
	)
	err = s.db.QueryRow(ctx, `
		SELECT CASE WHEN status = 'sent' AND expires_at <= now() THEN 'expired' ELSE status END,
		       responded_at, disclosed
		FROM openid4vp_outbound_requests
		WHERE organization_id = $1 AND lower(recipient_address) = lower($2)
		  AND credentials @> jsonb_build_array(jsonb_build_object('vct', $3::text))
		ORDER BY created_at DESC LIMIT 1`, orgID, address, registryprovider.EBWOIDVCT).
		Scan(&req.Status, &req.RespondedAt, &disclosed)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, nil, nil
	}
	if err != nil {
		return rulebook.Recipient{}, nil, fmt.Errorf("attestation: rulebook recipient request %q: %w", address, err)
	}
	if req.Status == RecipientRequestCompleted {
		if err := applyEBWOID(&r, disclosed); err != nil {
			return rulebook.Recipient{}, nil, err
		}
	}
	return r, &req, nil
}

// applyEBWOID takes the register's name and EUID from a verified EBWOID
// presentation over what the address book says.
func applyEBWOID(r *rulebook.Recipient, disclosed []byte) error {
	var presentations []struct {
		VCT    string         `json:"vct"`
		Claims map[string]any `json:"claims"`
	}
	if err := json.Unmarshal(disclosed, &presentations); err != nil {
		return fmt.Errorf("attestation: decode recipient disclosure: %w", err)
	}
	for _, p := range presentations {
		if p.VCT != registryprovider.EBWOIDVCT {
			continue
		}
		if name, ok := p.Claims[registryprovider.EBWOIDClaimName].(string); ok && name != "" {
			r.LegalName = name
		}
		if id, ok := p.Claims[registryprovider.EBWOIDClaimID].(string); ok && id != "" {
			r.EUID = id
		}
	}
	return nil
}
