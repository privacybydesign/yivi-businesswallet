package qerds

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"testing"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

type multipartFile struct {
	field       string
	filename    string
	contentType string
	content     []byte
}

func newMultipartRequest(t *testing.T, fields map[string]string, files []multipartFile) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			t.Fatalf("write field %q: %v", k, err)
		}
	}
	for _, f := range files {
		header := textproto.MIMEHeader{}
		if f.contentType != "" {
			header.Set("Content-Type", f.contentType)
		}
		part, err := w.CreatePart(mimeHeader(f.field, f.filename, header))
		if err != nil {
			t.Fatalf("create part %q: %v", f.filename, err)
		}
		if _, err := part.Write(f.content); err != nil {
			t.Fatalf("write part %q: %v", f.filename, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/orgs/acme/qerds/messages", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if err := req.ParseMultipartForm(multipartMemoryBytes); err != nil {
		t.Fatalf("parse multipart: %v", err)
	}
	return req
}

func mimeHeader(field, filename string, extra textproto.MIMEHeader) textproto.MIMEHeader {
	h := textproto.MIMEHeader{
		"Content-Disposition": {`form-data; name="` + field + `"; filename="` + filename + `"`},
	}
	maps.Copy(h, extra)
	return h
}

func TestParseAttachments(t *testing.T) {
	req := newMultipartRequest(t, map[string]string{"subject": "hi"}, []multipartFile{
		{field: attachmentFormKey, filename: "a.pdf", contentType: "application/pdf", content: []byte("one")},
		{field: attachmentFormKey, filename: "no-type.bin", content: []byte("two")},
		{field: "ignored", filename: "other.txt", contentType: "text/plain", content: []byte("skip")},
	})

	attachments, err := parseAttachments(req)
	if err != nil {
		t.Fatalf("parseAttachments: %v", err)
	}
	if len(attachments) != 2 {
		t.Fatalf("got %d attachments, want 2 (non-%q parts ignored)", len(attachments), attachmentFormKey)
	}
	if attachments[0].Filename != "a.pdf" || attachments[0].ContentType != "application/pdf" || string(attachments[0].Content) != "one" {
		t.Errorf("attachment[0] = %+v", attachments[0])
	}
	// Missing part content type falls back to octet-stream.
	if attachments[1].ContentType != defaultContentType {
		t.Errorf("attachment[1] content type = %q, want %q", attachments[1].ContentType, defaultContentType)
	}
}

func TestParseAttachmentsStripsPathFromFilename(t *testing.T) {
	req := newMultipartRequest(t, nil, []multipartFile{
		{field: attachmentFormKey, filename: "../../etc/passwd", content: []byte("x")},
	})
	attachments, err := parseAttachments(req)
	if err != nil {
		t.Fatalf("parseAttachments: %v", err)
	}
	if len(attachments) != 1 || attachments[0].Filename != "passwd" {
		t.Fatalf("filename = %q, want the base name %q", attachments[0].Filename, "passwd")
	}
}

func TestParseAttachmentsRejectsTooMany(t *testing.T) {
	files := make([]multipartFile, maxAttachmentCount+1)
	for i := range files {
		files[i] = multipartFile{field: attachmentFormKey, filename: "f.txt", content: []byte("x")}
	}
	req := newMultipartRequest(t, nil, files)

	_, err := parseAttachments(req)
	var apiErr *respond.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "too_many_attachments" {
		t.Fatalf("err = %v, want a too_many_attachments API error", err)
	}
}

// fakeOfferLookup stands in for the attestation-package annotator wired via
// Handler.SetOfferLookup, so annotateOffer can be tested without depending on
// internal/attestation (qerds cannot import it — see offerLookup).
type fakeOfferLookup struct {
	ann      CredentialOfferAnnotation
	redacted string
	ok       bool
}

func (f fakeOfferLookup) LookupOffer(_ context.Context, _, _ uuid.UUID, _ string) (CredentialOfferAnnotation, string, bool) {
	return f.ann, f.redacted, f.ok
}

func TestAnnotateOfferAttachesSummaryAndRedactsBody(t *testing.T) {
	offerID := uuid.New()
	ann := CredentialOfferAnnotation{
		SenderOrgName: "Acme", CredentialName: "Registration", Message: "hi",
		OfferID: &offerID, Status: "pending",
	}
	h := &Handler{offers: fakeOfferLookup{ann: ann, redacted: "[redacted]", ok: true}}

	got := h.annotateOffer(context.Background(), uuid.New(), Message{ID: uuid.New(), Direction: DirectionInbound, Body: "raw json with a live deeplink"})

	if got.Body != "[redacted]" {
		t.Errorf("Body = %q, want the redacted stand-in", got.Body)
	}
	if got.Offer == nil || *got.Offer != ann {
		t.Errorf("Offer = %+v, want %+v", got.Offer, ann)
	}
}

func TestAnnotateOfferLeavesOrdinaryMessageUnchanged(t *testing.T) {
	h := &Handler{offers: fakeOfferLookup{ok: false}}

	got := h.annotateOffer(context.Background(), uuid.New(), Message{ID: uuid.New(), Direction: DirectionInbound, Body: "just a message"})

	if got.Body != "just a message" || got.Offer != nil {
		t.Errorf("annotateOffer changed a non-offer message: %+v", got)
	}
}

func TestAnnotateOfferWithNoLookupWiredIsNoop(t *testing.T) {
	h := &Handler{}

	got := h.annotateOffer(context.Background(), uuid.New(), Message{ID: uuid.New(), Direction: DirectionInbound, Body: "just a message"})

	if got.Body != "just a message" || got.Offer != nil {
		t.Errorf("annotateOffer with no offer lookup wired changed the message: %+v", got)
	}
}

// TestAnnotateOfferLeavesOutboundMessageUnchanged guards against misrendering
// an org's own sent offer: the org's outbound copy of a credential-offer
// envelope carries the same recognisable body as the recipient's inbound copy,
// but annotating it would misrepresent a message the org sent as one it
// received, and irrecoverably redact the only place the console shows what was
// sent (see the offerLookup and annotateOffer doc comments).
func TestAnnotateOfferLeavesOutboundMessageUnchanged(t *testing.T) {
	offerID := uuid.New()
	ann := CredentialOfferAnnotation{
		SenderOrgName: "Acme", CredentialName: "Registration", Message: "hi",
		OfferID: &offerID, Status: "pending",
	}
	h := &Handler{offers: fakeOfferLookup{ann: ann, redacted: "[redacted]", ok: true}}

	body := "raw json with a live deeplink"
	got := h.annotateOffer(context.Background(), uuid.New(), Message{ID: uuid.New(), Direction: DirectionOutbound, Body: body})

	if got.Body != body {
		t.Errorf("Body = %q, want the outbound message left unredacted at %q", got.Body, body)
	}
	if got.Offer != nil {
		t.Errorf("Offer = %+v, want nil for an outbound message", got.Offer)
	}
}

// recordingContactManager records the contact the handler hands the store.
type recordingContactManager struct {
	created []Contact
}

func (m *recordingContactManager) ListContacts(context.Context, uuid.UUID) ([]Contact, error) {
	return nil, nil
}

func (m *recordingContactManager) CreateContact(_ context.Context, _ uuid.UUID, in Contact) (Contact, error) {
	m.created = append(m.created, in)
	return in, nil
}

func (m *recordingContactManager) DeleteContact(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func contactRequest(body string) (*httptest.ResponseRecorder, *http.Request) {
	req := httptest.NewRequest(http.MethodPost, "/orgs/acme/qerds/contacts", bytes.NewBufferString(body))
	ctx := organization.ContextWithOrg(req.Context(), organization.Organization{ID: uuid.New(), Slug: "acme"})
	return httptest.NewRecorder(), req.WithContext(ctx)
}

func TestCreateContactNormalizesEUID(t *testing.T) {
	cases := []struct {
		name string
		euid string
		want *string
	}{
		{name: "rulebook form", euid: `"NLNHR.12345678"`, want: new("NLNHR.12345678")},
		{name: "EBWOID form", euid: `"NLNHR.12345678.00001"`, want: new("NLNHR.12345678.00001")},
		{name: "blank", euid: `"  "`, want: nil},
		{name: "absent", euid: `null`, want: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mgr := &recordingContactManager{}
			h := &Handler{contacts: mgr}
			rec, req := contactRequest(`{"name":"KVK","address":"kvk@qerds.localhost","euid":` + tc.euid + `}`)
			if err := h.createContact(rec, req); err != nil {
				t.Fatalf("createContact: %v", err)
			}
			if len(mgr.created) != 1 {
				t.Fatalf("created %d contacts, want 1", len(mgr.created))
			}
			got := mgr.created[0].EUID
			if (got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want) {
				t.Fatalf("stored euid = %v, want %v", deref(got), deref(tc.want))
			}
		})
	}
}

func TestCreateContactRejectsInvalidEUID(t *testing.T) {
	for _, bad := range []string{"NLNHR.123", "NL.KVK.12345678", "NL-NHR-12345678"} {
		t.Run(bad, func(t *testing.T) {
			mgr := &recordingContactManager{}
			h := &Handler{contacts: mgr}
			rec, req := contactRequest(`{"name":"KVK","address":"kvk@qerds.localhost","euid":"` + bad + `"}`)

			var apiErr *respond.APIError
			if err := h.createContact(rec, req); !errors.As(err, &apiErr) || apiErr.Code != "invalid_euid" {
				t.Fatalf("err = %v, want an invalid_euid API error", err)
			}
			if len(mgr.created) != 0 {
				t.Fatalf("store was called with %v, want no contact created", mgr.created)
			}
		})
	}
}

func deref(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}
