package organization

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/auth"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

// Authorize resolves the {slug} organization, authorizes the caller (platform
// admin, else a member), and stashes the org, effective role and basis of
// authority in context. It must be composed inside auth.RequireUser, which puts
// the user in context.
//
// The authority lookup is what makes the mandate layer real-time: it is read
// fresh on every request, so revoking or expiring a mandate takes effect on the
// next one rather than whenever a sweep gets to it (Annex §12(3)(b)).
func (h *Handler) Authorize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		u := auth.UserFromContext(ctx)

		access, err := h.store.ResolveAccess(ctx, r.PathValue("slug"), u.ID)
		if errors.Is(err, ErrNotFound) {
			respond.Error(w, r, http.StatusNotFound, "org_not_found", "organization not found")
			return
		}
		if err != nil {
			if respond.ClientGone(r) {
				return
			}
			slog.ErrorContext(ctx, "resolving access", slog.String("error", err.Error()))
			respond.Error(w, r, http.StatusInternalServerError, "internal_error", "internal server error")
			return
		}
		org := access.Org

		role := RoleAdmin
		right := ReviewRightNone
		platformAdmin := h.admins.Has(u.Email)
		if !platformAdmin {
			if access.Member == nil {
				respond.Error(w, r, http.StatusForbidden, "forbidden", "forbidden")
				return
			}
			role = access.Member.Role
			right = access.Member.ReviewRight()
		}

		if org.Status != StatusActive && !allowedWhileInactive(r) {
			respond.Error(w, r, http.StatusConflict, WalletNotActiveCode,
				"this wallet is suspended or revoked: it can be read and exported, not changed")
			return
		}

		authority := access.Authority
		authority.PlatformAdmin = platformAdmin

		ctx = contextWithReviewRight(contextWithAuthority(contextWithRole(contextWithOrg(ctx, org), role), authority), right)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// WalletNotActiveCode is the API error code for a change refused because the
// org's wallet is suspended or revoked.
const WalletNotActiveCode = "wallet_not_active"

// changesWhileInactive are the changes a suspended or revoked wallet still
// allows: they only touch what is already there, or finish revoking it.
var changesWhileInactive = map[string]bool{
	"POST /orgs/{slug}/qerds/messages/{id}/read": true,
	"PUT /orgs/{slug}/notifications/settings":    true,
	"POST /orgs/{slug}/wallet/revoke":            true,
}

// allowedWhileInactive reports whether r may reach an org whose wallet is not
// active: any read, and the few changes in changesWhileInactive.
func allowedWhileInactive(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return changesWhileInactive[r.Pattern]
}

// RequireOrgAdmin gates the administrative surface. The caller's functional role
// must be admin and their administrative authority must not have been withdrawn:
// once an organization starts granting mandates, an admin whose mandates are all
// revoked, expired, or narrowed to one department stops being an admin org-wide,
// without a second write to the membership row. An organization that has never
// granted a mandate is unaffected, and so is a caller whose authority does not
// come from the register in the first place — see Authority.Withdrawn.
func RequireOrgAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if roleFromContext(ctx) != RoleAdmin {
			respond.Error(w, r, http.StatusForbidden, "forbidden", "forbidden")
			return
		}
		if AuthorityFromContext(ctx).Withdrawn() {
			respond.Error(w, r, http.StatusForbidden, "mandate_withdrawn",
				"your mandate for this organization is no longer active")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireReviewer gates deciding identity checks and data requests: an admin, on
// the same terms as RequireOrgAdmin, or a member with the reviewer right.
func RequireReviewer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if IsAdmin(r.Context()) {
			RequireOrgAdmin(next).ServeHTTP(w, r)
			return
		}
		if !MayReview(r.Context()) {
			respond.Error(w, r, http.StatusForbidden, "forbidden", "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireMandateAuthority gates granting and revoking mandates on Axis A: the
// caller must be a register-backed legal representative or hold an active
// org-wide full mandate. No functional role reaches it, so an admin cannot mint
// itself a mandate (rbac-model.md, "Axis B: functional roles").
func RequireMandateAuthority(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !AuthorityFromContext(r.Context()).MayGrantMandate() {
			respond.Error(w, r, http.StatusForbidden, "mandate_authority_required",
				"only a legal representative or a full-mandate holder may manage mandates")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireMandateReader lets the register and the member list through to an admin,
// on RequireOrgAdmin's terms, and to anyone who may grant mandates.
func RequireMandateReader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if AuthorityFromContext(r.Context()).MayGrantMandate() {
			next.ServeHTTP(w, r)
			return
		}
		RequireOrgAdmin(next).ServeHTTP(w, r)
	})
}
