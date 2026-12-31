package proofingengine

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/flow"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/session"
	pp "github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

// A reviewer sees the document's photo and what the scan read while the check
// waits, though the flow releases neither; the decision drops both. A photo
// the scan service did not black the BSN out on stays withheld.
func TestReviewShowsTheDocumentUntilDecided(t *testing.T) {
	blur := true
	for name, tc := range map[string]struct {
		blurBSN  *bool
		redacted bool
		want     bool
	}{
		"photo as taken":      {nil, false, false},
		"BSN blacked out":     {nil, true, true},
		"flow blacks out BSN": {&blur, true, true},
		"BSN not blacked out": {&blur, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
			fd := flow.FlowDefinition{
				ID: "flow", Version: 1, Name: "Outcome", Steps: []flow.Step{flow.StepDocumentPhoto},
				RequestedAttributes: []string{attrOutcomeOnly}, BlurBSN: tc.blurBSN,
			}
			sess := inProgress("ps_1")
			sess.Method, sess.Flow, sess.FlowVersion = session.MethodBrowser, "flow", 1
			sess.ExpiresAt, sess.RequestedAttributes = time.Now().UTC().Add(time.Hour), fd.RequestedAttributes
			s, store := documentPhotoServer(sess, fd)
			scan := authenticScan()
			scan.Verdict, scan.Score = pp.DocumentDoubtful, new(0.62)
			diffs := []pp.ZoneDiff{{Field: fieldSurname, MRZ: "JANSEN", Printed: "Janssen"}}
			scan.ZonesMatch, scan.ZonesMismatch, scan.ZoneDiffs = new(false), []string{fieldSurname}, diffs
			if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
				Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, BSNRedacted: tc.redacted, Check: scan,
			}); err != nil {
				t.Fatalf("SubmitDocumentPhoto = %v", err)
			}
			waiting, err := s.SessionIdentity(ctx, tenant, sess.ID, sess.Token)
			if err != nil || waiting.Status != pp.StatusNeedsReview {
				t.Fatalf("SessionIdentity = %s, %v; want needs_review", waiting.Status, err)
			}
			assertReviewEvidence(t, waiting, tc.want, diffs)
			assertDecisionDropsDocument(t, s, store, sess)
		})
	}
}

func assertReviewEvidence(t *testing.T, waiting pp.Identity, image bool, diffs []pp.ZoneDiff) {
	t.Helper()
	if (waiting.ReviewImage != nil) != image || waiting.DocumentImage != nil {
		t.Errorf("review image %v, released image %v; want %v, false", waiting.ReviewImage != nil, waiting.DocumentImage != nil, image)
	}
	if !waiting.ReadOffPhoto {
		t.Error("not read off the photo, the only source")
	}
	if !slices.Equal(waiting.ZoneDiffs, diffs) {
		t.Errorf("zone diffs %+v, want %+v", waiting.ZoneDiffs, diffs)
	}
}

func assertDecisionDropsDocument(t *testing.T, s *Server, store *memSessions, sess session.Session) {
	t.Helper()
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	if err := s.DecideReview(ctx, tenant, sess.ID, sess.Token, pp.ReviewDecision{Approve: true, Reason: "ok", Reviewer: "Rev"}); err != nil {
		t.Fatalf("DecideReview = %v", err)
	}
	decided, err := s.SessionIdentity(ctx, tenant, sess.ID, sess.Token)
	if err != nil || decided.ReviewImage != nil || decided.DocumentImage != nil || decided.ZoneDiffs != nil {
		t.Errorf("after the decision: %+v, %v; want no photo or values", decided, err)
	}
	stored, _ := store.Get("org", sess.ID)
	if p := stored.Steps.DocumentPhoto; p == nil || p.Front.Image != "" || p.Check == nil || p.Check.ZoneDiffs != nil {
		t.Errorf("stored after the decision: %+v; want the step without its photo and values", p)
	}
}

// The reviewer sees the shared value also when the flow releases no data, and
// the decision drops it.
func TestReviewKeepsTheSharedValueUntilDecided(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	fd := chipAndPhotoFlow
	fd.RequestedAttributes = []string{attrOutcomeOnly}
	sess := session.Session{
		ID: "ps_yivi", TenantID: "org", Token: "tok-yivi", Status: session.StatusCreated, RequestedAttributes: fd.RequestedAttributes,
		Method: session.MethodBiometricBoundLogin, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
	}
	s, store := documentPhotoServer(sess, fd)
	scan := authenticScan()
	scan.Document.Surname, scan.Document.GivenNames = "", ""
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
		Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, BSNRedacted: true, Check: scan,
	}); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	if _, err := s.SubmitReference(ctx, tenant, sess.ID, sess.Token, pp.Reference{Credential: "pbdf-staging.pbdf.passport", Attributes: map[string]string{
		"country": "NLD", "firstName": "Anna", "lastName": "Jansen", "dateOfBirth": "1990-03-10",
	}}); err != nil {
		t.Fatalf("SubmitReference = %v", err)
	}
	waiting, err := s.SessionIdentity(ctx, tenant, sess.ID, sess.Token)
	want := []pp.HolderDiff{
		{Field: fieldSurname, Compared: "Jansen", ComparedWith: comparedDocument},
		{Field: fieldGivenNames, Compared: "Anna", ComparedWith: comparedDocument},
	}
	if err == nil && waiting.ReadOffPhoto {
		t.Error("read off the photo, want the shared document's")
	}
	if err != nil || !slices.Equal(waiting.HolderDiffs, want) || waiting.FamilyName != "" {
		t.Errorf("waiting: %+v (released surname %q), %v; want %+v and none released", waiting.HolderDiffs, waiting.FamilyName, err, want)
	}
	assertDecisionDropsDocument(t, s, store, sess)
	if stored, _ := store.Get("org", sess.ID); stored.HolderDiffs != nil {
		t.Errorf("stored after the decision: %+v, want none", stored.HolderDiffs)
	}
}

