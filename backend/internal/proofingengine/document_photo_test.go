package proofingengine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/bsn"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/flow"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/privacy"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/session"
	pp "github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

var chipAndPhotoFlow = flow.FlowDefinition{
	ID: "flow", Version: 1, Name: "Chip and photo",
	Steps: []flow.Step{flow.StepDocumentCapture, flow.StepNFCRead, flow.StepDocumentPhoto},
}

func documentPhotoServer(sess session.Session, fd flow.FlowDefinition) (*Server, *memSessions) {
	store := newMemSessions(sess)
	return New(DefaultConfig(), store, singleFlow{fd: fd}, nil, nil), store
}

// The browser's document photo is stored for a flow that takes one, once:
// a repeat keeps the first. A flow without the step, or a finished session,
// refuses it.
func TestSubmitDocumentPhoto(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	photo := checkerboardPNG(t)
	first := pp.DocumentPhoto{Front: pp.Image{Base64: photo, MimeType: "image/png"}, BSNRedacted: true}

	sess := deviceSession("ps_1")
	s, store := documentPhotoServer(sess, chipAndPhotoFlow)
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, first); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	again := pp.DocumentPhoto{Front: pp.Image{Base64: photo, MimeType: "image/png"}, Back: &pp.Image{Base64: photo, MimeType: "image/png"}}
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, again); err != nil {
		t.Fatalf("repeat SubmitDocumentPhoto = %v, want nil", err)
	}
	stored, _ := store.Get("org", sess.ID)
	if p := stored.Steps.DocumentPhoto; p == nil || !p.Front.BSNRedacted || p.Back != nil {
		t.Errorf("stored %+v, want the first photo, BSN redacted", p)
	}

	noPhoto := chipAndPhotoFlow
	noPhoto.Steps = []flow.Step{flow.StepDocumentCapture, flow.StepNFCRead}
	s, _ = documentPhotoServer(sess, noPhoto)
	var refused *pp.RejectedError
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, first); !errors.As(err, &refused) || refused.Status != http.StatusConflict {
		t.Errorf("flow without document_photo: %v, want 409", err)
	}

	done := deviceSession("ps_2")
	done.Status = session.StatusApproved
	s, _ = documentPhotoServer(done, chipAndPhotoFlow)
	if err := s.SubmitDocumentPhoto(ctx, tenant, done.ID, done.Token, first); !errors.As(err, &refused) || refused.Status != http.StatusConflict {
		t.Errorf("finished session: %v, want 409", err)
	}
}

// A photo the scan service redacted itself is released and stored as taken
// under any BSN policy: it has no region to cover, and needs none.
func TestRedactedDocumentPhotoKept(t *testing.T) {
	photo := checkerboardPNG(t)
	policy := privacy.RedactionPolicy{BlurBSN: true}
	if got := releasedDocumentImage(session.Session{}, &documentImageInfo{ImageBase64: photo, MimeType: "image/png", BSNRedacted: true}, policy); got == nil || got.ImageBase64 != photo {
		t.Error("withheld or changed a redacted photo under BlurBSN, want it released as taken")
	}
	sess := session.Session{Steps: session.StepEvidence{DocumentPhoto: &session.DocumentPhotoStepEvidence{
		Front: session.DocumentPhotoSide{Image: photo, MimeType: "image/png", BSNRedacted: true},
	}}}
	redactStepsForStorage(&sess, privacy.BSNPolicyOmit, policy)
	if stored := sess.Steps.DocumentPhoto.Front.Image; stored != photo {
		t.Error("dropped or changed a redacted photo in storage, want it kept as taken")
	}
}

// The Idem app never sees the document photo: it is not among the view's
// steps, never its current step, and does not keep the app's QR on offer.
func TestAppViewLeavesDocumentPhotoToBrowser(t *testing.T) {
	sess := deviceSession("ps_1")
	sess.Steps.Document = &session.DocumentStepEvidence{}
	sess.Steps.NFC = &session.NFCStepEvidence{}
	s, _ := documentPhotoServer(sess, chipAndPhotoFlow)
	mux := http.NewServeMux()
	s.Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, appRequest(http.MethodGet, "/app/"+sess.Token, ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /app = %d %s", rec.Code, rec.Body.String())
	}
	var view struct {
		Steps         []flow.Step        `json:"steps"`
		CurrentStep   *string            `json:"currentStep"`
		NativeHandoff *nativeHandoffInfo `json:"nativeHandoff"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(view.Steps, flow.StepDocumentPhoto) {
		t.Errorf("steps = %v, want no document_photo", view.Steps)
	}
	if view.CurrentStep == nil || *view.CurrentStep != "" {
		t.Errorf("currentStep = %v, want \"\"", view.CurrentStep)
	}
	if view.NativeHandoff != nil {
		t.Error("offers the Idem app's QR for the browser's document photo")
	}
}

// The app's part comes before the browser's document scan: its submit waits
// (200, still active, nothing left for the app) and the status says the app
// is done; the scan then decides the session.
func TestAppSubmitWaitsForDocumentPhoto(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	sess := deviceSession("ps_1")
	sess.Method = session.MethodNFCPassport
	sess.Steps.Document = &session.DocumentStepEvidence{}
	sess.Steps.NFC = &session.NFCStepEvidence{}
	s, store := documentPhotoServer(sess, chipAndPhotoFlow)
	mux := http.NewServeMux()
	s.Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, appRequest(http.MethodPost, "/app/"+sess.Token+"/submit", ""))
	var body struct {
		Lifecycle     string `json:"lifecycle"`
		ReadyToSubmit bool   `json:"readyToSubmit"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if rec.Code != http.StatusOK || body.Lifecycle != lifecycleActive || body.ReadyToSubmit {
		t.Fatalf("submit = %d %s, want 200, still active", rec.Code, rec.Body.String())
	}
	status, err := s.SessionStatus(ctx, tenant, sess.ID, sess.Token)
	if err != nil || !status.AppDone {
		t.Fatalf("SessionStatus = %+v, %v; want the app done", status, err)
	}
	if status.App != pp.AppFinished {
		t.Errorf("SessionStatus app = %q, want %q: the phone no longer holds the session", status.App, pp.AppFinished)
	}
	_, err = s.SessionHandover(ctx, tenant, sess.ID, sess.Token)
	var refused *pp.RejectedError
	if !errors.As(err, &refused) || refused.Code != pp.CodeAppFinished {
		t.Errorf("SessionHandover after the app's part = %v, want %s", err, pp.CodeAppFinished)
	}

	photo := pp.DocumentPhoto{Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, Check: authenticScan()}
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, photo); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	decided, _ := store.Get("org", sess.ID)
	if !decided.Status.Terminal() && decided.Status != session.StatusNeedsReview {
		t.Errorf("status %q after the scan, want the session decided", decided.Status)
	}
}

