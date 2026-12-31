package proofingengine

import (
	"context"
	"errors"
	"maps"
	"net/http"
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

// personalDataFlow is DigiD onboarding: the Yivi app alone, accepting only the
// registered personal data, with the document photo and face in the ID scan.
var personalDataFlow = flow.FlowDefinition{
	ID: "flow", Version: 1, Name: "DigiD onboarding",
	Steps:          []flow.Step{flow.StepDocumentPhoto, flow.StepFaceVerification},
	RequiredChecks: []flow.Check{flow.CheckFaceMatch, flow.CheckFaceLiveness},
	SelfieLocation: flow.LocationBrowser, FaceProvider: flow.FaceProviderIDScan,
	Apps:                  []flow.App{flow.AppYivi},
	AcceptedDocumentTypes: []string{flow.DocumentKindPersonalData},
	RequestedAttributes:   []string{attrDocument},
}

// bothAppsChip offers both apps: the Idem app reads the identity card's chip,
// the Yivi app shares a document or the personal data.
var bothAppsChip = flow.FlowDefinition{
	ID: "flow", Version: 1, Name: "Chip or personal data",
	Steps:                 []flow.Step{flow.StepDocumentCapture, flow.StepNFCRead},
	RequiredChecks:        []flow.Check{flow.CheckNFCPassiveAuth},
	AcceptedDocumentTypes: []string{flow.DocumentKindIdentityCard, flow.DocumentKindPersonalData},
	RequestedAttributes:   []string{attrDocument},
}

func TestPersonalDataFlowValidation(t *testing.T) {
	// Only the steps decide whether an app runs: a ticked app with nothing to
	// do leaves the flow to the browser.
	idemOnly := personalDataFlow
	idemOnly.Apps, idemOnly.AcceptedDocumentTypes = []flow.App{flow.AppIdem}, nil
	yiviOnlyPhoto := idemOnly
	yiviOnlyPhoto.Apps = []flow.App{flow.AppYivi}
	bothAppsPersonalData := personalDataFlow
	bothAppsPersonalData.Apps = []flow.App{flow.AppYivi, flow.AppIdem}
	bothAppsPersonalData.AcceptedDocumentTypes = []string{flow.DocumentKindIdentityCard, flow.DocumentKindPersonalData}
	for name, tc := range map[string]struct {
		fd          flow.FlowDefinition
		browserOnly bool
	}{
		"the Yivi app alone":                           {personalDataFlow, false},
		"both apps":                                    {bothAppsChip, false},
		"the Idem app with no app step":                {idemOnly, true},
		"the Yivi app with only the document photo":    {yiviOnlyPhoto, true},
		"personal data with both apps and no app step": {bothAppsPersonalData, false},
	} {
		if err := flow.Validate(tc.fd); err != nil {
			t.Fatalf("%s: Validate = %v, want valid", name, err)
		}
		if got := tc.fd.BrowserOnly(); got != tc.browserOnly {
			t.Errorf("%s: BrowserOnly() = %v, want %v", name, got, tc.browserOnly)
		}
	}
	// The Idem app has no step there: only the Yivi app shares the personal data.
	if err := methodAllowed(&bothAppsPersonalData, session.MethodNFCPassport); err == nil {
		t.Error("an Idem session of a flow with no app step was allowed")
	}
	noDocumentForIdem := personalDataFlow
	noDocumentForIdem.Apps = nil
	personalDataWithoutYivi := personalDataFlow
	personalDataWithoutYivi.Apps = []flow.App{flow.AppIdem}
	chipPersonalDataOnly := bothAppsChip
	chipPersonalDataOnly.AcceptedDocumentTypes = []string{flow.DocumentKindPersonalData}
	repeated := personalDataFlow
	repeated.Apps = []flow.App{flow.AppIdem, flow.AppIdem}
	unknown := personalDataFlow
	unknown.Apps = []flow.App{"irma"}
	for name, fd := range map[string]flow.FlowDefinition{
		"a repeated app": repeated, "an unknown app": unknown,
		"personal data alone with the Idem app": noDocumentForIdem, "personal data without the Yivi app": personalDataWithoutYivi,
		"personal data alone with both apps": chipPersonalDataOnly,
	} {
		if err := flow.Validate(fd); err == nil {
			t.Errorf("%s: Validate passed", name)
		}
	}
}

// A flow locked to the Yivi app refuses an Idem or a browser session.
func TestYiviOnlyFlowRefusesOtherMethods(t *testing.T) {
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	s := New(DefaultConfig(), newMemSessions(), singleFlow{fd: personalDataFlow}, nil, nil)
	if _, err := s.CreateSession(ctx, tenant, pp.SessionInput{FlowID: "flow", Method: pp.MethodYivi}); err != nil {
		t.Fatalf("CreateSession(yivi) = %v", err)
	}
	for _, method := range []pp.Method{pp.MethodIdem, pp.MethodBrowser} {
		var refused *pp.RejectedError
		if _, err := s.CreateSession(ctx, tenant, pp.SessionInput{FlowID: "flow", Method: method}); !errors.As(err, &refused) || refused.Status != http.StatusBadRequest {
			t.Errorf("CreateSession(%s) = %v, want 400", method, err)
		}
	}
}

// The photographed document is tied to the registered personal data by the
// date of birth and surname: another date rejects, another surname goes to a
// reviewer, and the document in the result is the photographed one.
func TestPersonalDataDisclosure(t *testing.T) {
	for name, tc := range map[string]personalDataCase{
		"same person":        {"Jansen", "10-03-1990", session.StatusApproved, "", ""},
		"prefix and accents": {"Jánsen", "1990-03-10", session.StatusApproved, "", ""},
		"another surname":    {"de Vries", "10-03-1990", session.StatusNeedsReview, "", "personal_data_mismatch[surname]/personal_data"},
		"another birth date": {"Jansen", "11-03-1990", session.StatusRejected, errCodeDocMismatch, ""},
		"no birth date":      {"Jansen", "", session.StatusRejected, errCodeDocMismatch, ""},
	} {
		t.Run(name, func(t *testing.T) { checkPersonalDataDisclosure(t, personalDataFlow, tc) })
	}
}

// A flow that always reviews sends the disclosure it would approve to a
// reviewer, and still rejects the one it would reject.
func TestPersonalDataDisclosureAlwaysReview(t *testing.T) {
	fd := personalDataFlow
	fd.AlwaysReview = true
	for name, tc := range map[string]personalDataCase{
		"same person":        {"Jansen", "10-03-1990", session.StatusNeedsReview, "", "flow_always_review"},
		"another birth date": {"Jansen", "11-03-1990", session.StatusRejected, errCodeDocMismatch, ""},
	} {
		t.Run(name, func(t *testing.T) { checkPersonalDataDisclosure(t, fd, tc) })
	}
}

type personalDataCase struct {
	lastName, born string
	status         session.Status
	errorCode      string
	review         string
}

// checkPersonalDataDisclosure photographs the passport, discloses tc's
// personal data in a session of fd, and checks the session's decision.
func checkPersonalDataDisclosure(t *testing.T, fd flow.FlowDefinition, tc personalDataCase) {
	t.Helper()
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	sess := session.Session{
		ID: "ps_brp", TenantID: "org", Token: "tok-brp", Status: session.StatusCreated,
		Method: session.MethodBiometricBoundLogin, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
		RequestedAttributes: fd.RequestedAttributes,
	}
	s, store := documentPhotoServer(sess, fd)
	face := pp.FaceCheck{LivenessPassed: true, MatchScore: new(0.95), Selfie: &pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}}
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
		Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, Check: authenticScan(), Face: &face,
	}); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	attributes := map[string]string{"firstName": "Anna", "lastName": tc.lastName}
	if tc.born != "" {
		attributes["dateOfBirth"] = tc.born
	}
	if _, err := s.SubmitReference(ctx, tenant, sess.ID, sess.Token, pp.Reference{Credential: "pbdf.gemeente.personalData", Attributes: attributes}); err != nil {
		t.Fatalf("SubmitReference = %v", err)
	}
	decided, _ := store.Get("org", sess.ID)
	if decided.Status != tc.status || decided.ErrorCode != tc.errorCode {
		t.Fatalf("status %q, error %q; want %q, %q", decided.Status, decided.ErrorCode, tc.status, tc.errorCode)
	}
	if got := reasonsText(decided.ReviewReasons); got != tc.review {
		t.Errorf("review reasons %q, want %q", got, tc.review)
	}
	if tc.status == session.StatusRejected {
		return
	}
	// A reviewer sees both surnames, only when they differ.
	identity, err := s.SessionIdentity(ctx, tenant, sess.ID, sess.Token)
	if err != nil {
		t.Fatalf("SessionIdentity = %v", err)
	}
	var want []pp.HolderDiff
	if strings.Contains(tc.review, reasonPersonalDataMismatch) {
		want = []pp.HolderDiff{{Field: fieldSurname, Document: authenticScan().Document.Surname, Compared: tc.lastName, ComparedWith: comparedPersonalData}}
	}
	if waits := tc.status == session.StatusNeedsReview; identity.ReadOffPhoto != waits {
		t.Errorf("read off the photo %v, want %v: the photographed document is the result's", identity.ReadOffPhoto, waits)
	}
	if !slices.Equal(identity.HolderDiffs, want) {
		t.Errorf("holder diffs %+v, want %+v", identity.HolderDiffs, want)
	}
	doc, ok := decided.Result["document"].(documentInfo)
	if !ok || doc.Number != scannedNumber || doc.Kind != pp.DocumentKindPassport {
		t.Errorf("document %+v, want the photographed passport", decided.Result["document"])
	}
}

