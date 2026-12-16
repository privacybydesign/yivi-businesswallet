package proofing

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/email"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/flow"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

// testDocumentImage is a small PNG as the engine hands a document photo.
func testDocumentImage(t *testing.T) *proofingprovider.Image {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 40, 25))); err != nil {
		t.Fatalf("encode: %v", err)
	}
	return &proofingprovider.Image{MimeType: "image/png", Base64: base64.StdEncoding.EncodeToString(b.Bytes())}
}

// copyFixture is a fixture with an external request sent and the engine's
// identity for it set to identity, the request's status to status.
func copyFixture(t *testing.T, status Status, identity proofingprovider.Identity) (fixture, Request) {
	t.Helper()
	f := newFixture()
	sent, err := f.svc.CreateRequest(context.Background(), testOrg, sam,
		NewRequest{SubjectEmail: "a@example.org", FlowID: chipFlow.ID})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	f.requests.stored.Status = status
	f.ips.identity = identity
	f.ips.result = identity.Result
	return f, sent.Request
}

// An approved check whose flow photographed the document downloads as one
// PDF with both sides, named after the person, read and audited as the
// result is.
func TestDocumentCopy(t *testing.T) {
	completed := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	identity := proofingprovider.Identity{
		Result:    proofingprovider.Result{Status: proofingprovider.StatusApproved, CompletedAt: &completed},
		GivenName: "ANNA", FamilyName: "JANSEN", FullGivenName: "Anna Maria", FullFamilyName: "de Vries-Jansen",
		BirthDate:     testBirthDate,
		Evidence:      &proofingprovider.Evidence{DocumentType: "P", DocumentKind: flow.DocumentKindPassport, IssuingState: "NLD", ExpiryDate: "2031-05-02"},
		DocumentImage: testDocumentImage(t), DocumentImageBack: testDocumentImage(t),
	}
	f, req := copyFixture(t, StatusApproved, identity)

	out, err := f.svc.DocumentCopy(context.Background(), testOrg.ID, req.ID, ReviewScopeAll, email.LocaleNL)
	if err != nil {
		t.Fatalf("DocumentCopy: %v", err)
	}
	if !bytes.HasPrefix(out.PDF, []byte("%PDF-")) {
		t.Errorf("copy starts %q, want a PDF", out.PDF[:min(len(out.PDF), 8)])
	}
	if n := bytes.Count(out.PDF, []byte("/Subtype /Image")); n != 2 {
		t.Errorf("images = %d, want front and back", n)
	}
	for _, want := range []string{"Naam: Anna Maria de Vries-Jansen", "Document: Paspoort NLD", "Gecontroleerd op: 2026-12-09"} {
		if !bytes.Contains(out.PDF, []byte(want)) {
			t.Errorf("copy lacks %q", want)
		}
	}
	if out.Filename != "kopie-identiteitsbewijs-de-vries-jansen-anna-maria.pdf" {
		t.Errorf("filename = %q", out.Filename)
	}
	if f.requests.resultReads != 1 {
		t.Errorf("result reads audited = %d, want 1", f.requests.resultReads)
	}
}

// Only an approved check with a photo of the document has a copy; a
// member's request has no result to read at all.
func TestDocumentCopyRefuses(t *testing.T) {
	approved := proofingprovider.Result{Status: proofingprovider.StatusApproved}
	inReview := proofingprovider.Result{Status: proofingprovider.StatusNeedsReview}
	photo := testDocumentImage(t)
	for name, tc := range map[string]struct {
		status   Status
		identity proofingprovider.Identity
		member   bool
		want     error
	}{
		"no photo":  {StatusApproved, proofingprovider.Identity{Result: approved, FamilyName: "Jansen"}, false, ErrNoDocumentCopy},
		"in review": {StatusNeedsReview, proofingprovider.Identity{Result: inReview, FamilyName: "Jansen", DocumentImage: photo}, false, ErrNoDocumentCopy},
		"member":    {StatusApproved, proofingprovider.Identity{Result: approved, FamilyName: "Jansen", DocumentImage: photo}, true, ErrRequestNotFound},
	} {
		f, req := copyFixture(t, tc.status, tc.identity)
		if tc.member {
			f.requests.stored.SubjectKind = SubjectMember
		}
		if _, err := f.svc.DocumentCopy(context.Background(), testOrg.ID, req.ID, ReviewScopeAll, email.LocaleNL); !errors.Is(err, tc.want) {
			t.Errorf("%s: DocumentCopy = %v, want %v", name, err, tc.want)
		}
	}
}

// The copy's words follow the wallet's language, English for one it lacks.
func TestDocumentCopyLabels(t *testing.T) {
	if got := documentCopyLabelsFor(email.LocaleEN).title; got != "Copy of identity document" {
		t.Errorf("en title = %q", got)
	}
	if got := documentCopyLabelsFor("fr").title; got != documentCopyLabelsFor(email.DefaultLocale).title {
		t.Errorf("unknown locale title = %q, want the default's", got)
	}
}

// The file name is plain ASCII, whatever the name holds.
func TestCopyFilename(t *testing.T) {
	if got := copyFilename("kopie", "Zoë", "Ångström"); got != "kopie-angstrom-zoe.pdf" {
		t.Errorf("copyFilename(Zoë Ångström) = %q", got)
	}
	if got := copyFilename("kopie", "", ""); got != "kopie.pdf" {
		t.Errorf("copyFilename(no name) = %q", got)
	}
	if got := copyFilename("kopie", "Jan-Willem", "van 't Hof"); got != "kopie-van-t-hof-jan-willem.pdf" {
		t.Errorf("copyFilename(van 't Hof) = %q", got)
	}
}