// A Yivi disclosure on a flow with a document photo waits for the browser's
// photo, then releases it in the result.
func TestYiviDisclosureWithDocumentPhoto(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	sess := session.Session{
		ID: "ps_yivi", TenantID: "org", Token: "tok-yivi", Status: session.StatusCreated,
		Method: session.MethodBiometricBoundLogin, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
	}
	fd := chipAndPhotoFlow
	s, store := documentPhotoServer(sess, fd)
	ref := pp.Reference{Credential: "pbdf-staging.pbdf.passport", Attributes: map[string]string{
		"firstName": "Anna", "lastName": "Jansen", "country": "NLD",
	}}

	_, err := s.SubmitReference(ctx, tenant, sess.ID, sess.Token, ref)
	var refused *pp.RejectedError
	if !errors.As(err, &refused) || refused.Code != pp.CodeDocumentPhotoMissing {
		t.Fatalf("disclosure before the photo = %v, want %s", err, pp.CodeDocumentPhotoMissing)
	}
	if current, _ := store.Get("org", sess.ID); current.Status.Terminal() {
		t.Fatalf("decided the session (%s) without the document photo", current.Status)
	}

	photo := checkerboardPNG(t)
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
		Front: pp.Image{Base64: photo, MimeType: "image/png"}, BSNRedacted: true, Check: authenticScan(),
	}); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	disclosure, err := s.SubmitReference(ctx, tenant, sess.ID, sess.Token, ref)
	if err != nil || !disclosure.OK {
		t.Fatalf("disclosure with the photo = %+v, %v, want OK", disclosure, err)
	}
	decided, _ := store.Get("org", sess.ID)
	if decided.Status != session.StatusApproved || decided.Result["documentImage"] == nil {
		t.Errorf("status %s, documentImage %v, want approved with the photo", decided.Status, decided.Result["documentImage"])
	}

	// A document its scan service judged fake rejects the disclosure.
	sess.ID, sess.Token = "ps_fake", "tok-fake"
	s, store = documentPhotoServer(sess, fd)
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
		Front: pp.Image{Base64: photo, MimeType: "image/png"}, Check: pp.DocumentCheck{Verdict: pp.DocumentFake},
	}); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	if disclosure, err := s.SubmitReference(ctx, tenant, sess.ID, sess.Token, ref); err != nil || disclosure.OK {
		t.Fatalf("disclosure with a fake document = %+v, %v, want refused", disclosure, err)
	}
	if rejected, _ := store.Get("org", sess.ID); rejected.Status != session.StatusRejected || rejected.ErrorCode != errCodeDocNotAuthentic {
		t.Errorf("status %s, error %q; want rejected, %s", rejected.Status, rejected.ErrorCode, errCodeDocNotAuthentic)
	}
}

// A document the Yivi app shares carries the BSN its photo read, as the
// flow's BSN policy releases it, DG11 or not.
func TestYiviDocumentCarriesPhotographedBSN(t *testing.T) {
	const scannedBSN = "111222333"
	for name, tc := range map[string]struct {
		policy    privacy.BSNPolicy
		requested []string
		want      string
	}{
		"kept":         {privacy.BSNPolicyRetrieve, []string{attrDocument, attrDG11}, scannedBSN},
		"masked":       {privacy.BSNPolicyMask, []string{attrDocument, attrDG11}, bsn.Mask(scannedBSN)},
		"left out":     {privacy.BSNPolicyOmit, []string{attrDocument, attrDG11}, ""},
		"without DG11": {privacy.BSNPolicyMask, []string{attrDocument}, bsn.Mask(scannedBSN)},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
			fd := chipAndPhotoFlow
			fd.BSNPolicy, fd.RequestedAttributes = tc.policy, tc.requested
			sess := session.Session{
				ID: "ps_yivi", TenantID: "org", Token: "tok-yivi", Status: session.StatusCreated,
				Method: session.MethodBiometricBoundLogin, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
				RequestedAttributes: tc.requested,
			}
			s, store := documentPhotoServer(sess, fd)
			check := authenticScan()
			check.Document.PersonalNumber = scannedBSN
			if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
				Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, Check: check,
			}); err != nil {
				t.Fatalf("SubmitDocumentPhoto = %v", err)
			}
			ref := pp.Reference{Credential: "pbdf-staging.pbdf.passport", Attributes: map[string]string{
				"firstName": "Anna", "lastName": "Jansen", "country": "NLD",
			}}
			if disclosure, err := s.SubmitReference(ctx, tenant, sess.ID, sess.Token, ref); err != nil || !disclosure.OK {
				t.Fatalf("SubmitReference = %+v, %v", disclosure, err)
			}
			decided, _ := store.Get("org", sess.ID)
			if doc := decided.Result["document"].(documentInfo); doc.PersonalNumber != tc.want {
				t.Errorf("personal number %q, want %q", doc.PersonalNumber, tc.want)
			}
		})
	}
}

// scannedNumber is the document number the test scans read.
const scannedNumber = "XR1234567"

