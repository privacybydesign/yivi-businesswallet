package proofing

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/email"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/events"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/ratelimit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/themesettings"
)

// hostedCallLimit holds the hosted page per org across all its links, as
// apiCallLimit holds the API, and per API replica. A page polls its status and
// its Yivi disclosure every 2 s, so it fits some fifty people at once.
var hostedCallLimit = ratelimit.Limit{Burst: 3000, Per: time.Minute}

// hostedSourceLimit holds the hosted page per client address, valid links
// included, so one source cannot spend an org's hostedCallLimit. One
// person's page at its busiest sends some 60 calls a minute: the status and
// Yivi polls every 2 s. This leaves room for a reload, a second tab and some
// people behind one NAT.
var hostedSourceLimit = ratelimit.Limit{Burst: 600, Per: time.Minute}

// staleLinkLimit holds one link that is no longer live (Request.linkLive):
// its page only shows the outcome, polling its status every 2 s at most.
var staleLinkLimit = ratelimit.Limit{Burst: 60, Per: time.Minute}

// hostedPagePrefix is the SPA route of a hosted link's page, /p/:token.
const hostedPagePrefix = "/p/"

// frameNone is the CSP that lets no page frame the hosted page.
const frameNone = "frame-ancestors 'none'"

// PageHeaders sets the hosted page's Content-Security-Policy: only its
// org's allowed origins may frame it. An unknown or throttled link, a
// throttled source, or a failed read, may be framed by none; the page counts
// against its source's hostedSourceLimit, and an unknown link against its
// authFailureLimit, as limitHosted counts them.
func (h *Handler) PageHeaders(r *http.Request, header http.Header) {
	if token, ok := strings.CutPrefix(r.URL.Path, reviewPagePrefix); ok {
		if token != "" && !strings.Contains(token, "/") {
			header.Set(headerCSP, h.reviewFramePolicy(r, token))
		}
		return
	}
	token, ok := strings.CutPrefix(r.URL.Path, hostedPagePrefix)
	if !ok || token == "" || strings.Contains(token, "/") {
		return
	}
	header.Set(headerCSP, h.framePolicy(r, token))
}

func (h *Handler) framePolicy(r *http.Request, token string) string {
	if ok, _ := h.hostedSources.Allow(requestSource(r)); !ok {
		return frameNone
	}
	ctx, budget, err := h.service.hostedLimitKey(r.Context(), token)
	if errors.Is(err, ErrRequestNotFound) {
		h.authFailures.Allow(requestSource(r))
		return frameNone
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "proofing: hosted page frame origins", slog.Any("error", err))
		return frameNone
	}
	r = r.WithContext(ctx)
	if ok, _ := h.hostedLimiter(budget).Allow(budget.key); !ok {
		return frameNone
	}
	origins, err := h.service.HostedEmbedOrigins(r.Context(), token)
	if err != nil {
		if !errors.Is(err, ErrRequestNotFound) && !errors.Is(err, ErrOrgNotFound) {
			slog.ErrorContext(r.Context(), "proofing: hosted page frame origins", slog.Any("error", err))
		}
		return frameNone
	}
	if len(origins) == 0 {
		return frameNone
	}
	return "frame-ancestors " + strings.Join(origins, " ")
}

func (h *Handler) registerHosted(mux *http.ServeMux) {
	mux.Handle("GET /proof/{token}", h.limitHosted(h.hostedView))
	mux.Handle("GET /proof/{token}/status", h.limitHosted(h.hostedStatus))
	mux.Handle("GET /proof/{token}/events", h.limitHosted(h.hostedEvents))
	mux.Handle("POST /proof/{token}/start", h.limitHosted(h.hostedStart))
	mux.Handle("POST /proof/{token}/decline", h.limitHosted(h.hostedDecline))
	mux.Handle("GET /proof/{token}/logo", h.limitHosted(h.hostedLogo))
	mux.Handle("POST /proof/{token}/yivi/start", h.limitHosted(h.hostedStartYivi))
	mux.Handle("POST /proof/{token}/claim-link", h.limitHosted(h.hostedClaimLink))
	mux.Handle("GET /proof/{token}/yivi/disclosure", h.limitHosted(h.hostedYiviDisclosure))
	mux.Handle("POST /proof/{token}/document-scan/start", h.limitHosted(h.hostedStartDocumentScan))
	mux.Handle("POST /proof/{token}/document-scan/finish", h.limitHosted(h.hostedFinishDocumentScan))
	mux.Handle("POST /proof/{token}/method", h.limitHosted(h.hostedChooseMethod))
	mux.Handle("POST /proof/{token}/diplomas", h.limitHosted(h.hostedAddDiplomas))
	mux.Handle("POST /proof/{token}/address", h.limitHosted(h.hostedAddAddress))
	mux.Handle("POST /proof/{token}/employment", h.limitHosted(h.hostedAddEmployment))
	mux.Handle("POST /proof/{token}/documents", h.limitHosted(h.hostedAddDocuments))
	mux.Handle("GET /proof/{token}/address/lookup", h.limitHosted(h.hostedLookUpAddress))
	mux.Handle("GET /proof/{token}/data-export", h.limitHosted(h.hostedDataExport))
}

