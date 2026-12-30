package signing

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"
)

// The reminder path: the member who made a request, or an admin, mails the
// signers it is still waiting on once more. It is the notice they got when they
// were first asked, sent again — unlike that one it is not best-effort, because
// here a person pressed a button and is owed the outcome.

// Reminded is how a reminder went: how many signers were mailed, and how many
// were being waited on but could not be reached.
type Reminded struct {
	Sent   int `json:"sent"`
	Failed int `json:"failed"`
}

// RemindSigners mails every signer the request is waiting on that a document
// awaits their signature. Only the request's creator or an admin may; a signer
// reminded within ReminderCooldown is skipped. An external signee's reminder
// carries a new signing link, which replaces the one in their earlier mail.
func (s *Service) RemindSigners(ctx context.Context, orgID, userID uuid.UUID, isAdmin bool, slug string, requestID uuid.UUID) (Reminded, error) {
	req, err := s.store.GetRequest(ctx, orgID, requestID)
	if err != nil {
		return Reminded{}, err
	}
	if !isAdmin && req.CreatedBy != userID {
		// A signer may know the request exists; anyone else is told nothing.
		if !involves(req, userID) {
			return Reminded{}, ErrNotFound
		}
		return Reminded{}, ErrNotRequester
	}
	if req.Status != StatusAwaitingSignatures || !req.NotifySigners {
		return Reminded{}, ErrNothingToRemind
	}
	awaited := awaitedSigners(req)
	if len(awaited) == 0 {
		return Reminded{}, ErrNothingToRemind
	}
	due := dueForReminder(awaited, time.Now())
	if len(due) == 0 {
		return Reminded{}, ErrReminderTooSoon
	}
	if s.notifier == nil {
		return Reminded{}, ErrMailNotConfigured
	}
	// A new link sent while its signee is mid-ceremony would strand the browser
	// that comes back to the old one.
	external := func(sg Signer) bool { return sg.Kind == KindExternal }
	if slices.ContainsFunc(due, external) && s.isActive(req.ID) {
		return Reminded{}, ErrSignInProgress
	}
	members, err := s.members.ListMembers(ctx, orgID)
	if err != nil {
		return Reminded{}, err
	}
	var sent []uuid.UUID
	failed := 0
	for _, sg := range due {
		err := s.sendSignerNotice(ctx, orgID, slug, req.Filename, req.ID, sg, members)
		if errors.Is(err, ErrMailNotConfigured) {
			return Reminded{}, err
		}
		if err != nil {
			slog.WarnContext(ctx, "signing: remind signer", slog.String("error", err.Error()))
			failed++
			continue
		}
		sent = append(sent, sg.ID)
	}
	if len(sent) == 0 {
		return Reminded{}, ErrReminderFailed
	}
	if err := s.store.MarkReminded(ctx, orgID, req.ID, sent); err != nil {
		return Reminded{}, err
	}
	return Reminded{Sent: len(sent), Failed: failed}, nil
}

// awaitedSigners is the signers a request is waiting on right now: everyone who
// has not signed in parallel mode, and only the one whose turn it is in
// sequential mode — a later signer has not been asked yet, so there is nothing
// to remind them of.
func awaitedSigners(req Request) []Signer {
	var out []Signer
	for _, sg := range req.Signers {
		if sg.Status == SignerSigned || checkTurn(req, sg.ID) != nil {
			continue
		}
		out = append(out, sg)
	}
	return out
}

// dueForReminder keeps the signers not reminded within ReminderCooldown of now.
func dueForReminder(signers []Signer, now time.Time) []Signer {
	out := make([]Signer, 0, len(signers))
	for _, sg := range signers {
		if sg.LastRemindedAt != nil && now.Sub(*sg.LastRemindedAt) < ReminderCooldown {
			continue
		}
		out = append(out, sg)
	}
	return out
}

// canRemind reports whether a member may send a request's signers a reminder:
// they made it or are an admin, its signers are told by mail, and it is waiting
// on at least one of them.
func canRemind(req Request, userID uuid.UUID, isAdmin bool) bool {
	if !isAdmin && req.CreatedBy != userID {
		return false
	}
	return req.Status == StatusAwaitingSignatures && req.NotifySigners && len(awaitedSigners(req)) > 0
}
