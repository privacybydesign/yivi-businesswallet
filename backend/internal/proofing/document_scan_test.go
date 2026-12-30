package proofing

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/idscan"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/openid4vpverifier"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

// photoFlow photographs the document next to the chip read.
var photoFlow = func() proofingprovider.Flow {
	f := testFlow("f-photo", "Passport + photo", []string{"document_capture", "nfc_read", stepDocumentPhoto}, "native")
	f.RequestedAttributes = append(slices.Clone(f.RequestedAttributes), attributeDocumentImage)
	return f
}()

// fakeScanner is the document scan service: a transaction per start, and
// result for every read.
type fakeScanner struct {
	starts    int
	locales   []string
	options   []idscan.ScanOptions
	result    idscan.Result
	resultErr error
	reads     []string
	// status is what TransactionStatus answers for every transaction.
	status idscan.Status
}

func (s *fakeScanner) CreateTransaction(_ context.Context, locale string, opts idscan.ScanOptions) (idscan.Transaction, error) {
	s.starts++
	s.locales, s.options = append(s.locales, locale), append(s.options, opts)
	return idscan.Transaction{ID: "trx-" + string(rune('0'+s.starts)), URL: "https://scan.test/s/" + string(rune('0'+s.starts))}, nil
}

func (s *fakeScanner) Result(_ context.Context, transactionID, resultID string) (idscan.Result, error) {
	s.reads = append(s.reads, transactionID+"/"+resultID)
	return s.result, s.resultErr
}

func (s *fakeScanner) TransactionStatus(_ context.Context, _ string) (idscan.Status, error) {
	return s.status, nil
}

var scannedResult = idscan.Result{
	Completed:     true,
	Authenticity:  idscan.Doubtful,
	Score:         new(0.62),
	FieldsValid:   new(true),
	ZonesMatch:    new(false),
	FieldsInvalid: []string{"sex"},
	ZonesMismatch: []string{"surname"},
	ZoneDiffs:     []idscan.ZoneDiff{{Field: "surname", MRZ: "JANSEN", Printed: "Janssen"}},
	Document: idscan.Document{
		Type: "identity_card", IssuingState: "NLD", Number: "XR1234567", Surname: "Jansen", GivenNames: "Anna",
		DateOfBirth: "1990-03-10", DateOfExpiry: "2031-07-14", PersonalNumber: "999999990",
	},
	Front: idscan.Image{MimeType: "image/jpeg", Data: []byte("front")},
	Back:  &idscan.Image{MimeType: "image/jpeg", Data: []byte("back")},
}

// newScanFixture is newFixture with photoFlow as the members' default and a
// document scan service.
func newScanFixture(t *testing.T) (fixture, *fakeScanner) {
	t.Helper()
	f := newFixture()
	f.ips.flows = append(f.ips.flows, photoFlow)
	// Its version carries its steps, which decide the apps it runs in.
	f.ips.flowVersions = []proofingprovider.Flow{photoFlow}
	f.settings.selection = FlowSelection{FlowIDs: []string{photoFlow.ID}, DefaultFlowID: photoFlow.ID}
	scanner := &fakeScanner{result: scannedResult}
	f.svc.SetDocumentScanner(DocumentProviderIDScan, scanner)
	return f, scanner
}

func (f fixture) sendOnScreen(t *testing.T, flowID string, method proofingprovider.Method) Sent {
	t.Helper()
	if method == proofingprovider.MethodYivi {
		f.ips.noClaim = true
	}
	sent, err := f.svc.CreateRequest(context.Background(), testOrg, Requester{UserID: uuid.New(), Name: "Sam"},
		NewRequest{SubjectUserID: alex.UserID, FlowID: flowID, Method: method, Channel: ChannelOnScreen})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	return sent
}

// assertScanUnavailable checks that the scan service failing to hand over a
// result is answered as 502 document_scan_unavailable naming what it said,
// and that nothing reaches the engine.
func assertScanUnavailable(t *testing.T, f fixture, scanner *fakeScanner, id uuid.UUID) {
	t.Helper()
	scanner.resultErr = &idscan.APIError{Status: http.StatusInternalServerError, Message: "Internal Server Error"}
	err := f.svc.FinishDocumentScan(context.Background(), testOrg.ID, id, nil, "trx-1", "res-1")
	var answer *respond.APIError
	if !errors.Is(err, ErrDocumentScanUnavailable) || !errors.As(mapError(err), &answer) ||
		answer.Status != http.StatusBadGateway || answer.Code != "document_scan_unavailable" ||
		!strings.Contains(answer.Message, "500: Internal Server Error") {
		t.Errorf("the scan service's 500: %v, answered %+v; want 502 document_scan_unavailable naming it", err, answer)
	}
	if len(f.ips.documentPhotos) != 0 {
		t.Fatal("a scan without its result reached the engine")
	}
	scanner.resultErr = nil
}

