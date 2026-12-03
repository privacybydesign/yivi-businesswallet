package organization

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/auth"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/user"
)

type memberListPage struct {
	Entries []MemberEntry `json:"entries"`
	Total   int           `json:"total"`
	// The org's totals per status, whatever the list is narrowed to, so the
	// page needs no second and third read for them.
	ActiveTotal  int `json:"activeTotal"`
	InvitedTotal int `json:"invitedTotal"`
}

func (h *Handler) members(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()

	status := q.Get("status")
	if status != "" && status != StatusActive && status != StatusInvited {
		return badRequest("invalid_status", `status must be "active" or "invited"`)
	}

	sort := q.Get("sort")
	if sort == "" {
		sort = defaultMemberSort
	} else if _, ok := memberSortColumns[sort]; !ok {
		return badRequest("invalid_sort", "invalid sort column")
	}

	var desc bool
	switch q.Get("dir") {
	case "", "asc":
		desc = false
	case "desc":
		desc = true
	default:
		return badRequest("invalid_dir", `dir must be "asc" or "desc"`)
	}

	limit := DefaultMemberListLimit
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return badRequest("invalid_limit", "limit must be a positive integer")
		}
		if n > MaxMemberListLimit {
			n = MaxMemberListLimit
		}
		limit = n
	}

	offset := 0
	if raw := q.Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return badRequest("invalid_offset", "offset must be a non-negative integer")
		}
		offset = n
	}

	org := OrgFromContext(r.Context())
	// The list and what decorates it are independent reads: side by side.
	var (
		wg                sync.WaitGroup
		entries           []MemberEntry
		total             int
		listErr           error
		active, invited   int
		totalsErr         error
		lookahead         int
		lookaheadErr      error
		screeningSettings ScreeningSettings
		screeningErr      error
	)
	ctx := r.Context()
	wg.Go(func() {
		entries, total, listErr = h.store.ListMemberEntries(ctx, org.ID, MemberListParams{
			Status: status,
			Search: strings.TrimSpace(q.Get("q")),
			Sort:   sort,
			Desc:   desc,
			Limit:  limit,
			Offset: offset,
		})
	})
	wg.Go(func() { active, invited, totalsErr = h.store.MemberStatusTotals(ctx, org.ID) })
	wg.Go(func() { lookahead, lookaheadErr = h.identityLookaheadDays(ctx, org.ID) })
	wg.Go(func() { screeningSettings, screeningErr = h.store.GetScreeningSettings(ctx, org.ID) })
	wg.Wait()
	if listErr != nil {
		return fmt.Errorf("listing members: %w", listErr)
	}
	if totalsErr != nil {
		return fmt.Errorf("counting members: %w", totalsErr)
	}
	if lookaheadErr != nil {
		return fmt.Errorf("resolving identity lookahead: %w", lookaheadErr)
	}
	if screeningErr != nil {
		return fmt.Errorf("resolving screening settings: %w", screeningErr)
	}
	now := time.Now()
	for i := range entries {
		entries[i].AvatarURI = entryAvatarURI(org.Slug, entries[i])
		entries[i] = entries[i].withIdentityStatus(now, lookahead)
		entries[i] = entries[i].withVogStatus(screeningSettings, now)
	}
	respond.JSON(w, r, http.StatusOK, memberListPage{Entries: entries, Total: total, ActiveTotal: active, InvitedTotal: invited})
	return nil
}

// identityLookaheadDays resolves the org's "due soon" window (the largest
// configured reminder threshold, or the default) for decorating a member list or
// detail response with its derived IdentityStatus.
func (h *Handler) identityLookaheadDays(ctx context.Context, orgID uuid.UUID) (int, error) {
	settings, err := h.store.GetIdentitySettings(ctx, orgID)
	if err != nil {
		return 0, err
	}
	return settings.LookaheadDays(), nil
}

func (h *Handler) member(w http.ResponseWriter, r *http.Request) error {
	userID, err := uuid.Parse(r.PathValue("userId"))
	if err != nil {
		return badRequest("invalid_id", "invalid user id")
	}

	org := OrgFromContext(r.Context())
	member, err := h.store.GetMember(r.Context(), org.ID, userID)
	switch {
	case errors.Is(err, ErrNotMember):
		return &respond.APIError{Status: http.StatusNotFound, Code: "member_not_found", Message: "member not found"}
	case err != nil:
		return fmt.Errorf("getting member: %w", err)
	}

	member.AvatarURI = user.AvatarURL(MemberAvatarPath(org.Slug, member.UserID), member.HasAvatar, member.AvatarUpdatedAt)
	member, err = h.withStatuses(r.Context(), org.ID, member)
	if err != nil {
		return err
	}
	respond.JSON(w, r, http.StatusOK, member)
	return nil
}

