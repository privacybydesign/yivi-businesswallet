package qerds

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/qerdsprovider"
)

// multiOrgStore is a fakeStore variant holding several orgs' addresses, so
// PollAll's deployment-wide sweep and its per-message attribution can be
// exercised without a database.
type multiOrgStore struct {
	*fakeStore
	addresses []Address
}

func newMultiOrgStore(addrs ...Address) *multiOrgStore {
	return &multiOrgStore{fakeStore: newFakeStore(""), addresses: addrs}
}

func (m *multiOrgStore) AllAddresses(_ context.Context) ([]Address, error) {
	return m.addresses, nil
}

func (m *multiOrgStore) ListAddresses(_ context.Context, orgID uuid.UUID) ([]Address, error) {
	owned := []Address{}
	for _, a := range m.addresses {
		if a.OrganizationID == orgID {
			owned = append(owned, a)
		}
	}
	return owned, nil
}

// Folds case, like the real store's lower(address) = lower($1).
func (m *multiOrgStore) OrgByAddress(_ context.Context, address string) (uuid.UUID, error) {
	for _, a := range m.addresses {
		if strings.EqualFold(a.Address, address) {
			return a.OrganizationID, nil
		}
	}
	return uuid.Nil, ErrAddressNotFound
}

// scriptedProvider returns canned inbound per polled address and can fail for one.
type scriptedProvider struct {
	inbound  map[string][]qerdsprovider.InboundMessage
	failFor  string
	fetched  []string
	drained  map[string]bool
	sendCall int
}

func (p *scriptedProvider) Send(context.Context, qerdsprovider.OutboundMessage) (qerdsprovider.SendReceipt, error) {
	p.sendCall++
	return qerdsprovider.SendReceipt{}, nil
}

func (p *scriptedProvider) ResolveAddress(_ context.Context, id string) (qerdsprovider.Address, error) {
	return qerdsprovider.Address(id), nil
}

func (p *scriptedProvider) Fetch(_ context.Context, addr qerdsprovider.Address) ([]qerdsprovider.InboundMessage, error) {
	a := string(addr)
	p.fetched = append(p.fetched, a)
	if a == p.failFor {
		return nil, errors.New("access point unreachable")
	}
	if p.drained == nil {
		p.drained = map[string]bool{}
	}
	if p.drained[a] {
		return nil, nil // retrieveMessage consumes; a second poll sees nothing
	}
	p.drained[a] = true
	return p.inbound[a], nil
}

// recordingConsumer captures what the inbound consumer was told.
type recordingConsumer struct {
	calls []Inbound
}

func (c *recordingConsumer) OnInboundMessage(_ context.Context, in Inbound) error {
	c.calls = append(c.calls, in)
	return nil
}