// The on-screen page photographs the document through the scan service: the
// photos of the scan it started go to the engine as document_photo, with the
// BSN covered by the service, once.
func TestDocumentScanOnScreen(t *testing.T) {
	f, scanner := newScanFixture(t)
	ctx := context.Background()
	sent := f.sendOnScreen(t, photoFlow.ID, proofingprovider.MethodIdem)
	id := sent.Request.ID
	if !f.requests.stored.DocumentScan || documentScanState(*f.requests.stored) != documentScanPending {
		t.Fatalf("request = %+v, want a pending document scan", f.requests.stored)
	}

	url, err := f.svc.StartDocumentScan(ctx, testOrg.ID, id, nil, "nl")
	if err != nil || url != "https://scan.test/s/1" {
		t.Fatalf("StartDocumentScan = %q, %v", url, err)
	}
	if scanner.locales[0] != idscan.LocaleDutch {
		t.Errorf("transaction locale = %v, want Dutch", scanner.locales)
	}

	if err := f.svc.FinishDocumentScan(ctx, testOrg.ID, id, nil, "trx-other", "res-1"); !errors.Is(err, ErrDocumentScanMismatch) {
		t.Errorf("another transaction: %v, want ErrDocumentScanMismatch", err)
	}
	scanner.result = idscan.Result{}
	if err := f.svc.FinishDocumentScan(ctx, testOrg.ID, id, nil, "trx-1", "res-1"); !errors.Is(err, ErrDocumentScanFailed) {
		t.Errorf("an unfinished scan: %v, want ErrDocumentScanFailed", err)
	}
	if len(f.ips.documentPhotos) != 0 {
		t.Fatal("an unfinished scan reached the engine")
	}

	assertScanUnavailable(t, f, scanner, id)

	scanner.result = scannedResult
	if err := f.svc.FinishDocumentScan(ctx, testOrg.ID, id, nil, "trx-1", "res-1"); err != nil {
		t.Fatalf("FinishDocumentScan: %v", err)
	}
	if len(f.ips.documentPhotos) != 1 {
		t.Fatalf("document photos = %d, want 1", len(f.ips.documentPhotos))
	}
	checkScannedPhoto(t, f.ips.documentPhotos[0])
	if documentScanState(*f.requests.stored) != documentScanDone {
		t.Errorf("state = %q, want done", documentScanState(*f.requests.stored))
	}

	// A reload of the return page finishes it again: nothing changes.
	if err := f.svc.FinishDocumentScan(ctx, testOrg.ID, id, nil, "trx-1", "res-1"); err != nil || len(f.ips.documentPhotos) != 1 {
		t.Errorf("finish again: %v, %d photos; want nothing new", err, len(f.ips.documentPhotos))
	}
	if _, err := f.svc.StartDocumentScan(ctx, testOrg.ID, id, nil, "en"); !errors.Is(err, ErrDocumentScanDone) {
		t.Errorf("a scan once the photos are in: %v, want ErrDocumentScanDone", err)
	}
}

// checkScannedPhoto checks that the whole of scannedResult reached the
// engine, in its terms: the BSN left out (the flow does not keep it) and not
// blacked out (the flow does not say so).
func checkScannedPhoto(t *testing.T, photo proofingprovider.DocumentPhoto) {
	t.Helper()
	if photo.Front.Base64 != base64.StdEncoding.EncodeToString([]byte("front")) || photo.Back == nil || photo.BSNRedacted {
		t.Errorf("photo = %+v, want front and back, the BSN not blacked out", photo)
	}
	want := proofingprovider.DocumentCheck{
		Verdict: proofingprovider.DocumentDoubtful, Score: scannedResult.Score, FieldsValid: scannedResult.FieldsValid, ZonesMatch: scannedResult.ZonesMatch,
		FieldsInvalid: scannedResult.FieldsInvalid,
		ZonesMismatch: scannedResult.ZonesMismatch,
		ZoneDiffs:     []proofingprovider.ZoneDiff{{Field: "surname", MRZ: "JANSEN", Printed: "Janssen"}},
		Document: proofingprovider.ScannedDocument{
			Kind: proofingprovider.DocumentKindIdentityCard, IssuingState: "NLD", Number: "XR1234567", Surname: "Jansen", GivenNames: "Anna",
			DateOfBirth: "1990-03-10", DateOfExpiry: "2031-07-14",
		},
	}
	if !reflect.DeepEqual(photo.Check, want) {
		t.Errorf("check = %+v, want %+v", photo.Check, want)
	}
}