// limitHosted counts a hosted call against its source's hostedSourceLimit
// and its budget: the org's hostedCallLimit for a live link, the link's
// own staleLinkLimit otherwise. An unknown link counts against its source's
// authFailureLimit.
func (h *Handler) limitHosted(next respond.HandlerFunc) respond.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		if err := rateLimited(w, h.hostedSources, requestSource(r)); err != nil {
			return err
		}
		ctx, budget, err := h.service.hostedLimitKey(r.Context(), r.PathValue("token"))
		if errors.Is(err, ErrRequestNotFound) {
			if err := h.failureLimited(w, r); err != nil {
				return err
			}
		}
		if err != nil {
			return mapError(err)
		}
		if err := rateLimited(w, h.hostedLimiter(budget), budget.key); err != nil {
			return err
		}
		return next(w, r.WithContext(ctx))
	}
}

// hostedLimiter is the limiter budget's calls are counted in.
func (h *Handler) hostedLimiter(budget hostedBudget) *ratelimit.Limiter {
	if budget.live {
		return h.hostedCalls
	}
	return h.staleLinks
}

type hostedProgressResponse struct {
	Status        Status     `json:"status"`
	ErrorCode     string     `json:"errorCode,omitempty"`
	Method        string     `json:"method,omitempty"`
	LinkExpiresAt time.Time  `json:"linkExpiresAt"`
	Started       bool       `json:"started"`
	CompletedAt   *time.Time `json:"completedAt,omitempty"`
	// DiplomasUntil is when the subject can last add a diploma extract;
	// absent while they cannot.
	DiplomasUntil *time.Time `json:"diplomasUntil,omitempty"`
	// UncheckedDiplomas is how many of the subject's extracts a reviewer
	// checks, as their seal could not be checked at upload.
	UncheckedDiplomas int `json:"uncheckedDiplomas,omitempty"`
	// AddressUntil is when the subject can last enter their address; absent
	// while they cannot, and once they did (AddressGiven).
	AddressUntil *time.Time `json:"addressUntil,omitempty"`
	AddressGiven bool       `json:"addressGiven"`
	// EmploymentUntil is when the subject can last upload their
	// Verzekeringsbericht; absent while they cannot, and once one was kept
	// or waits for a reviewer to check its seal (EmploymentGiven).
	EmploymentUntil *time.Time `json:"employmentUntil,omitempty"`
	EmploymentGiven bool       `json:"employmentGiven"`
	// VOGUntil is when the subject can last upload their VOG; absent while
	// they cannot, and once one was kept (VOGGiven).
	VOGUntil *time.Time `json:"vogUntil,omitempty"`
	VOGGiven bool       `json:"vogGiven"`
	// DataExportUntil is until when an approved "see my data" request's data
	// downloads (GET /proof/{token}/data-export); absent otherwise.
	DataExportUntil *time.Time `json:"dataExportUntil,omitempty"`
	// DataMatchesKept is how many sessions an approved erasure kept, so its
	// person is not told everything was deleted when it was not.
	DataMatchesKept *int `json:"dataMatchesKept,omitempty"`
	// LegalRetention is what the org's legal retention kept of a "delete my
	// data" request's person: it declined the request, or an approved one left
	// those sessions; absent otherwise.
	LegalRetention *hostedLegalRetention `json:"legalRetention,omitempty"`
	// SessionTTLSeconds is the lifetime the started session was created with,
	// which a page that ran out names; absent before a start, and for a
	// session started before the wallet kept it.
	SessionTTLSeconds int `json:"sessionTtlSeconds,omitempty"`
	// DocumentScan is the document photo the page takes in the browser:
	// pending or done; absent when the flow takes none.
	DocumentScan string `json:"documentScan,omitempty"`
	// AppDone is an Idem session whose app did its part, before the
	// document scan.
	AppDone bool `json:"appDone,omitempty"`
	// Steps is where each of the flow's extra steps stands, which the end
	// screen tells the person.
	Steps []StepOutcome `json:"steps"`
}

