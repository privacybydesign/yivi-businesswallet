package signing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/auth"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/events"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

// maxDeclineReasonLength bounds the free-text decline reason, mirroring
// internal/organization's mandate-revocation reason cap.
const maxDeclineReasonLength = 500

const (
	// maxUploadMiB is the accepted size of an uploaded PDF, in MiB. It matches the
	// documented per-file cap on a QERDS attachment (qerds.maxAttachmentBytes), the
	// channel a signed document is delivered over. Signing only grows a document, so
	// that is where the number comes from rather than a guarantee the signed result
	// still fits. The error message names it and the frontend refuses a larger file
	// before uploading it.
	maxUploadMiB = 25
	// maxUploadBytes bounds the document part of the upload.
	maxUploadBytes = maxUploadMiB << 20
	// multipartMemory is how much of the form is buffered in RAM before spilling to
	// temp files during parsing. Deliberately below maxUploadBytes: the cap is what a
	// document may weigh, not what one upload may hold in memory.
	multipartMemory = 8 << 20
	// bodySlack allows for the multipart boundaries and the other form fields on top
	// of the document payload cap.
	bodySlack = 1 << 20
)

type signingService interface {
	StartLink(ctx context.Context, orgID, userID uuid.UUID, slug string) (Start, error)
	CreateRequest(ctx context.Context, orgID, createdBy uuid.UUID, slug, filename string, pdf []byte, signers []SignerInput, mode string, rec RecipientInput) (uuid.UUID, error)
	StartSign(ctx context.Context, orgID, userID uuid.UUID, slug string, requestID uuid.UUID) (Start, error)
	DeclineSign(ctx context.Context, orgID, userID, requestID uuid.UUID, reason string) error
	HandleCallback(ctx context.Context, code, state string) string
	GetRequest(ctx context.Context, orgID, userID, id uuid.UUID, isAdmin bool) (Request, error)
	GetSignedDocument(ctx context.Context, orgID, userID, id uuid.UUID, isAdmin bool) ([]byte, string, error)
	GetDocumentPreview(ctx context.Context, orgID, userID, id uuid.UUID, isAdmin bool) ([]byte, string, error)
	ListPending(ctx context.Context, orgID, userID uuid.UUID) ([]Request, error)
	ListRequests(ctx context.Context, orgID, userID uuid.UUID, isAdmin bool, cursor string, limit int) ([]Request, string, error)
	RemindSigners(ctx context.Context, orgID, userID uuid.UUID, isAdmin bool, slug string, requestID uuid.UUID) (Reminded, error)
	GetCredential(ctx context.Context, orgID, userID uuid.UUID) (LinkedCredential, error)
	Available(ctx context.Context, orgID uuid.UUID) (bool, error)
	MailConfigured(ctx context.Context, orgID uuid.UUID) (bool, error)

	// The external-signee flow, keyed by the invitation token alone (no session).
	ExternalView(ctx context.Context, token string) (ExternalView, error)
	ExternalRequestID(ctx context.Context, token string) (uuid.UUID, error)
	StartExternalLink(ctx context.Context, token string) (Start, error)
	StartExternalSign(ctx context.Context, token string) (Start, error)
	DeclineExternalSign(ctx context.Context, token, reason string) error
	ExternalDocument(ctx context.Context, token string) ([]byte, string, error)
}

// Handler serves the co-signing workflow. The per-org routes are member-gated.
// Routes that read requests widen access to org admins, else require the caller to
// be the request's creator or a signer; reminding its signers is for its creator
// or an admin. The OAuth callback is a central, unauthenticated route correlated by an
// unguessable state.
type Handler struct {
	svc         signingService
	requireUser func(http.Handler) http.Handler
	authorize   func(http.Handler) http.Handler
	// events tells an external signee's page when its request moves.
	events *events.Hub
}

