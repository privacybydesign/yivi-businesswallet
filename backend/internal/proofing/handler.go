package proofing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/auth"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/diploma"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/email"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/events"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/idscan"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/ratelimit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/user"
)

// Handler serves identity proofing: the org routes (any member reads the flows
// made available to them and sends requests; defining flows, choosing which
// members may use, and managing the org's settings, API keys and webhook is
// admin-only), the API and the hosted page. The org is the proofing engine's
// tenant under its own id; nothing is provisioned first.
type Handler struct {
	service     *Service
	requireUser func(http.Handler) http.Handler
	authorize   func(http.Handler) http.Handler
	// apiCalls and apiSessions rate-limit the public API per org,
	// hostedCalls the hosted page per org, across all its links.
	apiCalls    *ratelimit.Limiter
	apiSessions *ratelimit.Limiter
	hostedCalls *ratelimit.Limiter
	// staleLinks holds each hosted link no longer live on its own, off its
	// org's hostedCalls.
	staleLinks *ratelimit.Limiter
	// authFailures holds unknown API keys and hosted links per source
	// (failureLimited).
	authFailures *ratelimit.Limiter
	// hostedSources holds the hosted page per source, valid links included.
	hostedSources *ratelimit.Limiter
	// webhookTests holds an admin's test events per org: each one is a
	// delivery the shared deliverer sends.
	webhookTests *ratelimit.Limiter
	// idempotency keeps API POST answers by Idempotency-Key; nil runs every
	// call.
	idempotency *IdempotencyStore
	// platformAdmins may pause any org's proofing.
	platformAdmins auth.PlatformAdmins
	// appBranding dresses the hosted page as the Idem app dresses the
	// session; nil leaves the page the org's own colour only.
	appBranding *AppBrandingResolver
	// events tells a hosted page when its request moves; nil leaves it to its
	// own slow polling.
	events *events.Hub
	// selfReview is who may decide their own identity check.
	selfReview auth.SelfReview
}

// SetIdempotencyStore turns on Idempotency-Key handling for the API.
func (h *Handler) SetIdempotencyStore(s *IdempotencyStore) { h.idempotency = s }

// SetAppBranding gives the hosted page the branding the Idem app shows its
// session in: the proofing look, the flow's own over the org's, when it has
// one, else the org's theme.
func (h *Handler) SetAppBranding(r *AppBrandingResolver) { h.appBranding = r }

// SetSelfReview lets whom s allows decide a check they sent or are the
// subject of.
func (h *Handler) SetSelfReview(s auth.SelfReview) { h.selfReview = s }

// SetEvents streams a hosted page's request changes from hub.
func (h *Handler) SetEvents(hub *events.Hub) { h.events = hub }

func NewHandler(service *Service, requireUser, authorize func(http.Handler) http.Handler) *Handler {
	return &Handler{
		service: service, requireUser: requireUser, authorize: authorize,
		apiCalls: ratelimit.New(apiCallLimit), apiSessions: ratelimit.New(APISessionLimit),
		hostedCalls:  ratelimit.New(hostedCallLimit),
		authFailures: newAuthFailures(), hostedSources: ratelimit.New(hostedSourceLimit),
		webhookTests: ratelimit.New(webhookTestLimit), staleLinks: ratelimit.New(staleLinkLimit),
	}
}

func newAuthFailures() *ratelimit.Limiter { return ratelimit.New(authFailureLimit) }