// The scan follows the flow: the BSN blacked out only when the flow's
// "Black out the BSN" is on, and the flow's age check enforced by the scan
// service.
// A scan the page reports ended without a result fails the session once the
// scan service's own attempts ran out, so a new transaction gives none back;
// one the person left can be tried again. ID Scan's page posts only once a
// task is over, but its API leaves a face check out of attempts pending: the
// page's report at a face check fails the session.
func TestUnfinishedDocumentScan(t *testing.T) {
	failed := func(task, state string) idscan.Status {
		return idscan.Status{State: idscan.StateFailed, Failure: &idscan.Failure{Task: task, State: state, Attempts: 3}}
	}
	running := func(task string) idscan.Status {
		return idscan.Status{State: idscan.StatePending, Running: &idscan.Running{Task: task, Attempts: 2}}
	}
	for name, tc := range map[string]unfinishedScanCase{
		"face liveness out of attempts": {failed(idscan.TaskFaceLiveness, idscan.StateMaximumAttemptsExceeded), true},
		"face match out of attempts":    {failed(idscan.TaskFaceMatch, idscan.StateMaximumAttemptsExceeded), true},
		"document out of attempts":      {failed(idscan.TaskDocumentScan, idscan.StateMaximumAttemptsExceeded), true},
		"stopped by the person":         {failed(idscan.TaskFaceLiveness, idscan.StateAborted), false},
		"failed without a reason":       {idscan.Status{State: idscan.StateFailed, Failure: &idscan.Failure{}}, false},
		"still running":                 {idscan.Status{State: idscan.StatePending}, false},
		"ended at the photo":            {running(idscan.TaskDocumentScan), false},
		"ended at the liveness check":   {running(idscan.TaskFaceLiveness), true},
		"ended at the face match":       {running(idscan.TaskFaceMatch), true},
	} {
		t.Run(name, func(t *testing.T) { checkUnfinishedScan(t, tc) })
	}
}

type unfinishedScanCase struct {
	status idscan.Status
	failed bool
}

// failedTask is the task tc's session fails at.
func (tc unfinishedScanCase) failedTask() string {
	if tc.status.Failure != nil {
		return tc.status.Failure.Task
	}
	return tc.status.Running.Task
}

// checkUnfinishedScan reports a scan ended without a result whose transaction
// stands at tc's status, and checks whether it failed the session.
func checkUnfinishedScan(t *testing.T, tc unfinishedScanCase) {
	t.Helper()
	f, scanner := newScanFixture(t)
	ctx := context.Background()
	id := f.sendOnScreen(t, photoFlow.ID, proofingprovider.MethodIdem).Request.ID
	if _, err := f.svc.StartDocumentScan(ctx, testOrg.ID, id, nil, "nl"); err != nil {
		t.Fatalf("StartDocumentScan: %v", err)
	}
	if err := f.svc.FinishDocumentScan(ctx, testOrg.ID, id, nil, "trx-other", ""); !errors.Is(err, ErrDocumentScanMismatch) {
		t.Errorf("another transaction: %v, want ErrDocumentScanMismatch", err)
	}
	scanner.status = tc.status
	err := f.svc.FinishDocumentScan(ctx, testOrg.ID, id, nil, "trx-1", "")
	switch {
	case !tc.failed:
		if !errors.Is(err, ErrDocumentScanFailed) || len(f.ips.scanFailures) != 0 || len(f.requests.scanFailures) != 0 {
			t.Errorf("FinishDocumentScan = %v, failures %+v, audited %+v; want ErrDocumentScanFailed and no failure",
				err, f.ips.scanFailures, f.requests.scanFailures)
		}
	case err != nil || len(f.ips.scanFailures) != 1 || f.ips.scanFailures[0].Task != tc.failedTask():
		t.Errorf("FinishDocumentScan = %v, failures %+v; want the session failed at %s", err, f.ips.scanFailures, tc.failedTask())
	case len(f.requests.scanFailures) != 1 || f.requests.scanFailures[0] != f.ips.scanFailures[0]:
		t.Errorf("audited %+v, want the failure %+v", f.requests.scanFailures, f.ips.scanFailures[0])
	}
}

// The scanned BSN reaches the engine only for a flow that keeps it, and
// already masked for one that masks it.
func TestDocumentCheckBSN(t *testing.T) {
	res := idscan.Result{Document: idscan.Document{IssuingState: "NLD", PersonalNumber: "111222333"}}
	for policy, want := range map[string]string{"": "", "omit": "", bsnPolicyMask: "****.**.333", bsnPolicyRetrieve: "111222333"} {
		flow := photoFlow
		flow.BSNPolicy = policy
		if got := documentCheck(res, flow).Document.PersonalNumber; got != want {
			t.Errorf("policy %q: personal number %q, want %q", policy, got, want)
		}
	}

	// A misread number masked would pass for a BSN: it is not masked at all.
	misread := idscan.Result{Document: idscan.Document{IssuingState: "NLD", PersonalNumber: "123456783"}}
	flow := photoFlow
	flow.BSNPolicy = bsnPolicyMask
	if got := documentCheck(misread, flow).Document.PersonalNumber; got != "" {
		t.Errorf("a number failing the 11-proef under mask: %q, want none", got)
	}
}

// What the zones read of the date of birth stays out of a flow whose age
// check withholds it.
func TestZoneDiffsWithholdTheAgeChecksBirthDate(t *testing.T) {
	diffs := []idscan.ZoneDiff{{Field: "surname", MRZ: "A", Printed: "B"}, {Field: "date_of_birth", MRZ: "1990-03-10", Printed: "1990-03-11"}}
	flow := photoFlow
	if got := zoneDiffs(diffs, flow); len(got) != 2 {
		t.Errorf("zoneDiffs = %+v, want both", got)
	}
	flow.RequestedAttributes = []string{attributeAgeOver}
	if got := zoneDiffs(diffs, flow); len(got) != 1 || got[0].Field != "surname" {
		t.Errorf("zoneDiffs with an age check = %+v, want the surname only", got)
	}
}

