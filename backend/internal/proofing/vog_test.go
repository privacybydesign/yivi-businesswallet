package proofing

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/vog"
)

type fakeFlowVOG struct{ modes map[string]VOGMode }

func (f *fakeFlowVOG) Get(_ context.Context, _ uuid.UUID, flowID string) (VOGMode, error) {
	if mode, ok := f.modes[flowID]; ok {
		return mode, nil
	}
	return VOGOff, nil
}

func (f *fakeFlowVOG) All(context.Context, uuid.UUID) (map[string]VOGMode, error) {
	return f.modes, nil
}

func (f *fakeFlowVOG) Save(_ context.Context, _ uuid.UUID, flowID string, mode VOGMode) (VOGMode, error) {
	f.modes[flowID] = mode
	return mode, nil
}

// testVOGIssued is the day testVOG was issued.
var testVOGIssued = time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)

// testVOG is a VOG of the fixture's approved identity, Anna Jansen.
var testVOG = vog.Document{
	GivenNames: "Anna", Surname: "Jansen", DateOfBirth: testBirthDate, IssueDate: testVOGIssued,
	Reference: "1234567", AspectCodes: []string{"11", "12"}, ProfileCodes: []string{"45"},
}

// fakeVOGReader reads a file starting "VOG" as testVOG, "VOG of Piet" as
// someone else's and "VOG unreadable" as a VOG missing a field; any other
// file is no VOG.
type fakeVOGReader struct{ read int }

func (f *fakeVOGReader) Parse(pdf []byte) (vog.Document, error) {
	f.read++
	switch content := string(pdf); {
	case content == "VOG unreadable":
		return vog.Document{}, vog.ErrUnparseable
	case content == "VOG of Piet":
		other := testVOG
		other.GivenNames, other.Surname = "Piet", "de Vries"
		return other, nil
	case strings.HasPrefix(content, "VOG"):
		return testVOG, nil
	}
	return vog.Document{}, vog.ErrNotAVOG
}

// fakeVOGValidator answers code, or err, and keeps what it was sent.
type fakeVOGValidator struct {
	code vog.ResponseCode
	err  error
	sent []string
}

func (f *fakeVOGValidator) Validate(_ context.Context, pdf []byte) (vog.ResponseCode, error) {
	f.sent = append(f.sent, string(pdf))
	return f.code, f.err
}

type vogFixture struct {
	diplomaFixture
	reader    *fakeVOGReader
	validator *fakeVOGValidator
}

// newVOGFixture is a provisioned fixture whose appFlow asks for diplomas and
// a VOG as given. A file starting "VOG" or "unsealed" is sealed by nobody,
// any other by DUO.
func newVOGFixture(diplomas DiplomaMode, mode VOGMode) vogFixture {
	d, _ := newDocumentFixture(diplomas, EmploymentOff)
	v := vogFixture{diplomaFixture: d, reader: &fakeVOGReader{}, validator: &fakeVOGValidator{}}
	d.svc.flowVOGSettings = &fakeFlowVOG{modes: map[string]VOGMode{appFlow.ID: mode}}
	d.svc.SetVOGChecker(v.reader, v.validator)
	d.svc.detectDocument = func(pdf []byte) DocumentKind {
		if strings.HasPrefix(string(pdf), "VOG") || strings.HasPrefix(string(pdf), "unsealed") {
			return ""
		}
		return DocumentDiploma
	}
	return v
}

func TestVOGKeptWhenGenuineAndTheHolders(t *testing.T) {
	v := newVOGFixture(DiplomasOff, VOGRequired)
	req := v.sendApproved(t, time.Minute)
	verdicts, err := uploadDocuments(v.diplomaFixture, req, "VOG")
	if err != nil {
		t.Fatalf("AddDocuments: %v", err)
	}
	want := VOG{IssueDate: "2026-11-20", AspectCodes: []string{"11", "12"}, ProfileCodes: []string{"45"}}
	if len(verdicts) != 1 || verdicts[0].Kind != DocumentVOG || verdicts[0].Reason != "" || verdicts[0].VOG == nil {
		t.Fatalf("verdicts = %+v, want the VOG kept", verdicts)
	}
	kept := v.requests.stored.SubjectVOG
	if kept == nil || kept.IssueDate != want.IssueDate || !slices.Equal(kept.AspectCodes, want.AspectCodes) ||
		!slices.Equal(kept.ProfileCodes, want.ProfileCodes) {
		t.Errorf("kept = %+v, want %+v", kept, want)
	}
	if len(v.validator.sent) != 1 {
		t.Errorf("sent to validatie.nl = %d, want once", len(v.validator.sent))
	}
	steps := v.requests.stored.Steps(time.Now())
	if len(steps) != 1 || steps[0].Kind != StepVOG || steps[0].State != StepDone {
		t.Errorf("steps = %+v, want the VOG step done", steps)
	}
}