// hostedLegalRetention is what the person is told about the data an erasure
// left because the law holds it: how many of their sessions, the org's reason
// in each language the page speaks, and the date from which all of it can be
// erased.
type hostedLegalRetention struct {
	Sessions int       `json:"sessions"`
	Until    time.Time `json:"until"`
	Reason   struct {
		EN string `json:"en"`
		NL string `json:"nl"`
	} `json:"reason"`
}

func newHostedLegalRetention(n *LegalNotice) *hostedLegalRetention {
	if n == nil {
		return nil
	}
	out := &hostedLegalRetention{Sessions: n.Sessions, Until: n.Until}
	out.Reason.EN, out.Reason.NL = n.ReasonEN, n.ReasonNL
	return out
}

func newHostedProgress(req Request, now time.Time) hostedProgressResponse {
	expires := req.LinkExpiresAt
	if at := req.SessionExpiresAt(now); at != nil {
		expires = *at
	}
	var ttlSeconds int
	if req.session != nil {
		ttlSeconds = int(req.session.TTL / time.Second)
	}
	return hostedProgressResponse{
		Status: req.EffectiveStatus(now), ErrorCode: req.ErrorCode, Method: string(req.Method),
		LinkExpiresAt: expires, Started: req.session != nil, CompletedAt: req.CompletedAt,
		DiplomasUntil: diplomasUntil(req), DataExportUntil: openExport(req, now), DataMatchesKept: req.DataMatchesKept,
		AddressUntil: addressUntil(req), AddressGiven: req.SubjectAddress != nil,
		LegalRetention: newHostedLegalRetention(req.LegalNotice), SessionTTLSeconds: ttlSeconds,
		EmploymentUntil: employmentUntil(req), EmploymentGiven: req.SubjectEmployment != nil || req.UncheckedEmployment,
		VOGUntil: vogUntil(req), VOGGiven: req.SubjectVOG != nil,
		UncheckedDiplomas: req.UncheckedDiplomas,
		DocumentScan:      documentScanState(req), AppDone: req.appDone, Steps: req.Steps(now),
	}
}

// openExport is until when req's data downloads through its hosted link, or
// nil when it does not: hostedExportWindow from the approval.
func openExport(req Request, now time.Time) *time.Time {
	if req.Status != StatusApproved || req.DataExportUntil == nil || req.PurgedAt != nil {
		return nil
	}
	until := req.DataExportUntil.Add(hostedExportWindow - DataExportWindow)
	if !now.Before(until) {
		return nil
	}
	return &until
}