// authenticScan is a document scan that found a genuine, valid, unexpired
// passport.
func authenticScan() pp.DocumentCheck {
	return pp.DocumentCheck{
		Verdict: pp.DocumentAuthentic, Score: new(0.97), FieldsValid: new(true), ZonesMatch: new(true),
		Document: pp.ScannedDocument{
			Kind: pp.DocumentKindPassport, IssuingState: "NLD", Number: scannedNumber, Surname: "Jansen", GivenNames: "Anna",
			DateOfBirth: "1990-03-10", DateOfExpiry: time.Now().AddDate(1, 0, 0).Format(time.DateOnly),
		},
	}
}

// submitPhotoOnly submits a browser document photo with scan to a photo-only
// flow's session and returns the stored session.
func submitPhotoOnly(t *testing.T, photoOnly flow.FlowDefinition, scan pp.DocumentCheck) session.Session {
	t.Helper()
	photo := pp.DocumentPhoto{Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, BSNRedacted: true, Check: scan}
	sess := inProgress("ps_1")
	sess.Method = session.MethodBrowser
	sess.Flow, sess.FlowVersion, sess.ExpiresAt = "flow", 1, time.Now().UTC().Add(time.Hour)
	s, store := documentPhotoServer(sess, photoOnly)
	if err := s.SubmitDocumentPhoto(context.Background(), pp.Tenant{ID: "org"}, sess.ID, sess.Token, photo); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	stored, _ := store.Get("org", sess.ID)
	return stored
}

// The result names the fields that differ, never what was read.
func assertNamesScanFields(t *testing.T, stored session.Session, scan pp.DocumentCheck) {
	t.Helper()
	check, _ := stored.Result["documentCheck"].(documentCheckInfo)
	if !slices.Equal(check.ZonesMismatch, scan.ZonesMismatch) {
		t.Errorf("zones mismatch %v, want %v", check.ZonesMismatch, scan.ZonesMismatch)
	}
	if !slices.Equal(check.FieldsInvalid, scan.FieldsInvalid) {
		t.Errorf("fields invalid %v, want %v", check.FieldsInvalid, scan.FieldsInvalid)
	}
}

// A flow of the document photo alone has no app to submit it: the scan
// decides the session. A fake document, or a failed field without a name,
// rejects it, as does an expired one (what it read is the session's
// document); a doubtful one, a failed field, zones that
// read differently or no verdict send it to a person; an authentic one approves it, with the read document and
// the scan's check in the result.
func TestDocumentPhotoOnlyFlowDecidedByPhoto(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	photoOnly := flow.FlowDefinition{ID: "flow", Version: 1, Name: "Photo", Steps: []flow.Step{flow.StepDocumentPhoto}}
	for name, tc := range map[string]struct {
		scan      func(*pp.DocumentCheck)
		status    session.Status
		errorCode string
		review    string
	}{
		"authentic":                     {func(*pp.DocumentCheck) {}, session.StatusApproved, "", ""},
		"doubtful, no score":            {func(c *pp.DocumentCheck) { c.Verdict, c.Score = pp.DocumentDoubtful, nil }, session.StatusNeedsReview, "", "document_unchecked"},
		"doubtful, scan could not tell": {func(c *pp.DocumentCheck) { c.Verdict, c.Score = pp.DocumentDoubtful, new(-1.0) }, session.StatusNeedsReview, "", "document_unchecked"},
		"doubtful, scored":              {func(c *pp.DocumentCheck) { c.Verdict, c.Score = pp.DocumentDoubtful, new(0.62) }, session.StatusNeedsReview, "", "document_doubtful 0.62"},
		"no verdict":                    {func(c *pp.DocumentCheck) { *c = pp.DocumentCheck{} }, session.StatusNeedsReview, "", "document_unchecked"},
		"zones differ": {func(c *pp.DocumentCheck) {
			c.ZonesMatch, c.ZonesMismatch = new(false), []string{"surname"}
			c.ZoneDiffs = []pp.ZoneDiff{{Field: "surname", MRZ: "JANSEN", Printed: "Janssen"}}
		}, session.StatusNeedsReview, "", "document_zones_mismatch[surname]"},
		"doubtful, zones differ": {func(c *pp.DocumentCheck) {
			c.Verdict, c.Score = pp.DocumentDoubtful, new(0.5)
			c.ZonesMatch, c.ZonesMismatch = new(false), []string{"sex"}
		}, session.StatusNeedsReview, "", "document_doubtful 0.5, document_zones_mismatch[sex]"},
		"fake": {func(c *pp.DocumentCheck) { c.Verdict = pp.DocumentFake }, session.StatusRejected, errCodeDocNotAuthentic, ""},
		"invalid field": {func(c *pp.DocumentCheck) {
			c.FieldsValid, c.FieldsInvalid = new(false), []string{"date_of_birth"}
		}, session.StatusNeedsReview, "", "document_fields_invalid[date_of_birth]"},
		// A misread date: "24 OCT ?201" is no date and not the MRZ's either.
		"invalid field, zones differ": {func(c *pp.DocumentCheck) {
			c.FieldsValid, c.FieldsInvalid = new(false), []string{"date_of_birth"}
			c.ZonesMatch, c.ZonesMismatch = new(false), []string{"date_of_birth"}
		}, session.StatusNeedsReview, "", "document_fields_invalid[date_of_birth], document_zones_mismatch[date_of_birth]"},
		"invalid field, doubtful": {func(c *pp.DocumentCheck) {
			c.Verdict, c.Score = pp.DocumentDoubtful, new(0.62)
			c.FieldsValid, c.FieldsInvalid = new(false), []string{"date_of_birth"}
		}, session.StatusNeedsReview, "", "document_doubtful 0.62, document_fields_invalid[date_of_birth]"},
		"invalid field, scan could not tell": {func(c *pp.DocumentCheck) {
			c.Verdict, c.Score = pp.DocumentDoubtful, new(-1.0)
			c.FieldsValid, c.FieldsInvalid = new(false), []string{"date_of_birth"}
		}, session.StatusNeedsReview, "", "document_unchecked, document_fields_invalid[date_of_birth]"},
		"invalid field, fake": {func(c *pp.DocumentCheck) {
			c.Verdict, c.FieldsValid, c.FieldsInvalid = pp.DocumentFake, new(false), []string{"date_of_birth"}
		}, session.StatusRejected, errCodeDocNotAuthentic, ""},
		"invalid field, expired": {func(c *pp.DocumentCheck) {
			c.FieldsValid, c.FieldsInvalid = new(false), []string{"date_of_expiry"}
			c.Document.DateOfExpiry = "2020-01-01"
		}, session.StatusRejected, errCodeDocExpired, ""},
		"invalid, no field named": {func(c *pp.DocumentCheck) { c.FieldsValid = new(false) }, session.StatusRejected, errCodeDocFieldsInvalid, ""},
		"expired":                 {func(c *pp.DocumentCheck) { c.Document.DateOfExpiry = "2020-01-01" }, session.StatusRejected, errCodeDocExpired, ""},
	} {
		t.Run(name, func(t *testing.T) {
			scan := authenticScan()
			tc.scan(&scan)
			stored := submitPhotoOnly(t, photoOnly, scan)
			if stored.Status != tc.status || stored.ErrorCode != tc.errorCode {
				t.Errorf("status %q, error %q; want %q, %q", stored.Status, stored.ErrorCode, tc.status, tc.errorCode)
			}
			if got := reasonsText(stored.ReviewReasons); got != tc.review {
				t.Errorf("review reasons %q, want %q", got, tc.review)
			}
			assertNamesScanFields(t, stored, scan)
		})
	}

	// Approved, the result carries what the scan read and how it checked.
	sess := inProgress("ps_2")
	sess.Method, sess.RequestedAttributes = session.MethodBrowser, []string{attrDocument}
	sess.Flow, sess.FlowVersion, sess.ExpiresAt = "flow", 1, time.Now().UTC().Add(time.Hour)
	s, _ := documentPhotoServer(sess, photoOnly)
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
		Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, Check: authenticScan(),
	}); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	identity, err := s.SessionIdentity(ctx, tenant, sess.ID, sess.Token)
	if err != nil {
		t.Fatal(err)
	}
	ev := identity.Evidence
	if identity.FamilyName != "Jansen" || identity.BirthDate != "1990-03-10" || ev == nil ||
		ev.DocumentVerdict != string(pp.DocumentAuthentic) || ev.DocumentScore == nil || *ev.DocumentScore != 0.97 ||
		ev.DocumentFields != pp.CheckValid || ev.DocumentZones != pp.CheckValid || ev.DocumentKind != pp.DocumentKindPassport {
		t.Errorf("identity = %+v, evidence %+v; want the scanned holder and an authentic, valid, matching passport", identity, ev)
	}

	// With app steps left, the photo alone decides nothing.
	sess = deviceSession("ps_3")
	s, store := documentPhotoServer(sess, chipAndPhotoFlow)
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
		Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, Check: pp.DocumentCheck{Verdict: pp.DocumentFake},
	}); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	if stored, _ := store.Get("org", sess.ID); stored.Status.Terminal() {
		t.Errorf("status %q with app steps left, want undecided", stored.Status)
	}
}

