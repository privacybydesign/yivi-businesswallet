package attestation

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation/rulebook"
)

// RulebookRecipient returns what is known about the organization at a QERDS
// address in the issuing organization's address book: its own data when it is
// an organization on this platform, else the address book entry, else nothing.
// Another tenant is read only through the issuer's own address book, and
// without its board members' dates of birth. Only a
// declared company (registryprovider.DeclaredRegistry) has nothing but an
// "overig" representative; any other kind comes from the KVK register.
func (s *Store) RulebookRecipient(ctx context.Context, orgID uuid.UUID, address string) (rulebook.Recipient, error) {
	var (
		r         rulebook.Recipient
		recipient uuid.UUID
	)
	err := s.db.QueryRow(ctx, `
		SELECT o.id, o.name, o.euid, o.status = 'active',
		       EXISTS (SELECT 1 FROM wallet_representations r
		               WHERE r.organization_id = o.id AND r.kind <> 'overig' AND r.revoked_at IS NULL)
		FROM qerds_contacts c
		JOIN qerds_addresses a ON lower(a.address) = lower(c.address)
		JOIN organizations o ON o.id = a.organization_id
		WHERE c.organization_id = $1 AND lower(c.address) = lower($2)
		LIMIT 1`, orgID, address).Scan(&recipient, &r.LegalName, &r.EUID, &r.Active, &r.Confirmed)
	if errors.Is(err, pgx.ErrNoRows) {
		return s.addressBookRecipient(ctx, orgID, address)
	}
	if err != nil {
		return rulebook.Recipient{}, fmt.Errorf("attestation: rulebook recipient %q: %w", address, err)
	}
	if !r.Confirmed {
		return r, nil
	}
	rows, err := s.db.Query(ctx, `
		SELECT trim(given_names || ' ' || family_name), authority
		FROM wallet_representations
		WHERE organization_id = $1 AND kind = 'bestuurder' AND revoked_at IS NULL
		  AND (valid_until IS NULL OR valid_until > now())
		ORDER BY created_at, id`, recipient)
	if err != nil {
		return rulebook.Recipient{}, fmt.Errorf("attestation: rulebook recipient representatives: %w", err)
	}
	r.Representatives, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (rulebook.Representative, error) {
		var rep rulebook.Representative
		err := row.Scan(&rep.FullName, &rep.Authority)
		return rep, err
	})
	if err != nil {
		return rulebook.Recipient{}, fmt.Errorf("attestation: rulebook recipient representatives: %w", err)
	}
	return r, nil
}

func (s *Store) addressBookRecipient(ctx context.Context, orgID uuid.UUID, address string) (rulebook.Recipient, error) {
	var r rulebook.Recipient
	err := s.db.QueryRow(ctx, `
		SELECT name, COALESCE(legal_name, ''), COALESCE(euid, '')
		FROM qerds_contacts WHERE organization_id = $1 AND lower(address) = lower($2)
		ORDER BY created_at LIMIT 1`, orgID, address).Scan(&r.Name, &r.LegalName, &r.EUID)
	if errors.Is(err, pgx.ErrNoRows) {
		return rulebook.Recipient{}, nil
	}
	if err != nil {
		return rulebook.Recipient{}, fmt.Errorf("attestation: rulebook recipient contact %q: %w", address, err)
	}
	return r, nil
}
