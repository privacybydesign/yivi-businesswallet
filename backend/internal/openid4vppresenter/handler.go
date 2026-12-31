package openid4vppresenter

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/auth"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/clientip"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/ratelimit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

// maxStartBody caps the start request body: four short URL-ish strings.
const maxStartBody = 16 << 10

// startLimit is how many presentations one source may start: the endpoint takes
// no credential and each call fetches a URL and verifies a signature. An office
// can share one address.
var startLimit = ratelimit.Limit{Burst: 30, Per: time.Minute}

// Handler serves the inbound-presentation API. Three shapes on purpose (see the
// design): start/status/orgs are ordinary /api/v1 routes, select composes the
// tenant seam (requireUser → authorize) like every org-scoped route, and the
// wallet-metadata document goes on the root mux via RegisterRoot. GET /openid4vp
// itself — the address a verifier redirects to — needs no backend route: the SPA
// fallback serves it and the frontend drives the flow from there.
type Handler struct {
	svc         *Service
	metadata    *MetadataHandler
	requireUser func(http.Handler) http.Handler
	authorize   func(http.Handler) http.Handler
	starts      *ratelimit.Limiter
}

func NewHandler(svc *Service, metadata *MetadataHandler, requireUser, authorize func(http.Handler) http.Handler) *Handler {
	return &Handler{svc: svc, metadata: metadata, requireUser: requireUser, authorize: authorize, starts: ratelimit.New(startLimit)}
}

func (h *Handler) Register(mux *http.ServeMux) {
	admin := func(next http.Handler) http.Handler {
		return h.requireUser(h.authorize(organization.RequireOrgAdmin(next)))
	}

	mux.Handle("POST /openid4vp/start", respond.HandlerFunc(h.start))
	mux.Handle("GET /openid4vp/{id}/status", respond.HandlerFunc(h.status))
	mux.Handle("GET /openid4vp/{id}/orgs", h.requireUser(respond.HandlerFunc(h.orgs)))
	mux.Handle("POST /orgs/{slug}/openid4vp/{id}/select", h.requireUser(h.authorize(respond.HandlerFunc(h.selectOrg))))

	// The governance layer's approval queue (#113): presentation requests a
	// member selected this org for, waiting on an admin to approve or deny.
	mux.Handle("GET /orgs/{slug}/openid4vp/requests", admin(respond.HandlerFunc(h.pendingRequests)))
	mux.Handle("POST /orgs/{slug}/openid4vp/requests/{id}/approve", admin(respond.HandlerFunc(h.approveRequest)))
	mux.Handle("POST /orgs/{slug}/openid4vp/requests/{id}/decline", admin(respond.HandlerFunc(h.declineRequest)))
}

// RegisterRoot mounts the wallet-metadata document outside /api/v1: it is
// fetched by verifier software, has no API version, and must not fall through
// to the SPA's index.html.
func (h *Handler) RegisterRoot(mux *http.ServeMux) {
	h.metadata.RegisterRoot(mux)
}

type startRequest struct {
	ClientID         string `json:"clientId"`
	RequestURI       string `json:"requestUri"`
	RequestURIMethod string `json:"requestUriMethod"`
	Request          string `json:"request"`
}

type startResponse struct {
	ID string `json:"id"`
}

func (h *Handler) start(w http.ResponseWriter, r *http.Request) error {
	if ok, wait := h.starts.Allow(clientip.SourceKey(r)); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
		return &respond.APIError{Status: http.StatusTooManyRequests, Code: "rate_limited", Message: "too many presentations; retry after the Retry-After seconds"}
	}
	var req startRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxStartBody)).Decode(&req); err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_body", Message: "invalid JSON body"}
	}
	id, err := h.svc.Start(r.Context(), StartRequest(req))
	if err != nil {
		if errors.Is(err, ErrRequestURIUnreachable) {
			// The response says only that the fetch failed; the reason (which
			// never includes the URL, see do) belongs in the log.
			slog.WarnContext(r.Context(), "openid4vp request_uri fetch failed", slog.String("error", err.Error()))
		}
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusCreated, startResponse{ID: id})
	return nil
}

type statusResponse struct {
	Status   string `json:"status"`
	Verifier string `json:"verifier"`
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) error {
	v, err := h.svc.Status(r.Context(), r.PathValue("id"))
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, statusResponse(v))
	return nil
}

// orgSummary is the picker's row: what identifies the organization to its
// member. The slug only ever appears here — after authentication — never on the
// public /openid4vp surface.
type orgSummary struct {
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	LogoURI string `json:"logoUri,omitempty"`
}