func TestDocumentScanFollowsTheFlow(t *testing.T) {
	for name, tc := range map[string]struct {
		flow func(*proofingprovider.Flow)
		want idscan.ScanOptions
	}{
		"as created":          {func(*proofingprovider.Flow) {}, idscan.ScanOptions{RedactPortrait: true}},
		"BSN blacked":         {func(f *proofingprovider.Flow) { f.BlurBSN = new(true) }, idscan.ScanOptions{RedactBSN: true, RedactPortrait: true}},
		"BSN kept":            {func(f *proofingprovider.Flow) { f.BSNPolicy = bsnPolicyRetrieve }, idscan.ScanOptions{RedactPortrait: true, PersonalNumber: true}},
		"BSN masked":          {func(f *proofingprovider.Flow) { f.BSNPolicy = bsnPolicyMask }, idscan.ScanOptions{RedactPortrait: true, PersonalNumber: true}},
		"BSN left out":        {func(f *proofingprovider.Flow) { f.BSNPolicy = "omit" }, idscan.ScanOptions{RedactPortrait: true}},
		"face photos kept":    {func(f *proofingprovider.Flow) { f.KeepFacePhotos = new(true) }, idscan.ScanOptions{}},
		"face photos dropped": {func(f *proofingprovider.Flow) { f.KeepFacePhotos = new(false) }, idscan.ScanOptions{RedactPortrait: true}},
		"portrait shown":      {func(f *proofingprovider.Flow) { f.BlurPortrait = new(false) }, idscan.ScanOptions{}},
		"portrait blacked, face photos kept": {func(f *proofingprovider.Flow) {
			f.KeepFacePhotos, f.BlurPortrait = new(true), new(true)
		}, idscan.ScanOptions{RedactPortrait: true}},
		"age check, 18": {func(f *proofingprovider.Flow) { f.RequestedAttributes, f.AgeOver = []string{attributeAgeOver}, 18 }, idscan.ScanOptions{RedactBSN: true, RedactPortrait: true, MinimumAge: 18}},
		"face in the scan": {func(f *proofingprovider.Flow) {
			f.Steps, f.FaceProvider = append(slices.Clone(f.Steps), "face_verification"), faceProviderIDScan
		}, idscan.ScanOptions{RedactPortrait: true, Face: true}},
	} {
		t.Run(name, func(t *testing.T) {
			f, scanner := newScanFixture(t)
			sent := f.sendOnScreen(t, photoFlow.ID, proofingprovider.MethodIdem)
			flow := photoFlow
			flow.Version = sent.Request.FlowVersion
			tc.flow(&flow)
			f.ips.flowVersions = []proofingprovider.Flow{flow}
			if _, err := f.svc.StartDocumentScan(context.Background(), testOrg.ID, sent.Request.ID, nil, "en"); err != nil {
				t.Fatal(err)
			}
			if scanner.options[0] != tc.want || scanner.locales[0] != idscan.LocaleEnglish {
				t.Errorf("options %+v, locale %s; want %+v, English", scanner.options[0], scanner.locales[0], tc.want)
			}
		})
	}
}

// A flow that photographs the document runs on a page, and only where the
// scan service is configured.
func TestDocumentScanFlowSending(t *testing.T) {
	f, _ := newScanFixture(t)
	mailed := NewRequest{SubjectUserID: alex.UserID, FlowID: photoFlow.ID}
	if _, err := f.svc.CreateRequest(context.Background(), testOrg, Requester{UserID: uuid.New(), Name: "Sam"}, mailed); !errors.Is(err, ErrDocumentScanNeedsPage) {
		t.Errorf("mailed: %v, want ErrDocumentScanNeedsPage", err)
	}

	f = newFixture()
	f.ips.flows = append(f.ips.flows, photoFlow)
	f.settings.selection = FlowSelection{FlowIDs: []string{photoFlow.ID}, DefaultFlowID: photoFlow.ID}
	onScreen := NewRequest{SubjectUserID: alex.UserID, FlowID: photoFlow.ID, Channel: ChannelOnScreen}
	if _, err := f.svc.CreateRequest(context.Background(), testOrg, Requester{UserID: uuid.New(), Name: "Sam"}, onScreen); !errors.Is(err, ErrNoDocumentScanner) {
		t.Errorf("without a scan service: %v, want ErrNoDocumentScanner", err)
	}
}

func TestDocumentScanNotAsked(t *testing.T) {
	f, _ := newScanFixture(t)
	f.settings.selection = FlowSelection{FlowIDs: []string{appFlow.ID}, DefaultFlowID: appFlow.ID}
	sent := f.sendOnScreen(t, appFlow.ID, proofingprovider.MethodIdem)
	if _, err := f.svc.StartDocumentScan(context.Background(), testOrg.ID, sent.Request.ID, nil, "en"); !errors.Is(err, ErrDocumentScanNotAsked) {
		t.Errorf("StartDocumentScan: %v, want ErrDocumentScanNotAsked", err)
	}
	if documentScanState(*f.requests.stored) != "" {
		t.Errorf("state = %q, want none", documentScanState(*f.requests.stored))
	}
}

