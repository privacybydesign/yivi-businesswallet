package organization

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

// noticeStore answers GetMember from a fixed set; any other repository call panics.
type noticeStore struct {
	repository
	members map[uuid.UUID]Member
}

func (s noticeStore) GetMember(_ context.Context, _, userID uuid.UUID) (Member, error) {
	m, ok := s.members[userID]
	if !ok {
		return Member{}, ErrNotMember
	}
	return m, nil
}

type sentNotice struct{ kind, to, orgName, reason, walletURL string }

type noticeMailer struct {
	inviteMailer
	sent []sentNotice
}

func (m *noticeMailer) SendMandateGranted(_ context.Context, _ uuid.UUID, to, orgName, walletURL string) error {
	m.sent = append(m.sent, sentNotice{"granted", to, orgName, "", walletURL})
	return nil
}

func (m *noticeMailer) SendMandateRevoked(_ context.Context, _ uuid.UUID, to, orgName, reason, walletURL string) error {
	m.sent = append(m.sent, sentNotice{"revoked", to, orgName, reason, walletURL})
	return nil
}

func TestMandateNoticesReachEveryGranteeStillAMember(t *testing.T) {
	deputy, sub, gone, later := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	mailer := &noticeMailer{}
	h := &Handler{
		store: noticeStore{members: map[uuid.UUID]Member{
			deputy: {UserID: deputy, Email: "deputy@acme.test"},
			sub:    {UserID: sub, Email: "sub@acme.test"},
			later:  {UserID: later, Email: "later@acme.test"},
		}},
		mailer:     mailer,
		appBaseURL: "https://wallet.test",
	}
	org := Organization{ID: uuid.New(), Name: "Acme BV", Slug: "acme"}

	h.sendMandateGranted(context.Background(), org, Mandate{GranteeUserID: deputy})
	// A cascade: the revoked mandate, one delegated from it, one whose grantee left,
	// and one revoked from a future date, which is still active and not told yet.
	revoked := MandateStatusRevoked
	h.sendMandatesRevoked(context.Background(), org, []Mandate{
		{GranteeUserID: deputy, Status: revoked},
		{GranteeUserID: sub, Status: revoked},
		{GranteeUserID: gone, Status: revoked},
		{GranteeUserID: later, Status: MandateStatusActive},
	}, "Role changed.")

	want := []sentNotice{
		{"granted", "deputy@acme.test", "Acme BV", "", "https://wallet.test/acme"},
		{"revoked", "deputy@acme.test", "Acme BV", "Role changed.", "https://wallet.test/acme"},
		{"revoked", "sub@acme.test", "Acme BV", "Role changed.", "https://wallet.test/acme"},
	}
	if len(mailer.sent) != len(want) {
		t.Fatalf("sent %+v; want %+v", mailer.sent, want)
	}
	for i := range want {
		if mailer.sent[i] != want[i] {
			t.Errorf("notice %d = %+v; want %+v", i, mailer.sent[i], want[i])
		}
	}
}

// A deployment without mail still grants and revokes.
func TestMandateNoticesWithoutAMailer(t *testing.T) {
	h := &Handler{store: noticeStore{}}
	org := Organization{ID: uuid.New(), Slug: "acme"}
	h.sendMandateGranted(context.Background(), org, Mandate{GranteeUserID: uuid.New()})
	h.sendMandatesRevoked(context.Background(), org, []Mandate{{GranteeUserID: uuid.New(), Status: MandateStatusRevoked}}, "")
}