// The registered BSN is the result's personal number as the flow's BSN policy
// releases it, in the document and in the disclosure alike.
func TestPersonalDataBSN(t *testing.T) {
	const registered = "111222333"
	for policy, want := range map[privacy.BSNPolicy]string{
		privacy.BSNPolicyRetrieve: registered,
		privacy.BSNPolicyMask:     bsn.Mask(registered),
		privacy.BSNPolicyOmit:     "",
	} {
		t.Run(string(policy), func(t *testing.T) {
			fd := personalDataFlow
			fd.BSNPolicy = policy
			result := personalDataResult(t, fd, map[string]string{personalDataBSN: registered})
			if doc := result["document"].(documentInfo); doc.PersonalNumber != want {
				t.Errorf("document's personal number %q, want %q", doc.PersonalNumber, want)
			}
			if got := result["disclosure"].(disclosureInfo).Attributes[personalDataBSN]; got != want {
				t.Errorf("disclosure's bsn %q, want %q", got, want)
			}
		})
	}
	fd := personalDataFlow
	fd.BSNPolicy = privacy.BSNPolicyRetrieve
	result := personalDataResult(t, fd, map[string]string{personalDataBSN: "123456789"})
	if doc := result["document"].(documentInfo); doc.PersonalNumber != "" {
		t.Errorf("an invalid BSN gave personal number %q, want none", doc.PersonalNumber)
	}
}

