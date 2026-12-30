package proofing

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

// An admin reads an external request's identity in the wallet, audited each
// time; a member's request has no identity to show.
func TestAdminRequestResult(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	sent, err := f.svc.CreateRequest(ctx, testOrg, sam,
		NewRequest{SubjectEmail: "a@example.org", FlowID: chipFlow.ID})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	if _, _, err := f.svc.AdminRequestResult(ctx, testOrg.ID, sent.Request.ID, ReviewScopeAll); !errors.Is(err, ErrResultNotReady) {
		t.Errorf("AdminRequestResult while pending = %v, want %v", err, ErrResultNotReady)
	}
	f.requests.stored.Status = StatusApproved
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusApproved}
	_, identity, err := f.svc.AdminRequestResult(ctx, testOrg.ID, sent.Request.ID, ReviewScopeAll)
	if err != nil || identity.FamilyName != "Jansen" || f.requests.resultReads != 1 {
		t.Fatalf("AdminRequestResult = %+v, %v (%d audited); want IPS's identity, audited", identity, err, f.requests.resultReads)
	}

	f.requests.stored.SubjectKind = SubjectMember
	if _, _, err := f.svc.AdminRequestResult(ctx, testOrg.ID, sent.Request.ID, ReviewScopeAll); !errors.Is(err, ErrRequestNotFound) {
		t.Errorf("AdminRequestResult on a member's request = %v, want %v", err, ErrRequestNotFound)
	}
	if f.requests.resultReads != 1 {
		t.Errorf("a refused read was audited: %d reads, want 1", f.requests.resultReads)
	}
}

// A statement in review leaves the identity's approval: the API result shows
// the approved identity, with the employment step in review beside it.
func TestEmploymentReviewResult(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	sent, err := f.svc.CreateRequest(ctx, testOrg, sam,
		NewRequest{SubjectEmail: "a@example.org", FlowID: chipFlow.ID})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	checked := time.Now()
	f.requests.stored.Status, f.requests.stored.CheckedAt, f.requests.stored.Employment = StatusApproved, &checked, EmploymentRequired
	f.requests.stored.ReviewReason, f.requests.stored.EmploymentReview = ReviewNoCurrentEmployment, ReviewPending
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusApproved}
	req, identity, err := f.svc.AdminRequestResult(ctx, testOrg.ID, sent.Request.ID, ReviewScopeAll)
	if err != nil || identity.Status != proofingprovider.StatusApproved || identity.FamilyName != "Jansen" {
		t.Fatalf("AdminRequestResult = %+v, %v; want IPS's approved identity", identity, err)
	}
	out := newAPIResultResponse(req, identity, time.Now())
	if out.Identity == nil || out.Status != StatusApproved || len(out.Steps) != 1 || out.Steps[0].State != StepInReview {
		t.Errorf("API result = %s, %+v, steps %+v; want approved with the identity, the employment step in review",
			out.Status, out.Identity, out.Steps)
	}
}

// The API carries the selfie the engine released (a flow keeping the face
// photos and requesting it) for an approval only.
func TestAPIResultSelfie(t *testing.T) {
	req := Request{ID: uuid.New(), Status: StatusApproved}
	selfie := &proofingprovider.Image{MimeType: "image/png", Base64: "c2VsZmll"}
	identity := proofingprovider.Identity{Result: proofingprovider.Result{Status: proofingprovider.StatusApproved}, Selfie: selfie}
	if out := newAPIResultResponse(req, identity, time.Now()); out.Selfie == nil || out.Selfie.Data != selfie.Base64 {
		t.Errorf("approved selfie = %+v, want the released one", out.Selfie)
	}
	identity.Status = proofingprovider.StatusNeedsReview
	if out := newAPIResultResponse(req, identity, time.Now()); out.Selfie != nil {
		t.Errorf("selfie in review = %+v, want none", out.Selfie)
	}
}

// An age_over flow's approval carries the age answer in the identity, and a
// rejection carries no identity at all.
func TestAPIResultAgeOver(t *testing.T) {
	req := Request{ID: uuid.New(), Status: StatusApproved}
	identity := proofingprovider.Identity{
		Result:  proofingprovider.Result{Status: proofingprovider.StatusApproved},
		AgeOver: &proofingprovider.AgeOver{Age: 18, Over: true},
	}
	out := newAPIResultResponse(req, identity, time.Now())
	if out.Identity == nil || out.Identity.AgeOver == nil || *out.Identity.AgeOver != (apiAgeOver{Age: 18, Over: true}) {
		t.Fatalf("identity = %+v, want ageOver 18, over", out.Identity)
	}
	if out.Identity.BirthDate != "" {
		t.Errorf("birthDate = %q, want none", out.Identity.BirthDate)
	}

	identity.Status = proofingprovider.StatusRejected
	if out := newAPIResultResponse(req, identity, time.Now()); out.Identity != nil {
		t.Errorf("rejected identity = %+v, want none", out.Identity)
	}

	// A check waiting for review shows its reviewer the same identity.
	if got := newAPIIdentity(identity); got.AgeOver == nil || *got.AgeOver != (apiAgeOver{Age: 18, Over: true}) {
		t.Errorf("identity in review = %+v, want ageOver 18, over", got)
	}
}

