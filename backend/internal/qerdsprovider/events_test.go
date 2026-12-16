package qerdsprovider

import (
	"testing"
	"time"
)

// Expected values are the CS-15 §15.2 mapping table.
func TestERDSEventIDCoversAllCS15Events(t *testing.T) {
	const prefix = "http://uri.etsi.org/19522/Event/"
	want := map[string]string{
		EventSubmissionAccepted:  "SubmissionAcceptance",
		EventSubmissionRejected:  "SubmissionRejection",
		EventRelayAccepted:       "RelayAcceptance",
		EventRelayRejected:       "RelayRejection",
		EventRelayForwarded:      "ContentConsignment",
		EventDeliveryAttempted:   "ConsignmentNotification",
		EventDeliveryConfirmed:   "ContentHandover",
		EventDeliveryFailed:      "ContentHandoverFailure",
		EventDeliveryExpired:     "ContentHandoverFailure",
		EventRetrievalConfirmed:  "ContentAccessTracking",
		EventRetrievalTimeout:    "ContentHandoverFailure",
		EventAcceptanceConfirmed: "ConsignmentAcceptance",
		EventAcceptanceRejected:  "ConsignmentRejection",
	}
	if len(want) != 13 {
		t.Fatalf("table has %d events, CS-15 has 13", len(want))
	}
	for eventType, event := range want {
		got, ok := ERDSEventID(eventType)
		if !ok || got != prefix+event {
			t.Errorf("ERDSEventID(%q) = %q, %v; want %q", eventType, got, ok, prefix+event)
		}
	}
	if got, ok := ERDSEventID("x_future_event"); ok || got != "" {
		t.Errorf("ERDSEventID(unknown) = %q, %v; want \"\", false", got, ok)
	}
}

func TestOutboundStatus(t *testing.T) {
	submitted := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	delivered := submitted.Add(time.Minute)
	ev := func(eventType string, at time.Time) Evidence {
		return Evidence{Type: eventType, QualifiedTimestamp: at}
	}

	cases := []struct {
		name          string
		evidence      []Evidence
		status        string
		wantSubmitted bool
		wantDelivered bool
	}{
		{"submission only", []Evidence{ev(EventSubmissionAccepted, submitted)}, "accepted", true, false},
		{"delivered, any order", []Evidence{ev(EventDeliveryConfirmed, delivered), ev(EventSubmissionAccepted, submitted)}, "delivered", true, true},
		{"rejected at submission", []Evidence{ev(EventSubmissionRejected, submitted)}, "failed", false, false},
		{"expired in the queue", []Evidence{ev(EventSubmissionAccepted, submitted), ev(EventDeliveryExpired, delivered)}, "expired", true, false},
		{"retrieved", []Evidence{ev(EventSubmissionAccepted, submitted), ev(EventDeliveryConfirmed, delivered), ev(EventRetrievalConfirmed, delivered)}, "read", true, true},
		{"unknown event kept as accepted", []Evidence{ev(EventSubmissionAccepted, submitted), ev("x_future_event", delivered)}, "accepted", true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, deliveredAt, submittedAt := OutboundStatus(c.evidence)
			if status != c.status {
				t.Errorf("status = %q, want %q", status, c.status)
			}
			if (submittedAt != nil) != c.wantSubmitted || (submittedAt != nil && !submittedAt.Equal(submitted)) {
				t.Errorf("submittedAt = %v, want set=%v at %v", submittedAt, c.wantSubmitted, submitted)
			}
			if (deliveredAt != nil) != c.wantDelivered || (deliveredAt != nil && !deliveredAt.Equal(delivered)) {
				t.Errorf("deliveredAt = %v, want set=%v at %v", deliveredAt, c.wantDelivered, delivered)
			}
		})
	}
}
