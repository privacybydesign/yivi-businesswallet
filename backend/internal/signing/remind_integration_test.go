//go:build integration

package signing

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/signingprovider"
)

// These cover the requester's side of a request they do not sign themselves: they
// can find it, see how far it is, and remind the signers it is waiting on.

type fixedMail bool

func (m fixedMail) MailConfigured(context.Context, uuid.UUID) (bool, error) { return bool(m), nil }

// requesterFixture is an org with a requester (Rita, not an admin), a member
// signer (Alice) and an uninvolved member (Bob).
type requesterFixture struct {
	svc      *Service
	store    *Store
	notifier *capturingNotifier
	orgID    uuid.UUID
	rita     uuid.UUID
	alice    uuid.UUID
	bob      uuid.UUID
	pdf      []byte
}

func newRequesterFixture(t *testing.T) requesterFixture {
	t.Helper()
	store, pool := newStore(t)
	f := requesterFixture{store: store, notifier: &capturingNotifier{}}
	f.orgID = makeOrg(t, pool, "acme")
	f.rita = makeUser(t, pool, "rita@acme.example")
	f.alice = makeUser(t, pool, "alice@acme.example")
	f.bob = makeUser(t, pool, "bob@acme.example")

	stub, err := signingprovider.NewStubProvider()
	if err != nil {
		t.Fatalf("stub provider: %v", err)
	}
	f.svc = NewService(store, stub, stubConnection{},
		stubMembers{members: []OrgMember{
			{UserID: f.rita, Name: "Rita", Email: "rita@acme.example"},
			{UserID: f.alice, Name: "Alice", Email: "alice@acme.example"},
			{UserID: f.bob, Name: "Bob", Email: "bob@acme.example"},
		}},
		stubOrgs{}, nil, f.notifier,
		"https://wallet.example.org/api/v1/signing/callback", "https://wallet.example.org", "")

	f.pdf, err = os.ReadFile("testdata/sample.pdf")
	if err != nil {
		t.Fatalf("read sample pdf: %v", err)
	}
	return f
}

// create makes a parallel request by Rita for Alice and an external signee.
func (f requesterFixture) create(t *testing.T) uuid.UUID {
	t.Helper()
	id, err := f.svc.CreateRequest(context.Background(), f.orgID, f.rita, "acme", "Contract.pdf", f.pdf, []SignerInput{
		{Kind: KindInternal, UserID: f.alice},
		{Kind: KindExternal, Email: "outsider@example.org", Name: "Outsider"},
	}, ModeParallel, RecipientInput{Channel: ChannelNone})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	return id
}

func requestIDs(reqs []Request) []uuid.UUID {
	out := make([]uuid.UUID, len(reqs))
	for i, r := range reqs {
		out[i] = r.ID
	}
	return out
}

// The bug this pins: a member who made a request they do not sign had no list it
// appeared in, so they could not see whether it was signed.
func TestListRequestsShowsAMemberTheRequestsTheyMadeOrSign(t *testing.T) {
	f := newRequesterFixture(t)
	ctx := context.Background()
	id := f.create(t)

	for name, userID := range map[string]uuid.UUID{"the requester": f.rita, "a signer": f.alice} {
		reqs, _, err := f.svc.ListRequests(ctx, f.orgID, userID, false, "", 0)
		if err != nil {
			t.Fatalf("ListRequests as %s: %v", name, err)
		}
		if got := requestIDs(reqs); len(got) != 1 || got[0] != id {
			t.Errorf("%s sees %v, want the request", name, got)
		}
	}

	reqs, _, err := f.svc.ListRequests(ctx, f.orgID, f.bob, false, "", 0)
	if err != nil {
		t.Fatalf("ListRequests as an uninvolved member: %v", err)
	}
	if len(reqs) != 0 {
		t.Errorf("an uninvolved member sees %v, want nothing", requestIDs(reqs))
	}

	reqs, _, err = f.svc.ListRequests(ctx, f.orgID, f.bob, true, "", 0)
	if err != nil {
		t.Fatalf("ListRequests as an admin: %v", err)
	}
	if len(reqs) != 1 || !reqs[0].CanRemind {
		t.Errorf("an admin sees %d requests (canRemind %t), want the one, remindable", len(reqs), len(reqs) == 1 && reqs[0].CanRemind)
	}
}

