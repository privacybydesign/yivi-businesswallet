package proofing

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/openid4vpverifier"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

// A flow locked to one app offers only that app: unasked, it runs in it, and
// the other is refused.
func TestSessionMethodFollowsTheAppLock(t *testing.T) {
	yiviOnly := photoFlow
	yiviOnly.Apps = []string{appYivi}
	idemOnly := photoFlow
	idemOnly.Apps = []string{appIdem}
	for _, tc := range []struct {
		name  string
		flow  proofingprovider.Flow
		asked proofingprovider.Method
		want  proofingprovider.Method
	}{
		{"yivi only, unasked", yiviOnly, "", proofingprovider.MethodYivi},
		{"yivi only, yivi", yiviOnly, proofingprovider.MethodYivi, proofingprovider.MethodYivi},
		{"yivi only, idem", yiviOnly, proofingprovider.MethodIdem, ""},
		{"idem only, unasked", idemOnly, "", proofingprovider.MethodIdem},
		{"idem only, yivi", idemOnly, proofingprovider.MethodYivi, ""},
	} {
		got, err := sessionMethod(tc.flow, tc.asked)
		if got != tc.want || (tc.want == "") != errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: sessionMethod = %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
	if idemAppAvailable(yiviOnly) || yiviAppAvailable(idemOnly) {
		t.Error("an app the flow locks out is offered")
	}
}

// A ticked app with no step to run adds none: a flow of only the document
// photo runs in the browser whatever its apps, and saves locked to Yivi.
func TestAppWithoutStepLeavesTheBrowser(t *testing.T) {
	for _, apps := range [][]string{{appYivi}, {appIdem}, {appYivi, appIdem}} {
		spec := proofingprovider.FlowSpec{Name: "Scan", Steps: []string{stepDocumentPhoto}, Apps: apps}
		f := proofingprovider.Flow{FlowSpec: spec, BrowserOnly: proofingprovider.BrowserOnly(spec)}
		if got, err := sessionMethod(f, ""); err != nil || got != proofingprovider.MethodBrowser {
			t.Errorf("apps %v: sessionMethod = %q, %v; want the browser", apps, got, err)
		}
		if err := checkYiviOnly(spec); err != nil {
			t.Errorf("apps %v: checkYiviOnly = %v, want none", apps, err)
		}
	}
	// The personal data is the Yivi app's step; the Idem app has none there.
	spec := proofingprovider.FlowSpec{Name: "DigiD", Steps: []string{stepDocumentPhoto}, AcceptedDocumentTypes: []string{"personal_data"}}
	f := proofingprovider.Flow{FlowSpec: spec, BrowserOnly: proofingprovider.BrowserOnly(spec)}
	if got, err := sessionMethod(f, ""); err != nil || got != proofingprovider.MethodYivi || idemAppAvailable(f) {
		t.Errorf("personal data: sessionMethod = %q, %v, Idem offered %v; want the Yivi app alone", got, err, idemAppAvailable(f))
	}
}

// The Yivi app offers what the flow accepts: its document kinds and the
// personal data, every document for a code the credentials cannot be told by,
// and the default documents for a flow accepting any.
func TestYiviSources(t *testing.T) {
	for _, tc := range []struct {
		accepted []string
		want     []string
	}{
		{nil, nil},
		{[]string{"identity_card"}, []string{openid4vpverifier.SourceIdentityCard}},
		{[]string{"passport", "PERSONAL_DATA"}, []string{openid4vpverifier.SourcePassport, openid4vpverifier.SourcePersonalData}},
		{[]string{"P", "personal_data"}, []string{
			openid4vpverifier.SourcePersonalData, openid4vpverifier.SourcePassport,
			openid4vpverifier.SourceIdentityCard, openid4vpverifier.SourceResidencePermit,
		}},
	} {
		f := photoFlow
		f.AcceptedDocumentTypes = tc.accepted
		if got := yiviSources(f); !slices.Equal(got, tc.want) {
			t.Errorf("yiviSources(%v) = %v, want %v", tc.accepted, got, tc.want)
		}
	}
}

// On a substantial flow the Yivi app offers every source the flow accepts:
// each can reach substantial, a document on its issue date and the personal
// data on the DigiD level it was loaded with. A flow on personal data alone
// may run in the Yivi app only.
func TestYiviAtSubstantialOffersEverySource(t *testing.T) {
	spec := proofingprovider.FlowSpec{
		Name: "S", Steps: []string{stepDocumentCapture, stepNFCRead, stepFaceVerification},
		RequiredAssuranceLevel: eidasSubstantial, AcceptedDocumentTypes: []string{"passport", "personal_data", "drivers_license"},
	}
	f := proofingprovider.Flow{FlowSpec: spec}
	want := []string{openid4vpverifier.SourcePassport, openid4vpverifier.SourcePersonalData, openid4vpverifier.SourceDrivingLicence}
	if got := yiviSources(f); !slices.Equal(got, want) || !yiviAppAvailable(f) || !acceptsPersonalData(f) {
		t.Errorf("yiviSources = %v, available %v, personal data %v; want %v, the Yivi app and the personal data offered",
			got, yiviAppAvailable(f), acceptsPersonalData(f), want)
	}
	only := spec
	only.AcceptedDocumentTypes, only.Apps = []string{"personal_data"}, []string{appYivi}
	if err := checkYiviOnly(only); err != nil {
		t.Errorf("Yivi-only substantial flow on personal data = %v, want accepted", err)
	}
}

// The registered personal data reaches the engine under the document
// credentials' claim names, the prefix in the surname; a disclosed document
// goes as it is.
func TestDisclosedIdentityMapsPersonalData(t *testing.T) {
	p := openid4vpverifier.Presentation{ByCredential: map[string]map[string]string{"personaldata": {
		openid4vpverifier.ClaimPersonalFirstNames: "Anna Maria", openid4vpverifier.ClaimPersonalPrefix: "de",
		openid4vpverifier.ClaimPersonalFamilyName: "Vries", openid4vpverifier.ClaimPersonalDateOfBirth: "10-03-1990",
		openid4vpverifier.ClaimPersonalDigidLevel: "Substantieel",
	}}}
	doc, err := disclosedIdentity(p)
	if err != nil {
		t.Fatal(err)
	}
	// The DigiD level goes as it is: the engine sets the session's level by it.
	want := map[string]string{
		openid4vpverifier.ClaimGivenNames: "Anna Maria", openid4vpverifier.ClaimFamilyName: "de Vries",
		openid4vpverifier.ClaimDateOfBirth: "10-03-1990", openid4vpverifier.ClaimPersonalDigidLevel: "Substantieel",
	}
	for k, v := range want {
		if doc.Claims[k] != v {
			t.Errorf("claim %s = %q, want %q", k, doc.Claims[k], v)
		}
	}
	if len(doc.Claims) != len(want) || doc.Credential != "pbdf.gemeente.personalData" {
		t.Errorf("identity = %+v, want only the mapped claims of pbdf.gemeente.personalData", doc)
	}
	if _, err := disclosedIdentity(openid4vpverifier.Presentation{}); err == nil {
		t.Error("a presentation without an identity was accepted")
	}
}

// The personal data's yes/no on being Dutch goes apart from the nationality,
// which a document fills with a country code.
func TestDisclosedIdentityKeepsDutchNationalityApart(t *testing.T) {
	p := openid4vpverifier.Presentation{ByCredential: map[string]map[string]string{"personaldata": {
		openid4vpverifier.ClaimPersonalFamilyName: "Vries", openid4vpverifier.ClaimPersonalNationality: "Yes",
	}}}
	doc, err := disclosedIdentity(p)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Claims[proofingprovider.AttributeDutchNationality] != "Yes" || doc.Claims[openid4vpverifier.ClaimNationality] != "" {
		t.Errorf("claims = %v, want the yes/no under %s only", doc.Claims, proofingprovider.AttributeDutchNationality)
	}
}

// CheckFlow answers as saving would and saves nothing: only the document
// photo runs in the browser whatever its apps, the chip read in either app,
// and a flow saving refuses is refused.
func TestCheckFlow(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	for _, tc := range []struct {
		name                          string
		spec                          proofingprovider.FlowSpec
		browserOnly, yiviApp, idemApp bool
	}{
		{"photo, Yivi chosen", proofingprovider.FlowSpec{Name: "Scan", Steps: []string{stepDocumentPhoto}, Apps: []string{appYivi}}, true, false, false},
		{"chip", proofingprovider.FlowSpec{Name: "Chip", Steps: []string{"document_capture", "nfc_read"}}, false, true, true},
	} {
		check, err := f.svc.CheckFlow(ctx, testOrg, "", tc.spec)
		if err != nil {
			t.Fatalf("%s: CheckFlow: %v", tc.name, err)
		}
		if check.Flow.BrowserOnly != tc.browserOnly || check.YiviApp != tc.yiviApp || check.IdemApp != tc.idemApp {
			t.Errorf("%s: browser %v, Yivi %v, Idem %v; want %v, %v, %v", tc.name,
				check.Flow.BrowserOnly, check.YiviApp, check.IdemApp, tc.browserOnly, tc.yiviApp, tc.idemApp)
		}
	}
	if len(f.ips.createdFlows) != 0 || len(f.settings.flowEvents) != 0 {
		t.Error("CheckFlow saved or audited a flow")
	}
	bad := proofingprovider.FlowSpec{Name: "Bad", Steps: []string{stepDocumentPhoto, "face_verification"}, FaceProvider: "unknown"}
	_, checkErr := f.svc.CheckFlow(ctx, testOrg, "", bad)
	_, saveErr := f.svc.CreateFlow(ctx, testOrg, bad)
	if checkErr == nil || saveErr == nil || checkErr.Error() != saveErr.Error() {
		t.Errorf("CheckFlow = %v, CreateFlow = %v; want the same refusal", checkErr, saveErr)
	}
}

// The Yivi app answers an age check only at an age its credentials carry a
// claim for, and reaches level substantial at most.
func TestYiviAppAvailableAgeAndLevel(t *testing.T) {
	chip := proofingprovider.FlowSpec{Name: "Chip", Steps: []string{"document_capture", "nfc_read"}}
	for _, tc := range []struct {
		name string
		edit func(*proofingprovider.FlowSpec)
		want bool
	}{
		{"age 18", func(s *proofingprovider.FlowSpec) { s.RequestedAttributes, s.AgeOver = []string{attributeAgeOver}, 18 }, true},
		{"age 17", func(s *proofingprovider.FlowSpec) { s.RequestedAttributes, s.AgeOver = []string{attributeAgeOver}, 17 }, false},
		{"level low", func(s *proofingprovider.FlowSpec) { s.RequiredAssuranceLevel = "low" }, true},
		{"level substantial", func(s *proofingprovider.FlowSpec) { s.RequiredAssuranceLevel = "substantial" }, true},
		{"level high", func(s *proofingprovider.FlowSpec) { s.RequiredAssuranceLevel = "high" }, false},
		// Data a Yivi session cannot share leaves the app on; the org sees it per app.
		{"substantial, asks the face scores", func(s *proofingprovider.FlowSpec) {
			s.RequiredAssuranceLevel, s.RequestedAttributes = "substantial", []string{attributeBiometrics}
		}, true},
		{"substantial, asks the selfie", func(s *proofingprovider.FlowSpec) {
			s.RequiredAssuranceLevel, s.RequestedAttributes = "substantial", []string{attributeSelfie}
		}, true},
		{"low, asks the face scores", func(s *proofingprovider.FlowSpec) {
			s.RequiredAssuranceLevel, s.RequestedAttributes = "low", []string{attributeBiometrics}
		}, true},
	} {
		spec := chip
		tc.edit(&spec)
		if got := yiviAppAvailable(proofingprovider.Flow{FlowSpec: spec}); got != tc.want {
			t.Errorf("%s: yiviAppAvailable = %v, want %v", tc.name, got, tc.want)
		}
	}
}