func TestPollAllSweepsEveryOrgAndThreadsSender(t *testing.T) {
	orgA, orgB := uuid.New(), uuid.New()
	store := newMultiOrgStore(
		Address{ID: uuid.New(), OrganizationID: orgA, Address: "acme@qerds.localhost", IsDefault: true},
		Address{ID: uuid.New(), OrganizationID: orgB, Address: "globex@qerds.localhost", IsDefault: true},
	)
	prov := &scriptedProvider{inbound: map[string][]qerdsprovider.InboundMessage{
		"acme@qerds.localhost": {{
			ProviderRef: "ref-acme", FromParty: "verid-qerds", Sender: "verid@partners.test",
			Recipient: "acme@qerds.localhost", Body: "offer for acme",
		}},
		"globex@qerds.localhost": {{
			ProviderRef: "ref-globex", FromParty: "verid-qerds", Sender: "verid@partners.test",
			Recipient: "globex@qerds.localhost", Body: "offer for globex",
		}},
	}}
	consumer := &recordingConsumer{}
	svc := NewService(store, store, prov)
	svc.SetInboundConsumer(consumer)

	got, err := svc.PollAll(context.Background())
	if err != nil {
		t.Fatalf("PollAll: %v", err)
	}
	if got != 2 {
		t.Fatalf("received = %d, want 2 (one per org)", got)
	}
	if len(prov.fetched) != 2 {
		t.Fatalf("fetched %v, want one Fetch per provisioned address", prov.fetched)
	}
	if len(consumer.calls) != 2 {
		t.Fatalf("consumer calls = %d, want 2", len(consumer.calls))
	}

	// Each org must get its own message, and both sender identities must reach the
	// consumer — the trust gate is useless if it always sees "".
	byOrg := map[uuid.UUID]string{}
	for _, c := range consumer.calls {
		byOrg[c.OrgID] = c.Body
		if c.Sender != "verid@partners.test" {
			t.Errorf("consumer sender = %q, want the originalSender", c.Sender)
		}
		if c.FromParty != "verid-qerds" {
			t.Errorf("consumer fromParty = %q, want the verified ebMS3 From party", c.FromParty)
		}
	}
	if byOrg[orgA] != "offer for acme" || byOrg[orgB] != "offer for globex" {
		t.Errorf("messages misattributed across orgs: %v", byOrg)
	}

	// Idempotent: the queue is drained, so a second sweep stores nothing new.
	again, err := svc.PollAll(context.Background())
	if err != nil {
		t.Fatalf("second PollAll: %v", err)
	}
	if again != 0 {
		t.Errorf("second sweep received = %d, want 0", again)
	}
}

// One unreachable address must not stop the sweep: otherwise a single org's
// broken address silently stops every other org from receiving.
func TestPollAllContinuesPastAFailingAddress(t *testing.T) {
	orgA, orgB := uuid.New(), uuid.New()
	store := newMultiOrgStore(
		Address{ID: uuid.New(), OrganizationID: orgA, Address: "broken@qerds.localhost"},
		Address{ID: uuid.New(), OrganizationID: orgB, Address: "globex@qerds.localhost"},
	)
	prov := &scriptedProvider{
		failFor: "broken@qerds.localhost",
		inbound: map[string][]qerdsprovider.InboundMessage{
			"globex@qerds.localhost": {{
				ProviderRef: "ref-globex", Sender: "verid@partners.test",
				Recipient: "globex@qerds.localhost", Body: "offer for globex",
			}},
		},
	}
	svc := NewService(store, store, prov)

	got, err := svc.PollAll(context.Background())
	if err == nil {
		t.Error("expected the failing address to be reported in the returned error")
	}
	if got != 1 {
		t.Fatalf("received = %d, want 1 — the healthy address must still be drained", got)
	}
	if len(prov.fetched) != 2 {
		t.Errorf("fetched %v, want the sweep to continue past the failure", prov.fetched)
	}
}

// The WS-plugin queue is shared across the access point, so a provider may hand
// back a message whose finalRecipient is a different org. It must be filed under
// the org that owns that address, not the one we happened to be polling.
func TestPollAllAttributesByFinalRecipient(t *testing.T) {
	orgA, orgB := uuid.New(), uuid.New()
	store := newMultiOrgStore(
		Address{ID: uuid.New(), OrganizationID: orgA, Address: "acme@qerds.localhost"},
		Address{ID: uuid.New(), OrganizationID: orgB, Address: "globex@qerds.localhost"},
	)
	prov := &scriptedProvider{inbound: map[string][]qerdsprovider.InboundMessage{
		// Polling acme's address yields a message addressed to globex.
		"acme@qerds.localhost": {{
			ProviderRef: "ref-strayed", Sender: "verid@partners.test",
			Recipient: "globex@qerds.localhost", Body: "offer for globex",
		}},
	}}
	consumer := &recordingConsumer{}
	svc := NewService(store, store, prov)
	svc.SetInboundConsumer(consumer)

	if _, err := svc.PollAll(context.Background()); err != nil {
		t.Fatalf("PollAll: %v", err)
	}
	if len(consumer.calls) != 1 {
		t.Fatalf("consumer calls = %d, want 1", len(consumer.calls))
	}
	if consumer.calls[0].OrgID != orgB {
		t.Errorf("message filed under the polled org, not its finalRecipient owner")
	}
}