// reasonsText is reasons in one line: each code with its score, fields and
// what they were compared with.
func reasonsText(reasons []session.ReviewReason) string {
	texts := make([]string, 0, len(reasons))
	for _, r := range reasons {
		text := r.Code
		if r.Score != nil {
			text += fmt.Sprintf(" %v", *r.Score)
		}
		if len(r.Fields) > 0 {
			text += "[" + strings.Join(r.Fields, " ") + "]"
		}
		if r.ComparedWith != "" {
			text += "/" + r.ComparedWith
		}
		texts = append(texts, text)
	}
	return strings.Join(texts, ", ")
}

// The wallet reads why a session waits, the check's doubts before its flow's
// rule; one it does not have to review has no reason.
func TestSessionStatusTellsReviewReason(t *testing.T) {
	photoOnly := flow.FlowDefinition{ID: "flow", Version: 1, Name: "Photo", Steps: []flow.Step{flow.StepDocumentPhoto}}
	always := photoOnly
	always.AlwaysReview = true
	doubtful := authenticScan()
	doubtful.Verdict, doubtful.Score = pp.DocumentDoubtful, new(0.62)
	for name, tc := range map[string]struct {
		fd   flow.FlowDefinition
		scan pp.DocumentCheck
		want string
	}{
		"approved":                   {photoOnly, authenticScan(), ""},
		"doubtful":                   {photoOnly, doubtful, "document_doubtful 0.62"},
		"flow reviews all":           {always, authenticScan(), "flow_always_review"},
		"doubtful, flow reviews all": {always, doubtful, "document_doubtful 0.62, flow_always_review"},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
			sess := inProgress("ps_1")
			sess.Method, sess.Flow, sess.FlowVersion = session.MethodBrowser, "flow", 1
			sess.ExpiresAt = time.Now().UTC().Add(time.Hour)
			s, _ := documentPhotoServer(sess, tc.fd)
			if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
				Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, Check: tc.scan,
			}); err != nil {
				t.Fatalf("SubmitDocumentPhoto = %v", err)
			}
			res, err := s.SessionStatus(ctx, tenant, sess.ID, sess.Token)
			var got []session.ReviewReason
			for _, r := range res.ReviewReasons {
				got = append(got, session.ReviewReason(r))
			}
			if text := reasonsText(got); err != nil || text != tc.want {
				t.Errorf("review reasons %q (status %s), %v; want %q", text, res.Status, err, tc.want)
			}
		})
	}
}