// A result carries only what the flow produced: no empty steps or diplomas,
// and chip checks only on a chip read.
func TestAPIResultLeavesOutWhatTheFlowHasNot(t *testing.T) {
	req := Request{ID: uuid.New(), Status: StatusApproved}
	for evidenceType, wantChip := range map[string]bool{
		proofingprovider.EvidenceEMRTD:         true,
		proofingprovider.EvidenceYivi:          false,
		proofingprovider.EvidenceDocumentPhoto: false,
	} {
		identity := proofingprovider.Identity{
			Result: proofingprovider.Result{Status: proofingprovider.StatusApproved},
			Evidence: &proofingprovider.Evidence{
				Type: evidenceType, PassiveAuth: proofingprovider.CheckNotPerformed, ActiveAuth: proofingprovider.CheckNotPerformed,
			},
		}
		out := newAPIResultResponse(req, identity, time.Now())
		out.Diplomas = newDiplomaResponses(nil)
		raw, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]any
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"steps", "diplomas"} {
			if _, ok := got[key]; ok {
				t.Errorf("%s: result carries an empty %s", evidenceType, key)
			}
		}
		entry := got["evidence"].([]any)[0].(map[string]any)
		if _, ok := entry["passiveAuth"]; ok != wantChip {
			t.Errorf("%s: passiveAuth present = %v, want %v", evidenceType, ok, wantChip)
		}
		if _, ok := entry["activeAuth"]; ok != wantChip {
			t.Errorf("%s: activeAuth present = %v, want %v", evidenceType, ok, wantChip)
		}
	}
}

// A field the flow asked for shows even empty, as null; one it never asked
// for is absent.
func TestAPIResultShowsWhatTheFlowAskedFor(t *testing.T) {
	req := Request{ID: uuid.New(), Status: StatusApproved}
	identity := proofingprovider.Identity{
		Result:   proofingprovider.Result{Status: proofingprovider.StatusApproved},
		Asked:    &proofingprovider.Asked{Nationality: true, BSN: false, Face: true, FaceScore: true, DocumentCheck: true},
		Evidence: &proofingprovider.Evidence{Type: proofingprovider.EvidenceDocumentPhoto, Liveness: "passed"},
	}
	raw, err := json.Marshal(newAPIResultResponse(req, identity, time.Now()))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	person := got["identity"].(map[string]any)
	entry := got["evidence"].([]any)[0].(map[string]any)
	for key, want := range map[string]any{"nationality": nil, "faceMatch": nil, "faceMatched": nil, "liveness": "passed", "documentCheck": nil} {
		fields := entry
		if key == "nationality" {
			fields = person
		}
		if v, ok := fields[key]; !ok || v != want {
			t.Errorf("%s = %v (present %v), want %v", key, v, ok, want)
		}
	}
	for _, key := range []string{"bsn", "dutchNationality"} {
		if _, ok := person[key]; ok {
			t.Errorf("%s present, the flow never asked for it", key)
		}
	}
	for _, key := range []string{"passiveAuth", "activeAuth"} {
		if _, ok := entry[key]; ok {
			t.Errorf("%s present, the flow reads no chip", key)
		}
	}
}

// A flow that asks no face score gets whether the face matched, never the
// score, not even one an older session still holds.
func TestAPIResultHidesAnUnaskedFaceScore(t *testing.T) {
	identity := proofingprovider.Identity{
		Result: proofingprovider.Result{Status: proofingprovider.StatusApproved},
		Asked:  &proofingprovider.Asked{Face: true},
		Evidence: &proofingprovider.Evidence{
			Type: proofingprovider.EvidenceDocumentPhoto, FaceMatch: new(0.95), FaceMatched: new(true), Liveness: "passed",
		},
	}
	raw, err := json.Marshal(newAPIResultResponse(Request{ID: uuid.New(), Status: StatusApproved}, identity, time.Now()).Evidence[0])
	if err != nil {
		t.Fatal(err)
	}
	var entry map[string]any
	if err := json.Unmarshal(raw, &entry); err != nil {
		t.Fatal(err)
	}
	if _, ok := entry["faceMatch"]; ok {
		t.Errorf("faceMatch = %v, the flow never asked for the score", entry["faceMatch"])
	}
	if entry["faceMatched"] != true {
		t.Errorf("faceMatched = %v, want true", entry["faceMatched"])
	}
}