// A file that does not read as a VOG is refused as unsupported, and never
// sent to validatie.nl.
func TestVOGNoVOGNeverLeavesTheWallet(t *testing.T) {
	v := newVOGFixture(DiplomasOff, VOGRequired)
	req := v.sendApproved(t, time.Minute)
	verdicts, err := uploadDocuments(v.diplomaFixture, req, "unsealed scan")
	if err != nil {
		t.Fatalf("AddDocuments: %v", err)
	}
	if len(verdicts) != 1 || verdicts[0].Kind != "" || verdicts[0].Reason != DocumentReasonNotSupported {
		t.Errorf("verdicts = %+v, want not_supported", verdicts)
	}
	if len(v.validator.sent) != 0 || len(v.requests.vogRejections) != 0 {
		t.Errorf("sent %v, rejections %v; want nothing sent or audited", v.validator.sent, v.requests.vogRejections)
	}
}

func TestVOGRefused(t *testing.T) {
	cases := []struct {
		name, file string
		code       vog.ResponseCode
		reason     string
		validated  bool
	}{
		{"unreadable", "VOG unreadable", vog.ResponseAuthentic, VOGReasonUnreadable, false},
		{"not genuine", "VOG", 1, VOGReasonNotAuthentic, true},
		{"someone else's", "VOG of Piet", vog.ResponseAuthentic, VOGReasonHolderMismatch, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := newVOGFixture(DiplomasOff, VOGRequired)
			v.validator.code = tc.code
			req := v.sendApproved(t, time.Minute)
			verdicts, err := uploadDocuments(v.diplomaFixture, req, tc.file)
			if err != nil {
				t.Fatalf("AddDocuments: %v", err)
			}
			if len(verdicts) != 1 || verdicts[0].Kind != DocumentVOG || verdicts[0].Reason != tc.reason || verdicts[0].VOG != nil {
				t.Errorf("verdicts = %+v, want %s", verdicts, tc.reason)
			}
			if v.requests.stored.SubjectVOG != nil {
				t.Error("a refused VOG was kept")
			}
			if !slices.Equal(v.requests.vogRejections, []string{tc.reason}) {
				t.Errorf("rejections audited = %v, want %s", v.requests.vogRejections, tc.reason)
			}
			if validated := len(v.validator.sent) > 0; validated != tc.validated {
				t.Errorf("sent to validatie.nl = %v, want %v", validated, tc.validated)
			}
		})
	}
}

// A VOG and a diploma extract go in one upload; a second VOG is refused
// before any check.
func TestVOGBesideDiplomas(t *testing.T) {
	v := newVOGFixture(DiplomasRequired, VOGRequired)
	req := v.sendApproved(t, time.Minute)
	verdicts, err := uploadDocuments(v.diplomaFixture, req, "Anna Maria Jansen", "VOG", "VOG again")
	if err != nil {
		t.Fatalf("AddDocuments: %v", err)
	}
	if len(verdicts) != 3 || verdicts[0].Diploma == nil || verdicts[1].VOG == nil ||
		verdicts[2].Kind != DocumentVOG || verdicts[2].Reason != DiplomaReasonDuplicate {
		t.Fatalf("verdicts = %+v, want the extract and the VOG kept, the second VOG a duplicate", verdicts)
	}
	if len(v.validator.sent) != 1 {
		t.Errorf("sent to validatie.nl = %d, want once", len(v.validator.sent))
	}
}

// A hosted link takes the VOG beside the extracts, until one is kept.
func TestHostedDocumentsOpenCountsTheVOG(t *testing.T) {
	v := newVOGFixture(DiplomasRequired, VOGRequired)
	_, token := v.sendHosted(t)
	checked := time.Now().Add(-time.Minute)
	v.requests.stored.Status, v.requests.stored.CompletedAt, v.requests.stored.CheckedAt = StatusApproved, &checked, &checked
	ctx := context.Background()

	if slots, err := v.svc.HostedDocumentsOpen(ctx, token); err != nil || slots != MaxDiplomasPerRequest+1 {
		t.Errorf("slots = %d, %v; want %d", slots, err, MaxDiplomasPerRequest+1)
	}
	v.requests.stored.SubjectVOG = &VOG{IssueDate: "2026-11-20"}
	if slots, err := v.svc.HostedDocumentsOpen(ctx, token); err != nil || slots != MaxDiplomasPerRequest {
		t.Errorf("slots with a VOG kept = %d, %v; want %d", slots, err, MaxDiplomasPerRequest)
	}
}

