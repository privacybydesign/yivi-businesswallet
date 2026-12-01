package qerds

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
)

const addressColumns = `id, organization_id, address, is_default, provider_ref, created_at`

func scanAddress(row rowScanner) (Address, error) {
	var (
		a           Address
		providerRef *string
	)
	if err := row.Scan(&a.ID, &a.OrganizationID, &a.Address, &a.IsDefault, &providerRef, &a.CreatedAt); err != nil {
		return Address{}, err
	}
	if providerRef != nil {
		a.ProviderRef = *providerRef
	}
	a.Registered = IsEbcoreAddress(a.Address)
	return a, nil
}

// ProvisionAddress assigns a digital address to an organization. When
// makeDefault is set, any existing default is cleared first so the partial
// unique index (one default per org) holds.
func (s *Store) ProvisionAddress(ctx context.Context, orgID uuid.UUID, address string, makeDefault bool, providerRef string) (Address, error) {
	var a Address
	err := database.InTx(ctx, s.db, func(q database.Querier) error {
		if makeDefault {
			const clear = `UPDATE qerds_addresses SET is_default = false WHERE organization_id = $1 AND is_default`
			if _, err := q.Exec(ctx, clear, orgID); err != nil {
				return fmt.Errorf("qerds: clear default address org %s: %w", orgID, err)
			}
		}

		var ref *string
		if providerRef != "" {
			ref = &providerRef
		}
		const insert = `INSERT INTO qerds_addresses (organization_id, address, is_default, provider_ref)
			VALUES ($1, $2, $3, $4) RETURNING ` + addressColumns
		var err error
		a, err = scanAddress(q.QueryRow(ctx, insert, orgID, address, makeDefault, ref))
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return ErrAddressTaken
		}
		if err != nil {
			return fmt.Errorf("qerds: provision address org %s: %w", orgID, err)
		}
		return s.audit.Record(ctx, q, audit.QerdsAddressProvisioned,
			audit.Target{Type: audit.TargetQerdsAddress, ID: a.ID.String(), OrgID: &orgID},
			audit.Created(map[string]any{"address": address, "isDefault": makeDefault}))
	})
	return a, err
}

// SetDefaultAddress promotes an existing address to the organization's default
// (sending) address, clearing any previous default so the partial unique index
// (one default per org) holds. Returns ErrAddressNotFound if the address does
// not belong to the organization. Promoting the current default is a no-op.
func (s *Store) SetDefaultAddress(ctx context.Context, orgID, addressID uuid.UUID) (Address, error) {
	var a Address
	err := database.InTx(ctx, s.db, func(q database.Querier) error {
		// Scope the lookup to the org so one org can't promote another's address.
		const owned = `SELECT ` + addressColumns + ` FROM qerds_addresses WHERE id = $1 AND organization_id = $2`
		existing, err := scanAddress(q.QueryRow(ctx, owned, addressID, orgID))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAddressNotFound
		}
		if err != nil {
			return fmt.Errorf("qerds: load address %s: %w", addressID, err)
		}
		if existing.IsDefault {
			a = existing
			return nil
		}
		const registered = `SELECT EXISTS (SELECT 1 FROM qerds_addresses
			WHERE organization_id = $1 AND is_default AND address LIKE $2)`
		var keepsDefault bool
		if err := q.QueryRow(ctx, registered, orgID, ebcorePrefix+"%").Scan(&keepsDefault); err != nil {
			return fmt.Errorf("qerds: load default address org %s: %w", orgID, err)
		}
		if keepsDefault {
			return ErrDefaultRegistered
		}

		const clear = `UPDATE qerds_addresses SET is_default = false WHERE organization_id = $1 AND is_default`
		if _, err := q.Exec(ctx, clear, orgID); err != nil {
			return fmt.Errorf("qerds: clear default address org %s: %w", orgID, err)
		}
		const promote = `UPDATE qerds_addresses SET is_default = true WHERE id = $1 RETURNING ` + addressColumns
		a, err = scanAddress(q.QueryRow(ctx, promote, addressID))
		if err != nil {
			return fmt.Errorf("qerds: set default address %s: %w", addressID, err)
		}
		return s.audit.Record(ctx, q, audit.QerdsAddressDefaultChanged,
			audit.Target{Type: audit.TargetQerdsAddress, ID: a.ID.String(), OrgID: &orgID},
			audit.Updated(nil, map[string]any{"address": a.Address, "isDefault": true}))
	})
	return a, err
}