func TestDocumentScanAfterSessionOver(t *testing.T) {
	f, _ := newScanFixture(t)
	sent := f.sendOnScreen(t, photoFlow.ID, proofingprovider.MethodIdem)
	f.requests.stored.session.ExpiresAt = time.Now().Add(-time.Minute)
	if _, err := f.svc.StartDocumentScan(context.Background(), testOrg.ID, sent.Request.ID, nil, "en"); !errors.Is(err, ErrSessionOver) {
		t.Errorf("StartDocumentScan: %v, want ErrSessionOver", err)
	}
}

// The engine refusing the photos as such fails the scan; refusing them as the
// session decided ends it.
func TestDocumentScanEngineRefusal(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		want   error
	}{
		"bad photo":       {http.StatusBadRequest, ErrDocumentScanFailed},
		"session decided": {http.StatusConflict, ErrSessionOver},
		"session gone":    {http.StatusGone, ErrSessionOver},
	} {
		t.Run(name, func(t *testing.T) {
			f, _ := newScanFixture(t)
			sent := f.sendOnScreen(t, photoFlow.ID, proofingprovider.MethodIdem)
			if _, err := f.svc.StartDocumentScan(context.Background(), testOrg.ID, sent.Request.ID, nil, "en"); err != nil {
				t.Fatal(err)
			}
			f.ips.documentPhotoErr = &proofingprovider.RejectedError{Status: tc.status}
			if err := f.svc.FinishDocumentScan(context.Background(), testOrg.ID, sent.Request.ID, nil, "trx-1", "res-1"); !errors.Is(err, tc.want) {
				t.Errorf("FinishDocumentScan: %v, want %v", err, tc.want)
			}
			if f.requests.stored.DocumentScannedAt != nil {
				t.Error("a refused photo marked the scan done")
			}
		})
	}
}

// A flow the browser runs alone offers no app, the Yivi app included.
func TestBrowserOnlyFlowOffersNoApp(t *testing.T) {
	photoOnly := testFlow("f-photo-only", "Photo", []string{stepDocumentPhoto}, "")
	photoOnly.BrowserOnly = true
	if yiviAppAvailable(photoOnly) {
		t.Error("yiviAppAvailable(browser-only flow) = true, want no app")
	}
}

// A browser-only flow runs with the browser method, whatever app is left
// unasked; asking for an app is refused, as is the browser on a flow with app
// steps.
func TestSessionMethod(t *testing.T) {
	photoOnly := testFlow("f-photo-only", "Photo", []string{stepDocumentPhoto}, "")
	photoOnly.BrowserOnly = true
	for _, tc := range []struct {
		flow  proofingprovider.Flow
		asked proofingprovider.Method
		want  proofingprovider.Method
	}{
		{photoOnly, "", proofingprovider.MethodBrowser},
		{photoOnly, proofingprovider.MethodBrowser, proofingprovider.MethodBrowser},
		{photoOnly, proofingprovider.MethodIdem, ""},
		{photoFlow, "", proofingprovider.MethodIdem},
		{photoFlow, proofingprovider.MethodYivi, proofingprovider.MethodYivi},
		{photoFlow, proofingprovider.MethodBrowser, ""},
	} {
		got, err := sessionMethod(tc.flow, tc.asked)
		if got != tc.want || (tc.want == "") != errors.Is(err, ErrInvalidInput) {
			t.Errorf("sessionMethod(%s, %q) = %q, %v; want %q", tc.flow.Name, tc.asked, got, err, tc.want)
		}
	}
}

// The Yivi app runs a flow that photographs the document: the photo is taken
// in the browser, after the disclosure, which waits for it and then decides
// the session as the scan finishes.
func TestYiviRunsDocumentPhotoFlow(t *testing.T) {
	if !yiviAppAvailable(photoFlow) {
		t.Fatal("yiviAppAvailable(photoFlow) = false, want the Yivi app offered")
	}
	f, _ := newScanFixture(t)
	sent := f.sendOnScreen(t, photoFlow.ID, proofingprovider.MethodYivi)
	if _, err := f.svc.StartYivi(context.Background(), testOrg.ID, sent.Request.ID, nil, testBrowser); err != nil {
		t.Fatal(err)
	}
	f.verifier.presentation = &openid4vpverifier.Presentation{ByCredential: map[string]map[string]string{
		"idcard": {openid4vpverifier.ClaimGivenNames: "Anna"},
	}}
	f.ips.referenceErr = &proofingprovider.RejectedError{Status: http.StatusConflict, Code: proofingprovider.CodeDocumentPhotoMissing}
	if _, err := f.svc.YiviDisclosure(context.Background(), testOrg.ID, sent.Request.ID, nil, testBrowser); !errors.Is(err, ErrDocumentScanPending) {
		t.Errorf("YiviDisclosure: %v, want ErrDocumentScanPending", err)
	}

	f.ips.referenceErr = nil
	if _, err := f.svc.StartDocumentScan(context.Background(), testOrg.ID, sent.Request.ID, nil, "en"); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.FinishDocumentScan(context.Background(), testOrg.ID, sent.Request.ID, nil, "trx-1", "res-1"); err != nil {
		t.Fatal(err)
	}
	if len(f.ips.references) != 1 {
		t.Errorf("references after the scan = %d, want the waiting disclosure handed over", len(f.ips.references))
	}
}

