//go:build integration

package attestation_test

import (
	"context"
	"testing"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/events"
)

// eventWait bounds how long a NOTIFY takes to reach the hub.
const eventWait = 5 * time.Second

// A held credential that arrives or changes status tells the org's attestation
// pages, so the holder sees a revocation without the QERDS notice.
func TestEventsHearAHeldStatusChange(t *testing.T) {
	e := setup(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	hub := events.NewHub()
	changed, stop := hub.Subscribe(events.Topic(events.Attestations, e.orgID))
	defer stop()
	go hub.Run(ctx, e.pool)
	// Every subscriber is told once LISTEN holds.
	waitAttestationsEvent(t, changed, "LISTEN holding")

	held, err := e.store.RecordHeld(ctx, e.orgID, attestation.HeldInput{
		CredentialRef: "ref-1", VCT: "uri:eu.eudi.eucc.1", Issuer: "https://issuer.example", Source: attestation.HeldSourceOpenID4VCI,
	})
	if err != nil {
		t.Fatalf("RecordHeld: %v", err)
	}
	waitAttestationsEvent(t, changed, "the held credential arriving")

	recorded, err := e.store.RecordHeldStatusChange(ctx, e.orgID, held.ID, held.VCT, attestation.HeldRevoked)
	if err != nil || !recorded {
		t.Fatalf("RecordHeldStatusChange = %v, %v; want recorded", recorded, err)
	}
	waitAttestationsEvent(t, changed, "the held credential's revocation")
}

// A recipient answering the issuer's request for its company data tells the
// org's attestation pages, so the issue form fills without polling.
func TestEventsHearARecipientAnswer(t *testing.T) {
	e := setup(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	hub := events.NewHub()
	changed, stop := hub.Subscribe(events.Topic(events.Attestations, e.orgID))
	defer stop()
	go hub.Run(ctx, e.pool)
	waitAttestationsEvent(t, changed, "LISTEN holding")

	var id string
	if err := e.pool.QueryRow(ctx, `INSERT INTO openid4vp_outbound_requests
		(organization_id, sender_address, recipient_address, client_id, nonce, state, credentials,
		 request_object, status, expires_at)
		VALUES ($1, 'ebcore:a', 'ebcore:b', 'x509_hash:x', 'n', 's', '[]', 'jar', 'sent', now() + interval '1 hour')
		RETURNING id`, e.orgID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	waitAttestationsEvent(t, changed, "the request being sent")

	if _, err := e.pool.Exec(ctx, `UPDATE openid4vp_outbound_requests
		SET status = 'completed', disclosed = '[]', responded_at = now() WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	waitAttestationsEvent(t, changed, "the recipient's answer")
}

func waitAttestationsEvent(t *testing.T, changed <-chan events.Kind, what string) {
	t.Helper()
	select {
	case kind := <-changed:
		if kind != events.Attestations {
			t.Fatalf("heard %q for %s, want %q", kind, what, events.Attestations)
		}
	case <-time.After(eventWait):
		t.Fatalf("not told of %s within %s", what, eventWait)
	}
}