// A Yivi disclosure binds to the scanned document by its holder, with the
// claims the disclosure carries (no document number): another person's
// document is refused, another document of the same person approved, and a
// scan that read no holder goes to review. An age check withholds the date of
// birth on both sides, so the name alone decides there.
func TestYiviDisclosureBindsTheScannedHolder(t *testing.T) {
	ageCheck := chipAndPhotoFlow
	ageCheck.RequestedAttributes, ageCheck.AgeOver = []string{attrAgeOver}, 18
	for name, tc := range map[string]yiviHolderCase{
		"same holder, MRZ spelling": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "ANNA", "lastName": "JANSEN", "dateOfBirth": "1990-03-10"},
			status: session.StatusApproved,
		},
		"same holder, another document": {
			fd:     chipAndPhotoFlow,
			claims: map[string]string{"firstName": "Anna", "lastName": "Jansen", "dateOfBirth": "1990-03-10"},
			scan: func(c *pp.DocumentCheck) {
				c.Document.Kind, c.Document.Number = pp.DocumentKindIdentityCard, "IJ9876543"
			},
			status: session.StatusApproved,
		},
		"another name": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Piet", "lastName": "Jansen", "dateOfBirth": "1990-03-10"},
			status: session.StatusRejected, errorCode: errCodeDocMismatch,
		},
		"another date of birth": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Anna", "lastName": "Jansen", "dateOfBirth": "1991-03-10"},
			status: session.StatusRejected, errorCode: errCodeDocMismatch,
		},
		"a scan that read no holder": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Anna", "lastName": "Jansen", "dateOfBirth": "1990-03-10"},
			scan:   func(c *pp.DocumentCheck) { c.Document.Surname, c.Document.GivenNames = "", "" },
			status: session.StatusNeedsReview, review: "document_holder_unread[surname given_names]/document",
		},
		"no surname read, other given names": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Pieter", "lastName": "Jansen", "dateOfBirth": "1990-03-10"},
			scan:   func(c *pp.DocumentCheck) { c.Document.Surname = "" },
			status: session.StatusRejected, errorCode: errCodeDocMismatch,
		},
		"other given names, only the surname invalid": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Pieter", "lastName": "Janssen", "dateOfBirth": "1990-03-10"},
			scan:   func(c *pp.DocumentCheck) { c.FieldsValid, c.FieldsInvalid = new(false), []string{fieldSurname} },
			status: session.StatusRejected, errorCode: errCodeDocMismatch,
		},
		"other given names, full names differ": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Hanna", "lastName": "Jansen", "dateOfBirth": "1990-03-10"},
			scan:   func(c *pp.DocumentCheck) { c.ZonesMatch, c.ZonesMismatch = new(false), []string{fieldFullName} },
			status: session.StatusNeedsReview, review: "document_zones_mismatch[surname_and_given_names], document_holder_unread[given_names]/document",
		},
		"other given names, found invalid, MRZ spelling of the surname": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Hanna", "lastName": "Müller", "dateOfBirth": "1990-03-10"},
			scan: func(c *pp.DocumentCheck) {
				c.Document.Surname = "MUELLER"
				c.FieldsValid, c.FieldsInvalid = new(false), []string{fieldGivenNames}
			},
			status: session.StatusNeedsReview, review: "document_fields_invalid[given_names], document_holder_unread[given_names]/document",
		},
		"no surname read, another date of birth": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Anna", "lastName": "Jansen", "dateOfBirth": "1991-03-10"},
			scan:   func(c *pp.DocumentCheck) { c.Document.Surname, c.Document.GivenNames = "", "" },
			status: session.StatusRejected, errorCode: errCodeDocMismatch,
		},
		"another date of birth, found invalid": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Anna", "lastName": "Jansen", "dateOfBirth": "1991-03-10"},
			scan:   func(c *pp.DocumentCheck) { c.FieldsValid, c.FieldsInvalid = new(false), []string{fieldDateOfBirth} },
			status: session.StatusNeedsReview, review: "document_fields_invalid[date_of_birth], document_holder_unread[date_of_birth]/document",
		},
		"another surname, zones differ": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Anna", "lastName": "Janssen", "dateOfBirth": "1990-03-10"},
			scan:   func(c *pp.DocumentCheck) { c.ZonesMatch, c.ZonesMismatch = new(false), []string{fieldSurname} },
			status: session.StatusNeedsReview, review: "document_zones_mismatch[surname], document_holder_unread[surname]/document",
		},
		"another surname, full names differ": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Anna", "lastName": "Janssen", "dateOfBirth": "1990-03-10"},
			scan:   func(c *pp.DocumentCheck) { c.ZonesMatch, c.ZonesMismatch = new(false), []string{fieldFullName} },
			status: session.StatusNeedsReview, review: "document_zones_mismatch[surname_and_given_names], document_holder_unread[surname]/document",
		},
		"other given names, found invalid": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Hanna", "lastName": "Jansen", "dateOfBirth": "1990-03-10"},
			scan:   func(c *pp.DocumentCheck) { c.FieldsValid, c.FieldsInvalid = new(false), []string{fieldGivenNames} },
			status: session.StatusNeedsReview, review: "document_fields_invalid[given_names], document_holder_unread[given_names]/document",
		},
		"another surname, only the given names invalid": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Anna", "lastName": "de Vries", "dateOfBirth": "1990-03-10"},
			scan:   func(c *pp.DocumentCheck) { c.FieldsValid, c.FieldsInvalid = new(false), []string{fieldGivenNames} },
			status: session.StatusRejected, errorCode: errCodeDocMismatch,
		},
		"another date of birth, only the surname invalid": {
			fd: chipAndPhotoFlow, claims: map[string]string{"firstName": "Anna", "lastName": "Jansen", "dateOfBirth": "1991-03-10"},
			scan:   func(c *pp.DocumentCheck) { c.FieldsValid, c.FieldsInvalid = new(false), []string{fieldSurname} },
			status: session.StatusRejected, errorCode: errCodeDocMismatch,
		},
		"age check, same name": {
			fd: ageCheck, claims: map[string]string{"firstName": "Anna", "lastName": "Jansen", "over18": "Yes"},
			status: session.StatusApproved,
		},
		"age check, another name": {
			fd: ageCheck, claims: map[string]string{"firstName": "Piet", "lastName": "Jansen", "over18": "Yes"},
			status: session.StatusRejected, errorCode: errCodeDocMismatch,
		},
	} {
		t.Run(name, func(t *testing.T) { checkYiviHolder(t, tc) })
	}
}

