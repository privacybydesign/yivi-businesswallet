package attestation

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation/rulebook"
)

// RulebookRecipient returns the issuing organization's address book entry for
// a QERDS address, or nothing. It never reads the organization behind the
// address, even one on this platform: an address book takes any address.
func (s *Store) RulebookRecipient(ctx context.Context, orgID uuid.UUID, address string) (rulebook.Recipient, error) {
	var r rulebook.Recipient
	err := s.db.QueryRow(ctx, `
		SELECT name, COALESCE(legal_name, ''), COALESCE(euid, '')
		FROM qerds_contacts WHERE organization_id = $1 AND lower(address) = lower($2)
		ORDER BY created_at LIMIT 1`, orgID, address).Scan(&r.Name, &r.LegalName, &r.EUID)
	if errors.Is(err, pgx.ErrNoRows) {
		return rulebook.Recipient{}, nil
	}
	if err != nil {
		return rulebook.Recipient{}, fmt.Errorf("attestation: rulebook recipient %q: %w", address, err)
	}
	return r, nil
}