type hostedViewResponse struct {
	hostedProgressResponse
	// SessionID is the API's id for the session, handed back on completion.
	SessionID string `json:"sessionId"`
	// RedirectURL is where the page sends its subject once settled; absent
	// shows the page's own done screen. EmbedOrigins are the origins that may
	// frame the page and receive its completion message.
	RedirectURL  string   `json:"redirectUrl,omitempty"`
	EmbedOrigins []string `json:"embedOrigins"`
	// Language is the page's language (en/nl); absent leaves the browser's.
	// Locales are the languages the flow's page offers; empty is every one.
	Language string         `json:"language,omitempty"`
	Locales  []email.Locale `json:"locales"`
	// Test is a session of an org in test mode, labelled so on the page.
	Test         bool `json:"test,omitempty"`
	Organization struct {
		Name              string           `json:"name"`
		Branding          brandingResponse `json:"branding"`
		DataRetentionDays int              `json:"dataRetentionDays"`
	} `json:"organization"`
	// Flow is what the person is asked for. The flow's name and assurance
	// level are the org's internal labels and stay out: the token alone opens
	// this page, and the person's page shows neither.
	Flow struct {
		RequestedAttributes []string `json:"requestedAttributes"`
		// AttributeReasons is why each requested attribute is collected, by
		// attribute and language; empty for a flow saved without reasons.
		AttributeReasons map[string]map[string]string `json:"attributeReasons"`
		YiviAvailable    bool                         `json:"yiviAvailable"`
		// IdemAvailable is false for a flow locked to the Yivi app.
		IdemAvailable bool `json:"idemAvailable"`
		// YiviPersonalData is a flow whose Yivi app shares the registered
		// personal data, not a document.
		YiviPersonalData bool `json:"yiviPersonalData"`
		// DocumentPhoto is a flow that photographs the document.
		DocumentPhoto bool `json:"documentPhoto"`
		// BSN is a flow that keeps the BSN, in full or masked: from the
		// personal data it needs no requested item.
		BSN bool `json:"bsn"`
		// ScanDocuments are the documents the document photo takes; empty is
		// any.
		ScanDocuments []string `json:"scanDocuments"`
		// BrowserOnly is a flow the browser runs alone: no app is chosen.
		BrowserOnly bool `json:"browserOnly"`
		// FollowUp is a flow that follows another for the same person: the
		// consent screen leaves out what the first one already said.
		FollowUp bool `json:"followUp"`
		// DiplomaMode is whether the session asks for DUO diploma extracts.
		DiplomaMode DiplomaMode `json:"diplomaMode"`
		// AddressMode is whether the session asks for the postal address.
		AddressMode AddressMode `json:"addressMode"`
		// EmploymentMode is whether the session asks for the UWV
		// Verzekeringsbericht.
		EmploymentMode EmploymentMode `json:"employmentMode"`
		// VOGMode is whether the session asks for a VOG.
		VOGMode VOGMode `json:"vogMode"`
		// Kind is what the session is for: an identity check, or the person
		// asking for their data or its erasure.
		Kind FlowKind `json:"kind"`
		// RetentionDays is how many days the session's data is kept at most:
		// subjectRetentionDays, with the flow's override at send.
		RetentionDays int `json:"retentionDays"`
	} `json:"flow"`
	// Diplomas are the extracts the subject added, as the page lists them.
	Diplomas []hostedDiplomaResponse `json:"diplomas"`
	// Theme is the look the page takes: the one the Idem app shows the
	// session in, the flow's own branding over the org's. Absent when neither
	// the proofing branding nor the org's theme set one.
	Theme *hostedThemeResponse `json:"theme,omitempty"`
}

// hostedThemeResponse is AppBranding as the hosted page applies it: #rrggbb
// colours and a CSS font-family list, "" keeping the page's own. The logo is
// already in Organization.Branding.
type hostedThemeResponse struct {
	PrimaryColor   string `json:"primaryColor"`
	SecondaryColor string `json:"secondaryColor"`
	TextColor      string `json:"textColor"`
	SurfaceColor   string `json:"surfaceColor"`
	BorderColor    string `json:"borderColor"`
	LinkColor      string `json:"linkColor"`
	SuccessColor   string `json:"successColor"`
	WarningColor   string `json:"warningColor"`
	ErrorColor     string `json:"errorColor"`
	HeaderColor    string `json:"headerColor"`
	FontFamily     string `json:"fontFamily"`
}

// hostedTheme is the request's app branding as the hosted page's theme, and
// whether that branding has a logo; nil without a resolver or without any
// branding.
func (h *Handler) hostedTheme(r *http.Request, req Request) (*hostedThemeResponse, bool, error) {
	if h.appBranding == nil {
		return nil, false, nil
	}
	b, err := h.appBranding.Branding(r.Context(), req.OrganizationID, req.ID)
	if err != nil || b == nil {
		return nil, false, err
	}
	return &hostedThemeResponse{
		PrimaryColor: b.PrimaryColor, SecondaryColor: b.SecondaryColor, TextColor: b.TextColor,
		SurfaceColor: b.SurfaceColor, BorderColor: b.BorderColor, LinkColor: b.LinkColor,
		SuccessColor: b.SuccessColor, WarningColor: b.WarningColor, ErrorColor: b.ErrorColor,
		HeaderColor: b.HeaderColor, FontFamily: b.FontFamily,
	}, b.HasLogo, nil
}