// withStatuses decorates a Member with the identity and screening status the
// org's settings derive for it, as the member page reads them.
func (h *Handler) withStatuses(ctx context.Context, orgID uuid.UUID, member Member) (Member, error) {
	lookahead, err := h.identityLookaheadDays(ctx, orgID)
	if err != nil {
		return Member{}, fmt.Errorf("resolving identity lookahead: %w", err)
	}
	screeningSettings, err := h.store.GetScreeningSettings(ctx, orgID)
	if err != nil {
		return Member{}, fmt.Errorf("resolving screening settings: %w", err)
	}
	now := time.Now()
	return member.withIdentityStatus(now, lookahead).withVogStatus(screeningSettings, now), nil
}

// memberAvatar streams a member's portrait photo. Reachable to the same org
// admins who can already see the member list and the audit log; the store's
// membership join keeps it to people who are actually in this organisation.
func (h *Handler) memberAvatar(w http.ResponseWriter, r *http.Request) error {
	userID, err := uuid.Parse(r.PathValue("userId"))
	if err != nil {
		return badRequest("invalid_id", "invalid user id")
	}

	org := OrgFromContext(r.Context())
	avatar, err := h.store.GetMemberAvatar(r.Context(), org.ID, userID)
	if errors.Is(err, user.ErrNoAvatar) {
		return &respond.APIError{Status: http.StatusNotFound, Code: "not_found", Message: "no avatar set"}
	}
	if err != nil {
		return fmt.Errorf("getting member avatar: %w", err)
	}

	user.WriteAvatar(w, r, avatar)
	return nil
}

// MemberAvatarPath is the API path serving a member's portrait photo within an
// organisation. Member responses and the audit log both point at it, so the
// pattern is written once.
func MemberAvatarPath(slug string, userID uuid.UUID) string {
	return fmt.Sprintf("/api/v1/orgs/%s/members/%s/avatar", url.PathEscape(slug), userID)
}

// entryAvatarURI is MemberAvatarPath for an active member entry. An invited entry
// has no user row yet, so it has no avatar to point at.
func entryAvatarURI(slug string, e MemberEntry) string {
	if e.UserID == nil {
		return ""
	}
	return user.AvatarURL(MemberAvatarPath(slug, *e.UserID), e.HasAvatar, e.AvatarUpdatedAt)
}

type inviteRequest struct {
	Email                string  `json:"email"`
	GivenNames           string  `json:"givenNames"`
	LastName             string  `json:"lastName"`
	Role                 string  `json:"role"`
	JobTitle             *string `json:"jobTitle"`
	DepartmentID         *string `json:"departmentId"`
	MemberType           string  `json:"memberType"`
	ExternalOrganisation *string `json:"externalOrganisation"`
}

func (h *Handler) invite(w http.ResponseWriter, r *http.Request) error {
	var req inviteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return badRequest("invalid_body", "invalid request body")
	}

	givenNames := strings.TrimSpace(req.GivenNames)
	lastName := strings.TrimSpace(req.LastName)
	if strings.TrimSpace(req.Email) == "" || givenNames == "" || lastName == "" {
		return badRequest("invalid_input", "email, givenNames, and lastName are required")
	}
	email, err := user.ParseEmail(req.Email)
	if err != nil {
		return badRequest("invalid_email", "email is not valid")
	}

	role := req.Role
	if role == "" {
		role = RoleMember
	}
	if role != RoleMember && role != RoleAdmin {
		return badRequest("invalid_role", "role must be member or admin")
	}

	memberType := req.MemberType
	if memberType == "" {
		memberType = MemberTypeEmployee
	}
	if memberType != MemberTypeEmployee && memberType != MemberTypeExternal {
		return badRequest("invalid_input", `memberType must be "employee" or "external"`)
	}

	var deptID *uuid.UUID
	if req.DepartmentID != nil {
		id, err := uuid.Parse(*req.DepartmentID)
		if err != nil {
			return badRequest("invalid_department", "invalid department id")
		}
		deptID = &id
	}

	org := OrgFromContext(r.Context())
	inv, err := h.service.InviteMember(r.Context(), org.ID, Invite{
		Email:                email,
		GivenNames:           givenNames,
		LastName:             lastName,
		Role:                 role,
		JobTitle:             normalize(req.JobTitle),
		DepartmentID:         deptID,
		InvitedBy:            auth.UserFromContext(r.Context()).ID,
		MemberType:           memberType,
		ExternalOrganisation: normalize(req.ExternalOrganisation),
	})
	switch {
	case errors.Is(err, ErrAlreadyMember):
		return &respond.APIError{Status: http.StatusConflict, Code: "already_member", Message: "user is already a member of this organization"}
	case errors.Is(err, ErrAlreadyInvited):
		return &respond.APIError{Status: http.StatusConflict, Code: "already_invited", Message: "user is already invited to this organization"}
	case errors.Is(err, ErrDepartmentNotFound):
		return badRequest("department_not_found", "department not found")
	case err != nil:
		return fmt.Errorf("inviting member: %w", err)
	}

	h.sendInviteEmail(r.Context(), org, inv)

	w.WriteHeader(http.StatusCreated)
	return nil
}

