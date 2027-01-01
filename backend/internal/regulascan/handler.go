package regulascan

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/clientip"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/ratelimit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

// maxPhotoBytes caps one uploaded photo: the page scales a photo down before
// it uploads it, far below this.
const maxPhotoBytes = 8 << 20

// maxBodyBytes caps an upload's body: two photos in Base64, and the JSON
// around them.
const maxBodyBytes = 2*(maxPhotoBytes/3+1)*4 + 1024

// sourceLimit is how many calls one source may make of the scan page's
// endpoints: nobody is signed in there, and a read by DocReader takes
// seconds of CPU. A scan's own uploads are capped apart (maxUploads).
var sourceLimit = ratelimit.Limit{Burst: 60, Per: time.Minute}

// The photo formats the scan page uploads.
const (
	mimeJPEG = "image/jpeg"
	mimePNG  = "image/png"
)

const headerRetryAfter = "Retry-After"

// Handler serves the wallet's scan page: nobody is signed in there, the
// scan's unguessable id is what lets its page upload.
type Handler struct {
	scanner *Scanner
	sources *ratelimit.Limiter
}

// NewHandler returns the scan page's endpoints on scanner.
func NewHandler(scanner *Scanner) *Handler {
	return &Handler{scanner: scanner, sources: ratelimit.New(sourceLimit)}
}

// Register adds the scan page's endpoints to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("GET /document-scans/{scanToken}", h.limited(h.view))
	mux.Handle("POST /document-scans/{scanToken}/photos", h.limited(h.upload))
}

// PageHeaders lets any site frame the scan page: a customer's own page may
// embed it, and who that is is not known here.
func (h *Handler) PageHeaders(r *http.Request, header http.Header) {
	id, ok := strings.CutPrefix(r.URL.Path, PagePath)
	// An organization's slug may be "document-scan": its pages are not a scan.
	if ok && strings.HasPrefix(id, TransactionPrefix) && !strings.Contains(id, "/") {
		header.Set("Content-Security-Policy", "frame-ancestors *")
	}
}

func (h *Handler) limited(next respond.HandlerFunc) respond.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		if ok, wait := h.sources.Allow(clientip.SourceKey(r)); !ok {
			w.Header().Set(headerRetryAfter, strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			return &respond.APIError{Status: http.StatusTooManyRequests, Code: "rate_limited", Message: "too many requests; retry after the Retry-After seconds"}
		}
		return next(w, r)
	}
}

// scanResponse is a scan as its page reads it: pending while it takes
// photos, completed with the result the page hands its parent, or failed.
type scanResponse struct {
	State    string `json:"state"`
	Locale   string `json:"locale,omitempty"`
	ResultID string `json:"resultId,omitempty"`
	// NeedsOtherSide asks for the document's other side with the front.
	NeedsOtherSide bool `json:"needsOtherSide,omitempty"`
	// Problem is why the photos were not taken: the person takes another.
	Problem string `json:"problem,omitempty"`
}

func (h *Handler) view(w http.ResponseWriter, r *http.Request) error {
	v, err := h.scanner.View(r.Context(), r.PathValue("scanToken"))
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, scanResponse{State: v.State, Locale: v.Locale, ResultID: v.ResultID})
	return nil
}

// uploadRequest is the photos a scan's page took, in Base64: the document's
// front, and its back once the page was asked for it.
type uploadRequest struct {
	Front string `json:"front"`
	Back  string `json:"back"`
}

func (h *Handler) upload(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var body uploadRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_body", Message: "invalid request body"}
	}
	var pages [][]byte
	for _, encoded := range []string{body.Front, body.Back} {
		if encoded == "" {
			continue
		}
		photo, err := decodePhoto(encoded)
		if err != nil {
			return err
		}
		pages = append(pages, photo)
	}
	if body.Front == "" {
		pages = nil
	}
	out, err := h.scanner.Submit(r.Context(), r.PathValue("scanToken"), pages)
	if err != nil {
		return mapError(err)
	}
	state := statePending
	switch {
	case out.ResultID != "":
		state = stateCompleted
	case out.Failed:
		state = stateFailed
	}
	respond.JSON(w, r, http.StatusOK, scanResponse{
		State: state, ResultID: out.ResultID, NeedsOtherSide: out.NeedsOtherSide, Problem: out.Problem,
	})
	return nil
}

var errInvalidPhoto = &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_photo", Message: "a photo is a JPEG or PNG image in Base64, of at most 8 MB"}

// decodePhoto is the photo in encoded: a JPEG or PNG within maxPhotoBytes.
func decodePhoto(encoded string) ([]byte, error) {
	if base64.StdEncoding.DecodedLen(len(encoded)) > maxPhotoBytes+2 {
		return nil, errInvalidPhoto
	}
	photo, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(photo) > maxPhotoBytes {
		return nil, errInvalidPhoto
	}
	if mime := http.DetectContentType(photo); mime != mimeJPEG && mime != mimePNG {
		return nil, errInvalidPhoto
	}
	return photo, nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, ErrTransactionNotFound):
		return &respond.APIError{Status: http.StatusNotFound, Code: "document_scan_not_found", Message: "this scan does not exist or has expired"}
	case errors.Is(err, ErrTransactionOver):
		return &respond.APIError{Status: http.StatusConflict, Code: "document_scan_over", Message: "this scan is over"}
	case errors.Is(err, ErrNoPhoto):
		return errInvalidPhoto
	}
	return err
}