// personalDataResult photographs the passport, discloses Anna Jansen's
// personal data with extra in a session of fd, and answers its result.
func personalDataResult(t *testing.T, fd flow.FlowDefinition, extra map[string]string) map[string]any {
	t.Helper()
	ctx, tenant := context.Background(), pp.Tenant{ID: "org"}
	sess := session.Session{
		ID: "ps_brp", TenantID: "org", Token: "tok-brp", Status: session.StatusCreated,
		Method: session.MethodBiometricBoundLogin, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
		RequestedAttributes: fd.RequestedAttributes,
	}
	s, store := documentPhotoServer(sess, fd)
	face := pp.FaceCheck{LivenessPassed: true, MatchScore: new(0.95), Selfie: &pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}}
	if err := s.SubmitDocumentPhoto(ctx, tenant, sess.ID, sess.Token, pp.DocumentPhoto{
		Front: pp.Image{Base64: checkerboardPNG(t), MimeType: "image/png"}, Check: authenticScan(), Face: &face,
	}); err != nil {
		t.Fatalf("SubmitDocumentPhoto = %v", err)
	}
	attributes := map[string]string{"firstName": "Anna", "lastName": "Jansen", "dateOfBirth": "10-03-1990"}
	maps.Copy(attributes, extra)
	if _, err := s.SubmitReference(ctx, tenant, sess.ID, sess.Token, pp.Reference{Credential: "pbdf.gemeente.personalData", Attributes: attributes}); err != nil {
		t.Fatalf("SubmitReference = %v", err)
	}
	decided, _ := store.Get("org", sess.ID)
	if decided.Status != session.StatusApproved {
		t.Fatalf("status %q (%s), want approved", decided.Status, decided.ErrorCode)
	}
	return decided.Result
}

