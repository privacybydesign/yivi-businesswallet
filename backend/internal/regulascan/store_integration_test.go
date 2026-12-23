//go:build integration

package regulascan

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/idscan"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

func TestStore(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	store := NewStore(pool)
	ctx := context.Background()
	now := time.Now()
	const uploads = 2

	scan := transaction{
		ID: TransactionPrefix + "one", Locale: "nl",
		Options:   idscan.ScanOptions{RedactBSN: true},
		ExpiresAt: now.Add(time.Minute),
	}
	if err := store.create(ctx, scan); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := store.get(ctx, scan.ID, now)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.State != statePending || got.Locale != "nl" || !got.Options.RedactBSN || got.Attempts != 0 {
		t.Errorf("get = %+v; want the pending scan as created", got)
	}

	// Uploads count up to the limit, then the scan takes no more.
	for want := 1; want <= uploads; want++ {
		if got, err = store.attempt(ctx, scan.ID, uploads, now); err != nil || got.Attempts != want {
			t.Fatalf("attempt %d = %d, %v", want, got.Attempts, err)
		}
	}
	if _, err = store.attempt(ctx, scan.ID, uploads, now); !errors.Is(err, errNotFound) {
		t.Errorf("attempt past the limit = %v; want errNotFound", err)
	}

	// A completed scan keeps its sealed result, once.
	sealed := []byte{0x01, 0x02, 0x03}
	if err = store.complete(ctx, scan.ID, "result-1", sealed); err != nil {
		t.Fatalf("complete: %v", err)
	}
	if err = store.complete(ctx, scan.ID, "result-2", sealed); !errors.Is(err, errNotFound) {
		t.Errorf("complete again = %v; want errNotFound", err)
	}
	if got, err = store.get(ctx, scan.ID, now); err != nil || got.State != stateCompleted || got.ResultID != "result-1" || !bytes.Equal(got.Result, sealed) {
		t.Errorf("get after complete = %+v, %v", got, err)
	}
	// Failing it afterwards changes nothing.
	if err = store.fail(ctx, scan.ID, "late"); err != nil {
		t.Fatalf("fail: %v", err)
	}
	if got, err = store.get(ctx, scan.ID, now); err != nil || got.State != stateCompleted {
		t.Errorf("get after a late fail = %+v, %v; want still completed", got, err)
	}

	// A failed scan carries its code and takes no uploads.
	failed := transaction{ID: TransactionPrefix + "two", ExpiresAt: now.Add(time.Minute)}
	if err = store.create(ctx, failed); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err = store.fail(ctx, failed.ID, "spent"); err != nil {
		t.Fatalf("fail: %v", err)
	}
	if got, err = store.get(ctx, failed.ID, now); err != nil || got.State != stateFailed || got.FailureCode != "spent" {
		t.Errorf("get after fail = %+v, %v", got, err)
	}
	if _, err = store.attempt(ctx, failed.ID, uploads, now); !errors.Is(err, errNotFound) {
		t.Errorf("attempt on a failed scan = %v; want errNotFound", err)
	}

	// An expired scan is gone to its page before it is pruned, and pruning
	// takes only the expired.
	later := now.Add(2 * time.Minute)
	if _, err = store.get(ctx, scan.ID, later); !errors.Is(err, errNotFound) {
		t.Errorf("get after expiry = %v; want errNotFound", err)
	}
	fresh := transaction{ID: TransactionPrefix + "three", ExpiresAt: later.Add(time.Minute)}
	if err = store.create(ctx, fresh); err != nil {
		t.Fatalf("create: %v", err)
	}
	if n, err := store.prune(ctx, later); err != nil || n != 2 {
		t.Errorf("prune = %d, %v; want 2", n, err)
	}
	if _, err = store.get(ctx, fresh.ID, later); err != nil {
		t.Errorf("get the fresh scan after prune: %v", err)
	}
}
