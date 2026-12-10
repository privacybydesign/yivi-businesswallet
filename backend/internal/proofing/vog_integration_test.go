//go:build integration

package proofing

import (
	"context"
	"slices"
	"testing"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/vog"
)

func TestFlowVOGSaveAudit(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	store := NewFlowVOGStore(pool, audit.NewDBRecorder())
	orgID := makeOrg(t, pool, "acme")
	ctx := context.Background()

	if mode, err := store.Get(ctx, orgID, "f1"); err != nil || mode != VOGOff {
		t.Errorf("Get unset = %q, %v; want off", mode, err)
	}
	for range 2 {
		if _, err := store.Save(ctx, orgID, "f1", VOGRequired); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	all, err := store.All(ctx, orgID)
	if err != nil || len(all) != 1 || all["f1"] != VOGRequired {
		t.Errorf("All = %v, %v; want f1 required", all, err)
	}
	if n := auditCount(t, pool, audit.IdentityProofingFlowVOGConfigured); n != 1 {
		t.Errorf("audited %d times, want once: saving the same mode changes nothing", n)
	}
}

// A kept VOG is sealed, read back on the request, kept once, and gone after
// a purge, which the purged check holds the row to.
func TestVOGSealedTillPurge(t *testing.T) {
	f := newSealedFixture(t, EventSessionPurged)
	pool, requests, orgID, in := f.pool, f.requests, f.orgID, f.in
	ctx := context.Background()
	in.VOG = VOGRequired
	req := approvedRequest(t, requests, in, "s1")
	if req.VOG != VOGRequired {
		t.Errorf("stored vog mode = %q, want required", req.VOG)
	}

	notGenuine := vog.ResponseCode(1)
	if err := requests.RecordVOGRejected(ctx, req, VOGReasonNotAuthentic, &notGenuine); err != nil {
		t.Fatalf("RecordVOGRejected: %v", err)
	}
	kept := VOG{IssueDate: "2026-11-20", AspectCodes: []string{"11", "12"}, ProfileCodes: []string{"45"}}
	if added, err := requests.AddVOG(ctx, req, kept); err != nil || !added {
		t.Fatalf("AddVOG = %v, %v; want added", added, err)
	}
	if added, err := requests.AddVOG(ctx, req, kept); err != nil || added {
		t.Errorf("AddVOG again = %v, %v; want refused", added, err)
	}
	got, err := requests.Get(ctx, orgID, req.ID)
	if err != nil || got.SubjectVOG == nil || got.SubjectVOG.IssueDate != kept.IssueDate ||
		!slices.Equal(got.SubjectVOG.AspectCodes, kept.AspectCodes) || got.VOGAddedAt == nil {
		t.Fatalf("Get = %+v, %v; want the VOG", got.SubjectVOG, err)
	}
	var plain bool
	if err := pool.QueryRow(ctx, `SELECT position('2026-11-20' in encode(vog_ciphertext, 'escape')) > 0
		FROM identity_proofing_requests WHERE id = $1`, req.ID).Scan(&plain); err != nil || plain {
		t.Errorf("VOG stored in the clear (%v)", err)
	}
	if auditCount(t, pool, audit.IdentityProofingVOGAdded) != 1 || auditCount(t, pool, audit.IdentityProofingVOGRejected) != 1 {
		t.Error("want one vog_added and one vog_rejected event")
	}

	if err := requests.Purge(ctx, got, nil); err != nil {
		t.Fatalf("Purge: %v", err)
	}
	purged, err := requests.Get(ctx, orgID, req.ID)
	if err != nil || purged.SubjectVOG != nil {
		t.Errorf("after purge VOG = %+v, %v; want none", purged.SubjectVOG, err)
	}
}