func TestSameSurname(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"de Vries", "DE<VRIES", true},
		{"Müller", "MULLER", true},
		{"van den Berg-Jansen", "VAN DEN BERG JANSEN", true},
		{"Jansen", "Janssen", false},
		{"", "", false},
	} {
		if got := sameSurname(tc.a, tc.b); got != tc.want {
			t.Errorf("sameSurname(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

// Personal data accepted next to documents is no document: the photographed
// one must be among the documents, and personal data alone accepts any.
func TestAcceptsDocumentTypeIgnoresPersonalData(t *testing.T) {
	for _, tc := range []struct {
		accepted []string
		kind     string
		want     bool
	}{
		{[]string{flow.DocumentKindPersonalData}, flow.DocumentKindPassport, true},
		{[]string{flow.DocumentKindIdentityCard, flow.DocumentKindPersonalData}, flow.DocumentKindPassport, false},
		{[]string{flow.DocumentKindIdentityCard, flow.DocumentKindPersonalData}, flow.DocumentKindIdentityCard, true},
		{[]string{flow.DocumentKindPassport, flow.DocumentKindIdentityCard, flow.DocumentKindResidencePermit, flow.DocumentTypeDrivingLicence, flow.DocumentKindPersonalData}, "", true},
	} {
		fd := flow.FlowDefinition{AcceptedDocumentTypes: tc.accepted}
		if got := fd.AcceptsDocumentType("", tc.kind); got != tc.want {
			t.Errorf("AcceptsDocumentType(%v, %q) = %v, want %v", tc.accepted, tc.kind, got, tc.want)
		}
	}
}

// Another date of birth is for a reviewer when the scan doubts that date, and
// another person when it doubts something else.
func TestPersonalDataMatchDoubtsAMisreadDate(t *testing.T) {
	info := disclosureInfo{Credential: "pbdf.gemeente.personalData", Attributes: map[string]string{"lastName": "Jansen", "dateOfBirth": "10-03-1990"}}
	for name, tc := range map[string]struct {
		check      session.DocumentCheck
		code, want string
	}{
		"date invalid":     {session.DocumentCheck{FieldsInvalid: []string{fieldDateOfBirth}}, "", "document_holder_unread[date_of_birth]/personal_data"},
		"date zones apart": {session.DocumentCheck{ZonesMismatch: []string{fieldDateOfBirth}}, "", "document_holder_unread[date_of_birth]/personal_data"},
		"surname invalid":  {session.DocumentCheck{FieldsInvalid: []string{fieldSurname}}, errCodeDocMismatch, ""},
	} {
		t.Run(name, func(t *testing.T) {
			tc.check.Document = session.ScannedDocument{Surname: "Jansen", DateOfBirth: "1991-03-10"}
			sess := session.Session{}
			sess.Steps.DocumentPhoto = &session.DocumentPhotoStepEvidence{Check: &tc.check}
			code, doubts := personalDataMatch(sess, info)
			if got := reasonsText(doubts); code != tc.code || got != tc.want {
				t.Errorf("personalDataMatch = %q, %q; want %q, %q", code, got, tc.code, tc.want)
			}
		})
	}
}

// Every doubt about the holder is told: the date the scan did not read, and
// the surname that differs from the registered one.
func TestPersonalDataMatchTellsEveryDoubt(t *testing.T) {
	info := disclosureInfo{Credential: "pbdf.gemeente.personalData", Attributes: map[string]string{"lastName": "de Vries", "dateOfBirth": "10-03-1990"}}
	for name, tc := range map[string]struct{ surname, born, want string }{
		"date unread, other surname": {"Jansen", "", "document_holder_unread[date_of_birth]/personal_data, personal_data_mismatch[surname]/personal_data"},
		"nothing read":               {"", "", "document_holder_unread[surname date_of_birth]/personal_data"},
		"surname unread":             {"", "1990-03-10", "document_holder_unread[surname]/personal_data"},
		"same person":                {"DE<VRIES", "1990-03-10", ""},
	} {
		t.Run(name, func(t *testing.T) {
			sess := session.Session{}
			sess.Steps.DocumentPhoto = &session.DocumentPhotoStepEvidence{Check: &session.DocumentCheck{
				Document: session.ScannedDocument{Surname: tc.surname, DateOfBirth: tc.born},
			}}
			code, doubts := personalDataMatch(sess, info)
			if got := reasonsText(doubts); code != "" || got != tc.want {
				t.Errorf("personalDataMatch = %q, %q; want %q", code, got, tc.want)
			}
		})
	}
}