// hostedDiplomaResponse is an extract as the hosted page lists it: only what
// the subject needs to recognise it. The link's token alone opens the page, so
// it leaves out the document number and the rest of the admin view.
type hostedDiplomaResponse struct {
	Qualification string `json:"qualification"`
	Institution   string `json:"institution"`
	DateAwarded   string `json:"dateAwarded"`
	NLQFLevel     string `json:"nlqfLevel,omitempty"`
}

func newHostedDiplomas(diplomas []Diploma) []hostedDiplomaResponse {
	out := make([]hostedDiplomaResponse, 0, len(diplomas))
	for _, d := range diplomas {
		out = append(out, hostedDiplomaResponse{
			Qualification: d.Qualification, Institution: d.Institution,
			DateAwarded: d.DateAwarded.Format(time.DateOnly), NLQFLevel: d.NLQFLevel,
		})
	}
	return out
}

func (h *Handler) hostedView(w http.ResponseWriter, r *http.Request) error {
	token := r.PathValue("token")
	hosted, err := h.service.HostedRequest(r.Context(), token)
	if err != nil {
		return mapError(err)
	}

	var out hostedViewResponse
	out.hostedProgressResponse = newHostedProgress(hosted.Request, time.Now())
	out.SessionID = publicSessionID(hosted.Request.ID)
	out.RedirectURL = liveRedirect(hosted.Request.RedirectURL, hosted.Settings, hosted.FlowSettings)
	out.Language = string(hosted.Request.Language)
	out.Test = hosted.Request.Test

	st := hosted.Settings
	out.EmbedOrigins = append([]string{}, st.RedirectOrigins...)
	out.Locales = append([]email.Locale{}, hosted.FlowSettings.Locales...)
	out.Organization.Name = st.SignedAs()
	out.Organization.Branding = brandingResponse{
		DisplayName: st.Branding.DisplayName, PrimaryColor: st.Branding.PrimaryColor,
		SupportContact: st.Branding.SupportContact, PrivacyURL: st.Branding.PrivacyURL,
		HidePoweredBy: st.Branding.HidePoweredBy, ShowTheme: st.Branding.ShowTheme,
	}
	// The logo is the one the theme comes with: the session's brand's, else the
	// org's theme's.
	theme, hasLogo, err := h.hostedTheme(r, hosted.Request)
	if err != nil {
		return fmt.Errorf("proofing: hosted page theme: %w", err)
	}
	out.Theme = theme
	if hasLogo || (h.appBranding == nil && st.Branding.HasLogo) {
		out.Organization.Branding.LogoURI = fmt.Sprintf("/api/v1/proof/%s/logo?v=%d", url.PathEscape(token), st.UpdatedAt.Unix())
	}
	out.Organization.DataRetentionDays = st.Session.DataRetentionDays

	f := hosted.Flow
	out.Flow.RequestedAttributes = f.RequestedAttributes
	if out.Flow.RequestedAttributes == nil {
		out.Flow.RequestedAttributes = []string{}
	}
	out.Flow.AttributeReasons = f.AttributeReasons
	if out.Flow.AttributeReasons == nil {
		out.Flow.AttributeReasons = map[string]map[string]string{}
	}
	out.Flow.YiviAvailable = yiviAppAvailable(f)
	out.Flow.IdemAvailable = idemAppAvailable(f)
	out.Flow.YiviPersonalData = acceptsPersonalData(f)
	out.Flow.DocumentPhoto = takesDocumentPhoto(f)
	out.Flow.BSN = keepsBSN(f)
	out.Flow.ScanDocuments = scanDocuments(f)
	out.Flow.BrowserOnly = f.BrowserOnly
	out.Flow.FollowUp = hosted.FlowSettings.FollowUp
	out.Flow.DiplomaMode = diplomaModeOf(hosted.Request).forSubject()
	out.Flow.AddressMode = addressModeOf(hosted.Request).forSubject()
	out.Flow.EmploymentMode = employmentModeOf(hosted.Request).forSubject()
	out.Flow.VOGMode = vogModeOf(hosted.Request)
	out.Flow.Kind = hosted.Request.FlowKind
	out.Flow.RetentionDays = subjectRetentionDays(st, hosted.Request.FlowKind, hosted.Request.RetentionOverride, time.Now())

	diplomas, err := h.service.RequestDiplomas(r.Context(), []uuid.UUID{hosted.Request.ID})
	if err != nil {
		return mapError(err)
	}
	out.Diplomas = newHostedDiplomas(diplomas[hosted.Request.ID])

	// It lists the subject's diplomas: no browser keeps them past the purge.
	w.Header().Set(headerCacheControl, cacheNoStore)
	respond.JSON(w, r, http.StatusOK, out)
	return nil
}