// sendInviteEmail delivers the invitation e-mail best-effort: the invitation is
// already persisted and discoverable in-app, so a delivery failure (including an
// org with no SMTP configured) is logged, never fatal.
func (h *Handler) sendInviteEmail(ctx context.Context, org Organization, inv Invitation) {
	if h.mailer == nil {
		return
	}
	acceptURL := h.appBaseURL + "/invite/" + inv.Token
	if err := h.mailer.SendInvitation(ctx, org.ID, inv.Email, org.Name, acceptURL); err != nil {
		slog.WarnContext(ctx, "invitation e-mail not sent",
			slog.String("email", inv.Email), slog.Any("error", err))
	}
}

func (h *Handler) resendInvitation(w http.ResponseWriter, r *http.Request) error {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return badRequest("invalid_id", "invalid invitation id")
	}
	org := OrgFromContext(r.Context())
	inv, err := h.store.ResendInvitation(r.Context(), org.ID, id)
	switch {
	case errors.Is(err, ErrInvitationNotFound):
		return &respond.APIError{Status: http.StatusNotFound, Code: "invitation_not_found", Message: "invitation not found"}
	case err != nil:
		return fmt.Errorf("resending invitation: %w", err)
	}
	h.sendInviteEmail(r.Context(), org, inv)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) revokeInvitation(w http.ResponseWriter, r *http.Request) error {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return badRequest("invalid_id", "invalid invitation id")
	}
	org := OrgFromContext(r.Context())
	switch err := h.store.RevokeInvitation(r.Context(), org.ID, id); {
	case errors.Is(err, ErrInvitationNotFound):
		return &respond.APIError{Status: http.StatusNotFound, Code: "invitation_not_found", Message: "invitation not found"}
	case err != nil:
		return fmt.Errorf("revoking invitation: %w", err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

type updateMemberRequest struct {
	Role         *string `json:"role"`
	JobTitle     *string `json:"jobTitle"`
	DepartmentID *string `json:"departmentId"`
}

func (h *Handler) updateMember(w http.ResponseWriter, r *http.Request) error {
	userID, err := uuid.Parse(r.PathValue("userId"))
	if err != nil {
		return badRequest("invalid_id", "invalid user id")
	}

	var req updateMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return badRequest("invalid_body", "invalid request body")
	}

	if req.Role != nil && *req.Role != RoleMember && *req.Role != RoleAdmin {
		return badRequest("invalid_role", "role must be member or admin")
	}

	var deptID *uuid.UUID
	if req.DepartmentID != nil {
		id, err := uuid.Parse(*req.DepartmentID)
		if err != nil {
			return badRequest("invalid_department", "invalid department id")
		}
		deptID = &id
	}

	org := OrgFromContext(r.Context())
	_, err = h.store.UpdateMembership(r.Context(), org.ID, userID, req.Role, normalize(req.JobTitle), deptID)
	switch {
	case errors.Is(err, ErrNotMember):
		return &respond.APIError{Status: http.StatusNotFound, Code: "member_not_found", Message: "member not found"}
	case errors.Is(err, ErrLastAdmin):
		return &respond.APIError{Status: http.StatusConflict, Code: "last_admin", Message: "cannot demote the last admin of the organization"}
	case errors.Is(err, ErrDepartmentNotFound):
		return badRequest("department_not_found", "department not found")
	case err != nil:
		return fmt.Errorf("updating member: %w", err)
	}

	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) offboardMember(w http.ResponseWriter, r *http.Request) error {
	userID, err := uuid.Parse(r.PathValue("userId"))
	if err != nil {
		return badRequest("invalid_id", "invalid user id")
	}

	org := OrgFromContext(r.Context())
	switch err := h.store.RemoveMembership(r.Context(), org.ID, userID); {
	case errors.Is(err, ErrNotMember):
		return &respond.APIError{Status: http.StatusNotFound, Code: "member_not_found", Message: "member not found"}
	case errors.Is(err, ErrLastAdmin):
		return &respond.APIError{Status: http.StatusConflict, Code: "last_admin", Message: "cannot remove the last admin of the organization"}
	case err != nil:
		return fmt.Errorf("removing member: %w", err)
	}
	h.notifyBasisEnded(r.Context(), org.ID)

	w.WriteHeader(http.StatusNoContent)
	return nil
}

// normalize trims a job title and maps empty/whitespace to nil so the column
// stays NULL rather than storing "".
func normalize(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// nullIfEmpty maps an empty string to nil so an absent value stores as SQL NULL
// rather than an empty string (which the UI would render as a blank field).
func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
