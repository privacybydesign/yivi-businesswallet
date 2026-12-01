//go:build integration

package qerds_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/qerds"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/qerdsprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

// TestSelfSendReachesInbox is the regression for the provider_ref collision: a
// message sent to your own digital address loops back with the SAME provider ref
// as the outbound row. A global UNIQUE(provider_ref) silently dropped the inbound
// insert (ON CONFLICT DO NOTHING), leaving the inbox empty even though the sent
// item showed "delivered". Uniqueness must be per (direction, provider_ref).
func TestSelfSendReachesInbox(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
		VALUES ('Acme', 'acme', 'kvk-acme', 'NLNHR.acme', 'acme@qerds.localhost')`); err != nil {
		t.Fatalf("create org: %v", err)
	}
	org, err := organization.NewStore(pool, audit.NopRecorder{}).GetBySlug(ctx, "acme")
	if err != nil {
		t.Fatalf("get org: %v", err)
	}

	store := qerds.NewStore(pool, audit.NopRecorder{})
	const addr = "yivi@qerds.localhost"
	const ref = "stub-selfsend"
	ts := time.Date(2026, 7, 15, 10, 0, 0, 0, time.UTC)

	out, err := store.CreateOutbound(ctx, org.ID, addr, addr, "hello", "world", []qerdsprovider.Attachment{
		{Filename: "filing.pdf", ContentType: "application/pdf", Content: []byte("%PDF-1.4 stub")},
	})
	if err != nil {
		t.Fatalf("CreateOutbound: %v", err)
	}
	if err := store.RecordSent(ctx, out.ID, qerdsprovider.SendReceipt{
		ProviderRef: ref,
		Status:      qerdsprovider.StatusDelivered,
		Evidence: []qerdsprovider.Evidence{
			{Type: qerdsprovider.EvidenceSubmissionAcceptance, ProviderRef: ref, QualifiedTimestamp: ts, Raw: []byte("{}")},
			{Type: qerdsprovider.EvidenceDelivery, ProviderRef: ref, QualifiedTimestamp: ts, Raw: []byte("{}")},
		},
	}); err != nil {
		t.Fatalf("RecordSent: %v", err)
	}

	inbound := qerdsprovider.InboundMessage{
		ProviderRef: ref,
		Sender:      addr,
		Recipient:   addr,
		Subject:     "hello",
		Body:        "world",
		Evidence: []qerdsprovider.Evidence{
			{Type: qerdsprovider.EvidenceDelivery, ProviderRef: ref, QualifiedTimestamp: ts, Raw: []byte("{}")},
		},
	}

	// First intake must store the inbound copy despite sharing the outbound ref.
	first, created, err := store.CreateInbound(ctx, org.ID, inbound)
	if err != nil {
		t.Fatalf("CreateInbound: %v", err)
	}
	if !created {
		t.Fatal("inbound not stored — self-send collided on provider_ref")
	}

	// Repeated intake (poll/webhook retry) must dedupe, but still return the
	// existing row so the inbound consumer can re-run idempotently on re-delivery.
	again, createdAgain, err := store.CreateInbound(ctx, org.ID, inbound)
	if err != nil {
		t.Fatalf("CreateInbound (again): %v", err)
	}
	if createdAgain {
		t.Fatal("duplicate inbound stored — dedupe on (direction, provider_ref) broken")
	}
	if again.ID != first.ID {
		t.Fatalf("dedupe hit returned id %s, want the existing row %s", again.ID, first.ID)
	}
	if again.Body != inbound.Body {
		t.Fatalf("dedupe hit returned empty body %q, want %q — consumer would re-run with no offer", again.Body, inbound.Body)
	}

	messages, err := store.List(ctx, org.ID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	var inboundCount, outboundCount int
	for _, m := range messages {
		switch m.Direction {
		case qerds.DirectionInbound:
			inboundCount++
		case qerds.DirectionOutbound:
			outboundCount++
		}
	}
	if inboundCount != 1 || outboundCount != 1 {
		t.Fatalf("got inbound=%d outbound=%d, want 1 and 1", inboundCount, outboundCount)
	}
}

// TestAttachmentPersistenceAndScoping covers attachment storage: the outbound
// message carries its payload metadata, the bytes are downloadable, and the
// download is scoped to the owning organization.
func TestAttachmentPersistenceAndScoping(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()

	orgID := seedOrg(t, ctx, pool, "acme")
	otherID := seedOrg(t, ctx, pool, "other")

	store := qerds.NewStore(pool, audit.NopRecorder{})
	const addr = "acme@qerds.localhost"
	content := []byte("%PDF-1.4 quarterly filing")
	sum := sha256.Sum256(content)
	wantHash := hex.EncodeToString(sum[:])

	out, err := store.CreateOutbound(ctx, orgID, addr, "bob@qerds.localhost", "filing", "see attached", []qerdsprovider.Attachment{
		{Filename: "filing.pdf", ContentType: "application/pdf", Content: content},
	})
	if err != nil {
		t.Fatalf("CreateOutbound: %v", err)
	}

	detail, err := store.GetWithEvidence(ctx, orgID, out.ID)
	if err != nil {
		t.Fatalf("GetWithEvidence: %v", err)
	}
	if len(detail.Attachments) != 1 {
		t.Fatalf("attachments = %d, want 1", len(detail.Attachments))
	}
	att := detail.Attachments[0]
	if att.Filename != "filing.pdf" || att.ContentType != "application/pdf" {
		t.Errorf("attachment metadata = %+v", att)
	}
	if att.ContentHash != wantHash {
		t.Errorf("content hash = %q, want %q", att.ContentHash, wantHash)
	}
	if att.SizeBytes != int64(len(content)) {
		t.Errorf("size = %d, want %d", att.SizeBytes, len(content))
	}

	got, err := store.GetAttachmentContent(ctx, orgID, out.ID, att.ID)
	if err != nil {
		t.Fatalf("GetAttachmentContent: %v", err)
	}
	if !bytes.Equal(got.Content, content) {
		t.Errorf("downloaded content mismatch")
	}
	if got.Filename != "filing.pdf" || got.ContentType != "application/pdf" {
		t.Errorf("download metadata = %+v", got)
	}

	// Another organization must not be able to read the payload by id.
	if _, err := store.GetAttachmentContent(ctx, otherID, out.ID, att.ID); !errors.Is(err, qerds.ErrAttachmentNotFound) {
		t.Fatalf("cross-org download err = %v, want ErrAttachmentNotFound", err)
	}

	// An unknown attachment id is a not-found, not a server error.
	if _, err := store.GetAttachmentContent(ctx, orgID, out.ID, uuid.New()); !errors.Is(err, qerds.ErrAttachmentNotFound) {
		t.Fatalf("unknown attachment err = %v, want ErrAttachmentNotFound", err)
	}
}

func TestMarkReadCountsOnlyUnopenedInbound(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
		VALUES ('Acme', 'acme', 'kvk-acme', 'NLNHR.acme', 'acme@qerds.localhost')`); err != nil {
		t.Fatalf("create org: %v", err)
	}
	org, err := organization.NewStore(pool, audit.NopRecorder{}).GetBySlug(ctx, "acme")
	if err != nil {
		t.Fatalf("get org: %v", err)
	}
	store := qerds.NewStore(pool, audit.NopRecorder{})

	out, err := store.CreateOutbound(ctx, org.ID, "acme@qerds.localhost", "other@qerds.localhost", "out", "", nil)
	if err != nil {
		t.Fatalf("CreateOutbound: %v", err)
	}
	var inbound []qerds.Message
	for _, ref := range []string{"stub-in-1", "stub-in-2"} {
		m, _, err := store.CreateInbound(ctx, org.ID, qerdsprovider.InboundMessage{
			ProviderRef: ref, Sender: "other@qerds.localhost", Recipient: "acme@qerds.localhost", Subject: ref,
		})
		if err != nil {
			t.Fatalf("CreateInbound: %v", err)
		}
		inbound = append(inbound, m)
	}

	wantUnread := func(want int) {
		t.Helper()
		got, err := store.CountUnread(ctx, org.ID)
		if err != nil {
			t.Fatalf("CountUnread: %v", err)
		}
		if got != want {
			t.Fatalf("unread = %d, want %d", got, want)
		}
	}
	wantUnread(2)

	for _, tc := range []struct {
		name string
		id   uuid.UUID
		want bool
	}{
		{"inbound", inbound[0].ID, true},
		{"inbound again", inbound[0].ID, false},
		{"outbound", out.ID, false},
	} {
		moved, err := store.MarkRead(ctx, org.ID, tc.id)
		if err != nil {
			t.Fatalf("MarkRead %s: %v", tc.name, err)
		}
		if moved != tc.want {
			t.Fatalf("MarkRead %s moved = %v, want %v", tc.name, moved, tc.want)
		}
	}
	wantUnread(1)

	if moved, err := store.MarkRead(ctx, uuid.New(), inbound[1].ID); err != nil || moved {
		t.Fatalf("MarkRead from another org = %v, %v; want untouched", moved, err)
	}
	wantUnread(1)
}