// SetEvents streams an external signee's request changes from hub.
func (h *Handler) SetEvents(hub *events.Hub) { h.events = hub }

func NewHandler(svc signingService, requireUser, authorize func(http.Handler) http.Handler) *Handler {
	return &Handler{svc: svc, requireUser: requireUser, authorize: authorize}
}

func (h *Handler) Register(mux *http.ServeMux) {
	member := func(next http.Handler) http.Handler {
		return h.requireUser(h.authorize(next))
	}
	mux.Handle("GET /orgs/{slug}/signing/availability", member(respond.HandlerFunc(h.getAvailability)))
	mux.Handle("GET /orgs/{slug}/signing/credential", member(respond.HandlerFunc(h.getCredential)))
	mux.Handle("POST /orgs/{slug}/signing/credential/link", member(respond.HandlerFunc(h.linkCredential)))
	mux.Handle("POST /orgs/{slug}/signing/requests", member(respond.HandlerFunc(h.createRequest)))
	mux.Handle("GET /orgs/{slug}/signing/requests", member(respond.HandlerFunc(h.listRequests)))
	mux.Handle("GET /orgs/{slug}/signing/requests/pending", member(respond.HandlerFunc(h.listPending)))
	mux.Handle("POST /orgs/{slug}/signing/requests/{id}/sign", member(respond.HandlerFunc(h.signRequest)))
	mux.Handle("POST /orgs/{slug}/signing/requests/{id}/decline", member(respond.HandlerFunc(h.declineRequest)))
	mux.Handle("POST /orgs/{slug}/signing/requests/{id}/remind", member(respond.HandlerFunc(h.remindSigners)))
	mux.Handle("GET /orgs/{slug}/signing/requests/{id}", member(respond.HandlerFunc(h.getRequest)))
	mux.Handle("GET /orgs/{slug}/signing/requests/{id}/document", member(respond.HandlerFunc(h.getDocument)))
	mux.Handle("GET /orgs/{slug}/signing/requests/{id}/preview", member(respond.HandlerFunc(h.getDocumentPreview)))

	// Central OAuth redirect target (matches the QTSP client registration). It is
	// correlated by state, so it needs no session; it 302s the browser onward.
	mux.HandleFunc("GET /signing/callback", h.callback)

	// The external-signee routes are unauthenticated by design: an external signee has
	// no membership and no session, so the unguessable one-time invitation token in the
	// path is their whole authorization — exactly like GET /invite/{token}. Each route
	// resolves the token to a single signer row and reads nothing else from the caller.
	mux.Handle("GET /signing/external/{token}", respond.HandlerFunc(h.externalView))
	mux.Handle("GET /signing/external/{token}/events", respond.HandlerFunc(h.externalEvents))
	mux.Handle("GET /signing/external/{token}/document", respond.HandlerFunc(h.externalDocument))
	mux.Handle("POST /signing/external/{token}/credential/link", respond.HandlerFunc(h.externalLink))
	mux.Handle("POST /signing/external/{token}/sign", respond.HandlerFunc(h.externalSign))
	mux.Handle("POST /signing/external/{token}/decline", respond.HandlerFunc(h.externalDecline))
}

// PageHeaders lets any site frame an external signee's page: the signing API
// hands out its link to show in a frame, and does not ask on which site.
func (h *Handler) PageHeaders(r *http.Request, header http.Header) {
	token, ok := strings.CutPrefix(r.URL.Path, externalSignPagePrefix)
	// Anything shorter is a page of an organization whose slug is "sign".
	if ok && len(token) >= externalTokenBytes && !strings.Contains(token, "/") {
		header.Set("Content-Security-Policy", "frame-ancestors *")
	}
}

