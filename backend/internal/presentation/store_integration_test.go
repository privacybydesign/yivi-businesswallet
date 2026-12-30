//go:build integration

package presentation_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/browserbind"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/presentation"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

const ttl = time.Hour

// inBrowser runs fn as a request from a browser holding cookies, and returns the
// cookies it was given.
func inBrowser(cookies []*http.Cookie, fn func(ctx context.Context)) []*http.Cookie {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	browserbind.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { fn(r.Context()) })).ServeHTTP(rec, req)
	return rec.Result().Cookies()
}

func create(t *testing.T, store *presentation.Store, maxTTL time.Duration) (id string, cookies []*http.Cookie) {
	t.Helper()
	cookies = inBrowser(nil, func(ctx context.Context) {
		var err error
		if id, err = store.Create(ctx, "verifier-tx-1", maxTTL); err != nil {
			t.Fatalf("Create: %v", err)
		}
	})
	return id, cookies
}

func lookup(store *presentation.Store, cookies []*http.Cookie, id string) (tx string, err error) {
	inBrowser(cookies, func(ctx context.Context) { tx, err = store.TransactionID(ctx, id) })
	return tx, err
}

func TestStoreAnswersOnlyTheBrowserThatStarted(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	store := presentation.NewStore(pool, ttl)
	id, _ := create(t, store, 0)
	_, others := create(t, store, 0)
	for name, cookies := range map[string][]*http.Cookie{"no cookie": nil, "another session's cookie": others} {
		if _, err := lookup(store, cookies, id); !errors.Is(err, presentation.ErrNotFound) {
			t.Errorf("%s: err = %v, want ErrNotFound", name, err)
		}
	}
}

func TestStoreConsumesAnIDOnce(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	store := presentation.NewStore(pool, ttl)
	id, cookies := create(t, store, 0)
	if err := store.Consume(context.Background(), id); err != nil {
		t.Fatalf("Consume: %v", err)
	}
	if err := store.Consume(context.Background(), id); !errors.Is(err, presentation.ErrNotFound) {
		t.Errorf("second Consume = %v, want ErrNotFound", err)
	}
	if _, err := lookup(store, cookies, id); !errors.Is(err, presentation.ErrNotFound) {
		t.Errorf("TransactionID after Consume = %v, want ErrNotFound", err)
	}
}

func TestStoreCapsTheTTL(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	_, cookies := create(t, presentation.NewStore(pool, ttl), time.Minute)
	var left float64
	if err := pool.QueryRow(context.Background(),
		`SELECT extract(epoch FROM expires_at - now())::float8 FROM presentation_sessions`).Scan(&left); err != nil {
		t.Fatalf("read expiry: %v", err)
	}
	// A second of room: the database has its own clock.
	if left > 61 || cookies[0].MaxAge != 60 {
		t.Errorf("lives %vs with a cookie of %ds, want at most a minute", left, cookies[0].MaxAge)
	}
}

func TestStoreCreateResolvesToTransactionID(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	store := presentation.NewStore(pool, ttl)

	id, cookies := create(t, store, 0)
	// The client-facing id is not the verifier transaction id.
	if id == "verifier-tx-1" {
		t.Fatal("client id must not equal the verifier transaction id")
	}

	got, err := lookup(store, cookies, id)
	if err != nil {
		t.Fatalf("TransactionID: %v", err)
	}
	if got != "verifier-tx-1" {
		t.Errorf("transaction id = %q, want verifier-tx-1", got)
	}
}

func TestStoreUnknownIDIsNotFound(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	store := presentation.NewStore(pool, ttl)

	if _, err := store.TransactionID(context.Background(), "never-minted"); !errors.Is(err, presentation.ErrNotFound) {
		t.Errorf("TransactionID err = %v, want ErrNotFound", err)
	}
}

func TestStoreExpiredIDIsNotFoundAndPrunable(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	store := presentation.NewStore(pool, -time.Hour) // already expired on create
	ctx := context.Background()

	id, cookies := create(t, store, 0)

	if _, err := lookup(store, cookies, id); !errors.Is(err, presentation.ErrNotFound) {
		t.Errorf("expired TransactionID err = %v, want ErrNotFound", err)
	}

	deleted, err := store.DeleteExpired(ctx)
	if err != nil {
		t.Fatalf("DeleteExpired: %v", err)
	}
	if deleted != 1 {
		t.Errorf("DeleteExpired removed %d rows, want 1", deleted)
	}
}