// A message for an address no org owns must be skipped, not filed under the
// polling org — that would hand one org another party's credential offer. The
// sweep still reports the drop: retrieveMessage has already consumed the
// message, so nothing will offer it again.
func TestPollAllSkipsUnknownRecipient(t *testing.T) {
	orgA := uuid.New()
	store := newMultiOrgStore(
		Address{ID: uuid.New(), OrganizationID: orgA, Address: "acme@qerds.localhost"},
	)
	prov := &scriptedProvider{inbound: map[string][]qerdsprovider.InboundMessage{
		"acme@qerds.localhost": {{
			ProviderRef: "ref-unknown", Sender: "verid@partners.test",
			Recipient: "nobody@qerds.localhost", Body: "offer for nobody",
		}},
	}}
	consumer := &recordingConsumer{}
	svc := NewService(store, store, prov)
	svc.SetInboundConsumer(consumer)

	got, err := svc.PollAll(context.Background())
	if err == nil {
		t.Error("PollAll returned no error for a dropped message")
	}
	if got != 0 {
		t.Errorf("received = %d, want 0 for an unowned recipient", got)
	}
	if len(consumer.calls) != 0 {
		t.Errorf("consumer was notified for an unowned recipient")
	}
}

// Domibus filters listPendingMessages on finalRecipient case-insensitively, so a
// sender that varies the case of an address we own still lands in that address's
// pending list. Attribution must fold too: an exact compare would send this down
// the unknown-recipient path and lose a message retrieveMessage has already
// consumed.
func TestPollAllAttributesRecipientCaseInsensitively(t *testing.T) {
	orgA := uuid.New()
	store := newMultiOrgStore(
		Address{ID: uuid.New(), OrganizationID: orgA, Address: "acme@qerds.localhost"},
	)
	prov := &scriptedProvider{inbound: map[string][]qerdsprovider.InboundMessage{
		"acme@qerds.localhost": {{
			ProviderRef: "ref-cased", Sender: "verid@partners.test",
			Recipient: "Acme@QERDS.localhost", Body: "offer for acme",
		}},
	}}
	consumer := &recordingConsumer{}
	svc := NewService(store, store, prov)
	svc.SetInboundConsumer(consumer)

	got, err := svc.PollAll(context.Background())
	if err != nil {
		t.Fatalf("PollAll: %v", err)
	}
	if got != 1 {
		t.Fatalf("received = %d, want 1", got)
	}
	if len(consumer.calls) != 1 {
		t.Fatalf("consumer calls = %d, want 1", len(consumer.calls))
	}
	if consumer.calls[0].OrgID != orgA {
		t.Errorf("orgID = %s, want %s", consumer.calls[0].OrgID, orgA)
	}
}

// The console's Poll reads the same shared WS-plugin queue as the sweep, so it
// needs the same finalRecipient attribution: a strayed message must land in the
// owning org's inbox, not the polling org's. It must also not be counted as
// received for the org that asked — it cannot see it.
func TestPollAttributesByFinalRecipient(t *testing.T) {
	orgA, orgB := uuid.New(), uuid.New()
	store := newMultiOrgStore(
		Address{ID: uuid.New(), OrganizationID: orgA, Address: "acme@qerds.localhost", IsDefault: true},
		Address{ID: uuid.New(), OrganizationID: orgB, Address: "globex@qerds.localhost"},
	)
	prov := &scriptedProvider{inbound: map[string][]qerdsprovider.InboundMessage{
		"acme@qerds.localhost": {{
			ProviderRef: "ref-strayed", FromParty: "verid-qerds", Sender: "verid@partners.test",
			Recipient: "globex@qerds.localhost", Body: "offer for globex",
		}},
	}}
	consumer := &recordingConsumer{}
	svc := NewService(store, store, prov)
	svc.SetInboundConsumer(consumer)

	got, err := svc.Poll(context.Background(), orgA)
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if got != 0 {
		t.Errorf("received = %d, want 0 — the message belongs to another org", got)
	}
	if len(consumer.calls) != 1 {
		t.Fatalf("consumer calls = %d, want 1", len(consumer.calls))
	}
	if consumer.calls[0].OrgID != orgB {
		t.Errorf("message filed under the polling org, not its finalRecipient owner")
	}
}