// getAvailability reports whether a signing provider is configured for the org,
// and whether the org can send the mail a new request depends on. Member-safe (no
// secret), so members — who cannot read the admin-only CSC and e-mail settings —
// can still have the signing feature gated for them in the UI.
func (h *Handler) getAvailability(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	available, err := h.svc.Available(r.Context(), org.ID)
	if err != nil {
		return fmt.Errorf("checking signing availability: %w", err)
	}
	mailConfigured, err := h.svc.MailConfigured(r.Context(), org.ID)
	if err != nil {
		return fmt.Errorf("checking signing mail availability: %w", err)
	}
	respond.JSON(w, r, http.StatusOK, map[string]bool{"available": available, "mailConfigured": mailConfigured})
	return nil
}

func (h *Handler) getCredential(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	u := auth.UserFromContext(r.Context())
	cred, err := h.svc.GetCredential(r.Context(), org.ID, u.ID)
	if errors.Is(err, ErrNoCredential) {
		return &respond.APIError{Status: http.StatusNotFound, Code: "no_credential", Message: "no signing credential linked yet"}
	}
	if err != nil {
		return fmt.Errorf("getting linked credential: %w", err)
	}
	respond.JSON(w, r, http.StatusOK, cred)
	return nil
}

func (h *Handler) linkCredential(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	u := auth.UserFromContext(r.Context())
	start, err := h.svc.StartLink(r.Context(), org.ID, u.ID, org.Slug)
	if err := h.mapStartError(err); err != nil {
		return err
	}
	respond.JSON(w, r, http.StatusOK, start)
	return nil
}

// createRequest stores a new co-signing request: a PDF plus the selected signers,
// mode and recipient. It does not sign — each signer signs later via signRequest.
func (h *Handler) createRequest(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	u := auth.UserFromContext(r.Context())

	upload, err := parseUpload(w, r)
	if err != nil {
		return err
	}
	id, err := h.svc.CreateRequest(r.Context(), org.ID, u.ID, org.Slug, upload.filename, upload.pdf, upload.signers, upload.mode, upload.recipient)
	if err := h.mapStartError(err); err != nil {
		return err
	}
	respond.JSON(w, r, http.StatusCreated, map[string]string{"id": id.String()})
	return nil
}

// upload is a new request as its multipart form carries it: the document and who
// signs it, how, and where the result goes.
type upload struct {
	filename  string
	pdf       []byte
	signers   []SignerInput
	mode      string
	recipient RecipientInput
}

// parseUpload reads the multipart form a request is created from. The wallet's
// own create and the API's take the same form.
func parseUpload(w http.ResponseWriter, r *http.Request) (upload, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+bodySlack)
	if err := r.ParseMultipartForm(multipartMemory); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return upload{}, documentTooLarge()
		}
		return upload{}, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_upload", Message: "could not read the uploaded document"}
	}
	file, header, err := r.FormFile("document")
	if err != nil {
		return upload{}, &respond.APIError{Status: http.StatusBadRequest, Code: "missing_document", Message: "a PDF document is required in the 'document' field"}
	}
	defer func() { _ = file.Close() }()
	pdf, err := io.ReadAll(io.LimitReader(file, maxUploadBytes+1))
	if err != nil {
		return upload{}, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_upload", Message: "could not read the uploaded document"}
	}
	if len(pdf) > maxUploadBytes {
		return upload{}, documentTooLarge()
	}

	signers, err := parseSigners(r.Form["signers"])
	if err != nil {
		return upload{}, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_signers", Message: "select one or more valid signers"}
	}
	rec := RecipientInput{
		Channel: strings.TrimSpace(r.FormValue("recipientChannel")),
		Address: strings.TrimSpace(r.FormValue("recipientAddress")),
		Name:    strings.TrimSpace(r.FormValue("recipientName")),
		Message: r.FormValue("message"),
	}
	if rec.Channel == "" {
		rec.Channel = ChannelNone
	}
	mode := strings.TrimSpace(r.FormValue("mode"))
	if mode == "" {
		mode = ModeParallel
	}
	return upload{filename: header.Filename, pdf: pdf, signers: signers, mode: mode, recipient: rec}, nil
}