func (h *Handler) hostedStatus(w http.ResponseWriter, r *http.Request) error {
	req, err := h.service.HostedStatus(r.Context(), r.PathValue("token"))
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, newHostedProgress(req, time.Now()))
	return nil
}

// hostedEvents streams an event each time the link's request, or its session
// in the engine, moves, so the page re-reads its status then instead of
// polling. It follows this one request only: an org-wide topic would have
// every open hosted page re-read on every other page's progress, each read
// against the org's hosted call budget. The events carry no data.
func (h *Handler) hostedEvents(w http.ResponseWriter, r *http.Request) error {
	req, err := h.service.HostedStatus(r.Context(), r.PathValue("token"))
	if err != nil {
		return mapError(err)
	}
	if h.events == nil {
		return mapError(ErrRequestNotFound)
	}
	return h.events.Serve(w, r, events.Topic(events.ProofingRequest, req.ID))
}

type hostedStartRequest struct {
	Method proofingprovider.Method `json:"method"`
}

// hostedStartResponse is the started session, with an Idem session's deep link.
type hostedStartResponse struct {
	hostedProgressResponse
	DeepLink string `json:"deepLink,omitempty"`
}

func (h *Handler) hostedStart(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBodyBytes)
	var body hostedStartRequest
	if err := decode(r, &body); err != nil {
		return err
	}
	sent, err := h.service.StartHosted(r.Context(), r.PathValue("token"), body.Method)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusCreated, hostedStartResponse{
		hostedProgressResponse: newHostedProgress(sent.Request, time.Now()), DeepLink: sent.DeepLink,
	})
	return nil
}

// hostedDecline cancels the link: its subject declined what is collected.
func (h *Handler) hostedDecline(w http.ResponseWriter, r *http.Request) error {
	req, err := h.service.DeclineHosted(r.Context(), r.PathValue("token"))
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, newHostedProgress(req, time.Now()))
	return nil
}

func (h *Handler) hostedLogo(w http.ResponseWriter, r *http.Request) error {
	logo, err := h.hostedLogoOf(r)
	if err != nil {
		return mapError(err)
	}
	themesettings.SetLogoResponseHeaders(w.Header(), logo.ContentType)
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(logo.Bytes); err != nil {
		// The status is committed; a failed write can only be logged.
		slog.ErrorContext(r.Context(), "proofing: write hosted logo", slog.Any("error", err))
	}
	return nil
}

// hostedLogoOf is the logo the page's theme comes with (see hostedView).
func (h *Handler) hostedLogoOf(r *http.Request) (Logo, error) {
	token := r.PathValue("token")
	if h.appBranding == nil {
		return h.service.HostedLogo(r.Context(), token)
	}
	hosted, err := h.service.HostedRequest(r.Context(), token)
	if err != nil {
		return Logo{}, err
	}
	logo, err := h.appBranding.Logo(r.Context(), hosted.Request.OrganizationID, hosted.Request.ID)
	if errors.Is(err, ErrNoAppLogo) {
		return Logo{}, ErrNoLogo
	}
	return logo, err
}

func (h *Handler) hostedStartYivi(w http.ResponseWriter, r *http.Request) error {
	started, err := h.service.HostedStartYivi(r.Context(), r.PathValue("token"), r.Header.Get(yiviBrowserHeader))
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, yiviStartResponse(started))
	return nil
}

func (h *Handler) hostedClaimLink(w http.ResponseWriter, r *http.Request) error {
	claim, err := h.service.HostedClaimLink(r.Context(), r.PathValue("token"))
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, claimLinkResponse{DeepLink: claim.DeepLink, ExpiresAt: claim.ExpiresAt})
	return nil
}

func (h *Handler) hostedYiviDisclosure(w http.ResponseWriter, r *http.Request) error {
	disclosure, err := h.service.HostedYiviDisclosure(r.Context(), r.PathValue("token"), r.Header.Get(yiviBrowserHeader))
	return writeYiviDisclosure(w, r, disclosure, err)
}