func TestHostedDocumentScan(t *testing.T) {
	f, scanner := newScanFixture(t)
	f.svc.SetHostedBaseURL(testHostedBase)
	sent, err := f.svc.CreateRequest(context.Background(), testOrg, Requester{Name: "Portal key", APIKeyID: new(uuid.UUID)},
		NewRequest{FlowID: photoFlow.ID, Channel: ChannelHosted})
	if err != nil {
		t.Fatalf("CreateRequest(hosted): %v", err)
	}
	token := strings.TrimPrefix(sent.HostedURL, testHostedBase)
	if _, err := f.svc.StartHosted(context.Background(), token, proofingprovider.MethodIdem); err != nil {
		t.Fatalf("StartHosted: %v", err)
	}
	if got := newHostedProgress(*f.requests.stored, time.Now()).DocumentScan; got != documentScanPending {
		t.Fatalf("progress documentScan = %q, want pending", got)
	}
	if _, err := f.svc.HostedStartDocumentScan(context.Background(), token, "en"); err != nil {
		t.Fatalf("HostedStartDocumentScan: %v", err)
	}
	if err := f.svc.HostedFinishDocumentScan(context.Background(), token, "trx-1", "res-1"); err != nil {
		t.Fatalf("HostedFinishDocumentScan: %v", err)
	}
	if len(f.ips.documentPhotos) != 1 || scanner.reads[0] != "trx-1/res-1" {
		t.Errorf("photos %d, reads %v; want the scan's photos in", len(f.ips.documentPhotos), scanner.reads)
	}
	if got := newHostedProgress(*f.requests.stored, time.Now()).DocumentScan; got != documentScanDone {
		t.Errorf("progress documentScan = %q, want done", got)
	}
}

// A hosted start runs the flow active now, but whether the page photographs
// the document was fixed at the send: a flow that gained or lost the photo
// since, or a server that lost its scan service, cannot run.
func TestHostedStartFollowsTheSentDocumentScan(t *testing.T) {
	for name, drift := range map[string]func(f fixture){
		"photo added since the send":   func(f fixture) { f.requests.stored.DocumentScan = false },
		"scan service gone since then": func(f fixture) { f.svc.SetDocumentScanner(DocumentProviderIDScan, nil) },
	} {
		t.Run(name, func(t *testing.T) {
			f, _ := newScanFixture(t)
			f.svc.SetHostedBaseURL(testHostedBase)
			sent, err := f.svc.CreateRequest(context.Background(), testOrg, Requester{Name: "Portal key", APIKeyID: new(uuid.UUID)},
				NewRequest{FlowID: photoFlow.ID, Channel: ChannelHosted})
			if err != nil {
				t.Fatalf("CreateRequest(hosted): %v", err)
			}
			drift(f)
			token := strings.TrimPrefix(sent.HostedURL, testHostedBase)
			if _, err := f.svc.StartHosted(context.Background(), token, proofingprovider.MethodIdem); err == nil {
				t.Error("StartHosted ran a flow whose document photo the page cannot take")
			}
		})
	}
}

// The on-screen page polls through RequestIf: it hears there that the Idem
// app did its part, so it starts the document scan.
func TestPagePollSeesAppDone(t *testing.T) {
	f, _ := newScanFixture(t)
	ctx := context.Background()
	id := f.sendOnScreen(t, photoFlow.ID, proofingprovider.MethodIdem).Request.ID
	allow := func(Request) bool { return true }
	if req, err := f.svc.RequestIf(ctx, testOrg.ID, id, allow); err != nil || req.appDone {
		t.Fatalf("poll before the app's part: appDone %v, %v", req.appDone, err)
	}
	f.ips.result.AppDone = true
	if req, err := f.svc.RequestIf(ctx, testOrg.ID, id, allow); err != nil || !req.appDone {
		t.Errorf("poll after the app's part: appDone %v, %v; want the app done", req.appDone, err)
	}
}