// documentTooLarge is the 413 both size gates return: the body cap that stops an
// oversized upload during parsing, and the payload cap checked after the document
// part has been read. It names the limit so a caller knows what to send instead.
func documentTooLarge() error {
	return &respond.APIError{
		Status:  http.StatusRequestEntityTooLarge,
		Code:    "document_too_large",
		Message: fmt.Sprintf("the document is larger than the %d MB maximum", maxUploadMiB),
	}
}

// signRequest starts the acting user's signing ceremony for a request and returns
// the authorize URL to hand off to.
func (h *Handler) signRequest(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	u := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: "invalid request id"}
	}
	start, err := h.svc.StartSign(r.Context(), org.ID, u.ID, org.Slug, id)
	if err := h.mapStartError(err); err != nil {
		return err
	}
	respond.JSON(w, r, http.StatusOK, start)
	return nil
}

// declineRequestBody is a decline's optional free-text reason. Absent means no
// reason was given, which is the common case and not an error.
type declineRequestBody struct {
	Reason string `json:"reason"`
}

// parseDeclineReason reads a decline's optional reason from the request body. An
// empty body is the common case (no reason given); anything present but
// unparseable, or over maxDeclineReasonLength, is rejected.
func parseDeclineReason(r *http.Request) (string, error) {
	var body declineRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		return "", &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_body", Message: "invalid request body"}
	}
	reason := strings.TrimSpace(body.Reason)
	if len(reason) > maxDeclineReasonLength {
		return "", &respond.APIError{
			Status: http.StatusBadRequest, Code: "invalid_input",
			Message: fmt.Sprintf("reason must be at most %d characters", maxDeclineReasonLength),
		}
	}
	return reason, nil
}

// declineRequest lets a pending signer refuse to sign the request, with an
// optional reason. It stops the request outright rather than starting a ceremony.
func (h *Handler) declineRequest(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	u := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: "invalid request id"}
	}
	reason, err := parseDeclineReason(r)
	if err != nil {
		return err
	}
	if err := h.svc.DeclineSign(r.Context(), org.ID, u.ID, id, reason); err != nil {
		return h.mapStartError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) listPending(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	u := auth.UserFromContext(r.Context())
	reqs, err := h.svc.ListPending(r.Context(), org.ID, u.ID)
	if err != nil {
		return fmt.Errorf("listing pending signing requests: %w", err)
	}
	respond.JSON(w, r, http.StatusOK, map[string]any{"requests": reqs})
	return nil
}

// remindSigners mails the signers a request is still waiting on once more. Only
// the request's creator or an admin may.
func (h *Handler) remindSigners(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	u := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: "invalid request id"}
	}
	reminded, err := h.svc.RemindSigners(r.Context(), org.ID, u.ID, organization.IsAdmin(r.Context()), org.Slug, id)
	if err := h.mapStartError(err); err != nil {
		return err
	}
	respond.JSON(w, r, http.StatusOK, reminded)
	return nil
}

// listRequests pages the requests the caller may read: all of the org's for an
// admin, their own (made or to sign) for any other member.
func (h *Handler) listRequests(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	u := auth.UserFromContext(r.Context())
	// A missing or unparseable limit becomes 0; Store.ListRequests is the single
	// authority that clamps it into range (see its page-limit consts).
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	reqs, next, err := h.svc.ListRequests(r.Context(), org.ID, u.ID, organization.IsAdmin(r.Context()), r.URL.Query().Get("cursor"), limit)
	if errors.Is(err, ErrInvalidRequest) {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_cursor", Message: "invalid pagination cursor"}
	}
	if err != nil {
		return fmt.Errorf("listing signing requests: %w", err)
	}
	respond.JSON(w, r, http.StatusOK, map[string]any{"requests": reqs, "nextCursor": next})
	return nil
}