func TestListRequestsInvolvingPagesWithACursor(t *testing.T) {
	f := newRequesterFixture(t)
	ctx := context.Background()
	first, second := f.create(t), f.create(t)

	page, next, err := f.svc.ListRequests(ctx, f.orgID, f.rita, false, "", 1)
	if err != nil {
		t.Fatalf("first page: %v", err)
	}
	if len(page) != 1 || page[0].ID != second || next == "" {
		t.Fatalf("first page = %v (next %q), want the newest request and a cursor", requestIDs(page), next)
	}
	page, next, err = f.svc.ListRequests(ctx, f.orgID, f.rita, false, next, 1)
	if err != nil {
		t.Fatalf("second page: %v", err)
	}
	if len(page) != 1 || page[0].ID != first || next != "" {
		t.Fatalf("second page = %v (next %q), want the older request and no cursor", requestIDs(page), next)
	}
}

func TestRequesterRemindsTheSignersBeingWaitedOn(t *testing.T) {
	f := newRequesterFixture(t)
	ctx := context.Background()
	id := f.create(t)
	if len(f.notifier.members) != 1 || len(f.notifier.tokens) != 1 {
		t.Fatalf("create notified %d members and %d external signees, want 1 and 1", len(f.notifier.members), len(f.notifier.tokens))
	}
	firstLink := f.notifier.tokens[0]

	reminded, err := f.svc.RemindSigners(ctx, f.orgID, f.rita, false, "acme", id)
	if err != nil {
		t.Fatalf("RemindSigners: %v", err)
	}
	if reminded.Sent != 2 || reminded.Failed != 0 {
		t.Fatalf("reminded = %+v, want both signers mailed", reminded)
	}
	if len(f.notifier.members) != 2 || f.notifier.members[1] != "alice@acme.example" {
		t.Errorf("member notices = %v, want Alice mailed again", f.notifier.members)
	}
	if len(f.notifier.tokens) != 2 {
		t.Fatalf("external notices = %d, want the signee mailed again", len(f.notifier.tokens))
	}

	// The reminder's link is the one that works now.
	if _, err := f.svc.ExternalView(ctx, f.notifier.tokens[1]); err != nil {
		t.Errorf("the reminder's signing link does not open: %v", err)
	}
	if _, err := f.svc.ExternalView(ctx, firstLink); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("the replaced signing link: err = %v, want ErrInvalidToken", err)
	}

	req, err := f.svc.GetRequest(ctx, f.orgID, f.rita, id, false)
	if err != nil {
		t.Fatalf("GetRequest: %v", err)
	}
	for _, sg := range req.Signers {
		if sg.LastRemindedAt == nil {
			t.Errorf("signer %s carries no reminder time", sg.Email)
		}
	}

	// Straight away again: everyone was only just reminded.
	if _, err := f.svc.RemindSigners(ctx, f.orgID, f.rita, false, "acme", id); !errors.Is(err, ErrReminderTooSoon) {
		t.Fatalf("an immediate second reminder: err = %v, want ErrReminderTooSoon", err)
	}
	if len(f.notifier.members) != 2 {
		t.Errorf("a refused reminder still mailed: %v", f.notifier.members)
	}
}

func TestRemindSignersIsForTheRequesterOrAnAdmin(t *testing.T) {
	f := newRequesterFixture(t)
	ctx := context.Background()
	id := f.create(t)

	if _, err := f.svc.RemindSigners(ctx, f.orgID, f.alice, false, "acme", id); !errors.Is(err, ErrNotRequester) {
		t.Errorf("a signer reminding: err = %v, want ErrNotRequester", err)
	}
	if _, err := f.svc.RemindSigners(ctx, f.orgID, f.bob, false, "acme", id); !errors.Is(err, ErrNotFound) {
		t.Errorf("an uninvolved member reminding: err = %v, want ErrNotFound", err)
	}
	if reminded, err := f.svc.RemindSigners(ctx, f.orgID, f.bob, true, "acme", id); err != nil || reminded.Sent != 2 {
		t.Errorf("an admin reminding: %+v, %v; want both signers mailed", reminded, err)
	}
}

func TestRemindSignersOfADeclinedRequestHasNobodyToRemind(t *testing.T) {
	f := newRequesterFixture(t)
	ctx := context.Background()
	id := f.create(t)
	if err := f.svc.DeclineSign(ctx, f.orgID, f.alice, id, ""); err != nil {
		t.Fatalf("DeclineSign: %v", err)
	}
	if _, err := f.svc.RemindSigners(ctx, f.orgID, f.rita, false, "acme", id); !errors.Is(err, ErrNothingToRemind) {
		t.Fatalf("err = %v, want ErrNothingToRemind", err)
	}
}