// DeleteAddress removes a digital address from an organization's set. It
// refuses to remove the current default (ErrAddressIsDefault — promote another
// address first via SetDefaultAddress) or the organization's only remaining
// address (ErrAddressLastRemaining), since an org with zero addresses can
// neither send nor receive. Returns ErrAddressNotFound if the address does not
// belong to the organization.
func (s *Store) DeleteAddress(ctx context.Context, orgID, id uuid.UUID) error {
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		const owned = `SELECT ` + addressColumns + ` FROM qerds_addresses WHERE id = $1 AND organization_id = $2`
		existing, err := scanAddress(q.QueryRow(ctx, owned, id, orgID))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAddressNotFound
		}
		if err != nil {
			return fmt.Errorf("qerds: load address %s: %w", id, err)
		}

		const count = `SELECT count(*) FROM qerds_addresses WHERE organization_id = $1`
		var total int
		if err := q.QueryRow(ctx, count, orgID).Scan(&total); err != nil {
			return fmt.Errorf("qerds: count addresses org %s: %w", orgID, err)
		}
		if total <= 1 {
			return ErrAddressLastRemaining
		}
		if existing.IsDefault {
			return ErrAddressIsDefault
		}
		if IsEbcoreAddress(existing.Address) {
			return ErrAddressRegistered
		}

		const del = `DELETE FROM qerds_addresses WHERE id = $1`
		if _, err := q.Exec(ctx, del, id); err != nil {
			return fmt.Errorf("qerds: delete address %s: %w", id, err)
		}
		return s.audit.Record(ctx, q, audit.QerdsAddressDeleted,
			audit.Target{Type: audit.TargetQerdsAddress, ID: id.String(), OrgID: &orgID},
			audit.Deleted(map[string]any{"address": existing.Address}))
	})
}

// ListAddresses returns an organization's digital addresses, default first.
func (s *Store) ListAddresses(ctx context.Context, orgID uuid.UUID) ([]Address, error) {
	const query = `SELECT ` + addressColumns + ` FROM qerds_addresses WHERE organization_id = $1 ORDER BY is_default DESC, created_at`
	rows, err := s.db.Query(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("qerds: list addresses org %s: %w", orgID, err)
	}
	defer rows.Close()

	addresses := []Address{}
	for rows.Next() {
		a, err := scanAddress(rows)
		if err != nil {
			return nil, fmt.Errorf("qerds: list addresses scan: %w", err)
		}
		addresses = append(addresses, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("qerds: list addresses rows: %w", err)
	}
	return withSenders(addresses), nil
}

// AllAddresses returns every provisioned digital address across all
// organizations, each carrying its owning org. It backs the background inbound
// poller, which must drain the access point's queue for addresses nobody is
// currently looking at — an offer pushed by a remote party must land without an
// operator having a browser tab open.
func (s *Store) AllAddresses(ctx context.Context) ([]Address, error) {
	// A suspended or revoked wallet receives nothing new (Art 6(2)(f)).
	const query = `SELECT ` + addressColumns + ` FROM qerds_addresses
		WHERE organization_id IN (SELECT id FROM organizations WHERE status = 'active')
		ORDER BY created_at`
	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("qerds: list all addresses: %w", err)
	}
	defer rows.Close()

	addresses := []Address{}
	for rows.Next() {
		a, err := scanAddress(rows)
		if err != nil {
			return nil, fmt.Errorf("qerds: list all addresses scan: %w", err)
		}
		addresses = append(addresses, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("qerds: list all addresses rows: %w", err)
	}
	return addresses, nil
}

// OrgByAddress resolves the organization that owns a digital address. Used by
// the inbound webhook and the background poller, both of which are keyed on the
// recipient address a remote party put on the message, not on an org slug.
//
// The match folds case: the address comes off the wire as the sender typed it,
// and eDelivery access points treat the finalRecipient property
// case-insensitively, so an exact comparison would fail to resolve an address we
// do own and drop a message the provider has already handed over. Provisioning
// lowercases every address it mints, so the fold resolves one row — the UNIQUE
// constraint on `address` is case-sensitive and does not enforce that.
func (s *Store) OrgByAddress(ctx context.Context, address string) (uuid.UUID, error) {
	const query = `SELECT organization_id FROM qerds_addresses WHERE lower(address) = lower($1)`
	var orgID uuid.UUID
	err := s.db.QueryRow(ctx, query, address).Scan(&orgID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrAddressNotFound
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("qerds: org by address %q: %w", address, err)
	}
	return orgID, nil
}

// RegisteredAddress is the ebcore address of the org that owns address, or
// owned it as its original slug address, when it holds one: as WE BUILD's
// CS-15 (§6.3) knows that org by it alone, an old address of it is used as
// that id. "" when address is no such org's.
func (s *Store) RegisteredAddress(ctx context.Context, address string) (string, error) {
	return registeredAddress(ctx, s.db, address)
}

func registeredAddress(ctx context.Context, q database.Querier, address string) (string, error) {
	const query = `SELECT e.address FROM qerds_addresses e
		JOIN organizations o ON o.id = e.organization_id
		WHERE e.address LIKE $2 AND (lower(o.digital_address) = lower($1) OR EXISTS (
			SELECT 1 FROM qerds_addresses a WHERE a.organization_id = o.id AND lower(a.address) = lower($1)))`
	var registered string
	err := q.QueryRow(ctx, query, address, ebcorePrefix+"%").Scan(&registered)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("qerds: registered address of %q: %w", address, err)
	}
	return registered, nil
}

// DefaultAddress returns the organization's default sending address, or
// ErrNoSenderAddress if none is provisioned.
func (s *Store) DefaultAddress(ctx context.Context, orgID uuid.UUID) (Address, error) {
	const query = `SELECT ` + addressColumns + ` FROM qerds_addresses WHERE organization_id = $1 AND is_default`
	a, err := scanAddress(s.db.QueryRow(ctx, query, orgID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Address{}, ErrNoSenderAddress
	}
	if err != nil {
		return Address{}, fmt.Errorf("qerds: default address org %s: %w", orgID, err)
	}
	return a, nil
}