func (h *Handler) getRequest(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	u := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: "invalid request id"}
	}
	req, err := h.svc.GetRequest(r.Context(), org.ID, u.ID, id, organization.IsAdmin(r.Context()))
	if errors.Is(err, ErrNotFound) {
		return &respond.APIError{Status: http.StatusNotFound, Code: "not_found", Message: "signing request not found"}
	}
	if err != nil {
		return fmt.Errorf("getting signing request: %w", err)
	}
	respond.JSON(w, r, http.StatusOK, req)
	return nil
}

func (h *Handler) getDocument(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	u := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: "invalid request id"}
	}
	doc, filename, err := h.svc.GetSignedDocument(r.Context(), org.ID, u.ID, id, organization.IsAdmin(r.Context()))
	if errors.Is(err, ErrNotFound) {
		return &respond.APIError{Status: http.StatusNotFound, Code: "not_found", Message: "signing request not found"}
	}
	if errors.Is(err, ErrNotCompleted) {
		return &respond.APIError{Status: http.StatusConflict, Code: "not_completed", Message: "the signed document is not ready yet"}
	}
	if err != nil {
		return fmt.Errorf("getting signed document: %w", err)
	}
	writePDF(w, "attachment", signedName(filename), doc)
	return nil
}

// getDocumentPreview serves the document a signer is asked to sign, to read in
// the wallet before signing.
func (h *Handler) getDocumentPreview(w http.ResponseWriter, r *http.Request) error {
	org := organization.OrgFromContext(r.Context())
	u := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: "invalid request id"}
	}
	doc, filename, err := h.svc.GetDocumentPreview(r.Context(), org.ID, u.ID, id, organization.IsAdmin(r.Context()))
	if errors.Is(err, ErrNotFound) {
		return &respond.APIError{Status: http.StatusNotFound, Code: "not_found", Message: "signing request not found"}
	}
	if err != nil {
		return fmt.Errorf("getting document preview: %w", err)
	}
	writePDF(w, "inline", documentName(filename), doc)
	return nil
}

// writePDF answers with a PDF, as a download (attachment) or to read in the
// browser (inline).
func writePDF(w http.ResponseWriter, disposition, filename string, doc []byte) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("%s; filename=%q", disposition, filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(doc)
}

func (h *Handler) callback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	dest := h.svc.HandleCallback(r.Context(), code, state)
	// The wallet's own signing pages show the Yivi step in a dialog and finish the
	// ceremony from there, without leaving: they ask for JSON and read where the
	// browser would have been sent, whose query says how the ceremony ended.
	if callerWantsJSON(r) {
		w.Header().Set("Cache-Control", "no-store")
		respond.JSON(w, r, http.StatusOK, callbackResult{RedirectURL: dest})
		return
	}
	http.Redirect(w, r, dest, http.StatusFound)
}

// callbackResult is the callback's answer to a page that asked for JSON.
type callbackResult struct {
	RedirectURL string `json:"redirectUrl"`
}

// callerWantsJSON reports whether the caller is a page's own request and not a
// browser navigating: it accepts JSON and does not accept a document.
func callerWantsJSON(r *http.Request) bool {
	accept := r.Header.Get("Accept")
	return strings.Contains(accept, "application/json") && !strings.Contains(accept, "text/html")
}

// signerForm is one repeated `signers` multipart value. Each signer is sent as its
// own small JSON object rather than as two parallel arrays (member ids + external
// addresses), because the position in the list *is* the sequential signing order and
// two lists cannot express one order across both kinds.
type signerForm struct {
	Kind   string `json:"kind"`
	UserID string `json:"userId"`
	Email  string `json:"email"`
	Name   string `json:"name"`
	// Placements travel inside the signer object rather than as their own form field
	// because a placement only means anything as "this signer's mark", and the signer
	// list has no stable key to correlate a parallel list against: an external signee
	// is identified by an address and a member by an id.
	Placements []Placement `json:"placements"`
}

