package audit

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
)

const (
	DefaultListLimit = 50
	MaxListLimit     = 200
)

var ErrInvalidCursor = fmt.Errorf("audit: invalid cursor")

type EventActor struct {
	UserID        uuid.UUID `json:"userId"`
	PreferredName *string   `json:"preferredName"`
	GivenNames    string    `json:"givenNames"`
	LastName      string    `json:"lastName"`
	// AvatarURI is the API path serving the actor's portrait photo, "" when they
	// have not set one. The reader only reports whether one exists and when it
	// changed (HasAvatar / AvatarUpdatedAt) — the path is org-scoped, so the
	// org-scoped handler fills it in.
	AvatarURI       string     `json:"avatarUri"`
	HasAvatar       bool       `json:"-"`
	AvatarUpdatedAt *time.Time `json:"-"`
}

type Event struct {
	ID         uuid.UUID       `json:"id"`
	OccurredAt time.Time       `json:"occurredAt"`
	Action     string          `json:"action"`
	TargetType string          `json:"targetType"`
	TargetID   string          `json:"targetId"`
	Metadata   json.RawMessage `json:"metadata"`
	Actor      *EventActor     `json:"actor"`
	// ActorLabel names a non-user actor, e.g. `api_key:<prefix>`.
	ActorLabel *string `json:"actorLabel"`
	// DetailHidden marks an event read by an ordinary member: Actor,
	// ActorLabel, TargetID and Metadata are withheld, so who acted, on whom and
	// what changed is visible to admins only.
	DetailHidden bool `json:"detailHidden,omitempty"`
	// Test is an event about a test proofing session.
	Test bool `json:"test,omitempty"`
}

// HideDetail withholds who acted, the target's id and what changed from each
// event, leaving what happened, to what kind of target and when: the audit log
// as an ordinary member reads it. A target id can be personal data (an
// invitee's email, a colleague's user id).
func HideDetail(events []Event) {
	for i := range events {
		events[i].Metadata = json.RawMessage(`{}`)
		events[i].Actor = nil
		events[i].ActorLabel = nil
		events[i].TargetID = ""
		events[i].DetailHidden = true
	}
}

// memberVisibleTargets are the target types an ordinary member reads in the
// org log: the org's own configuration. Events about people (members,
// invitees, proofing subjects, customers) and their messages stay admin-only.
var memberVisibleTargets = []string{
	TargetOrganization,
	TargetDepartment,
	TargetAttestationSchema,
	TargetAttestationTemplate,
	TargetAttestationKey,
	TargetHeldAttestation,
	TargetEmailSettings,
	TargetEmailTemplate,
	TargetIssuerSettings,
	TargetThemeSettings,
	TargetOnboardingSettings,
	TargetNotificationSettings,
	TargetIdentitySettings,
	TargetScreeningSettings,
	TargetSlackSettings,
	TargetTeamsSettings,
	TargetProvisioningSettings,
	TargetCSCSettings,
	TargetIdentityProofingSettings,
	TargetIdentityProofingFlow,
	TargetIdentityProofingBrand,
}

type Page struct {
	Events     []Event `json:"events"`
	NextCursor *string `json:"nextCursor"`
}

// Cursor is the keyset position: the (occurred_at, id) of the last event a page
// returned. Both are needed because occurred_at alone is not unique.
type Cursor struct {
	OccurredAt time.Time
	ID         uuid.UUID
}

func EncodeCursor(c Cursor) string {
	raw := c.OccurredAt.UTC().Format(time.RFC3339Nano) + "|" + c.ID.String()
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func DecodeCursor(s string) (Cursor, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return Cursor{}, ErrInvalidCursor
	}
	ts, idStr, ok := strings.Cut(string(b), "|")
	if !ok {
		return Cursor{}, ErrInvalidCursor
	}
	occurredAt, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return Cursor{}, ErrInvalidCursor
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return Cursor{}, ErrInvalidCursor
	}
	return Cursor{OccurredAt: occurredAt, ID: id}, nil
}

type Reader struct {
	db database.DB
}

func NewReader(db database.DB) *Reader { return &Reader{db: db} }

// ListForOrganization returns one page of events for an org, newest first. A nil
// after starts from the newest event; otherwise it returns events strictly older
// than the cursor. limit is clamped to [1, MaxListLimit].
func (r *Reader) ListForOrganization(ctx context.Context, orgID uuid.UUID, after *Cursor, limit int) (Page, error) {
	return r.page(ctx, "a.organization_id = $1", []any{orgID}, after, limit)
}

