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
// waits, though the flow releases neither; the decision ends that. A photo
// whose BSN could not be covered stays withheld.
func TestReviewShowsTheDocumentUntilDecided(t *testing.T) {
	blur := true
	for name, tc := range map[string]struct {
		blurBSN  *bool
		redacted bool
		want     bool
	}{
		"photo as taken":      {nil, false, true},
		"BSN blacked out":     {&blur, true, true},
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
			s, _ := documentPhotoServer(sess, fd)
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
			if (waiting.ReviewImage != nil) != tc.want || waiting.DocumentImage != nil {
				t.Errorf("review image %v, released image %v; want %v, false", waiting.ReviewImage != nil, waiting.DocumentImage != nil, tc.want)
			}
			if !slices.Equal(waiting.ZoneDiffs, diffs) {
				t.Errorf("zone diffs %+v, want %+v", waiting.ZoneDiffs, diffs)
			}
			assertDecisionHidesDocument(t, s, sess)
		})
	}
}

func assertDecisionHidesDocument(t *testing.T, s *Server, sess session.Session) {
	t.Helper()
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	if err := s.DecideReview(ctx, tenant, sess.ID, sess.Token, pp.ReviewDecision{Approve: true, Reason: "ok", Reviewer: "Rev"}); err != nil {
		t.Fatalf("DecideReview = %v", err)
	}
	decided, err := s.SessionIdentity(ctx, tenant, sess.ID, sess.Token)
	if err != nil || decided.ReviewImage != nil || decided.DocumentImage != nil || decided.ZoneDiffs != nil {
		t.Errorf("after the decision: %+v, %v; want no photo or values", decided, err)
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
	surname := pp.HolderDiff{Field: fieldSurname, Document: "JANSEN", Compared: "de Vries", ComparedWith: comparedPersonalData}
	born := pp.HolderDiff{Field: fieldDateOfBirth, Compared: "1990-03-10", ComparedWith: comparedPersonalData}
	if got := holderDiffs(sess, info); !slices.Equal(got, []pp.HolderDiff{born, surname}) {
		t.Errorf("holder diffs %+v", got)
	}
	sess.RequestedAttributes = []string{attrAgeOver}
	if got := holderDiffs(sess, info); !slices.Equal(got, []pp.HolderDiff{surname}) {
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