// parseSigners parses the repeated `signers` form values, in order. It requires at
// least one and rejects any malformed value; who may actually sign (an active member,
// a usable address, nobody twice) and whether their placements fit the document are
// the service's call.
func parseSigners(values []string) ([]SignerInput, error) {
	out := make([]SignerInput, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		var form signerForm
		if err := json.Unmarshal([]byte(v), &form); err != nil {
			return nil, err
		}
		switch form.Kind {
		case KindInternal:
			id, err := uuid.Parse(strings.TrimSpace(form.UserID))
			if err != nil {
				return nil, err
			}
			out = append(out, SignerInput{Kind: KindInternal, UserID: id, Placements: form.Placements})
		case KindExternal:
			out = append(out, SignerInput{
				Kind: KindExternal, Email: form.Email, Name: form.Name, Placements: form.Placements,
			})
		default:
			return nil, fmt.Errorf("signing: unknown signer kind %q", form.Kind)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("signing: no signers selected")
	}
	return out, nil
}

// externalView serves the external signing page's own view of the request behind an
// invitation token.
func (h *Handler) externalView(w http.ResponseWriter, r *http.Request) error {
	view, err := h.svc.ExternalView(r.Context(), r.PathValue("token"))
	if err := h.mapExternalError(err); err != nil {
		return err
	}
	respond.JSON(w, r, http.StatusOK, view)
	return nil
}

// externalEvents streams an event each time the signee's request or one of
// its signers moves, so the page re-reads then instead of polling. The events
// carry no data.
func (h *Handler) externalEvents(w http.ResponseWriter, r *http.Request) error {
	requestID, err := h.svc.ExternalRequestID(r.Context(), r.PathValue("token"))
	if err := h.mapExternalError(err); err != nil {
		return err
	}
	if h.events == nil {
		return h.mapExternalError(ErrInvalidToken)
	}
	return h.events.Serve(w, r, events.Topic(events.SigningRequest, requestID))
}

// externalLink starts an external signee's credential-link ceremony.
func (h *Handler) externalLink(w http.ResponseWriter, r *http.Request) error {
	start, err := h.svc.StartExternalLink(r.Context(), r.PathValue("token"))
	if err := h.mapExternalError(err); err != nil {
		return err
	}
	respond.JSON(w, r, http.StatusOK, start)
	return nil
}

// externalSign starts an external signee's signing ceremony.
func (h *Handler) externalSign(w http.ResponseWriter, r *http.Request) error {
	start, err := h.svc.StartExternalSign(r.Context(), r.PathValue("token"))
	if err := h.mapExternalError(err); err != nil {
		return err
	}
	respond.JSON(w, r, http.StatusOK, start)
	return nil
}

// externalDecline lets an external signee refuse to sign, with an optional reason.
func (h *Handler) externalDecline(w http.ResponseWriter, r *http.Request) error {
	reason, err := parseDeclineReason(r)
	if err != nil {
		return err
	}
	if err := h.svc.DeclineExternalSign(r.Context(), r.PathValue("token"), reason); err != nil {
		return h.mapExternalError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// externalDocument serves the document an external signee is being asked to sign, so
// they can read it before signing. It is the current state of the document (the
// original upload, or the accumulating PAdES once earlier signers have signed).
func (h *Handler) externalDocument(w http.ResponseWriter, r *http.Request) error {
	doc, filename, err := h.svc.ExternalDocument(r.Context(), r.PathValue("token"))
	if err := h.mapExternalError(err); err != nil {
		return err
	}
	writePDF(w, "inline", documentName(filename), doc)
	return nil
}

// mapExternalError adds the invitation-token cases to the shared mapping. An unknown
// or expired link is a 404: an external signee is told the link is no longer usable,
// never whether a request behind it exists.
func (h *Handler) mapExternalError(err error) error {
	if errors.Is(err, ErrInvalidToken) {
		return &respond.APIError{Status: http.StatusNotFound, Code: "invalid_link", Message: "this signing link is not valid or has expired"}
	}
	return h.mapStartError(err)
}

// mapStartError translates domain errors into API errors.
func (h *Handler) mapStartError(err error) error {
	return mapStartError(err)
}

func mapStartError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrNotConfigured):
		return &respond.APIError{Status: http.StatusConflict, Code: "not_configured", Message: "configure a CSC signing provider in settings first"}
	case errors.Is(err, ErrNoCredential):
		return &respond.APIError{Status: http.StatusConflict, Code: "no_credential", Message: "link a signing credential before signing"}
	case errors.Is(err, ErrCredentialMismatch):
		return &respond.APIError{Status: http.StatusConflict, Code: "credential_mismatch", Message: "the linked signing credential does not carry your name; link it again"}
	case errors.Is(err, ErrEncryptedPDF):
		return &respond.APIError{Status: http.StatusBadRequest, Code: "encrypted_pdf", Message: "the PDF is encrypted or protected against changes and cannot be signed; upload a copy without protection"}
	case errors.Is(err, ErrInvalidPDF):
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_pdf", Message: "the uploaded file is not a valid PDF"}
	case errors.Is(err, ErrInvalidRequest):
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_request", Message: "the signing request is invalid"}
	case errors.Is(err, ErrSignerIdentityBlocked):
		return &respond.APIError{Status: http.StatusConflict, Code: "signer_identity_blocked", Message: "a selected signer's identity re-confirmation is overdue and must be completed before they can sign"}
	case errors.Is(err, ErrNotFound):
		return &respond.APIError{Status: http.StatusNotFound, Code: "not_found", Message: "signing request not found"}
	case errors.Is(err, ErrNotSigner):
		return &respond.APIError{Status: http.StatusForbidden, Code: "not_signer", Message: "you are not a signer of this request"}
	case errors.Is(err, ErrAlreadySigned):
		return &respond.APIError{Status: http.StatusConflict, Code: "already_signed", Message: "you have already signed this document"}
	case errors.Is(err, ErrNotYourTurn):
		return &respond.APIError{Status: http.StatusConflict, Code: "not_your_turn", Message: "an earlier signer must sign first"}
	case errors.Is(err, ErrMailNotConfigured):
		return &respond.APIError{Status: http.StatusConflict, Code: "mail_not_configured", Message: "configure and enable this organization's e-mail settings first: signers are asked to sign by e-mail"}
	case errors.Is(err, ErrNotRequester):
		return &respond.APIError{Status: http.StatusForbidden, Code: "not_requester", Message: "only the member who made this request or an admin may do this"}
	case errors.Is(err, ErrNothingToRemind):
		return &respond.APIError{Status: http.StatusConflict, Code: "nothing_to_remind", Message: "no signer of this request is being waited on"}
	case errors.Is(err, ErrReminderTooSoon):
		return &respond.APIError{Status: http.StatusConflict, Code: "reminded_recently", Message: "the signers were reminded only recently; try again later"}
	case errors.Is(err, ErrReminderFailed):
		return &respond.APIError{Status: http.StatusBadGateway, Code: "reminder_failed", Message: "the reminder could not be sent"}
	case errors.Is(err, ErrSignInProgress):
		return &respond.APIError{Status: http.StatusConflict, Code: "sign_in_progress", Message: "another signature is in progress; try again shortly"}
	default:
		return fmt.Errorf("starting signing ceremony: %w", err)
	}
}

func signedName(filename string) string {
	if filename == "" {
		return "signed.pdf"
	}
	return "signed-" + filename
}

// documentName is the filename for the not-yet-finished document an external signee
// reviews — the upload's own name, since it is not the signed result.
func documentName(filename string) string {
	if filename == "" {
		return "document.pdf"
	}
	return filename
}