func (h *Handler) Register(mux *http.ServeMux) {
	// A paused org's routes stay open: the service refuses only what starts
	// proofing (CreateRequest, startHosted), so an admin can still revoke a
	// key, remove a webhook or erase data, and running sessions still settle.
	member := func(next http.Handler) http.Handler { return h.requireUser(h.authorize(next)) }
	admin := func(next http.Handler) http.Handler {
		return h.requireUser(h.authorize(organization.RequireOrgAdmin(next)))
	}
	// reviewer admits an admin and a member an admin gave the reviewer right.
	reviewer := func(next http.Handler) http.Handler {
		return h.requireUser(h.authorize(organization.RequireReviewer(next)))
	}
	mux.Handle("GET /orgs/{slug}/identity-proofing/flows", member(respond.HandlerFunc(h.listFlows)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/flows", admin(respond.HandlerFunc(h.createFlow)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/flows/check", admin(respond.HandlerFunc(h.checkFlow)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/flows/{flowID}/check", admin(respond.HandlerFunc(h.checkFlow)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/flows/{flowID}/versions", admin(respond.HandlerFunc(h.listFlowVersions)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/flows/{flowID}/hosted", admin(respond.HandlerFunc(h.getFlowHosted)))
	mux.Handle("PUT /orgs/{slug}/identity-proofing/flows/{flowID}/hosted", admin(respond.HandlerFunc(h.saveFlowHosted)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/flows/{flowID}/brand", admin(respond.HandlerFunc(h.getFlowBrand)))
	mux.Handle("PUT /orgs/{slug}/identity-proofing/flows/{flowID}/brand", admin(respond.HandlerFunc(h.saveFlowBrand)))
	// Members send sessions too, so they pick from the brands; admins keep them.
	mux.Handle("GET /orgs/{slug}/identity-proofing/brands", member(respond.HandlerFunc(h.listBrands)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/brands", admin(respond.HandlerFunc(h.createBrand)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/brands/{brandID}", admin(respond.HandlerFunc(h.getBrand)))
	mux.Handle("PUT /orgs/{slug}/identity-proofing/brands/{brandID}", admin(respond.HandlerFunc(h.updateBrand)))
	mux.Handle("DELETE /orgs/{slug}/identity-proofing/brands/{brandID}", admin(respond.HandlerFunc(h.deleteBrand)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/brands/{brandID}/logo", member(respond.HandlerFunc(h.serveBrandLogo)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/flows/{flowID}/diplomas", admin(respond.HandlerFunc(h.getFlowDiplomas)))
	mux.Handle("PUT /orgs/{slug}/identity-proofing/flows/{flowID}/diplomas", admin(respond.HandlerFunc(h.saveFlowDiplomas)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/flows/{flowID}/address", admin(respond.HandlerFunc(h.getFlowAddress)))
	mux.Handle("PUT /orgs/{slug}/identity-proofing/flows/{flowID}/address", admin(respond.HandlerFunc(h.saveFlowAddress)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/flows/{flowID}/employment", admin(respond.HandlerFunc(h.getFlowEmployment)))
	mux.Handle("PUT /orgs/{slug}/identity-proofing/flows/{flowID}/employment", admin(respond.HandlerFunc(h.saveFlowEmployment)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/flows/{flowID}/vog", admin(respond.HandlerFunc(h.getFlowVOG)))
	mux.Handle("PUT /orgs/{slug}/identity-proofing/flows/{flowID}/vog", admin(respond.HandlerFunc(h.saveFlowVOG)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/flows/{flowID}/versions", admin(respond.HandlerFunc(h.editFlow)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/flows/{flowID}/versions/{version}/activate", admin(respond.HandlerFunc(h.activateFlowVersion)))
	mux.Handle("PUT /orgs/{slug}/identity-proofing/flow-selection", admin(respond.HandlerFunc(h.configureFlows)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/data-request-flows", admin(respond.HandlerFunc(h.listDataRequestFlows)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/requests", member(respond.HandlerFunc(h.listRequests)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/overview", member(respond.HandlerFunc(h.overview)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests", member(respond.HandlerFunc(h.createRequest)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/stats", member(respond.HandlerFunc(h.stats)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/requests/{requestID}", member(respond.HandlerFunc(h.getRequest)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/requests/{requestID}/events", member(respond.HandlerFunc(h.requestEvents)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests/{requestID}/yivi/start", member(respond.HandlerFunc(h.startYivi)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests/{requestID}/claim-link", member(respond.HandlerFunc(h.claimLink)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/requests/{requestID}/app", member(respond.HandlerFunc(h.app)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/requests/{requestID}/yivi/disclosure", member(respond.HandlerFunc(h.yiviDisclosure)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests/{requestID}/document-scan/start", member(respond.HandlerFunc(h.startDocumentScan)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests/{requestID}/document-scan/finish", member(respond.HandlerFunc(h.finishDocumentScan)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests/{requestID}/method", member(respond.HandlerFunc(h.chooseMethod)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests/{requestID}/diplomas", member(respond.HandlerFunc(h.addDiplomas)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests/{requestID}/address", member(respond.HandlerFunc(h.addAddress)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests/{requestID}/employment", member(respond.HandlerFunc(h.addEmployment)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests/{requestID}/documents", member(respond.HandlerFunc(h.addDocuments)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/requests/{requestID}/address/lookup", member(respond.HandlerFunc(h.lookUpAddress)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests/{requestID}/review-items/{kind}", reviewer(respond.HandlerFunc(h.decideReviewItem)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests/{requestID}/review-items/{kind}/seal-check", reviewer(respond.HandlerFunc(h.checkSealsAgain)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/review-items/counts", member(respond.HandlerFunc(h.reviewItemCounts)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/review-items/closed", reviewer(respond.HandlerFunc(h.closedReviews)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/requests/{requestID}/review", reviewer(respond.HandlerFunc(h.decideReview)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/requests/{requestID}/result", reviewer(respond.HandlerFunc(h.requestResult)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/requests/{requestID}/data-matches", reviewer(respond.HandlerFunc(h.dataMatches)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/requests/{requestID}/data-export", reviewer(respond.HandlerFunc(h.adminDataExport)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/settings", member(respond.HandlerFunc(h.getSettings)))
	mux.Handle("PATCH /orgs/{slug}/identity-proofing/settings", admin(respond.HandlerFunc(h.updateSettings)))
	mux.Handle("PUT /orgs/{slug}/identity-proofing/settings/branding", admin(respond.HandlerFunc(h.saveBranding)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/settings/branding/mail-preview", admin(respond.HandlerFunc(h.previewBrandingMail)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/api-keys", admin(respond.HandlerFunc(h.listAPIKeys)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/api-keys", admin(respond.HandlerFunc(h.createAPIKey)))
	mux.Handle("DELETE /orgs/{slug}/identity-proofing/api-keys/{keyID}", admin(respond.HandlerFunc(h.revokeAPIKey)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/api-keys/{keyID}/secret", admin(respond.HandlerFunc(h.revealAPIKey)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/webhook", admin(respond.HandlerFunc(h.getWebhook)))
	mux.Handle("PUT /orgs/{slug}/identity-proofing/webhook", admin(respond.HandlerFunc(h.saveWebhook)))
	mux.Handle("DELETE /orgs/{slug}/identity-proofing/webhook", admin(respond.HandlerFunc(h.removeWebhook)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/webhook/rotate-secret", admin(respond.HandlerFunc(h.rotateWebhookSecret)))
	mux.Handle("POST /orgs/{slug}/identity-proofing/webhook/test", admin(respond.HandlerFunc(h.testWebhook)))
	mux.Handle("GET /orgs/{slug}/identity-proofing/webhook/deliveries", admin(respond.HandlerFunc(h.listWebhookDeliveries)))
	h.registerPublicAPI(mux)
	h.registerPublicSetupAPI(mux)
	h.registerPublicReviewAPI(mux)
	h.registerReviewLinks(mux)
	h.registerHosted(mux)
	h.registerPause(mux)
}

func orgFromRequest(r *http.Request) Org {
	// An API key acts for its own org, on the routes it shares with an admin.
	if caller, ok := r.Context().Value(apiCallerKey{}).(APIKeyCaller); ok {
		return caller.Org
	}
	org := organization.OrgFromContext(r.Context())
	return Org{ID: org.ID, Name: org.Name}
}

type flowResponse struct {
	proofingprovider.Flow
	// flowCompletable is false for a flow a recipient cannot finish with only the
	// vcmrtd app (see flowCompletable); it cannot be made available to members.
	Completable bool `json:"completable"`
	// Allowed is the admin having made the flow available to members; Default
	// is the org's default, the one a request form preselects, whoever may use it.
	Allowed bool `json:"allowed"`
	Default bool `json:"default"`
	// DiplomaMode is whether the flow asks for DUO diploma extracts after the
	// identity check; absent on a single version (create, edit, versions),
	// whose answer does not read the wallet's setting.
	DiplomaMode DiplomaMode `json:"diplomaMode,omitempty"`
	// AddressMode is whether the flow asks for the subject's postal address
	// after the identity check; absent on a single version, as DiplomaMode.
	AddressMode AddressMode `json:"addressMode,omitempty"`
	// EmploymentMode is whether the flow asks for the UWV Verzekeringsbericht
	// after the identity check; absent on a single version, as DiplomaMode.
	EmploymentMode EmploymentMode `json:"employmentMode,omitempty"`
	// VOGMode is whether the flow asks for a VOG after the identity check;
	// absent on a single version, as DiplomaMode.
	VOGMode VOGMode `json:"vogMode,omitempty"`
	// flowNeedsReferencePhoto is a flow that matches the face without reading the
	// chip: only the API can send it, with the sender's own photo.
	NeedsReferencePhoto bool `json:"needsReferencePhoto"`
	// Kind is what the flow's sessions are for (an identity check, or a
	// person asking for their data or its erasure); absent on a single
	// version, as DiplomaMode.
	Kind FlowKind `json:"kind,omitempty"`
	// HostedEnabled is the flow's "Allow sending this flow as a link" switch:
	// off, the Verify a person dialog offers only Show on this screen. Absent
	// on a single version, as DiplomaMode.
	HostedEnabled *bool `json:"hostedEnabled,omitempty"`
	// BrandID is the brand the flow's sessions wear by default; absent for
	// none.
	BrandID *uuid.UUID `json:"brandId,omitempty"`
	// HostedReturnURL is the page the flow's links send their subject back
	// to; absent for none and on a single version.
	HostedReturnURL string `json:"hostedReturnUrl,omitempty"`
	// RetentionDays is how many days an external person's data is kept at most
	// on this flow, as the on-screen page tells them; absent on a single version.
	RetentionDays int `json:"retentionDays,omitempty"`
	// YiviApp and IdemApp are whether that app can run the flow, as a
	// session's start decides it; neither on a flow the browser runs alone.
	// The wallet shows these, never its own reading of the rules.
	YiviApp bool `json:"yiviApp"`
	IdemApp bool `json:"idemApp"`
}

func newFlowResponse(f OrgFlow) flowResponse {
	if f.Steps == nil {
		f.Steps = []string{}
	}
	return flowResponse{
		Flow: f.Flow, Completable: flowCompletable(f.Flow), Allowed: f.Allowed, Default: f.Default, DiplomaMode: f.Diplomas,
		AddressMode: f.Address, EmploymentMode: f.Employment, VOGMode: f.VOG, NeedsReferencePhoto: flowNeedsReferencePhoto(f.Flow), Kind: f.Kind,
		RetentionDays: f.RetentionDays, YiviApp: yiviAppAvailable(f.Flow), IdemApp: idemAppAvailable(f.Flow),
	}
}

// newListedFlowResponse is a flow as a flow list has it, with the wallet's
// settings for it.
func newListedFlowResponse(f OrgFlow) flowResponse {
	out := newFlowResponse(f)
	out.HostedEnabled, out.HostedReturnURL = &f.HostedEnabled, f.HostedReturnURL
	out.BrandID = f.BrandID
	return out
}

// listFlows shows an admin every flow of the org and a member the ones the admin
// made available to them. Neither sees the data request flows (See my data,
// Delete my data): they are the wallet's, not flows anyone edits or picks.
func (h *Handler) listFlows(w http.ResponseWriter, r *http.Request) error {
	flows, err := h.service.Flows(r.Context(), orgFromRequest(r), flowView(r))
	if err != nil {
		return mapError(err)
	}
	out := make([]flowResponse, 0, len(flows))
	for _, f := range flows {
		if f.Kind.dataRequest() {
			continue
		}
		out = append(out, newListedFlowResponse(f))
	}
	respond.JSON(w, r, http.StatusOK, out)
	return nil
}

// listDataRequestFlows shows an admin the org's See my data and Delete my
// data flows, creating them the first time.
func (h *Handler) listDataRequestFlows(w http.ResponseWriter, r *http.Request) error {
	flows, err := h.service.DataRequestFlows(r.Context(), orgFromRequest(r))
	if err != nil {
		return mapError(err)
	}
	out := make([]flowResponse, 0, len(flows))
	for _, f := range flows {
		out = append(out, newListedFlowResponse(f))
	}
	respond.JSON(w, r, http.StatusOK, out)
	return nil
}

type flowSelectionRequest struct {
	FlowIDs       []string `json:"flowIds"`
	DefaultFlowID string   `json:"defaultFlowId"`
}

func (h *Handler) configureFlows(w http.ResponseWriter, r *http.Request) error {
	var req flowSelectionRequest
	if err := decode(r, &req); err != nil {
		return err
	}
	org := orgFromRequest(r)
	if err := h.service.ConfigureFlows(r.Context(), org, FlowSelection(req)); err != nil {
		return mapError(err)
	}
	return h.listFlows(w, r)
}

func (h *Handler) createFlow(w http.ResponseWriter, r *http.Request) error {
	var spec proofingprovider.FlowSpec
	if err := decode(r, &spec); err != nil {
		return err
	}
	flow, err := h.service.CreateFlow(r.Context(), orgFromRequest(r), spec)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusCreated, newFlowResponse(OrgFlow{Flow: flow}))
	return nil
}

// flowCheckResponse is what saving the body would make of it: the apps that
// can run it, or neither when the browser runs it alone.
type flowCheckResponse struct {
	BrowserOnly bool `json:"browserOnly"`
	YiviApp     bool `json:"yiviApp"`
	IdemApp     bool `json:"idemApp"`
	// DocumentProviders are the document scan services this deployment has
	// for the document photo, its default first: the editor offers those.
	DocumentProviders []string `json:"documentProviders"`
}

// checkFlow answers what saving the body as a new flow, or as the next
// version of the flow named, would do, and saves nothing. A body saving
// refuses is refused here with the same error.
func (h *Handler) checkFlow(w http.ResponseWriter, r *http.Request) error {
	var spec proofingprovider.FlowSpec
	if err := decode(r, &spec); err != nil {
		return err
	}
	check, err := h.service.CheckFlow(r.Context(), orgFromRequest(r), r.PathValue("flowID"), spec)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, flowCheckResponse{
		BrowserOnly: check.Flow.BrowserOnly, YiviApp: check.YiviApp, IdemApp: check.IdemApp,
		DocumentProviders: append([]string{}, h.service.DocumentProviders()...),
	})
	return nil
}

// editFlow saves the body as the next version of the flow, active at once.
func (h *Handler) editFlow(w http.ResponseWriter, r *http.Request) error {
	var spec proofingprovider.FlowSpec
	if err := decode(r, &spec); err != nil {
		return err
	}
	flow, err := h.service.EditFlow(r.Context(), orgFromRequest(r), r.PathValue("flowID"), spec)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusCreated, newFlowResponse(OrgFlow{Flow: flow}))
	return nil
}

func (h *Handler) listFlowVersions(w http.ResponseWriter, r *http.Request) error {
	versions, err := h.service.FlowVersions(r.Context(), orgFromRequest(r), r.PathValue("flowID"))
	if err != nil {
		return mapError(err)
	}
	out := make([]flowResponse, 0, len(versions))
	for _, f := range versions {
		out = append(out, newFlowResponse(OrgFlow{Flow: f}))
	}
	respond.JSON(w, r, http.StatusOK, out)
	return nil
}

func (h *Handler) activateFlowVersion(w http.ResponseWriter, r *http.Request) error {
	version, err := strconv.Atoi(r.PathValue("version"))
	if err != nil || version < 1 {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: "version must be a positive number"}
	}
	flow, err := h.service.ActivateFlowVersion(r.Context(), orgFromRequest(r), r.PathValue("flowID"), version)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, newFlowResponse(OrgFlow{Flow: flow}))
	return nil
}

type requestResponse struct {
	ID uuid.UUID `json:"id"`
	// RequestedByID is the member who sent it: absent for one the API created,
	// and once the member's user is gone. A reviewer does not decide a check
	// they sent (ErrOwnReview).
	RequestedByID   *uuid.UUID `json:"requestedById,omitempty"`
	RequestedByName string     `json:"requestedByName"`
	APIKeyName      string     `json:"apiKeyName,omitempty"`
	SubjectUserID   *uuid.UUID `json:"subjectUserId,omitempty"`
	// External is a request for an external person, not a member.
	External     bool   `json:"external"`
	SubjectName  string `json:"subjectName"`
	SubjectEmail string `json:"subjectEmail"`
	// ProofedName is the name read off an external person's approved document,
	// until its retention clears it.
	ProofedName string `json:"proofedName,omitempty"`
	FlowID      string `json:"flowId"`
	FlowName    string `json:"flowName"`
	FlowVersion int    `json:"flowVersion,omitempty"`
	// Method is the app the session was created for, then the one the engine reports
	// the subject used; absent on a request from before the choice existed.
	Method         string `json:"method,omitempty"`
	Status         Status `json:"status"`
	AssuranceLevel string `json:"assuranceLevel,omitempty"`
	EIDASLevel     string `json:"eidasLevel,omitempty"`
	// RequiredAssuranceLevel is the level the flow demanded at send, which a
	// rejection for falling short names.
	RequiredAssuranceLevel string     `json:"requiredAssuranceLevel,omitempty"`
	ErrorCode              string     `json:"errorCode,omitempty"`
	LinkExpiresAt          time.Time  `json:"linkExpiresAt"`
	CreatedAt              time.Time  `json:"createdAt"`
	CompletedAt            *time.Time `json:"completedAt,omitempty"`
	// PurgeAt is when the session's personal data is due to be purged;
	// PurgedAt when it was.
	PurgeAt  *time.Time `json:"purgeAt,omitempty"`
	PurgedAt *time.Time `json:"purgedAt,omitempty"`
	// DiplomaMode is whether the request asks for DUO diploma extracts;
	// Diplomas the ones it holds, and DiplomasUntil when the subject can last
	// add one (absent until the identity is approved).
	DiplomaMode   DiplomaMode       `json:"diplomaMode"`
	Diplomas      []diplomaResponse `json:"diplomas"`
	DiplomasUntil *time.Time        `json:"diplomasUntil,omitempty"`
	// AddressMode is whether the request asks for the subject's postal
	// address; Address the one they entered, and AddressUntil when they can
	// last enter it (absent until the identity is approved, and once entered).
	AddressMode  AddressMode `json:"addressMode"`
	Address      *Address    `json:"address,omitempty"`
	AddressUntil *time.Time  `json:"addressUntil,omitempty"`
	// AddressReview is a self-declared address's review: pending, confirmed
	// or rejected.
	AddressReview AddressReview `json:"addressReview,omitempty"`
	// AddressReviewedAt is when a reviewer decided it.
	AddressReviewedAt *time.Time `json:"addressReviewedAt,omitempty"`
	// StepReviewDueAt is when the first waiting step review lapses.
	StepReviewDueAt *time.Time `json:"stepReviewDueAt,omitempty"`
	// IdentityReviewedAt is when a reviewer last decided the identity.
	IdentityReviewedAt *time.Time `json:"identityReviewedAt,omitempty"`
	// Decisions are the reviewers' decisions, with their reasons: only on
	// GET .../requests/{id}, for an admin or a reviewer (decisionsFor).
	Decisions []decisionResponse `json:"decisions,omitempty"`
	// EmploymentMode is whether the request asks for the UWV
	// Verzekeringsbericht; Employment what was kept of it, and EmploymentUntil
	// when the subject can last upload it (absent until the identity is
	// approved, and once kept).
	EmploymentMode  EmploymentMode `json:"employmentMode"`
	Employment      *Employment    `json:"employment,omitempty"`
	EmploymentUntil *time.Time     `json:"employmentUntil,omitempty"`
	// VOGMode is whether the request asks for a VOG; VOG what was kept of it,
	// and VOGUntil when the subject can last upload it (absent until the
	// identity is approved, and once kept).
	VOGMode  VOGMode    `json:"vogMode"`
	VOG      *VOG       `json:"vog,omitempty"`
	VOGUntil *time.Time `json:"vogUntil,omitempty"`
	// ExpectedSubject is a request for one known person: only subjectName,
	// born on the date it was sent with, is approved.
	ExpectedSubject bool `json:"expectedSubject"`
	// Test is a request made while the org was in test mode.
	Test bool `json:"test,omitempty"`
	// BrandID is the brand the request wears; absent for none.
	BrandID *uuid.UUID `json:"brandId,omitempty"`
	// ReviewReason is why the kept Verzekeringsbericht went to review
	// (no_current_employment, current_benefit, current_other_income); absent
	// otherwise. EmploymentReview is where that review stands, and
	// EmploymentReviewedAt when it was decided or lapsed.
	ReviewReason         string      `json:"reviewReason,omitempty"`
	EmploymentReview     ReviewState `json:"employmentReview,omitempty"`
	EmploymentReviewedAt *time.Time  `json:"employmentReviewedAt,omitempty"`
	// DiplomasReview is where the kept extracts' review stands, and
	// DiplomasReviewedAt when it was decided or lapsed.
	DiplomasReview     ReviewState `json:"diplomasReview,omitempty"`
	DiplomasReviewedAt *time.Time  `json:"diplomasReviewedAt,omitempty"`
	// UncheckedDiplomas is how many extracts, and UncheckedEmployment whether
	// the statement, wait for a reviewer to check their seal again: it could
	// not be checked at upload. Their step cannot be confirmed before.
	UncheckedDiplomas   int  `json:"uncheckedDiplomas,omitempty"`
	UncheckedEmployment bool `json:"uncheckedEmployment,omitempty"`
	// SealChecks are those files, waiting or decided, by name and outcome.
	SealChecks []SealCheck `json:"sealChecks,omitempty"`
	// Steps are the extra steps the flow asks for, each with its own outcome
	// beside the identity's.
	Steps []StepOutcome `json:"steps"`
	// FlowAlwaysReview is a request in review whose flow version sends every
	// session to review.
	FlowAlwaysReview bool `json:"flowAlwaysReview,omitempty"`
	// CheckReviewReasons is every reason the engine sent a request in review
	// there; absent otherwise.
	CheckReviewReasons []proofingprovider.ReviewReason `json:"checkReviewReasons,omitempty"`
	// FlowKind is what the session is for; a data request goes to review once
	// the person is proven. DataExportUntil is until when an approved "see my
	// data" request's data downloads.
	FlowKind        FlowKind   `json:"flowKind"`
	DataExportUntil *time.Time `json:"dataExportUntil,omitempty"`
	// DocumentScan is the document photo the on-screen page takes in the
	// browser: pending or done; absent when the flow takes none.
	DocumentScan string `json:"documentScan,omitempty"`
	// AppDone is an Idem session whose app did its part: the page shows the
	// document scan, which comes after it.
	AppDone bool `json:"appDone,omitempty"`
}

// withDiplomas adds the extracts a request holds to its response.
func (r requestResponse) withDiplomas(diplomas []Diploma) requestResponse {
	r.Diplomas = newDiplomaResponses(diplomas)
	return r
}

// checkReviewReasons is why the engine sent req to review, while it waits there.
func checkReviewReasons(req Request, now time.Time) []proofingprovider.ReviewReason {
	if req.EffectiveStatus(now) != StatusNeedsReview {
		return nil
	}
	return req.CheckReviewReasons
}

func newRequestResponse(req Request, now time.Time) requestResponse {
	return requestResponse{
		DiplomaMode: diplomaModeOf(req), Diplomas: []diplomaResponse{}, DiplomasUntil: diplomasUntil(req),
		AddressMode: addressModeOf(req), Address: req.SubjectAddress, AddressUntil: addressUntil(req), AddressReview: req.AddressReview,
		AddressReviewedAt: req.AddressReviewedAt, StepReviewDueAt: req.StepReviewDueAt,
		IdentityReviewedAt: req.IdentityReviewedAt,
		EmploymentMode:     employmentModeOf(req), Employment: req.SubjectEmployment, EmploymentUntil: employmentUntil(req),
		VOGMode: vogModeOf(req), VOG: req.SubjectVOG, VOGUntil: vogUntil(req),
		ID: req.ID, RequestedByID: req.RequestedBy, RequestedByName: req.RequestedByName, APIKeyName: req.APIKeyName, SubjectUserID: req.SubjectUserID,
		External:    req.External(),
		SubjectName: req.SubjectName, SubjectEmail: req.SubjectEmail, ProofedName: req.ProofedName,
		FlowID: req.FlowID, FlowName: req.FlowName, FlowVersion: req.FlowVersion, Method: string(req.Method), Status: req.EffectiveStatus(now),
		AssuranceLevel: req.AssuranceLevel, EIDASLevel: req.EIDASLevel, ErrorCode: req.ErrorCode,
		RequiredAssuranceLevel: req.RequiredAssuranceLevel,
		LinkExpiresAt:          req.LinkExpiresAt, CreatedAt: req.CreatedAt, CompletedAt: req.CompletedAt,
		PurgeAt: req.PurgeAt, PurgedAt: req.PurgedAt, ExpectedSubject: req.ExpectsSubject, Test: req.Test, DocumentScan: documentScanState(req),
		AppDone:            req.appDone,
		CheckReviewReasons: checkReviewReasons(req, now),
		ReviewReason:       req.ReviewReason, EmploymentReview: req.EmploymentReview, EmploymentReviewedAt: req.EmploymentReviewedAt,
		DiplomasReview: req.DiplomasReview, DiplomasReviewedAt: req.DiplomasReviewedAt,
		UncheckedDiplomas: req.UncheckedDiplomas, UncheckedEmployment: req.UncheckedEmployment,
		SealChecks: req.SealChecks,
		Steps:      req.Steps(now),
		FlowKind:   req.FlowKind, DataExportUntil: req.DataExportUntil, BrandID: req.BrandID,
	}
}

// flowKindDataRequest is ?flowKind='s one value: the data requests, of either
// kind.
const flowKindDataRequest = "data_request"

// listRequests shows an admin every request of the org and a member the ones they
// sent; ?subjectUserId= narrows either to the ones proofing one member,
// ?subjectKind= to those sent to members or to external people, ?flowId= to
// those sent on one flow, ?status= to those that read in one status, expired
// and cancelled included, and ?flowKind=data_request to the data requests. A
// member with the reviewer right also sees the org's requests for a list
// ReviewScopeReviews holds whole: those waiting for review and the data
// requests (listsEveryRequest).
func (h *Handler) listRequests(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	filter, err := requestFilterFrom(r.URL.Query())
	if err != nil {
		return err
	}
	if !listsEveryRequest(r.Context(), filter) {
		id := auth.UserFromContext(r.Context()).ID
		filter.RequestedBy = &id
	}
	reqs, err := h.service.Requests(r.Context(), org.ID, filter)
	if err != nil {
		return mapError(err)
	}
	out, err := h.listedResponses(r.Context(), reqs)
	if err != nil {
		return err
	}
	respond.JSON(w, r, http.StatusOK, out)
	return nil
}

// closedReviews is the Reviews page's Closed tab in one read (ClosedReviews):
// the org's, for an admin and for a reviewer, as the page lists it.
func (h *Handler) closedReviews(w http.ResponseWriter, r *http.Request) error {
	reqs, err := h.service.Requests(r.Context(), orgFromRequest(r).ID, RequestFilter{ClosedReviews: true})
	if err != nil {
		return mapError(err)
	}
	out, err := h.listedResponses(r.Context(), reqs)
	if err != nil {
		return err
	}
	respond.JSON(w, r, http.StatusOK, out)
	return nil
}

// listedResponses is reqs as a list shows them, each with its diplomas.
func (h *Handler) listedResponses(ctx context.Context, reqs []Request) ([]requestResponse, error) {
	ids := make([]uuid.UUID, 0, len(reqs))
	for _, req := range reqs {
		ids = append(ids, req.ID)
	}
	diplomas, err := h.service.RequestDiplomas(ctx, ids)
	if err != nil {
		return nil, mapError(err)
	}
	now := time.Now()
	always, err := h.service.AlwaysReviewed(ctx, reqs, now)
	if err != nil {
		return nil, mapError(err)
	}
	out := make([]requestResponse, 0, len(reqs))
	for _, req := range reqs {
		res := requestResponseFor(ctx, req, diplomas[req.ID], now)
		res.FlowAlwaysReview = always[req.ID]
		out = append(out, res)
	}
	return out, nil
}

// requestResponseFor is req's response as the caller sees it: a member who
// reaches it only for its steps' reviews (onlyStepReviews) gets it without
// its proofed name, and without its address, employment and diplomas unless
// they review that step: deciding a step needs only the step.
func requestResponseFor(ctx context.Context, req Request, diplomas []Diploma, now time.Time) requestResponse {
	return requestResponseLimited(req, diplomas, now, onlyStepReviews(ctx, req))
}

// requestResponseLimited is req's response, holding only its steps' reviews
// when stepsOnly (requestResponseFor).
func requestResponseLimited(req Request, diplomas []Diploma, now time.Time, stepsOnly bool) requestResponse {
	out := newRequestResponse(req, now)
	if stepsOnly {
		out.ProofedName = ""
		if req.AddressReview == "" {
			out.Address = nil
		}
		if req.EmploymentReview == "" {
			out.Employment = nil
		}
		out.SealChecks = slices.DeleteFunc(slices.Clone(out.SealChecks), func(c SealCheck) bool {
			return req.stepReview(c.Kind) == ""
		})
		if req.DiplomasReview == "" {
			return out
		}
	}
	return out.withDiplomas(diplomas)
}

// onlyStepReviews reports whether the caller reaches req only for its steps'
// reviews: not an admin, not its sender, and not on the Reviews page for the
// request itself.
func onlyStepReviews(ctx context.Context, req Request) bool {
	if organization.ActsAsAdmin(ctx) {
		return false
	}
	caller := auth.UserFromContext(ctx).ID
	return (req.RequestedBy == nil || *req.RequestedBy != caller) && !ReviewScopeReviews.reaches(req)
}

// requestFilterFrom reads a request list's filter from its query, refusing a
// value it does not know.
func requestFilterFrom(query url.Values) (RequestFilter, error) {
	var filter RequestFilter
	if raw := query.Get("subjectUserId"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return RequestFilter{}, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: "invalid subject user id"}
		}
		filter.SubjectUserID = &id
	}
	if raw := query.Get("subjectKind"); raw != "" {
		kind := SubjectKind(raw)
		if kind != SubjectMember && kind != SubjectExternal {
			return RequestFilter{}, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: "subjectKind must be member or external"}
		}
		filter.SubjectKind = &kind
	}
	if raw := query.Get("flowId"); raw != "" {
		filter.FlowID = &raw
	}
	if raw := query.Get("status"); raw != "" {
		status := Status(raw)
		if !status.known() {
			return RequestFilter{}, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: "status must be pending, in_progress, needs_review, approved, rejected, expired or cancelled"}
		}
		filter.Status = &status
	}
	if raw := query.Get("flowKind"); raw != "" {
		if raw != flowKindDataRequest {
			return RequestFilter{}, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: "flowKind must be " + flowKindDataRequest}
		}
		filter.DataRequests = true
	}
	if err := reviewFilterFrom(query, &filter); err != nil {
		return RequestFilter{}, err
	}
	filter.WaitingReviews = query.Get("waiting") == "true"
	return filter, nil
}

// reviewFilterFrom reads ?reviewKind and ?reviewState, which needs a kind.
func reviewFilterFrom(query url.Values, filter *RequestFilter) error {
	if raw := query.Get("reviewKind"); raw != "" {
		kind := ReviewKind(raw)
		if !kind.known() {
			return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: "reviewKind must be identity, address, employment or data_request"}
		}
		filter.ReviewKind = &kind
	}
	if raw := query.Get("reviewState"); raw != "" {
		state := ReviewState(raw)
		if !state.known() {
			return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: "reviewState must be pending, confirmed, rejected or lapsed"}
		}
		if filter.ReviewKind == nil {
			return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: "reviewState needs a reviewKind"}
		}
		filter.ReviewState = &state
	}
	return nil
}

// listsEveryRequest reports whether the caller lists the org's requests whoever
// sent them: an admin always, a reviewer only a list ReviewScopeReviews holds
// whole, the requests waiting for review (?status=needs_review) or the data
// requests (?flowKind=data_request), the review items of a kind, waiting or
// decided (?reviewKind=), or everything that waits (?waiting=true). Any other
// list is the ones they sent.
func listsEveryRequest(ctx context.Context, filter RequestFilter) bool {
	if organization.ActsAsAdmin(ctx) {
		return true
	}
	if !organization.MayReview(ctx) {
		return false
	}
	return filter.DataRequests || (filter.Status != nil && *filter.Status == StatusNeedsReview) ||
		filter.ReviewKind != nil || filter.WaitingReviews
}

// reviewScope is the requests the caller reaches on a review route, which
// RequireReviewer let them onto: an admin every one, a member with the reviewer
// right what the Reviews page shows.
func reviewScope(ctx context.Context) ReviewScope {
	if organization.ActsAsAdmin(ctx) {
		return ReviewScopeAll
	}
	return ReviewScopeReviews
}

// invalidRequestIDMessage is the 400 to a request id parseRequestID cannot read.
const invalidRequestIDMessage = "invalid request id"

// parseRequestID reads a request id as the dashboard has it (a UUID) or as the
// API and webhooks show it (a ps_ id), so either can be looked up.
func parseRequestID(s string) (uuid.UUID, error) {
	if id, ok := parsePublicSessionID(s); ok {
		return id, nil
	}
	return uuid.Parse(s)
}

// sentRequestTarget is the request a per-request route names, and the caller
// it is scoped to: nil for an admin, who reaches every request of the org, else
// the member, who reaches only the ones they sent.
func sentRequestTarget(r *http.Request) (uuid.UUID, *uuid.UUID, error) {
	id, err := parseRequestID(r.PathValue("requestID"))
	if err != nil {
		return uuid.Nil, nil, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: invalidRequestIDMessage}
	}
	if organization.ActsAsAdmin(r.Context()) {
		return id, nil, nil
	}
	caller := auth.UserFromContext(r.Context()).ID
	return id, &caller, nil
}

// mayOpen reports whether a caller who is not an admin opens req: one they sent,
// or as a reviewer one the Reviews page shows (ReviewScopeReviews).
func mayOpen(ctx context.Context, req Request, caller uuid.UUID) bool {
	if req.RequestedBy != nil && *req.RequestedBy == caller {
		return true
	}
	return organization.MayReview(ctx) && ReviewScopeReviews.reachesStepReview(req)
}

// getRequest is one request, re-checked in the engine: what the on-screen page polls.
func (h *Handler) getRequest(w http.ResponseWriter, r *http.Request) error {
	id, requestedBy, err := sentRequestTarget(r)
	if err != nil {
		return err
	}
	req, err := h.service.RequestIf(r.Context(), orgFromRequest(r).ID, id, func(req Request) bool {
		return requestedBy == nil || mayOpen(r.Context(), req, *requestedBy)
	})
	if err != nil {
		return mapError(err)
	}
	diplomas, err := h.service.RequestDiplomas(r.Context(), []uuid.UUID{req.ID})
	if err != nil {
		return mapError(err)
	}
	out := requestResponseFor(r.Context(), req, diplomas[req.ID], time.Now())
	if out.Decisions, err = h.decisionsFor(r.Context(), req); err != nil {
		return mapError(err)
	}
	always, err := h.service.AlwaysReviewed(r.Context(), []Request{req}, time.Now())
	if err != nil {
		return mapError(err)
	}
	out.FlowAlwaysReview = always[req.ID]
	respond.JSON(w, r, http.StatusOK, out)
	return nil
}

// decisionResponse is a reviewer's decision on the request (Decision).
type decisionResponse struct {
	Kind      DecisionKind `json:"kind"`
	Outcome   string       `json:"outcome"`
	Reason    string       `json:"reason,omitempty"`
	ErrorCode string       `json:"errorCode,omitempty"`
	DecidedBy string       `json:"decidedBy,omitempty"`
	DecidedAt time.Time    `json:"decidedAt"`
}

// decisionsFor is what reviewers decided on req, with their reasons, for an
// admin or a reviewer: those who read the reasons in its timeline and on the
// Reviews page. A member who only sent it gets none, as their timeline leaves
// the reasons out. One reached only for its steps' reviews (onlyStepReviews)
// gets the steps' decisions alone, plus the identity's once a reviewer decided
// it, as the Reviews page lists that check as closed.
func (h *Handler) decisionsFor(ctx context.Context, req Request) ([]decisionResponse, error) {
	if !organization.ActsAsAdmin(ctx) && !organization.MayReview(ctx) {
		return nil, nil
	}
	decisions, err := h.service.RequestDecisions(ctx, req.OrganizationID, req.ID)
	if err != nil {
		return nil, err
	}
	stepsOnly := onlyStepReviews(ctx, req) && req.IdentityReviewedAt == nil
	out := []decisionResponse{}
	for _, d := range decisions {
		if stepsOnly && d.Kind == DecisionReview {
			continue
		}
		out = append(out, decisionResponse(d))
	}
	return out, nil
}

// reviewDecisionRequest is a reviewer's decision on a request under review:
// decision "approve" or "reject", a required reason, and for a rejection an
// optional errorCode.
type reviewDecisionRequest struct {
	Decision  string `json:"decision"`
	Reason    string `json:"reason"`
	ErrorCode string `json:"errorCode"`
	// RequestIDs are the matched sessions approving a data request takes;
	// absent takes them all.
	RequestIDs []uuid.UUID `json:"requestIds"`
}

func (h *Handler) decideReview(w http.ResponseWriter, r *http.Request) error {
	id, err := parseRequestID(r.PathValue("requestID"))
	if err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: invalidRequestIDMessage}
	}
	var body reviewDecisionRequest
	if err := decode(r, &body); err != nil {
		return err
	}
	if body.Decision != "approve" && body.Decision != "reject" {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: "decision is approve or reject"}
	}
	caller := auth.UserFromContext(r.Context())
	req, err := h.service.DecideReview(r.Context(), orgFromRequest(r).ID, id, string(caller.Email),
		ReviewInput{
			Approve: body.Decision == "approve", ErrorCode: body.ErrorCode, Reason: body.Reason, RequestIDs: body.RequestIDs,
			ReviewerID: caller.ID, Scope: reviewScope(r.Context()), OwnAllowed: h.selfReview.Allows(caller.Email),
		})
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, newRequestResponse(req, time.Now()))
	return nil
}

// reviewItemRequest is a reviewer's decision on a review item: decision
// "confirm" or "reject", the required reason, and for rejecting a session's
// own review an optional errorCode.
type reviewItemRequest struct {
	Decision  string `json:"decision"`
	Reason    string `json:"reason"`
	ErrorCode string `json:"errorCode"`
}

func (h *Handler) decideReviewItem(w http.ResponseWriter, r *http.Request) error {
	id, err := parseRequestID(r.PathValue("requestID"))
	if err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: invalidRequestIDMessage}
	}
	kind := ReviewKind(r.PathValue("kind"))
	if !kind.known() {
		return &respond.APIError{Status: http.StatusNotFound, Code: "not_found", Message: "no such review item kind"}
	}
	var body reviewItemRequest
	if err := decode(r, &body); err != nil {
		return err
	}
	if body.Decision != "confirm" && body.Decision != "reject" {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: "decision is confirm or reject"}
	}
	caller := auth.UserFromContext(r.Context())
	req, err := h.service.DecideReviewItem(r.Context(), orgFromRequest(r).ID, id, kind, string(caller.Email), ReviewItemInput{
		Confirm: body.Decision == "confirm", Reason: body.Reason, ErrorCode: body.ErrorCode, ReviewerID: caller.ID,
		Scope: reviewScope(r.Context()), OwnAllowed: h.selfReview.Allows(caller.Email),
	})
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, requestResponseFor(r.Context(), req, nil, time.Now()))
	return nil
}

// checkSealsAgain checks the seals of a step's files that could not be
// checked at upload, for the reviewer of its waiting item.
func (h *Handler) checkSealsAgain(w http.ResponseWriter, r *http.Request) error {
	id, err := parseRequestID(r.PathValue("requestID"))
	if err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: invalidRequestIDMessage}
	}
	kind := ReviewKind(r.PathValue("kind"))
	if !kind.known() {
		return &respond.APIError{Status: http.StatusNotFound, Code: "not_found", Message: "no such review item kind"}
	}
	caller := auth.UserFromContext(r.Context())
	req, err := h.service.CheckSealsAgain(r.Context(), orgFromRequest(r).ID, id, kind, StepReviewInput{
		ReviewerID: caller.ID, Scope: reviewScope(r.Context()), OwnAllowed: h.selfReview.Allows(caller.Email),
	})
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, requestResponseFor(r.Context(), req, nil, time.Now()))
	return nil
}

// reviewItemCountsResponse is what waits: sessions per kind, all of them, and
// those waiting for a step, each once.
type reviewItemCountsResponse struct {
	Counts       map[ReviewKind]int `json:"counts"`
	Sessions     int                `json:"sessions"`
	StepSessions int                `json:"stepSessions"`
}

// reviewItemCounts is what waits for a reviewer. Every member's page asks, so
// it need not learn the caller's rights first; who cannot decide is told that
// nothing waits for them, never the org's numbers.
func (h *Handler) reviewItemCounts(w http.ResponseWriter, r *http.Request) error {
	var tally ReviewTally
	if organization.MayReview(r.Context()) {
		var err error
		if tally, err = h.service.ReviewCounts(r.Context(), orgFromRequest(r).ID); err != nil {
			return mapError(err)
		}
	} else {
		tally.Kinds = make(map[ReviewKind]int, len(ReviewKinds))
		for _, kind := range ReviewKinds {
			tally.Kinds[kind] = 0
		}
	}
	respond.JSON(w, r, http.StatusOK, reviewItemCountsResponse{
		Counts: tally.Kinds, Sessions: tally.Sessions, StepSessions: tally.StepSessions,
	})
	return nil
}

// claimLinkResponse is a fresh vcmrtd link for the Idem app, shown as a QR.
type claimLinkResponse struct {
	DeepLink  string    `json:"deepLink"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func (h *Handler) claimLink(w http.ResponseWriter, r *http.Request) error {
	id, requestedBy, err := sentRequestTarget(r)
	if err != nil {
		return err
	}
	claim, err := h.service.ClaimLink(r.Context(), orgFromRequest(r).ID, id, requestedBy)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, claimLinkResponse{DeepLink: claim.DeepLink, ExpiresAt: claim.ExpiresAt})
	return nil
}

// appResponse is where a running Idem request's phone is: waiting, connected
// or away.
type appResponse struct {
	App proofingprovider.App `json:"app"`
}

func (h *Handler) app(w http.ResponseWriter, r *http.Request) error {
	id, requestedBy, err := sentRequestTarget(r)
	if err != nil {
		return err
	}
	app, err := h.service.App(r.Context(), orgFromRequest(r).ID, id, requestedBy)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, appResponse{App: app})
	return nil
}

type yiviStartResponse struct {
	// WalletLink is the openid4vp:// request the subject's Yivi app opens.
	WalletLink string    `json:"walletLink"`
	ExpiresAt  time.Time `json:"expiresAt"`
}

// yiviBrowserHeader carries the page's own random key, which ties a Yivi
// disclosure to its browser. Not a cookie: an org may embed the page, and
// browsers keep a cookie from an embedded one.
const yiviBrowserHeader = "X-Yivi-Browser"

func (h *Handler) startYivi(w http.ResponseWriter, r *http.Request) error {
	id, requestedBy, err := sentRequestTarget(r)
	if err != nil {
		return err
	}
	started, err := h.service.StartYivi(r.Context(), orgFromRequest(r).ID, id, requestedBy, r.Header.Get(yiviBrowserHeader))
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, yiviStartResponse(started))
	return nil
}

type yiviDisclosureResponse struct {
	// Done is false while the subject has not finished in the Yivi app.
	Done bool `json:"done"`
	// WaitsForDocumentScan: the subject finished in the Yivi app, and the
	// document scan, which comes after it, decides the session.
	WaitsForDocumentScan bool `json:"waitsForDocumentScan,omitempty"`
	// OK is the disclosure approving the session; false rejected it, and Code
	// says why.
	OK   bool   `json:"ok"`
	Code string `json:"code,omitempty"`
}

func (h *Handler) yiviDisclosure(w http.ResponseWriter, r *http.Request) error {
	id, requestedBy, err := sentRequestTarget(r)
	if err != nil {
		return err
	}
	disclosure, err := h.service.YiviDisclosure(r.Context(), orgFromRequest(r).ID, id, requestedBy, r.Header.Get(yiviBrowserHeader))
	return writeYiviDisclosure(w, r, disclosure, err)
}

// writeYiviDisclosure answers a Yivi disclosure poll: not done while pending.
func writeYiviDisclosure(w http.ResponseWriter, r *http.Request, disclosure proofingprovider.YiviDisclosure, err error) error {
	if errors.Is(err, ErrDisclosurePending) {
		respond.JSON(w, r, http.StatusOK, yiviDisclosureResponse{})
		return nil
	}
	if errors.Is(err, ErrDocumentScanPending) {
		respond.JSON(w, r, http.StatusOK, yiviDisclosureResponse{WaitsForDocumentScan: true})
		return nil
	}
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, yiviDisclosureResponse{
		Done: true, OK: disclosure.OK, Code: disclosure.Code,
	})
	return nil
}

// requestEvents is one request's timeline, oldest first: every audit event
// about it (sent, session created and started, outcome, expiry). An admin sees
// any request's in full, a member only one they sent, trimmed (memberTimeline).
func (h *Handler) requestEvents(w http.ResponseWriter, r *http.Request) error {
	id, requestedBy, err := sentRequestTarget(r)
	if err != nil {
		return err
	}
	events, err := h.service.RequestEvents(r.Context(), orgFromRequest(r).ID, id, requestedBy)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, struct {
		Events []audit.Event `json:"events"`
	}{events})
	return nil
}

// createRequestRequest names a member (userId), or an external person by
// e-mail address and optional name (with a birth date: only that person).
// Method (idem_app, the default, or yivi_app) is the app the subject proofs
// with, Channel (email, the default, or on_screen) how the session reaches them.
type createRequestRequest struct {
	UserID  uuid.UUID               `json:"userId"`
	Email   string                  `json:"email"`
	Name    string                  `json:"name"`
	FlowID  string                  `json:"flowId"`
	Method  proofingprovider.Method `json:"method"`
	Channel Channel                 `json:"channel"`
	// FlowKind data_access or data_erasure sends a data request, on the org's
	// standard flow of that kind, instead of an identity check on FlowID.
	FlowKind FlowKind `json:"flowKind"`
	// Language is the sender's wallet language (en/nl).
	Language email.Locale `json:"language"`
	// BirthDate (YYYY-MM-DD) with Name makes an external request one for
	// that person only.
	BirthDate string `json:"birthDate"`
	// Redirect false ends a link on its own done screen, though its flow has
	// a return page.
	Redirect *bool `json:"redirect"`
	// BrandID is the org's brand an external person's request wears.
	BrandID *uuid.UUID `json:"brandId"`
}

type createRequestResponse struct {
	requestResponse
	// MailSent is false when the org's mail could not be sent; the request
	// stands, but the recipient never got its link.
	MailSent bool `json:"mailSent"`
	// DeepLink is an on-screen Idem session's vcmrtd link, for the page to show
	// as the QR code; absent for a mailed request and a Yivi one.
	DeepLink          string     `json:"deepLink,omitempty"`
	DeepLinkExpiresAt *time.Time `json:"deepLinkExpiresAt,omitempty"`
	// HostedURL is a hosted request's link (channel hosted), for the member
	// to hand the external person; valid hostedLinkTTL.
	HostedURL string `json:"hostedUrl,omitempty"`
}

func (h *Handler) createRequest(w http.ResponseWriter, r *http.Request) error {
	var body createRequestRequest
	if err := decode(r, &body); err != nil {
		return err
	}
	caller := auth.UserFromContext(r.Context())
	sent, err := h.service.CreateRequest(r.Context(), orgFromRequest(r),
		Requester{UserID: caller.ID, Name: displayName(caller), Admin: organization.ActsAsAdmin(r.Context())}, NewRequest{
			SubjectUserID: body.UserID,
			SubjectEmail:  body.Email, SubjectName: body.Name, SubjectBirthDate: body.BirthDate, FlowID: body.FlowID,
			FlowKind: body.FlowKind, Method: body.Method, Channel: body.Channel, Language: body.Language,
			NoRedirect: body.Redirect != nil && !*body.Redirect, BrandID: body.BrandID,
		})
	if err != nil {
		return mapError(err)
	}
	out := createRequestResponse{
		requestResponse: newRequestResponse(sent.Request, time.Now()), MailSent: sent.MailSent, HostedURL: sent.HostedURL,
	}
	if body.Channel == ChannelOnScreen && sent.DeepLink != "" {
		out.DeepLink, out.DeepLinkExpiresAt = sent.DeepLink, &sent.DeepLinkExpiresAt
	}
	respond.JSON(w, r, http.StatusCreated, out)
	return nil
}

func displayName(u user.User) string {
	if u.PreferredName != nil && strings.TrimSpace(*u.PreferredName) != "" {
		return strings.TrimSpace(*u.PreferredName)
	}
	if name := strings.TrimSpace(u.GivenNames + " " + u.LastName); name != "" {
		return name
	}
	return string(u.Email)
}

type statsRowResponse struct {
	FlowID      string `json:"flowId"`
	Sessions    int    `json:"sessions"`
	Approved    int    `json:"approved"`
	Rejected    int    `json:"rejected"`
	NeedsReview int    `json:"needsReview"`
	Expired     int    `json:"expired"`
	Cancelled   int    `json:"cancelled"`
}

type statsResponse struct {
	Since time.Time          `json:"since"`
	Rows  []statsRowResponse `json:"rows"`
}

// stats counts the external requests of the last statsWindow per flow: an
// admin's over every request of the org, a member's over the ones they sent, as
// listRequests shows them.
func (h *Handler) stats(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	var requestedBy *uuid.UUID
	if !organization.ActsAsAdmin(r.Context()) {
		id := auth.UserFromContext(r.Context()).ID
		requestedBy = &id
	}
	rows, since, err := h.service.Stats(r.Context(), org.ID, requestedBy)
	if err != nil {
		return mapError(err)
	}
	out := statsResponse{Since: since, Rows: make([]statsRowResponse, 0, len(rows))}
	for _, row := range rows {
		out.Rows = append(out.Rows, statsRowResponse(row))
	}
	respond.JSON(w, r, http.StatusOK, out)
	return nil
}

func decode(r *http.Request, v any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_body", Message: "invalid request body"}
	}
	return nil
}

// sealCheckUnavailable is a seal the checker could not check: the file is
// not at fault.
var sealCheckUnavailable = respond.APIError{Status: http.StatusServiceUnavailable, Code: "seal_check_unavailable", Message: "the seal cannot be checked right now: the trust lists or the revocation responder cannot be reached; try again later"}

// errorResponses is the API error each sentinel maps to, matched in order.
var errorResponses = []struct {
	err      error
	response respond.APIError
}{
	{ErrNoEncryptionKey, respond.APIError{Status: http.StatusConflict, Code: "no_encryption_key", Message: "this deployment has no identity proofing encryption key configured; set IDENTITY_PROOFING_ENCRYPTION_KEY on the server"}},
	{ErrFlowNotFound, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "flow_not_found", Message: "the selected flow does not exist"}},
	{ErrBrandNotFound, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "brand_not_found", Message: "the brand is not one of the organisation's"}},
	{ErrTooManyBrands, respond.APIError{Status: http.StatusConflict, Code: "too_many_brands", Message: "the organisation has the most brands it may have"}},
	{ErrFlowNotCompletable, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "flow_not_completable", Message: "this flow cannot be finished from the wallet: its face step needs the NFC chip read to compare against and must run in the app"}},
	{ErrMemberNotFound, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "member_not_found", Message: "that person is not a member of this organization"}},
	{ErrAPIKeyNotRevealable, respond.APIError{Status: http.StatusConflict, Code: "api_key_not_revealable", Message: "this API key was made before keys could be shown again: only its hash is kept, so create a new one"}},
	{ErrAPIKeyNotFound, respond.APIError{Status: http.StatusNotFound, Code: "api_key_not_found", Message: "this API key does not exist"}},
	{ErrRequestNotFound, respond.APIError{Status: http.StatusNotFound, Code: "session_not_found", Message: "this session does not exist"}},
	{ErrWebhookNotFound, respond.APIError{Status: http.StatusNotFound, Code: "webhook_not_found", Message: "this organization has no webhook endpoint"}},
	{ErrNoDefaultFlow, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "no_default_flow", Message: "name a flow: the organization has no default flow"}},
	{ErrNoLogo, respond.APIError{Status: http.StatusNotFound, Code: "not_found", Message: "no logo set"}},
	{ErrFlowNotAllowed, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "flow_not_allowed", Message: "your organization's admin has not made this flow available"}},
	{ErrWrongMethod, respond.APIError{Status: http.StatusConflict, Code: "wrong_method", Message: "this session does not run in that app"}},
	{ErrNotHosted, respond.APIError{Status: http.StatusConflict, Code: "not_hosted", Message: "create the session with hosted: true to pick its app from your own UI"}},
	{ErrSessionNotStarted, respond.APIError{Status: http.StatusConflict, Code: "session_not_started", Message: "start the session first: POST /proofing/sessions/{id}/methods/{method}"}},
	{ErrResultNotReady, respond.APIError{Status: http.StatusConflict, Code: "result_not_ready", Message: "this session has no outcome yet"}},
	{ErrDeviceActive, respond.APIError{Status: http.StatusConflict, Code: "device_active", Message: "the Idem app still has this session open; carry on there"}},
	{ErrAppFinished, respond.APIError{Status: http.StatusConflict, Code: "app_finished", Message: "the Idem app already did its part; carry on on this page"}},
	{ErrSessionOver, respond.APIError{Status: http.StatusConflict, Code: "session_over", Message: "this session has ended"}},
	{ErrYiviElsewhere, respond.APIError{Status: http.StatusConflict, Code: "yivi_elsewhere", Message: "this check is open in another browser; carry on there"}},
	{ErrReviewLinkNotFound, respond.APIError{Status: http.StatusNotFound, Code: reviewLinkNotFoundCode, Message: "this review link is unknown or has expired"}},
	{ErrNothingToReview, respond.APIError{Status: http.StatusConflict, Code: "nothing_to_review", Message: "nothing of this session waits for a review"}},
	{ErrNotUnderReview, respond.APIError{Status: http.StatusConflict, Code: "not_under_review", Message: "this request is not under review"}},
	{ErrAddressNotUnderReview, respond.APIError{Status: http.StatusConflict, Code: "address_not_under_review", Message: "this address does not wait for a review"}},
	{ErrSealUnchecked, respond.APIError{Status: http.StatusConflict, Code: "seal_unchecked", Message: "a document of this step has a seal nobody checked yet: check it again before confirming"}},
	{ErrOwnReview, respond.APIError{Status: http.StatusForbidden, Code: "own_review", Message: "you sent this check or it is about you: another reviewer decides it"}},
	{ErrLinkStarted, respond.APIError{Status: http.StatusConflict, Code: "link_started", Message: "this link was started already"}},
	{ErrDiplomasNotAsked, respond.APIError{Status: http.StatusConflict, Code: "diplomas_not_asked", Message: "this session asks for no diplomas"}},
	{ErrDiplomasClosed, respond.APIError{Status: http.StatusConflict, Code: "diplomas_closed", Message: "diplomas can be added for a while after the identity check: " + DiplomaUploadWindow.String()}},
	{ErrAddressNotAsked, respond.APIError{Status: http.StatusConflict, Code: "address_not_asked", Message: "this session asks for no address"}},
	{ErrAddressClosed, respond.APIError{Status: http.StatusConflict, Code: "address_closed", Message: "the address can be entered once, for a while after the identity check: " + AddressWindow.String()}},
	{ErrEmploymentNotAsked, respond.APIError{Status: http.StatusConflict, Code: "employment_not_asked", Message: "this session asks for no Verzekeringsbericht"}},
	{ErrDocumentsNotAsked, respond.APIError{Status: http.StatusConflict, Code: "documents_not_asked", Message: "this session asks for no document"}},
	{ErrEmploymentClosed, respond.APIError{Status: http.StatusConflict, Code: "employment_closed", Message: "a Verzekeringsbericht is kept once, for a while after the identity check: " + EmploymentWindow.String()}},
	{ErrVOGNotAsked, respond.APIError{Status: http.StatusConflict, Code: "vog_not_asked", Message: "this session asks for no VOG"}},
	{ErrVOGClosed, respond.APIError{Status: http.StatusConflict, Code: "vog_closed", Message: "a VOG is kept once, for a while after the identity check: " + VOGWindow.String()}},
	{ErrAddressNotFound, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "address_not_found", Message: "this address is not in the Dutch address register: check the postal code, house number and street"}},
	{ErrAddressLookupUnavailable, respond.APIError{Status: http.StatusServiceUnavailable, Code: "address_lookup_unavailable", Message: "the Dutch address register cannot be reached; enter the address in full"}},
	{ErrReferencePhotoRequired, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "reference_photo_required", Message: "this flow matches the face against your own photo of the person: send it as referencePhoto through the API"}},
	{ErrDiplomasNeedPage, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "diplomas_need_page", Message: "this flow asks for diplomas, which are uploaded on a page: show the session on screen or send a hosted link"}},
	{ErrAddressNeedsPage, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "address_needs_page", Message: "this flow asks for the address, which is entered on a page: show the session on screen or send a hosted link"}},
	{ErrNoDiplomaChecker, respond.APIError{Status: http.StatusConflict, Code: "no_diploma_checker", Message: "this deployment checks no diplomas; set DIPLOMA_VALIDATOR_PROVIDER on the server"}},
	{ErrNoEmploymentChecker, respond.APIError{Status: http.StatusConflict, Code: "no_employment_checker", Message: "this deployment checks no Verzekeringsbericht; set EMPLOYMENT_VALIDATOR_PROVIDER on the server"}},
	{ErrNoVOGChecker, respond.APIError{Status: http.StatusConflict, Code: "no_vog_checker", Message: "this deployment checks no VOG"}},
	{diploma.ErrTrustUnavailable, sealCheckUnavailable},
	{diploma.ErrRevocationUnavailable, sealCheckUnavailable},
	{ErrDocumentScanNeedsPage, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "document_scan_needs_page", Message: "this flow photographs the document, which is done on a page: show the session on screen or send a hosted link"}},
	{ErrNoDocumentScanner, respond.APIError{Status: http.StatusConflict, Code: "no_document_scanner", Message: "this deployment lacks the document scan service of this flow; set ID_SCAN_KEY_ID and ID_SCAN_SECRET (CM.com ID Scan) or REGULA_DOCREADER_URL (Regula DocReader) on the server"}},
	{ErrDocumentScanNotAsked, respond.APIError{Status: http.StatusConflict, Code: "document_scan_not_asked", Message: "this session takes no document photo"}},
	{ErrDocumentScanDone, respond.APIError{Status: http.StatusConflict, Code: "document_scan_done", Message: "the document photo is in already"}},
	{ErrDocumentScanMismatch, respond.APIError{Status: http.StatusConflict, Code: "document_scan_mismatch", Message: "this is not the document scan the session started last"}},
	{ErrDocumentScanFailed, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "document_scan_failed", Message: "the document scan did not finish: start another"}},
	{ErrDocumentScanPending, respond.APIError{Status: http.StatusConflict, Code: "document_scan_pending", Message: "the document photo is not in yet: scan the document first"}},
	{ErrEmploymentNeedsPage, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "employment_needs_page", Message: "this flow asks for the Verzekeringsbericht, which is uploaded on a page: show the session on screen or send a hosted link"}},
	{ErrVOGNeedsPage, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "vog_needs_page", Message: "this flow asks for a VOG, which is uploaded on a page: show the session on screen or send a hosted link"}},
	{ErrHostedDisabled, respond.APIError{Status: http.StatusConflict, Code: "hosted_disabled", Message: "this flow's hosted page is switched off"}},
	{ErrProofingPaused, respond.APIError{Status: http.StatusForbidden, Code: "proofing_paused", Message: "identity proofing is paused for this organisation"}},
	{ErrOrgNotFound, respond.APIError{Status: http.StatusNotFound, Code: "organization_not_found", Message: "organisation not found"}},
	{ErrFlowNoIdentity, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "flow_no_identity", Message: "the flow must read the name and date of birth: a data request finds a person's sessions by them, and a diploma's, Verzekeringsbericht's or VOG's holder is matched against them"}},
	{ErrDataRequestFlow, respond.APIError{Status: http.StatusConflict, Code: "data_request_flow", Message: "See my data and Delete my data are the wallet's own flows: they cannot be changed"}},
	{ErrDataFlowForMember, respond.APIError{Status: http.StatusUnprocessableEntity, Code: "data_flow_for_member", Message: "a data request flow is for external people, not for members"}},
	{ErrLegalRetention, respond.APIError{Status: http.StatusConflict, Code: "legal_retention", Message: "a session within the organisation's legal retention cannot be erased yet"}},
	{ErrExportUnavailable, respond.APIError{Status: http.StatusGone, Code: "export_unavailable", Message: "no data is available to download for this session"}},
	{ErrRedirectNotAllowed, respond.APIError{Status: http.StatusBadRequest, Code: "redirect_not_allowed", Message: "redirectUrl must be on one of the organization's allowed redirect origins"}},
	{ErrRedirectOriginInUse, respond.APIError{Status: http.StatusConflict, Code: "redirect_origin_in_use", Message: "a flow's return page is on a redirect origin this removes: change that flow's return page first"}},
}

func mapError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrInvalidInput) {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: strings.TrimPrefix(err.Error(), ErrInvalidInput.Error()+": ")}
	}
	var cmErr *idscan.APIError
	if errors.Is(err, ErrDocumentScanUnavailable) && errors.As(err, &cmErr) {
		return &respond.APIError{
			Status: http.StatusBadGateway, Code: "document_scan_unavailable",
			Message: fmt.Sprintf("the scan service could not give this scan's result (%d: %s): scan again", cmErr.Status, cmErr.Message),
		}
	}
	if errors.Is(err, ErrReasonsMissing) {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "reasons_missing", Message: strings.TrimPrefix(err.Error(), ErrReasonsMissing.Error()+": ")}
	}
	for _, m := range errorResponses {
		if errors.Is(err, m.err) {
			response := m.response
			return &response
		}
	}
	if rejected, ok := errors.AsType[*proofingprovider.RejectedError](err); ok {
		// The engine's own validation message (e.g. which check a step requires) is what
		// the admin needs to fix the flow.
		return &respond.APIError{Status: http.StatusUnprocessableEntity, Code: "rejected_by_provider", Message: rejected.Message}
	}
	return fmt.Errorf("identity proofing: %w", err)
}

// flowView is the flows a caller sees: every one for an admin, the ones
// members may send on for a member.
func flowView(r *http.Request) FlowView {
	if organization.ActsAsAdmin(r.Context()) {
		return FlowsAll
	}
	return FlowsAllowed
}
