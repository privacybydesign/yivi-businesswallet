package signing

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// remindable is a request made by creator that is waiting on its signers.
func remindable(creator uuid.UUID, mode string, signers ...Signer) Request {
	for i := range signers {
		signers[i].Order = i + 1
	}
	return Request{
		ID: uuid.New(), Status: StatusAwaitingSignatures, Mode: mode,
		CreatedBy: creator, NotifySigners: true, Signers: signers,
	}
}

func signerIDs(signers []Signer) []uuid.UUID {
	out := make([]uuid.UUID, len(signers))
	for i, sg := range signers {
		out[i] = sg.ID
	}
	return out
}

func TestAwaitedSignersParallelIsEveryoneWhoHasNotSigned(t *testing.T) {
	signed := memberSigner(uuid.New())
	signed.Status = SignerSigned
	failed := memberSigner(uuid.New())
	failed.Status = SignerFailed
	pending := externalSignerRow("outsider@example.org")
	req := remindable(uuid.New(), ModeParallel, signed, failed, pending)

	got := signerIDs(awaitedSigners(req))
	if len(got) != 2 || got[0] != failed.ID || got[1] != pending.ID {
		t.Fatalf("awaited = %v, want the failed and the pending signer", got)
	}
}

// A later signer of a sequential request has not been asked yet: an external one
// has no link, so a reminder would be the first they hear of it.
func TestAwaitedSignersSequentialIsOnlyTheOneWhoseTurnItIs(t *testing.T) {
	first := memberSigner(uuid.New())
	first.Status = SignerSigned
	second := externalSignerRow("outsider@example.org")
	third := memberSigner(uuid.New())
	req := remindable(uuid.New(), ModeSequential, first, second, third)

	got := signerIDs(awaitedSigners(req))
	if len(got) != 1 || got[0] != second.ID {
		t.Fatalf("awaited = %v, want only the second signer", got)
	}
}

func TestDueForReminderSkipsARecentlyRemindedSigner(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	recent, old := now.Add(-ReminderCooldown/2), now.Add(-2*ReminderCooldown)
	never := memberSigner(uuid.New())
	justReminded := memberSigner(uuid.New())
	justReminded.LastRemindedAt = &recent
	longAgo := memberSigner(uuid.New())
	longAgo.LastRemindedAt = &old

	got := signerIDs(dueForReminder([]Signer{never, justReminded, longAgo}, now))
	if len(got) != 2 || got[0] != never.ID || got[1] != longAgo.ID {
		t.Fatalf("due = %v, want the never- and the long-ago-reminded signer", got)
	}
}

func TestCanRemindIsForTheRequesterOrAnAdmin(t *testing.T) {
	creator, signer, other := uuid.New(), uuid.New(), uuid.New()
	req := remindable(creator, ModeParallel, memberSigner(signer))

	if !canRemind(req, creator, false) {
		t.Error("the member who made the request cannot remind its signers")
	}
	if !canRemind(req, other, true) {
		t.Error("an admin cannot remind a request's signers")
	}
	if canRemind(req, signer, false) {
		t.Error("a signer who did not make the request can remind its signers")
	}
}

func TestCanRemindNeedsSomeoneToWaitOn(t *testing.T) {
	creator := uuid.New()

	completed := remindable(creator, ModeParallel, memberSigner(uuid.New()))
	completed.Status = StatusCompleted
	if canRemind(completed, creator, false) {
		t.Error("a completed request can be reminded")
	}

	// An API request made without mail: its caller hands out the links itself.
	silent := remindable(creator, ModeParallel, memberSigner(uuid.New()))
	silent.NotifySigners = false
	if canRemind(silent, creator, true) {
		t.Error("a request that mails no signer can be reminded")
	}
}

func TestNeedsMail(t *testing.T) {
	apiKey := uuid.New()
	cases := []struct {
		name    string
		origin  Origin
		channel string
		want    bool
	}{
		{"a member's request mails its signers", MemberOrigin(uuid.New()), ChannelNone, true},
		{"an API request that mails its signers", APIOrigin(apiKey, true, ""), ChannelNone, true},
		{"an API request that hands out its own links", APIOrigin(apiKey, false, ""), ChannelNone, false},
		{"over QERDS only", APIOrigin(apiKey, false, ""), ChannelQERDS, false},
		{"the finished document is mailed", APIOrigin(apiKey, false, ""), ChannelEmail, true},
		{"the finished document goes to the signers", APIOrigin(apiKey, false, ""), ChannelSigners, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := needsMail(c.origin, RecipientInput{Channel: c.channel}); got != c.want {
				t.Fatalf("needsMail = %t, want %t", got, c.want)
			}
		})
	}
}