// A request whose signers are told by mail is refused while the organisation
// cannot send any: it would be made, and nobody would ever hear of it.
func TestCreateRequestNeedsMailToBeConfigured(t *testing.T) {
	f := newRequesterFixture(t)
	ctx := context.Background()
	f.svc.RequireMail(fixedMail(false))

	_, err := f.svc.CreateRequest(ctx, f.orgID, f.rita, "acme", "Contract.pdf", f.pdf, []SignerInput{
		{Kind: KindInternal, UserID: f.alice},
	}, ModeParallel, RecipientInput{Channel: ChannelNone})
	if !errors.Is(err, ErrMailNotConfigured) {
		t.Fatalf("CreateRequest without mail: err = %v, want ErrMailNotConfigured", err)
	}
	if reqs, _, err := f.svc.ListRequests(ctx, f.orgID, f.rita, false, "", 0); err != nil || len(reqs) != 0 {
		t.Fatalf("the refused request was stored: %v, %v", requestIDs(reqs), err)
	}

	f.svc.RequireMail(fixedMail(true))
	if f.create(t) == uuid.Nil {
		t.Fatal("CreateRequest with mail configured returned no id")
	}
}

// The signing date is a placement kind of its own, which the table has to accept
// and hand back as it was placed.
func TestCreateRequestPersistsASigningDatePlacement(t *testing.T) {
	store, pool := newStore(t)
	ctx := context.Background()
	orgID := makeOrg(t, pool, "acme")
	alice := makeUser(t, pool, "alice@acme.example")

	date := Placement{Kind: PlacementDateTime, Page: 1, X: 300, Y: 80, Width: 140, Height: 20}
	id, _, err := store.CreateRequest(ctx, orgID, alice, "Contract.pdf", []byte(samplePDF), ModeParallel,
		[]SignerInput{{Kind: KindInternal, UserID: alice, Order: 1, Placements: []Placement{
			{Kind: PlacementSignature, Page: 1, X: 60, Y: 80, Width: 180, Height: 60},
			date,
		}}}, RecipientInput{Channel: ChannelNone})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	req, err := store.GetRequest(ctx, orgID, id)
	if err != nil {
		t.Fatalf("GetRequest: %v", err)
	}
	got := datePlacement(req.Signers[0].Placements)
	if got == nil || *got != date {
		t.Fatalf("the signing date came back as %+v, want %+v", got, date)
	}

	// One per signer is the table's rule too, not only the service's.
	_, _, err = store.CreateRequest(ctx, orgID, alice, "Contract.pdf", []byte(samplePDF), ModeParallel,
		[]SignerInput{{Kind: KindInternal, UserID: alice, Order: 1, Placements: []Placement{
			date,
			{Kind: PlacementDate, Page: 1, X: 300, Y: 120, Width: 140, Height: 20},
		}}}, RecipientInput{Channel: ChannelNone})
	if err == nil {
		t.Fatal("a signer with two signing dates was stored")
	}
}

// failingExternalMail stands in for an SMTP server that refuses the external
// signee's mail once the request exists.
type failingExternalMail struct {
	*capturingNotifier
	fail bool
}

func (m *failingExternalMail) NotifyExternalSignatureRequested(ctx context.Context, orgID uuid.UUID, email, doc, token string) error {
	if m.fail {
		return errors.New("smtp: relay refused")
	}
	return m.capturingNotifier.NotifyExternalSignatureRequested(ctx, orgID, email, doc, token)
}

// A reminder mints the external signee a new link before it is mailed. When that
// mail fails they never see the new link, so the one they have must keep working.
func TestAFailedReminderLeavesTheExternalSigneeTheirLink(t *testing.T) {
	f := newRequesterFixture(t)
	ctx := context.Background()
	mail := &failingExternalMail{capturingNotifier: f.notifier}
	f.svc.notifier = mail
	id := f.create(t)
	link := f.notifier.tokens[0]

	mail.fail = true
	reminded, err := f.svc.RemindSigners(ctx, f.orgID, f.rita, false, "acme", id)
	if err != nil {
		t.Fatalf("RemindSigners: %v", err)
	}
	if reminded.Sent != 1 || reminded.Failed != 1 {
		t.Fatalf("reminded = %+v, want the member mailed and the external signee failed", reminded)
	}
	if _, err := f.svc.ExternalView(ctx, link); err != nil {
		t.Errorf("the signee's link after a reminder that never reached them: %v", err)
	}
}