// CM's page posts nothing once its attempts ran out: the page's poll
// (RequestIf) finds it and fails the session, with no finish call. A scan still running is left.
func TestPollFailsSpentDocumentScan(t *testing.T) {
	f, scanner := newScanFixture(t)
	ctx := context.Background()
	id := f.sendOnScreen(t, photoFlow.ID, proofingprovider.MethodIdem).Request.ID
	allow := func(Request) bool { return true }
	if _, err := f.svc.RequestIf(ctx, testOrg.ID, id, allow); err != nil || len(f.ips.scanFailures) != 0 {
		t.Fatalf("poll before the scan: %v, failures %+v", err, f.ips.scanFailures)
	}
	if _, err := f.svc.StartDocumentScan(ctx, testOrg.ID, id, nil, "nl"); err != nil {
		t.Fatalf("StartDocumentScan: %v", err)
	}
	for _, task := range []string{idscan.TaskDocumentScan, idscan.TaskFaceLiveness} {
		scanner.status = idscan.Status{State: idscan.StatePending, Running: &idscan.Running{Task: task, Attempts: 4}}
		if _, err := f.svc.RequestIf(ctx, testOrg.ID, id, allow); err != nil || len(f.ips.scanFailures) != 0 {
			t.Fatalf("poll while scanning at %s: %v, failures %+v", task, err, f.ips.scanFailures)
		}
	}
	scanner.status = idscan.Status{State: idscan.StateFailed, Failure: &idscan.Failure{
		Task: idscan.TaskFaceMatch, State: idscan.StateMaximumAttemptsExceeded, Attempts: 3,
	}}
	if _, err := f.svc.RequestIf(ctx, testOrg.ID, id, allow); err != nil || len(f.ips.scanFailures) != 1 {
		t.Fatalf("poll after the attempts ran out: %v, failures %+v; want the session failed", err, f.ips.scanFailures)
	}
	if f.ips.scanFailures[0].Task != idscan.TaskFaceMatch {
		t.Errorf("failed at %q, want %q", f.ips.scanFailures[0].Task, idscan.TaskFaceMatch)
	}
}

// ID Scan may send the page facing the data page of a passport photographed
// open: a flow that keeps no BSN never keeps it as the back. A card keeps its
// back.
func TestDocumentScanBack(t *testing.T) {
	for name, tc := range map[string]struct {
		document, bsnPolicy string
		wantBack            bool
	}{
		"passport, no BSN":        {"passport", "omit", false},
		"passport, BSN kept":      {"passport", bsnPolicyRetrieve, true},
		"identity card, no BSN":   {"identity_card", "omit", true},
		"identity card, BSN kept": {"identity_card", bsnPolicyRetrieve, true},
	} {
		t.Run(name, func(t *testing.T) {
			flow := photoFlow
			flow.BSNPolicy = tc.bsnPolicy
			res := scannedResult
			res.Document.Type = tc.document
			if got := documentPhotoOf(res, flow).Back != nil; got != tc.wantBack {
				t.Errorf("back kept = %v, want %v", got, tc.wantBack)
			}
		})
	}
}

// regulaFakeScanner is a second scan service that knows its transactions by
// their id, as Regula DocReader's scanner does.
type regulaFakeScanner struct{ fakeScanner }

func (s *regulaFakeScanner) CreateTransaction(ctx context.Context, locale string, opts idscan.ScanOptions) (idscan.Transaction, error) {
	trx, err := s.fakeScanner.CreateTransaction(ctx, locale, opts)
	trx.ID, trx.URL = "rds_"+trx.ID, "https://wallet.test/document-scan/rds_"+trx.ID
	return trx, err
}

func (s *regulaFakeScanner) Owns(transactionID string) bool {
	return strings.HasPrefix(transactionID, "rds_")
}

// startProviderScan starts the scan of a flow that names provider, on a
// deployment with Regula DocReader and, withIDScan, ID Scan.
func startProviderScan(t *testing.T, provider string, withIDScan bool) (fixture, *fakeScanner, *regulaFakeScanner, uuid.UUID, string, error) {
	t.Helper()
	ctx := context.Background()
	f, cm := newScanFixture(t)
	regula := &regulaFakeScanner{fakeScanner{result: scannedResult}}
	f.svc.SetDocumentScanner(DocumentProviderRegula, regula)
	if !withIDScan {
		f.svc.SetDocumentScanner(DocumentProviderIDScan, nil)
	}
	flow := photoFlow
	flow.DocumentProvider = provider
	f.ips.flows, f.ips.flowVersions = []proofingprovider.Flow{flow}, []proofingprovider.Flow{flow}
	sent, err := f.svc.CreateRequest(ctx, testOrg, Requester{UserID: uuid.New(), Name: "Sam"},
		NewRequest{SubjectUserID: alex.UserID, FlowID: flow.ID, Method: proofingprovider.MethodIdem, Channel: ChannelOnScreen})
	if err != nil {
		return f, cm, regula, uuid.Nil, "", err
	}
	flow.Version = sent.Request.FlowVersion
	f.ips.flowVersions = []proofingprovider.Flow{flow}
	url, err := f.svc.StartDocumentScan(ctx, testOrg.ID, sent.Request.ID, nil, "en")
	return f, cm, regula, sent.Request.ID, url, err
}

