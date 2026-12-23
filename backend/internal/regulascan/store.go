package regulascan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/idscan"
)

// A transaction's states, as ID Scan names them.
const (
	statePending   = idscan.StatePending
	stateCompleted = idscan.StateCompleted
	stateFailed    = idscan.StateFailed
)

// errNotFound is a transaction the store does not hold: never started, or
// pruned after it expired.
var errNotFound = errors.New("regulascan: transaction not found")

// transaction is one scan: what its page may still upload, and once
// completed its sealed result.
type transaction struct {
	ID          string
	Locale      string
	Options     idscan.ScanOptions
	State       string
	Attempts    int
	FailureCode string
	ResultID    string
	// Result is the sealed scan result of a completed transaction.
	Result    []byte
	ExpiresAt time.Time
}

// Store is the Postgres transactions (identity_proofing_regula_scans).
type Store struct {
	db database.Querier
}

// NewStore returns the transactions on db.
func NewStore(db database.Querier) *Store { return &Store{db: db} }

const transactionColumns = `id, locale, options, state, attempts, failure_code, result_id, result, expires_at`

func scanTransaction(row pgx.Row) (transaction, error) {
	var t transaction
	var options []byte
	err := row.Scan(&t.ID, &t.Locale, &options, &t.State, &t.Attempts, &t.FailureCode, &t.ResultID, &t.Result, &t.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return transaction{}, errNotFound
	}
	if err != nil {
		return transaction{}, fmt.Errorf("regulascan: read transaction: %w", err)
	}
	if err := json.Unmarshal(options, &t.Options); err != nil {
		return transaction{}, fmt.Errorf("regulascan: transaction %s options: %w", t.ID, err)
	}
	return t, nil
}

func (s *Store) create(ctx context.Context, t transaction) error {
	options, err := json.Marshal(t.Options)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(ctx, `
		INSERT INTO identity_proofing_regula_scans (id, locale, options, expires_at) VALUES ($1, $2, $3, $4)`,
		t.ID, t.Locale, options, t.ExpiresAt); err != nil {
		return fmt.Errorf("regulascan: create transaction: %w", err)
	}
	return nil
}

// get is the transaction id while it has not expired.
func (s *Store) get(ctx context.Context, id string, now time.Time) (transaction, error) {
	return scanTransaction(s.db.QueryRow(ctx, `
		SELECT `+transactionColumns+` FROM identity_proofing_regula_scans WHERE id = $1 AND expires_at > $2`, id, now))
}

// attempt counts one upload against the pending transaction id, up to limit:
// errNotFound when it is not pending, expired or spent.
func (s *Store) attempt(ctx context.Context, id string, limit int, now time.Time) (transaction, error) {
	return scanTransaction(s.db.QueryRow(ctx, `
		UPDATE identity_proofing_regula_scans SET attempts = attempts + 1
		WHERE id = $1 AND state = $2 AND attempts < $3 AND expires_at > $4
		RETURNING `+transactionColumns, id, statePending, limit, now))
}

// complete keeps the sealed result of the pending transaction id.
func (s *Store) complete(ctx context.Context, id, resultID string, sealed []byte) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE identity_proofing_regula_scans SET state = $2, result_id = $3, result = $4
		WHERE id = $1 AND state = $5`, id, stateCompleted, resultID, sealed, statePending)
	if err != nil {
		return fmt.Errorf("regulascan: complete transaction: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	return nil
}

// fail ends the pending transaction id without a result.
func (s *Store) fail(ctx context.Context, id, code string) error {
	if _, err := s.db.Exec(ctx, `
		UPDATE identity_proofing_regula_scans SET state = $2, failure_code = $3
		WHERE id = $1 AND state = $4`, id, stateFailed, code, statePending); err != nil {
		return fmt.Errorf("regulascan: fail transaction: %w", err)
	}
	return nil
}

// prune deletes the transactions expired at now, their results with them.
func (s *Store) prune(ctx context.Context, now time.Time) (int64, error) {
	tag, err := s.db.Exec(ctx, `DELETE FROM identity_proofing_regula_scans WHERE expires_at <= $1`, now)
	if err != nil {
		return 0, fmt.Errorf("regulascan: prune transactions: %w", err)
	}
	return tag.RowsAffected(), nil
}