// Two companies reach each other by ebcore id alone: A sends from its default,
// the ebcore address of its KVK number, to B's, and B's poll finds it from A's.
func TestSendAndReceiveByEbcoreID(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()
	store := qerds.NewStore(pool, audit.NopRecorder{})
	svc := qerds.NewService(store, store, qerdsprovider.NewStubProvider())

	company := func(slug, kvk string) (uuid.UUID, string) {
		t.Helper()
		orgID := seedOrg(t, ctx, pool, slug)
		if _, err := store.ProvisionAddress(ctx, orgID, slug+"@qerds.localhost", false, ""); err != nil {
			t.Fatal(err)
		}
		ebcore := "ebcore:iso6523:0106:" + kvk
		if _, err := store.ProvisionAddress(ctx, orgID, ebcore, true, ""); err != nil {
			t.Fatal(err)
		}
		return orgID, ebcore
	}
	orgA, ebcoreA := company("acme", "12345678")
	orgB, ebcoreB := company("other", "87654321")

	if _, err := svc.Send(ctx, orgA, "", ebcoreB, "hello", "world", nil); err != nil {
		t.Fatalf("Send to %s: %v", ebcoreB, err)
	}
	if received, err := svc.Poll(ctx, orgB); err != nil || received != 1 {
		t.Fatalf("B's poll = %d, %v; want the message", received, err)
	}
	inbox, err := store.List(ctx, orgB)
	if err != nil {
		t.Fatal(err)
	}
	if len(inbox) != 1 || inbox[0].SenderAddress != ebcoreA || inbox[0].RecipientAddress != ebcoreB {
		t.Fatalf("B's inbox = %+v; want the message from %s to %s", inbox, ebcoreA, ebcoreB)
	}
}