type yiviHolderCase struct {
	fd        flow.FlowDefinition
	claims    map[string]string
	scan      func(*pp.DocumentCheck)
	status    session.Status
	errorCode string
	review    string
}

// checkYiviHolder submits tc's scan, then its Yivi disclosure, and checks the
// session's decision.
func checkYiviHolder(t *testing.T, tc yiviHolderCase) {
	t.Helper()
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	sess := session.Session{
		ID: "ps_yivi", TenantID: "org", Token: "tok-yivi", Status: session.StatusCreated,
		Method: session.MethodBiometricBoundLogin, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
	}
	s, store := documentPhotoServer(sess, tc.fd)
	scan := authenticScan()
	if tc.scan != nil {
		tc.scan(&scan)
	}
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
		Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, Check: scan,
	}); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	claims := map[string]string{"country": "NLD"}
	maps.Copy(claims, tc.claims)
	ref := pp.Reference{Credential: "pbdf-staging.pbdf.passport", Attributes: claims}
	disclosure, err := s.SubmitReference(ctx, tenant, sess.ID, sess.Token, ref)
	if err != nil {
		t.Fatalf("SubmitReference = %v", err)
	}
	if disclosure.OK != (tc.status != session.StatusRejected) {
		t.Errorf("disclosure OK = %v, want %v", disclosure.OK, tc.status != session.StatusRejected)
	}
	if decided, _ := store.Get("org", sess.ID); decided.Status != tc.status || decided.ErrorCode != tc.errorCode {
		t.Errorf("status %s, error %q; want %s, %q", decided.Status, decided.ErrorCode, tc.status, tc.errorCode)
	} else if got := reasonsText(decided.ReviewReasons); got != tc.review {
		t.Errorf("review reasons %q, want %q", got, tc.review)
	}
}

// A flow the browser runs alone is created with the browser method, and only
// such a flow: no app link is minted, and the session reports the browser.
func TestBrowserMethodOnlyForBrowserOnlyFlows(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	photoOnly := flow.FlowDefinition{ID: "flow", Version: 1, Name: "Photo", Steps: []flow.Step{flow.StepDocumentPhoto}}
	var refused *pp.RejectedError

	s := New(DefaultConfig(), newMemSessions(), singleFlow{fd: photoOnly}, nil, nil)
	for _, method := range []pp.Method{"", pp.MethodIdem, pp.MethodYivi} {
		if _, err := s.CreateSession(ctx, tenant, pp.SessionInput{FlowID: "flow", Method: method}); !errors.As(err, &refused) || refused.Status != http.StatusBadRequest {
			t.Errorf("method %q on a browser-only flow: %v, want 400", method, err)
		}
	}
	created, err := s.CreateSession(ctx, tenant, pp.SessionInput{FlowID: "flow", Method: pp.MethodBrowser})
	if err != nil {
		t.Fatalf("CreateSession(browser) = %v", err)
	}
	if created.Claim != nil {
		t.Error("a browser session got an app link, want none")
	}
	res, err := s.SessionStatus(ctx, tenant, created.ID, created.Token)
	if err != nil || res.Method != pp.MethodBrowser {
		t.Errorf("SessionStatus method = %q, %v; want %q", res.Method, err, pp.MethodBrowser)
	}

	s = New(DefaultConfig(), newMemSessions(), singleFlow{fd: chipAndPhotoFlow}, nil, nil)
	if _, err := s.CreateSession(ctx, tenant, pp.SessionInput{FlowID: "flow", Method: pp.MethodBrowser}); !errors.As(err, &refused) || refused.Status != http.StatusBadRequest {
		t.Errorf("browser method on a flow with app steps: %v, want 400", err)
	}
}

// A browser-only flow with a browser step after the document photo (the
// face) takes the photo and waits for that step: the session stays
// undecided, and the photo's submit is no failure.
func TestDocumentPhotoBeforeAnotherBrowserStep(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	photoAndFace := flow.FlowDefinition{
		ID: "flow", Version: 1, Name: "Photo and face",
		Steps:          []flow.Step{flow.StepDocumentPhoto, flow.StepFaceVerification},
		SelfieLocation: flow.LocationBrowser,
	}
	if !photoAndFace.BrowserOnly() {
		t.Fatal("a flow of the photo and a browser face is not browser-only")
	}
	sess := inProgress("ps_1")
	sess.Method = session.MethodBrowser
	sess.Flow, sess.FlowVersion, sess.ExpiresAt = "flow", 1, time.Now().UTC().Add(time.Hour)
	s, store := documentPhotoServer(sess, photoAndFace)
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
		Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, Check: authenticScan(),
	}); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v, want the photo taken", err)
	}
	stored, _ := store.Get("org", sess.ID)
	if stored.Steps.DocumentPhoto == nil || stored.Status.Terminal() {
		t.Errorf("photo %v, status %s; want the photo kept and the session undecided", stored.Steps.DocumentPhoto != nil, stored.Status)
	}
}