// validatie.nl out of reach breaks that file's check only: nothing is kept
// or held against the subject, who uploads it again.
func TestVOGValidatorDown(t *testing.T) {
	v := newVOGFixture(DiplomasOff, VOGRequired)
	v.validator.err = errors.New("vog: validatie.nl validate: 503")
	req := v.sendApproved(t, time.Minute)
	verdicts, err := uploadDocuments(v.diplomaFixture, req, "VOG")
	if err != nil {
		t.Fatalf("AddDocuments: %v", err)
	}
	if len(verdicts) != 1 || verdicts[0].Reason != DocumentReasonCheckFailed {
		t.Errorf("verdicts = %+v, want check_failed", verdicts)
	}
	if v.requests.stored.SubjectVOG != nil || len(v.requests.vogRejections) != 0 {
		t.Error("a VOG nobody could check was kept or refused")
	}
}

func TestVOGWindow(t *testing.T) {
	v := newVOGFixture(DiplomasOff, VOGRequired)
	req := v.sendApproved(t, VOGWindow+time.Minute)
	if _, err := uploadDocuments(v.diplomaFixture, req, "VOG"); !errors.Is(err, ErrVOGClosed) {
		t.Errorf("AddDocuments after the window = %v, want ErrVOGClosed", err)
	}
	steps := v.requests.stored.Steps(time.Now())
	if len(steps) != 1 || steps[0].State != StepNotProvided || steps[0].Code != ErrorVOGNotProvided {
		t.Errorf("steps = %+v, want the VOG step not provided", steps)
	}
	if v.reader.read != 0 {
		t.Errorf("files read = %d, want none", v.reader.read)
	}
}

func TestVOGFlowIsNotMailed(t *testing.T) {
	v := newVOGFixture(DiplomasOff, VOGRequired)
	_, err := v.svc.CreateRequest(context.Background(), testOrg, Requester{UserID: uuid.New(), Name: "Sam"},
		NewRequest{SubjectUserID: alex.UserID, FlowID: appFlow.ID})
	if !errors.Is(err, ErrVOGNeedsPage) {
		t.Fatalf("CreateRequest by mail = %v, want ErrVOGNeedsPage", err)
	}
}

func TestVOGModeOnRequest(t *testing.T) {
	v := newVOGFixture(DiplomasOff, VOGRequired)
	v.sendApproved(t, time.Minute)
	if got := v.requests.created[0].VOG; got != VOGRequired {
		t.Errorf("stored vog mode = %q, want required", got)
	}
}

// Without a checker no VOG could be kept, so neither a flow nor a request
// asks for one.
func TestVOGNeedsAChecker(t *testing.T) {
	v := newVOGFixture(DiplomasOff, VOGRequired)
	v.svc.SetVOGChecker(nil, nil)
	if _, err := v.svc.SaveFlowVOG(context.Background(), testOrg, chipFlow.ID, VOGRequired); !errors.Is(err, ErrNoVOGChecker) {
		t.Errorf("SaveFlowVOG = %v, want ErrNoVOGChecker", err)
	}
	_, err := v.svc.CreateRequest(context.Background(), testOrg, Requester{UserID: uuid.New(), Name: "Sam"},
		NewRequest{SubjectUserID: alex.UserID, FlowID: appFlow.ID, Channel: ChannelOnScreen})
	if !errors.Is(err, ErrNoVOGChecker) {
		t.Errorf("CreateRequest = %v, want ErrNoVOGChecker", err)
	}
}

// A VOG's holder is matched against the name and date of birth: only a flow
// that reads them asks for one.
func TestSaveFlowVOG(t *testing.T) {
	v := newVOGFixture(DiplomasOff, VOGOff)
	if _, err := v.svc.SaveFlowVOG(context.Background(), testOrg, chipFlow.ID, "always_review"); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("SaveFlowVOG(always_review) = %v, want ErrInvalidInput", err)
	}
	if _, err := v.svc.SaveFlowVOG(context.Background(), testOrg, appFlow.ID, VOGRequired); !errors.Is(err, ErrFlowNoIdentity) {
		t.Errorf("SaveFlowVOG on a flow without dg1 = %v, want ErrFlowNoIdentity", err)
	}
	got, err := v.svc.SaveFlowVOG(context.Background(), testOrg, chipFlow.ID, VOGRequired)
	if err != nil || got != VOGRequired {
		t.Fatalf("SaveFlowVOG = %q, %v; want required", got, err)
	}
	flows, err := v.svc.Flows(context.Background(), testOrg, FlowsAll)
	if err != nil {
		t.Fatalf("Flows: %v", err)
	}
	for _, f := range flows {
		if f.ID == chipFlow.ID && f.VOG != VOGRequired {
			t.Errorf("listed vog mode = %q, want required", f.VOG)
		}
	}
}