// A Yivi document carries the chip check its issuer ran, shown as a chip
// read's when the session asked for it.
func TestAPIResultShowsTheYiviChipCheck(t *testing.T) {
	identity := proofingprovider.Identity{
		Result: proofingprovider.Result{Status: proofingprovider.StatusApproved},
		Asked:  &proofingprovider.Asked{ChipChecks: true},
		Evidence: &proofingprovider.Evidence{
			Type: proofingprovider.EvidenceYivi, PassiveAuth: proofingprovider.CheckValid, ActiveAuth: proofingprovider.CheckValid,
		},
	}
	out := newAPIResultResponse(Request{ID: uuid.New(), Status: StatusApproved}, identity, time.Now())
	entry := out.Evidence[0]
	if v := entry.PassiveAuth.Value(); v == nil || *v != proofingprovider.CheckValid {
		t.Errorf("passiveAuth = %v, want %s", v, proofingprovider.CheckValid)
	}
	if v := entry.ActiveAuth.Value(); v == nil || *v != proofingprovider.CheckValid {
		t.Errorf("activeAuth = %v, want %s", v, proofingprovider.CheckValid)
	}
}

type heldResultReader struct {
	req      Request
	identity proofingprovider.Identity
}

func (r heldResultReader) RequestResult(context.Context, uuid.UUID, uuid.UUID) (Request, proofingprovider.Identity, error) {
	return r.req, r.identity, nil
}

func (heldResultReader) RequestDiplomas(context.Context, []uuid.UUID) (map[uuid.UUID][]Diploma, error) {
	return nil, nil
}

// A data request the engine approved waits for the org's review; the API
// result shows the person only once it is approved.
func TestAPIResultHidesADataRequestInReview(t *testing.T) {
	completed := time.Now()
	reader := heldResultReader{
		req: Request{ID: uuid.New(), Status: StatusNeedsReview, FlowKind: FlowDataAccess},
		identity: proofingprovider.Identity{
			Result:    proofingprovider.Result{Status: proofingprovider.StatusApproved, CompletedAt: &completed},
			GivenName: "Anna", FamilyName: "Jansen",
			Photo: &proofingprovider.Image{MimeType: "image/jpeg", Base64: "AAAA"},
		},
	}
	out, err := sessionResult(context.Background(), reader, uuid.New(), reader.req.ID)
	if err != nil {
		t.Fatal(err)
	}
	if out.Identity != nil || out.VerifiedAt != nil || out.Photo != nil {
		t.Errorf("identity %v, verifiedAt %v, photo %v: want none before the review approves it", out.Identity, out.VerifiedAt, out.Photo)
	}
}

// The session shows a data request's proofed name only once its review
// approves it, as the result shows the person.
func TestAPISessionHidesADataRequestsNameInReview(t *testing.T) {
	req := Request{ID: uuid.New(), Status: StatusNeedsReview, FlowKind: FlowDataAccess, ProofedName: "Anna Jansen"}
	if got := newAPISessionResponse(req, time.Now()).ProofedName; got != "" {
		t.Errorf("proofedName = %q, want none before the review approves it", got)
	}
}

// A reviewer in the wallet gets the document's photo and the values it could
// not match while the check waits; the API does not, and neither does the
// wallet once it is decided.
func TestReviewEvidenceIsTheWalletsWhileWaiting(t *testing.T) {
	photo := &proofingprovider.Image{MimeType: "image/png", Base64: "aGVsZA=="}
	identity := proofingprovider.Identity{
		Result:      proofingprovider.Result{Status: proofingprovider.StatusNeedsReview},
		ReviewImage: photo, ReviewImageBack: photo,
		HolderDiffs: []proofingprovider.HolderDiff{{Field: "surname", Document: "JANSEN", Compared: "de Vries", ComparedWith: "personal_data"}},
		ZoneDiffs:   []proofingprovider.ZoneDiff{{Field: "surname", MRZ: "JANSEN", Printed: "Janssen"}}, ReadOffPhoto: true,
	}
	req := Request{Status: StatusNeedsReview}
	wallet := newAdminResultResponse(req, identity, time.Now())
	if wallet.DocumentImage == nil || wallet.DocumentImageBack == nil || len(wallet.HolderDiffs) != 1 {
		t.Errorf("wallet while waiting = %+v, want both photos and the compared surname", wallet)
	}
	if len(wallet.ZoneDiffs) != 1 || !wallet.ReadOffPhoto {
		t.Errorf("wallet while waiting = %+v, want both readings and that they come off the photo", wallet)
	}
	api := (&Handler{}).newAPIReviewResponse(ReviewView{Request: req, Identity: &identity}).Result
	if api.DocumentImage != nil || api.DocumentImageBack != nil || api.HolderDiffs != nil {
		t.Errorf("review API = %+v, want no photo the flow did not ask for", api)
	}
	if api.ZoneDiffs != nil || api.ReadOffPhoto {
		t.Errorf("review API = %+v, want none of the readings", api)
	}
	identity.Status, req.Status = proofingprovider.StatusApproved, StatusApproved
	if decided := newAdminResultResponse(req, identity, time.Now()); decided.DocumentImage != nil || decided.HolderDiffs != nil || decided.ReadOffPhoto {
		t.Errorf("wallet once decided = %+v, want neither", decided)
	}
}