// ListMemberVisible is ListForOrganization narrowed to memberVisibleTargets:
// the page an ordinary member reads, before HideDetail.
func (r *Reader) ListMemberVisible(ctx context.Context, orgID uuid.UUID, after *Cursor, limit int) (Page, error) {
	return r.page(ctx, "a.organization_id = $1 AND a.target_type = ANY($2)", []any{orgID, memberVisibleTargets}, after, limit)
}

// ListForMember matches both target_id keys a member's events use: email (for
// invitations, before a user row exists) and the user id (everything after).
func (r *Reader) ListForMember(ctx context.Context, orgID, userID uuid.UUID, after *Cursor, limit int) (Page, error) {
	filter := `a.organization_id = $1 AND (
		(a.target_type = 'user' AND a.target_id = $2)
		OR (a.target_type = 'membership'
			AND a.target_id IN ($2, (SELECT email FROM users WHERE id = $3))))`
	return r.page(ctx, filter, []any{orgID, userID.String(), userID}, after, limit)
}

// ListForTarget returns the org's events about one target (e.g. one identity
// proofing request), newest first.
func (r *Reader) ListForTarget(ctx context.Context, orgID uuid.UUID, targetType, targetID string, after *Cursor, limit int) (Page, error) {
	filter := `a.organization_id = $1 AND a.target_type = $2 AND a.target_id = $3`
	return r.page(ctx, filter, []any{orgID, targetType, targetID}, after, limit)
}

func (r *Reader) page(ctx context.Context, filter string, filterArgs []any, after *Cursor, limit int) (Page, error) {
	switch {
	case limit <= 0:
		limit = DefaultListLimit
	case limit > MaxListLimit:
		limit = MaxListLimit
	}

	var cursorTime *time.Time
	var cursorID *uuid.UUID
	if after != nil {
		cursorTime = &after.OccurredAt
		cursorID = &after.ID
	}

	// Fetch one extra row to detect whether a further page exists.
	args := append(append([]any{}, filterArgs...), cursorTime, cursorID, limit+1)
	c := len(filterArgs) + 1

	q := fmt.Sprintf(`
		SELECT a.id, a.occurred_at, a.action, a.target_type, a.target_id, a.metadata,
		       u.id, u.preferred_name, u.given_names, u.last_name,
		       u.avatar_bytes IS NOT NULL, u.avatar_updated_at, a.actor_label, a.test
		FROM audit_events a
		LEFT JOIN users u ON u.id = a.actor_user_id
		WHERE %s
		  AND ($%d::timestamptz IS NULL OR (a.occurred_at, a.id) < ($%d, $%d::uuid))
		ORDER BY a.occurred_at DESC, a.id DESC
		LIMIT $%d`, filter, c, c, c+1, c+2)
	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return Page{}, fmt.Errorf("audit: list events: %w", err)
	}
	defer rows.Close()

	events := []Event{}
	for rows.Next() {
		var (
			e            Event
			meta         []byte
			actorID      *uuid.UUID
			preferred    *string
			given        *string
			last         *string
			hasAvatar    *bool
			avatarUpdate *time.Time
		)
		if err := rows.Scan(&e.ID, &e.OccurredAt, &e.Action, &e.TargetType, &e.TargetID, &meta,
			&actorID, &preferred, &given, &last, &hasAvatar, &avatarUpdate, &e.ActorLabel, &e.Test); err != nil {
			return Page{}, fmt.Errorf("audit: list events scan: %w", err)
		}
		e.Metadata = meta
		if actorID != nil {
			e.Actor = &EventActor{UserID: *actorID, PreferredName: preferred, AvatarUpdatedAt: avatarUpdate}
			if given != nil {
				e.Actor.GivenNames = *given
			}
			if last != nil {
				e.Actor.LastName = *last
			}
			if hasAvatar != nil {
				e.Actor.HasAvatar = *hasAvatar
			}
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return Page{}, fmt.Errorf("audit: list events rows: %w", err)
	}

	page := Page{Events: events}
	if len(events) > limit {
		page.Events = events[:limit]
		last := page.Events[limit-1]
		cursor := EncodeCursor(Cursor{OccurredAt: last.OccurredAt, ID: last.ID})
		page.NextCursor = &cursor
	}
	return page, nil
}