// A recipient no org owns must not be filed under the polling org, and must not
// fail the console request either: the messages that DID arrive would be hidden
// behind a 500.
func TestPollSkipsUnknownRecipientWithoutFailing(t *testing.T) {
	orgA := uuid.New()
	store := newMultiOrgStore(
		Address{ID: uuid.New(), OrganizationID: orgA, Address: "acme@qerds.localhost", IsDefault: true},
	)
	prov := &scriptedProvider{inbound: map[string][]qerdsprovider.InboundMessage{
		"acme@qerds.localhost": {
			{
				ProviderRef: "ref-unknown", FromParty: "verid-qerds", Sender: "verid@partners.test",
				Recipient: "nobody@qerds.localhost", Body: "offer for nobody",
			},
			{
				ProviderRef: "ref-ours", FromParty: "verid-qerds", Sender: "verid@partners.test",
				Recipient: "acme@qerds.localhost", Body: "offer for acme",
			},
		},
	}}
	consumer := &recordingConsumer{}
	svc := NewService(store, store, prov)
	svc.SetInboundConsumer(consumer)

	got, err := svc.Poll(context.Background(), orgA)
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if got != 1 {
		t.Errorf("received = %d, want 1 — the org's own message must still arrive", got)
	}
	if len(consumer.calls) != 1 || consumer.calls[0].Body != "offer for acme" {
		t.Errorf("consumer calls = %+v, want only the org's own message", consumer.calls)
	}
}

// gateProvider records the high-water mark of drains inside Fetch at once. It
// returns no messages, so only the fetch half is exercised — enough to see an
// overlap, and it keeps the non-concurrent fakes out of the race.
type gateProvider struct {
	mu      sync.Mutex
	inside  int
	maxSeen int
}

func (p *gateProvider) Send(context.Context, qerdsprovider.OutboundMessage) (qerdsprovider.SendReceipt, error) {
	return qerdsprovider.SendReceipt{}, nil
}

func (p *gateProvider) ResolveAddress(_ context.Context, id string) (qerdsprovider.Address, error) {
	return qerdsprovider.Address(id), nil
}

func (p *gateProvider) Fetch(context.Context, qerdsprovider.Address) ([]qerdsprovider.InboundMessage, error) {
	p.mu.Lock()
	p.inside++
	if p.inside > p.maxSeen {
		p.maxSeen = p.inside
	}
	p.mu.Unlock()

	// Long enough that an unserialised pair reliably overlaps.
	time.Sleep(5 * time.Millisecond)

	p.mu.Lock()
	p.inside--
	p.mu.Unlock()
	return nil, nil
}

// The console's Poll and the background sweep read the same access-point queue,
// and retrieveMessage consumes: if they overlap, both can see one message id and
// the loser's retrieve fails — which on the console path is a 500 on "check
// inbox". They must never drain at the same time within a process.
func TestPollAndPollAllDoNotDrainConcurrently(t *testing.T) {
	orgA := uuid.New()
	store := newMultiOrgStore(
		Address{ID: uuid.New(), OrganizationID: orgA, Address: "acme@qerds.localhost", IsDefault: true},
	)
	prov := &gateProvider{}
	svc := NewService(store, store, prov)

	var wg sync.WaitGroup
	for range 5 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := svc.Poll(context.Background(), orgA); err != nil {
				t.Errorf("Poll: %v", err)
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := svc.PollAll(context.Background()); err != nil {
				t.Errorf("PollAll: %v", err)
			}
		}()
	}
	wg.Wait()

	prov.mu.Lock()
	defer prov.mu.Unlock()
	if prov.maxSeen != 1 {
		t.Errorf("%d drains were inside Fetch at once, want 1 — the drains are not serialised", prov.maxSeen)
	}
}

