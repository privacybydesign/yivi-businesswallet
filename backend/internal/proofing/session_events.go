package proofing

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

// SessionChannel is the Postgres channel that wakes ReconcileDue early.
const SessionChannel = "identity_proofing_sessions"

// deadlineRetry is how soon ReconcileDue looks again at a session whose cap
// passed while the engine still had it open.
const deadlineRetry = 30 * time.Second

// deadlineSafetyNet is the longest ReconcileDue sleeps: a request another
// replica leased and then died with has no deadline ahead to wake a timer, so
// without it that request waits for an unrelated notice.
const deadlineSafetyNet = time.Minute

// SessionChanged reconciles the request of a session the engine reports
// changed (it opened, a step started, or it settled): the engine calls it,
// off its request path, as the engine's event webhook used to.
func (s *Service) SessionChanged(ctx context.Context, sessionID string) {
	ctx = audit.WithoutActor(ctx)
	req, err := s.requests.GetBySession(ctx, sessionID)
	if errors.Is(err, ErrRequestNotFound) {
		// Created a moment ago and not attached yet; its deadline or the
		// next change reconciles it.
		return
	}
	if err == nil && req.needsReconcile() {
		s.reconcile(ctx, requestTenant(req), req)
	}
	if err != nil {
		slog.WarnContext(ctx, "identity proofing: session change not reconciled", slog.Any("error", err))
	}
}

// ReconcileDue ends every hosted link that lapsed unstarted, asks the engine about
// every session whose cap has passed without the wallet seeing it end, so its
// expiry (and webhook) lands on time, and returns the next deadline: a
// database.Job, woken early by SessionChannel.
func (s *Service) ReconcileDue(ctx context.Context) (time.Time, error) {
	ctx = audit.WithoutActor(ctx)
	now := s.now()
	lapsed, err := s.requests.LapseLinks(ctx, now, maxReconcilePerRound)
	if err != nil {
		return time.Time{}, err
	}
	if lapsed == maxReconcilePerRound {
		return now, nil
	}
	reviewsLapsed, err := s.requests.LapseReviewItems(ctx, now, maxReconcilePerRound)
	if err != nil {
		return time.Time{}, err
	}
	if reviewsLapsed == maxReconcilePerRound {
		return now, nil
	}
	due, err := s.requests.ListDue(ctx, now, maxReconcilePerRound)
	if err != nil {
		return time.Time{}, err
	}
	open, settled := false, 0
	for _, req := range due {
		if s.reconcile(ctx, requestTenant(req), req).stillOpen() {
			open = true
		} else {
			settled++
		}
	}
	if len(due) == maxReconcilePerRound && settled > 0 {
		return now, nil
	}
	if err := s.fillReviewReasons(ctx); err != nil {
		return time.Time{}, err
	}
	next, err := s.requests.NextDeadline(ctx, now)
	if err != nil {
		return time.Time{}, err
	}
	reviewDue, err := s.requests.NextReviewItemDue(ctx)
	if err != nil {
		return time.Time{}, err
	}
	next = earliest(next, reviewDue)
	if open {
		next = earliest(next, now.Add(deadlineRetry))
	}
	return earliest(next, now.Add(deadlineSafetyNet)), nil
}

// fillReviewReasons asks the engine why a check waits that went to review
// before its reasons were kept.
func (s *Service) fillReviewReasons(ctx context.Context) error {
	reqs, err := s.requests.ListWithoutReviewReasons(ctx, maxReconcilePerRound)
	if err != nil {
		return err
	}
	for _, req := range reqs {
		res, err := s.ips.SessionStatus(ctx, requestTenant(req), req.session.ID, req.session.Token)
		if err != nil && !errors.Is(err, proofingprovider.ErrNotFound) {
			slog.WarnContext(ctx, "identity proofing: read review reasons failed",
				slog.String("request_id", req.ID.String()), slog.Any("error", err))
			continue
		}
		if err := s.requests.FillReviewReasons(ctx, req, res.ReviewReasons); err != nil {
			return err
		}
	}
	return nil
}

// earliest is the earlier of a and b, a zero time standing for none.
func earliest(a, b time.Time) time.Time {
	if a.IsZero() || (!b.IsZero() && b.Before(a)) {
		return b
	}
	return a
}

func (r Request) stillOpen() bool {
	return (r.Status == StatusPending || r.Status == StatusInProgress) && r.session != nil && r.session.EndedAt == nil
}