// Either decision drops what the flow does not ask for, and only that.
func TestDecisionDropsOnlyWhatTheFlowDoesNotAsk(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	for _, approve := range []bool{true, false} {
		for requested, keeps := range map[string]struct{ data, photo bool }{
			attrOutcomeOnly: {}, attrDocument: {data: true}, attrDocumentImage: {photo: true},
		} {
			sess := inProgress("ps_1")
			sess.Method, sess.Flow, sess.FlowVersion, sess.Status = session.MethodBrowser, "flow", 1, session.StatusNeedsReview
			sess.ExpiresAt, sess.RequestedAttributes = time.Now().UTC().Add(time.Hour), []string{requested}
			sess.Steps.DocumentPhoto = &session.DocumentPhotoStepEvidence{
				Front: session.DocumentPhotoSide{Image: "aW1n", MimeType: "image/png"},
				Check: &session.DocumentCheck{
					ZoneDiffs: []session.ZoneDiff{{Field: fieldSurname, MRZ: "JANSEN", Printed: "Janssen"}},
					Document:  session.ScannedDocument{Surname: "JANSEN"},
				},
			}
			sess.HolderDiffs = []session.HolderDiff{{Field: fieldSurname, Compared: "de Vries"}}
			sess.Result = map[string]any{}
			addDocumentCheck(sess.Result, sess)
			s, store := documentPhotoServer(sess, chipAndPhotoFlow)
			if err := s.DecideReview(ctx, tenant, sess.ID, sess.Token, pp.ReviewDecision{Approve: approve, Reason: "ok", Reviewer: "Rev"}); err != nil {
				t.Fatalf("DecideReview = %v", err)
			}
			stored, _ := store.Get("org", sess.ID)
			_, released := stored.Result["documentZoneDiffs"]
			p := stored.Steps.DocumentPhoto
			if released != keeps.data || (p.Check.ZoneDiffs != nil) != keeps.data || (p.Check.Document.Surname != "") != keeps.data ||
				(p.Front.Image != "") != keeps.photo || stored.HolderDiffs != nil {
				t.Errorf("%s, approve %v: result %+v, step %+v, holder %+v; want kept %+v", requested, approve, stored.Result, p, stored.HolderDiffs, keeps)
			}
		}
	}
}

// Each field a reason compares comes with both values, once; one the flow
// withholds (the date of birth under an age check) does not.
func TestHolderDiffs(t *testing.T) {
	info := disclosureInfo{Credential: "pbdf.gemeente.personalData", Attributes: map[string]string{"lastName": "de Vries", "dateOfBirth": "10-03-1990"}}
	sess := session.Session{
		ReviewReasons: []session.ReviewReason{
			{Code: reasonDocumentZonesMismatch, Fields: []string{fieldSurname}},
			{Code: reasonDocumentHolderUnread, Fields: []string{fieldDateOfBirth}, ComparedWith: comparedPersonalData},
			{Code: reasonPersonalDataMismatch, Fields: []string{fieldSurname}, ComparedWith: comparedPersonalData},
		},
		Steps: session.StepEvidence{DocumentPhoto: &session.DocumentPhotoStepEvidence{Check: &session.DocumentCheck{Document: session.ScannedDocument{Surname: "JANSEN"}}}},
	}
	surname := session.HolderDiff{Field: fieldSurname, Document: "JANSEN", Compared: "de Vries", ComparedWith: comparedPersonalData}
	born := session.HolderDiff{Field: fieldDateOfBirth, Compared: "1990-03-10", ComparedWith: comparedPersonalData}
	if got := holderDiffs(sess, info); !slices.Equal(got, []session.HolderDiff{born, surname}) {
		t.Errorf("holder diffs %+v", got)
	}
	sess.RequestedAttributes = []string{attrAgeOver}
	if got := holderDiffs(sess, info); !slices.Equal(got, []session.HolderDiff{surname}) {
		t.Errorf("under an age check: %+v, want the surname only", got)
	}
}

// A session sent to review before its reasons were kept tells the doubts of
// its stored scan.
func TestSessionStatusReadsOldReasonsOffTheScan(t *testing.T) {
	sess := inProgress("ps_1")
	sess.Method, sess.Status = session.MethodBrowser, session.StatusNeedsReview
	sess.ExpiresAt = time.Now().UTC().Add(time.Hour)
	sess.Steps.DocumentPhoto = &session.DocumentPhotoStepEvidence{Check: &session.DocumentCheck{
		Verdict: string(pp.DocumentAuthentic), ZonesMatch: new(false), ZonesMismatch: []string{fieldSurname},
	}}
	s, _ := documentPhotoServer(sess, chipAndPhotoFlow)
	res, err := s.SessionStatus(context.Background(), pp.Tenant{ID: "org"}, sess.ID, sess.Token)
	if err != nil || len(res.ReviewReasons) != 1 || res.ReviewReasons[0].Code != reasonDocumentZonesMismatch ||
		!slices.Equal(res.ReviewReasons[0].Fields, []string{fieldSurname}) {
		t.Errorf("reasons = %+v, %v; want the zones mismatch", res.ReviewReasons, err)
	}
}