// A drain queued behind a long one must give up with the caller's deadline
// rather than park the goroutine past it — the console poll is a request.
func TestPollRespectsContextWhileWaitingForTheDrainSlot(t *testing.T) {
	orgA := uuid.New()
	store := newMultiOrgStore(
		Address{ID: uuid.New(), OrganizationID: orgA, Address: "acme@qerds.localhost", IsDefault: true},
	)
	svc := NewService(store, store, &gateProvider{})

	// Hold the slot, so the poll below can only wait for it.
	release, err := svc.acquireDrain(context.Background())
	if err != nil {
		t.Fatalf("acquireDrain: %v", err)
	}
	defer release()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := svc.Poll(ctx, orgA); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Poll error = %v, want context.DeadlineExceeded", err)
	}
}

// loopbackProvider delivers what it sends to the recipient's inbox, like one
// gateway serving both organizations.
type loopbackProvider struct {
	mu    sync.Mutex
	inbox map[string][]qerdsprovider.InboundMessage
}

func (p *loopbackProvider) Send(_ context.Context, msg qerdsprovider.OutboundMessage) (qerdsprovider.SendReceipt, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	ref := "ref-" + uuid.NewString()
	p.inbox[string(msg.Recipient)] = append(p.inbox[string(msg.Recipient)], qerdsprovider.InboundMessage{
		ProviderRef: ref, Sender: msg.Sender, Recipient: msg.Recipient, Subject: msg.Subject, Body: msg.Body,
	})
	return qerdsprovider.SendReceipt{ProviderRef: ref}, nil
}

func (p *loopbackProvider) Fetch(_ context.Context, addr qerdsprovider.Address) ([]qerdsprovider.InboundMessage, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	got := p.inbox[string(addr)]
	delete(p.inbox, string(addr))
	return got, nil
}

func (p *loopbackProvider) ResolveAddress(_ context.Context, id string) (qerdsprovider.Address, error) {
	return qerdsprovider.Address(id), nil
}

// signallingConsumer reports each message it is told of.
type signallingConsumer struct{ got chan Inbound }

func (c signallingConsumer) OnInboundMessage(_ context.Context, in Inbound) error {
	c.got <- in
	return nil
}

// A message to an organization in this wallet reaches its inbox right after the
// send, without the background poller.
func TestSendFetchesALocalRecipientAtOnce(t *testing.T) {
	sender, recipient := uuid.New(), uuid.New()
	store := newMultiOrgStore(
		Address{ID: uuid.New(), OrganizationID: sender, Address: "acme@qerds.localhost", IsDefault: true},
		Address{ID: uuid.New(), OrganizationID: recipient, Address: "globex@qerds.localhost", IsDefault: true},
	)
	store.defaultAddr = Address{ID: uuid.New(), OrganizationID: sender, Address: "acme@qerds.localhost", IsDefault: true}
	svc := NewService(store, store, &loopbackProvider{inbox: map[string][]qerdsprovider.InboundMessage{}})
	consumer := signallingConsumer{got: make(chan Inbound, 1)}
	svc.SetInboundConsumer(consumer)

	if _, err := svc.Send(context.Background(), sender, "", "globex@qerds.localhost", "hello", "body", nil); err != nil {
		t.Fatalf("Send: %v", err)
	}
	select {
	case in := <-consumer.got:
		if in.OrgID != recipient || in.Body != "body" {
			t.Fatalf("delivered %+v, want the message in the recipient's inbox", in)
		}
	case <-time.After(localFetchTimeout):
		t.Fatal("the message to a local recipient was not fetched without the poller")
	}
}

// RegisteredAddress: the fake holds no ebcore addresses.
func (*multiOrgStore) RegisteredAddress(context.Context, string) (string, error) { return "", nil }