func (h *Handler) orgs(w http.ResponseWriter, r *http.Request) error {
	u := auth.UserFromContext(r.Context())
	orgs, err := h.svc.Organizations(r.Context(), r.PathValue("id"), u.ID)
	if err != nil {
		return mapError(err)
	}
	out := make([]orgSummary, 0, len(orgs))
	for _, o := range orgs {
		out = append(out, orgSummary{Slug: o.Slug, Name: o.Name, LogoURI: o.LogoURI})
	}
	respond.JSON(w, r, http.StatusOK, out)
	return nil
}

type selectResponse struct {
	Status      string `json:"status"`
	RedirectURI string `json:"redirectUri,omitempty"`
}

func (h *Handler) selectOrg(w http.ResponseWriter, r *http.Request) error {
	u := auth.UserFromContext(r.Context())
	org := organization.OrgFromContext(r.Context())
	res, err := h.svc.Select(r.Context(), r.PathValue("id"), u.ID, org)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, selectResponse(res))
	return nil
}

// pendingRequestView is one row of the approval queue: enough for an admin to
// decide — who asks, and which credential types and claims an approval would
// share (requestedCredentials) — never the raw query, nonce or response
// material (the same minimisation as statusResponse).
type pendingRequestView struct {
	ID          string                `json:"id"`
	Verifier    string                `json:"verifier"`
	ExpiresAt   time.Time             `json:"expiresAt"`
	Credentials []requestedCredential `json:"credentials"`
}

func (h *Handler) pendingRequests(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	pending, err := h.svc.PendingApprovals(r.Context(), org.ID)
	if err != nil {
		return fmt.Errorf("listing pending presentation requests: %w", err)
	}
	out := make([]pendingRequestView, 0, len(pending))
	for _, t := range pending {
		out = append(out, pendingRequestView{
			ID: t.ID.String(), Verifier: t.VerifierIdentity, ExpiresAt: t.ExpiresAt,
			Credentials: requestedCredentials(t.DCQLQuery),
		})
	}
	respond.JSON(w, r, http.StatusOK, out)
	return nil
}

func requestID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return uuid.Nil, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: "invalid request id"}
	}
	return id, nil
}

func (h *Handler) approveRequest(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r)
	if err != nil {
		return err
	}
	org := organization.OrgFromContext(r.Context())
	redirect, err := h.svc.Approve(r.Context(), org.ID, id)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, selectResponse{Status: StatusCompleted, RedirectURI: redirect})
	return nil
}

func (h *Handler) declineRequest(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r)
	if err != nil {
		return err
	}
	org := organization.OrgFromContext(r.Context())
	if err := h.svc.Deny(r.Context(), org.ID, id); err != nil {
		return mapError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// mapError turns the service's sentinels into API errors. Validation failures
// carry their reason (a verifier integrator needs it); internal failures do not.
func mapError(err error) error {
	switch {
	case errors.Is(err, ErrInvalidRequest):
		return &respond.APIError{Status: http.StatusBadRequest, Code: ErrInvalidRequest.Error(), Message: err.Error()}
	case errors.Is(err, ErrInvalidRequestURIMethod):
		return &respond.APIError{Status: http.StatusBadRequest, Code: ErrInvalidRequestURIMethod.Error(), Message: err.Error()}
	case errors.Is(err, ErrInvalidRequestObject):
		return &respond.APIError{Status: http.StatusBadRequest, Code: ErrInvalidRequestObject.Error(), Message: err.Error()}
	case errors.Is(err, ErrRequestURIUnreachable):
		return &respond.APIError{Status: http.StatusBadGateway, Code: ErrRequestURIUnreachable.Error(), Message: "the request object could not be fetched"}
	case errors.Is(err, ErrNoMatchingCredential):
		return &respond.APIError{Status: http.StatusUnprocessableEntity, Code: ErrNoMatchingCredential.Error(), Message: "the organization holds no credential that satisfies this request"}
	case errors.Is(err, ErrNotFound):
		return &respond.APIError{Status: http.StatusNotFound, Code: "transaction_not_found", Message: "unknown presentation transaction"}
	case errors.Is(err, ErrNotPending):
		return &respond.APIError{Status: http.StatusConflict, Code: "transaction_not_pending", Message: "this presentation request has already been handled or has expired"}
	case errors.Is(err, ErrForbidden):
		return &respond.APIError{Status: http.StatusForbidden, Code: "forbidden", Message: "forbidden"}
	case errors.Is(err, ErrPresentationFailed):
		return &respond.APIError{Status: http.StatusBadGateway, Code: ErrPresentationFailed.Error(), Message: "the presentation could not be delivered to the verifier"}
	default:
		return fmt.Errorf("openid4vppresenter: %w", err)
	}
}