// A flow's document photo is taken through the scan service it names. A flow
// that names none takes the deployment's first: ID Scan where it has it.
func TestDocumentScanFollowsTheFlowsProvider(t *testing.T) {
	const idScanURL, regulaURL = "https://scan.test/s/1", "https://wallet.test/document-scan/rds_trx-1"
	both, regulaAlone := []string{DocumentProviderIDScan, DocumentProviderRegula}, []string{DocumentProviderRegula}
	for name, tc := range map[string]struct {
		provider               string
		providers              []string
		wantURL                string
		wantIDScan, wantRegula int
		wantErr                error
	}{
		"Regula DocReader":          {DocumentProviderRegula, both, regulaURL, 0, 1, nil},
		"ID Scan":                   {DocumentProviderIDScan, both, idScanURL, 1, 0, nil},
		"none named, ID Scan first": {"", both, idScanURL, 1, 0, nil},
		"none named, Regula alone":  {"", regulaAlone, regulaURL, 0, 1, nil},
		"the named one is missing":  {DocumentProviderIDScan, regulaAlone, "", 0, 0, ErrNoDocumentScanner},
	} {
		t.Run(name, func(t *testing.T) {
			f, cm, regula, _, url, err := startProviderScan(t, tc.provider, len(tc.providers) == len(both))
			if !errors.Is(err, tc.wantErr) || url != tc.wantURL {
				t.Fatalf("start = %q, %v; want %q, %v", url, err, tc.wantURL, tc.wantErr)
			}
			if cm.starts != tc.wantIDScan || regula.starts != tc.wantRegula {
				t.Errorf("started ID Scan %d, Regula %d; want %d, %d", cm.starts, regula.starts, tc.wantIDScan, tc.wantRegula)
			}
			if got := f.svc.DocumentProviders(); !slices.Equal(got, tc.providers) {
				t.Errorf("providers = %v, want %v", got, tc.providers)
			}
		})
	}
}

// A scan is finished with the service that started it.
func TestFinishDocumentScanReadsTheServiceThatStartedIt(t *testing.T) {
	f, cm, regula, id, _, err := startProviderScan(t, DocumentProviderRegula, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.FinishDocumentScan(context.Background(), testOrg.ID, id, nil, "rds_trx-1", "res-1"); err != nil {
		t.Fatal(err)
	}
	if len(regula.reads) != 1 || len(cm.reads) != 0 || len(f.ips.documentPhotos) != 1 {
		t.Fatalf("results read: Regula %v, ID Scan %v, photos %d; want Regula's alone", regula.reads, cm.reads, len(f.ips.documentPhotos))
	}
}

// A flow names a document provider only with the document photo, and Regula
// DocReader not with ID Scan's face check.
func TestNormalizeFlowDocumentProvider(t *testing.T) {
	photo := []string{stepDocumentPhoto}
	out, err := normalizeFlow(proofingprovider.FlowSpec{Name: "Photo", Steps: photo, DocumentProvider: DocumentProviderRegula})
	if err != nil || out.DocumentProvider != DocumentProviderRegula {
		t.Fatalf("normalizeFlow = %+v, %v; want Regula kept", out, err)
	}
	out, err = normalizeFlow(proofingprovider.FlowSpec{Name: "Chip", Steps: []string{stepDocumentCapture, stepNFCRead}, DocumentProvider: DocumentProviderRegula})
	if err != nil || out.DocumentProvider != "" {
		t.Fatalf("without the photo: %+v, %v; want none", out, err)
	}
	for name, spec := range map[string]proofingprovider.FlowSpec{
		"unknown":               {Name: "Photo", Steps: photo, DocumentProvider: "acme"},
		"face in Regula's scan": {Name: "Photo", Steps: []string{stepDocumentPhoto, "face_verification"}, DocumentProvider: DocumentProviderRegula, FaceProvider: faceProviderIDScan},
	} {
		if _, err := normalizeFlow(spec); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: %v, want ErrInvalidInput", name, err)
		}
	}
}

// A photo the flow does not ask for is only for a reviewer: its BSN is always
// blacked out.
func TestRedactsDocumentBSN(t *testing.T) {
	for name, tc := range map[string]struct {
		blur  *bool
		items []string
		want  bool
	}{
		"asks the photo":             {nil, []string{attributeDocumentImage}, false},
		"asks the photo, BSN off it": {new(true), []string{attributeDocumentImage}, true},
		"does not ask the photo":     {new(false), []string{"document"}, true},
		"asks everything":            {nil, nil, false},
	} {
		if got := redactsDocumentBSN(proofingprovider.Flow{FlowSpec: proofingprovider.FlowSpec{BlurBSN: tc.blur, RequestedAttributes: tc.items}}); got != tc.want {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}

// What the maker picked is stored as sent; a document method the editor does
// not offer is refused.
func TestNormalizeFlowChosen(t *testing.T) {
	spec := func(method string) proofingprovider.FlowSpec {
		return proofingprovider.FlowSpec{
			Name: "Chip", Steps: []string{stepDocumentCapture, stepNFCRead},
			Chosen: &proofingprovider.FlowChosen{Holder: true, DocumentMethod: method},
		}
	}
	for _, method := range []string{"", "chip", "photo", "both", "none"} {
		out, err := normalizeFlow(spec(method))
		if err != nil || out.Chosen == nil || out.Chosen.DocumentMethod != method {
			t.Errorf("method %q: chosen = %+v, err = %v, want it kept", method, out.Chosen, err)
		}
	}
	if _, err := normalizeFlow(spec("fax")); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("unknown method: err = %v, want ErrInvalidInput", err)
	}
}