// An age-check flow run in the browser answers the age from the date of
// birth the scan read, and keeps the answer, never the date.
func TestDocumentScanAnswersAgeCheck(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	const age = 18
	ageCheck := flow.FlowDefinition{ID: "flow", Version: 1, Name: "Age", Steps: []flow.Step{flow.StepDocumentPhoto}, AgeOver: age}
	sess := inProgress("ps_1")
	sess.Method, sess.RequestedAttributes = session.MethodBrowser, []string{attrAgeOver}
	sess.Flow, sess.FlowVersion, sess.ExpiresAt = "flow", 1, time.Now().UTC().Add(time.Hour)
	s, store := documentPhotoServer(sess, ageCheck)
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
		Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, Check: authenticScan(),
	}); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	stored, _ := store.Get("org", sess.ID)
	if p := stored.Steps.DocumentPhoto; p == nil || p.Check == nil || p.Check.Document.DateOfBirth != "" {
		t.Error("kept the scanned date of birth on an age check")
	}
	identity, err := s.SessionIdentity(ctx, tenant, sess.ID, sess.Token)
	if err != nil {
		t.Fatal(err)
	}
	if identity.Status != pp.StatusApproved || identity.AgeOver == nil || identity.AgeOver.Age != age || !identity.AgeOver.Over || identity.BirthDate != "" {
		t.Errorf("identity = %+v, age %+v; want approved, %d or older, no date of birth", identity.Result, identity.AgeOver, age)
	}

	// A scan that read no date of birth leaves the age unanswered: refused.
	unread := inProgress("ps_2")
	unread.Method, unread.RequestedAttributes = session.MethodBrowser, []string{attrAgeOver}
	unread.Flow, unread.FlowVersion, unread.ExpiresAt = "flow", 1, time.Now().UTC().Add(time.Hour)
	scan := authenticScan()
	scan.Document.DateOfBirth = ""
	s, store = documentPhotoServer(unread, ageCheck)
	if err := s.SubmitDocumentPhoto(ctx, tenant, unread.ID, unread.Token, pp.DocumentPhoto{
		Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, Check: scan,
	}); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	if stored, _ := store.Get("org", unread.ID); stored.Status != session.StatusRejected || stored.ErrorCode != errCodeAgeNotDisclosed {
		t.Errorf("no date of birth: status %q, error %q; want rejected, %s", stored.Status, stored.ErrorCode, errCodeAgeNotDisclosed)
	}
}

// An age check whose date of birth the scan finds invalid waits with its
// answer, on a doubtful document too, and an approval releases that answer.
func TestMisreadAgeCheckGoesToReview(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	ageCheck := flow.FlowDefinition{
		ID: "flow", Version: 1, Name: "Age", Steps: []flow.Step{flow.StepDocumentPhoto},
		RequestedAttributes: []string{attrAgeOver}, AgeOver: 18,
	}
	for name, verdict := range map[string]pp.DocumentVerdict{"authentic": pp.DocumentAuthentic, "doubtful": pp.DocumentDoubtful} {
		t.Run(name, func(t *testing.T) {
			sess := inProgress("ps_1")
			sess.Method, sess.RequestedAttributes = session.MethodBrowser, ageCheck.RequestedAttributes
			sess.Flow, sess.FlowVersion, sess.ExpiresAt = "flow", 1, time.Now().UTC().Add(time.Hour)
			s, _ := documentPhotoServer(sess, ageCheck)
			scan := authenticScan()
			scan.Verdict, scan.FieldsValid, scan.FieldsInvalid = verdict, new(false), []string{fieldDateOfBirth}
			if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
				Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, BSNRedacted: true, Check: scan,
			}); err != nil {
				t.Fatalf("SubmitDocumentPhoto = %v", err)
			}
			waiting, err := s.SessionIdentity(ctx, tenant, sess.ID, sess.Token)
			if err != nil || waiting.Status != pp.StatusNeedsReview || waiting.AgeOver == nil || !waiting.AgeOver.Over ||
				!waiting.ReadOffPhoto || waiting.ReviewImage == nil || waiting.BirthDate != "" {
				t.Fatalf("waiting = %+v, %v; want a review with the answer and the photo, no date of birth", waiting, err)
			}
			if err := s.DecideReview(ctx, tenant, sess.ID, sess.Token, pp.ReviewDecision{Approve: true, Reason: "ok", Reviewer: "Rev"}); err != nil {
				t.Fatalf("DecideReview = %v", err)
			}
			decided, err := s.SessionIdentity(ctx, tenant, sess.ID, sess.Token)
			if err != nil || decided.Status != pp.StatusApproved || decided.AgeOver == nil || !decided.AgeOver.Over || decided.ReviewImage != nil {
				t.Errorf("decided = %+v, %v; want approved with the answer, without the photo", decided, err)
			}
		})
	}
}

// A scan that used up the scan service's attempts rejects the session, with
// the face step's code for a face task; a session with its photo in already,
// or decided, is not failed again.
func TestFailDocumentScan(t *testing.T) {
	for name, tc := range map[string]struct {
		failure pp.DocumentScanFailure
		code    string
	}{
		"liveness":         {pp.DocumentScanFailure{Task: pp.DocumentScanTaskFaceLiveness, Attempts: 3}, errCodeLivenessFailed},
		"face match":       {pp.DocumentScanFailure{Task: pp.DocumentScanTaskFaceMatch, Attempts: 3}, errCodeFaceNoMatch},
		"expired document": {pp.DocumentScanFailure{Task: pp.DocumentScanTaskDocument, Code: documentScanExpiredCode}, errCodeDocExpired},
		"document":         {pp.DocumentScanFailure{Task: pp.DocumentScanTaskDocument, Code: "image_quality"}, errCodeDocScanFailed},
	} {
		t.Run(name, func(t *testing.T) { checkFailDocumentScan(t, tc.failure, tc.code) })
	}
}

