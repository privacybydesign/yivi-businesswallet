package qerdsprovider

import "time"

// Evidence event types: the WMP event names of WE BUILD CS-15 §15.2, which
// every QTSP must support.
const (
	EventSubmissionAccepted  = "submission_accepted"
	EventSubmissionRejected  = "submission_rejected"
	EventRelayAccepted       = "relay_accepted"
	EventRelayRejected       = "relay_rejected"
	EventRelayForwarded      = "relay_forwarded"
	EventDeliveryAttempted   = "delivery_attempted"
	EventDeliveryConfirmed   = "delivery_confirmed"
	EventDeliveryFailed      = "delivery_failed"
	EventDeliveryExpired     = "delivery_expired"
	EventRetrievalConfirmed  = "retrieval_confirmed"
	EventRetrievalTimeout    = "retrieval_timeout"
	EventAcceptanceConfirmed = "acceptance_confirmed"
	EventAcceptanceRejected  = "acceptance_rejected"
)

const erdsEventPrefix = "http://uri.etsi.org/19522/Event/" // NOSONAR an ETSI identifier, never fetched; the standard fixes the http scheme

// erdsEvents maps each event type to its EN 319 522-3 Table 2 event (CS-15 §15.2).
var erdsEvents = map[string]string{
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

// ERDSEventID returns the ERDSEventId URI for an event type, false for a type
// CS-15 does not define.
func ERDSEventID(eventType string) (string, bool) {
	event, ok := erdsEvents[eventType]
	if !ok {
		return "", false
	}
	return erdsEventPrefix + event, true
}

// eventStatus is the outbound status an event moves a message to. Events not
// listed (relay and queueing steps, unknown types) leave it accepted.
var eventStatus = map[string]string{
	EventDeliveryConfirmed:   StatusDelivered,
	EventRetrievalConfirmed:  StatusRead,
	EventAcceptanceConfirmed: StatusRead,
	EventDeliveryExpired:     StatusExpired,
	EventSubmissionRejected:  StatusFailed,
	EventRelayRejected:       StatusFailed,
	EventDeliveryFailed:      StatusFailed,
	EventRetrievalTimeout:    StatusFailed,
	EventAcceptanceRejected:  StatusFailed,
}

// statusRank orders statuses so the furthest one wins whatever order the
// evidence arrives in; a failure outranks any progress.
var statusRank = map[string]int{
	StatusAccepted:  0,
	StatusDelivered: 1,
	StatusRead:      2,
	StatusExpired:   3,
	StatusFailed:    3,
}

// OutboundStatus derives a sent message's status from its evidence, with the
// qualified times of submission and of handover when that evidence is present.
func OutboundStatus(evidence []Evidence) (status string, deliveredAt, submittedAt *time.Time) {
	status = StatusAccepted
	for _, e := range evidence {
		ts := e.QualifiedTimestamp
		switch e.Type {
		case EventSubmissionAccepted:
			submittedAt = &ts
		case EventDeliveryConfirmed:
			deliveredAt = &ts
		}
		if s, ok := eventStatus[e.Type]; ok && statusRank[s] > statusRank[status] {
			status = s
		}
	}
	return status, deliveredAt, submittedAt
}
