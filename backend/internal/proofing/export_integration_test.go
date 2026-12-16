//go:build integration

package proofing

import (
	"context"
	"testing"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

// The export pages through every request, real and test, oldest first, so
// a request made while the org was in test mode is not lost to it.
func TestListAllPageReadsEveryRequestOldestFirst(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	store := NewRequestStore(pool, audit.NopRecorder{}, newTestCipher(t))
	orgID := makeOrg(t, pool, "acme")
	sam := makeUser(t, pool, "sam@example.org")
	ctx := context.Background()
	running := time.Now().Add(SessionTTL)

	first := createdRequest(t, store, hostedRequestIn(t, orgID, sam, running))
	setTestMode(t, pool, orgID, true)
	second := createdRequest(t, store, hostedRequestIn(t, orgID, sam, running))

	page, err := store.ListAllPage(ctx, orgID, nil, 1)
	if err != nil {
		t.Fatalf("ListAllPage: %v", err)
	}
	assertIDs(t, "first page", page, first.ID)
	page, err = store.ListAllPage(ctx, orgID, &RequestCursor{CreatedAt: page[0].CreatedAt, ID: page[0].ID}, 1)
	if err != nil {
		t.Fatalf("ListAllPage after: %v", err)
	}
	assertIDs(t, "second page", page, second.ID)
}