// checkFailDocumentScan fails a fresh session's scan with f and checks it is
// rejected with code, once.
func checkFailDocumentScan(t *testing.T, f pp.DocumentScanFailure, code string) {
	t.Helper()
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	sess := session.Session{
		ID: "ps_scan", TenantID: "org", Token: "tok-scan", Status: session.StatusCreated,
		Method: session.MethodNFCPassport, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
	}
	s, store := documentPhotoServer(sess, chipAndPhotoFlow)
	if err := s.FailDocumentScan(ctx, tenant, sess.ID, sess.Token, f); err != nil {
		t.Fatalf("FailDocumentScan = %v", err)
	}
	if decided, _ := store.Get("org", sess.ID); decided.Status != session.StatusRejected || decided.ErrorCode != code {
		t.Errorf("status %s, error %q; want rejected, %q", decided.Status, decided.ErrorCode, code)
	}
	var refused *pp.RejectedError
	if err := s.FailDocumentScan(ctx, tenant, sess.ID, sess.Token, f); !errors.As(err, &refused) || refused.Status != http.StatusConflict {
		t.Errorf("FailDocumentScan again = %v, want 409", err)
	}
}

// A session rejected for its scan drops the stored selfie, as every other
// decision does, unless the flow keeps face photos.
func TestFailDocumentScanRedactsSelfie(t *testing.T) {
	for name, keep := range map[string]bool{"dropped": false, "kept": true} {
		t.Run(name, func(t *testing.T) {
			sess := session.Session{
				ID: "ps_scan", TenantID: "org", Token: "tok-scan", Status: session.StatusCreated,
				Method: session.MethodNFCPassport, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
				Steps: session.StepEvidence{Selfie: &session.SelfieStepEvidence{Image: "c2VsZmll", MimeType: "image/png"}},
			}
			fd := chipAndPhotoFlow
			fd.KeepFacePhotos = &keep
			s, store := documentPhotoServer(sess, fd)
			failure := pp.DocumentScanFailure{Task: pp.DocumentScanTaskFaceMatch, Attempts: 3}
			if err := s.FailDocumentScan(context.Background(), pp.Tenant{ID: "org"}, sess.ID, sess.Token, failure); err != nil {
				t.Fatalf("FailDocumentScan = %v", err)
			}
			decided, _ := store.Get("org", sess.ID)
			if got := decided.Steps.Selfie != nil && decided.Steps.Selfie.Image != ""; got != keep {
				t.Errorf("selfie image stored = %v, want %v", got, keep)
			}
		})
	}
}

// A flow that takes no document photo has no scan to fail.
func TestFailDocumentScanWithoutPhotoStep(t *testing.T) {
	sess := session.Session{
		ID: "ps_chip", TenantID: "org", Token: "tok-chip", Status: session.StatusCreated,
		Method: session.MethodNFCPassport, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
	}
	chip := chipAndPhotoFlow
	chip.Steps = []flow.Step{flow.StepDocumentCapture, flow.StepNFCRead}
	s, _ := documentPhotoServer(sess, chip)
	var refused *pp.RejectedError
	err := s.FailDocumentScan(context.Background(), pp.Tenant{ID: "org"}, sess.ID, sess.Token, pp.DocumentScanFailure{Task: pp.DocumentScanTaskDocument})
	if !errors.As(err, &refused) || refused.Status != http.StatusConflict {
		t.Errorf("FailDocumentScan = %v, want 409", err)
	}
}

// Until the app did its part, its phone holds the session and can hand it on.
func TestAppHoldsSessionUntilItsPartIsDone(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	sess := deviceSession("ps_1")
	sess.Method = session.MethodNFCPassport
	sess.Steps.Document = &session.DocumentStepEvidence{}
	s, _ := documentPhotoServer(sess, chipAndPhotoFlow)
	status, err := s.SessionStatus(ctx, tenant, sess.ID, sess.Token)
	if err != nil || status.App == pp.AppFinished || status.AppDone {
		t.Fatalf("SessionStatus = %+v, %v; want the app not finished before the chip read", status, err)
	}
	_, err = s.SessionHandover(ctx, tenant, sess.ID, sess.Token)
	var refused *pp.RejectedError
	if errors.As(err, &refused) && refused.Code == pp.CodeAppFinished {
		t.Errorf("SessionHandover before the chip read = %v, want no %s", err, pp.CodeAppFinished)
	}
}

// With no browser step after the chip read, the app still has to submit: its
// phone holds the session until it did.
func TestAppHoldsSessionUntilItSubmits(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	sess := deviceSession("ps_1")
	sess.Method = session.MethodNFCPassport
	sess.Steps.Document = &session.DocumentStepEvidence{}
	sess.Steps.NFC = &session.NFCStepEvidence{}
	chipOnly := chipAndPhotoFlow
	chipOnly.Steps = []flow.Step{flow.StepDocumentCapture, flow.StepNFCRead}
	s, _ := documentPhotoServer(sess, chipOnly)
	status, err := s.SessionStatus(ctx, tenant, sess.ID, sess.Token)
	if err != nil || status.App == pp.AppFinished {
		t.Fatalf("SessionStatus = %+v, %v; want the app not finished before its submit", status, err)
	}
	_, err = s.SessionHandover(ctx, tenant, sess.ID, sess.Token)
	var refused *pp.RejectedError
	if errors.As(err, &refused) && refused.Code == pp.CodeAppFinished {
		t.Errorf("SessionHandover before the app's submit = %v, want no %s", err, pp.CodeAppFinished)
	}
}

// What the zones read is document data: released with dg1 alone.
func TestZoneDiffsReleasedWithTheDocument(t *testing.T) {
	sess := session.Session{Steps: session.StepEvidence{DocumentPhoto: &session.DocumentPhotoStepEvidence{
		Check: &session.DocumentCheck{ZoneDiffs: []session.ZoneDiff{{Field: "surname", MRZ: "JANSEN", Printed: "Janssen"}}},
	}}}
	for requested, want := range map[string]bool{attrDocument: true, attrSelfie: false} {
		sess.RequestedAttributes = []string{requested}
		result := map[string]any{}
		addDocumentCheck(result, sess)
		if _, released := result["documentZoneDiffs"]; released != want {
			t.Errorf("requested %s: zone diffs released %v, want %v", requested, released, want)
		}
	}
}