// As WE BUILD's CS-15 asks, an org with an ebcore address sends from it alone,
// and it stays the default; an org without one still sends from any address.
func TestEbcoreAddressIsTheOnlySender(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()
	store := qerds.NewStore(pool, audit.NopRecorder{})
	svc := qerds.NewService(store, store, qerdsprovider.NewStubProvider())

	orgID := seedOrg(t, ctx, pool, "acme")
	slugAddr, err := store.ProvisionAddress(ctx, orgID, "acme@qerds.localhost", true, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveSender(ctx, orgID, slugAddr.Address); err != nil {
		t.Fatalf("no ebcore address yet: sender %s refused: %v", slugAddr.Address, err)
	}
	if _, err := store.ProvisionAddress(ctx, orgID, "ebcore:iso6523:0106:12345678", false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveSender(ctx, orgID, slugAddr.Address); !errors.Is(err, qerds.ErrSenderNotRegistered) {
		t.Fatalf("sender %s beside an ebcore address: %v, want ErrSenderNotRegistered", slugAddr.Address, err)
	}

	ebcore, err := store.ProvisionAddress(ctx, orgID, "ebcore:iso6523:0106:12345678", false, "")
	if err == nil {
		t.Fatalf("the same ebcore address provisioned twice: %+v", ebcore)
	}
	list, err := store.ListAddresses(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	var ebcoreID uuid.UUID
	for _, a := range list {
		if qerds.IsEbcoreAddress(a.Address) {
			ebcoreID = a.ID
		}
	}
	if _, err := store.SetDefaultAddress(ctx, orgID, ebcoreID); err != nil {
		t.Fatalf("make the ebcore address the default: %v", err)
	}
	if _, err := store.SetDefaultAddress(ctx, orgID, slugAddr.ID); !errors.Is(err, qerds.ErrDefaultRegistered) {
		t.Fatalf("slug address made the default over the ebcore one: %v, want ErrDefaultRegistered", err)
	}
}

// An org known by its ebcore id is reached under it: a message or a new
// contact at one of its old addresses, also one it deleted, goes to the id,
// and saved contacts move to it once it holds one.
func TestOldAddressesLeadToTheEbcoreID(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()
	store := qerds.NewStore(pool, audit.NopRecorder{})
	svc := qerds.NewService(store, store, qerdsprovider.NewStubProvider())

	sender := seedOrg(t, ctx, pool, "acme")
	if _, err := store.ProvisionAddress(ctx, sender, "acme@qerds.localhost", true, ""); err != nil {
		t.Fatal(err)
	}
	other := seedOrg(t, ctx, pool, "other")
	old, err := store.ProvisionAddress(ctx, other, "other@qerds.localhost", true, "")
	if err != nil {
		t.Fatal(err)
	}
	saved, err := store.CreateContact(ctx, sender, qerds.Contact{Name: "Other", Address: old.Address})
	if err != nil {
		t.Fatal(err)
	}
	const ebcore = "ebcore:iso6523:0106:87654321"
	if _, err := store.ProvisionAddress(ctx, other, ebcore, true, ""); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteAddress(ctx, other, old.ID); err != nil {
		t.Fatalf("delete the old address: %v", err)
	}
	if err := qerds.RepointContacts(ctx, pool, other); err != nil {
		t.Fatal(err)
	}

	contacts, err := store.ListContacts(ctx, sender)
	if err != nil {
		t.Fatal(err)
	}
	if len(contacts) != 1 || contacts[0].ID != saved.ID || contacts[0].Address != ebcore {
		t.Fatalf("contacts = %+v, want the saved one moved to %s", contacts, ebcore)
	}
	if _, err := store.CreateContact(ctx, sender, qerds.Contact{Name: "Again", Address: old.Address}); !errors.Is(err, qerds.ErrContactAddressTaken) {
		t.Fatalf("a new contact at the deleted address: %v, want it saved under the ebcore id (taken)", err)
	}

	msg, err := svc.Send(ctx, sender, "", old.Address, "hello", "world", nil)
	if err != nil {
		t.Fatalf("Send to the deleted address: %v", err)
	}
	if msg.RecipientAddress != ebcore {
		t.Fatalf("recipient = %q, want %s", msg.RecipientAddress, ebcore)
	}
}
