package proofingengine

import (
	"context"
	"testing"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/flow"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/session"
	pp "github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

// The disclosed credential, not its claims, tells a residence permit apart.
func TestDisclosureDocumentKind(t *testing.T) {
	for credential, want := range map[string]string{
		"pbdf-staging.pbdf.passport":        flow.DocumentKindPassport,
		"pbdf-staging.pbdf.idcard":          flow.DocumentKindIdentityCard,
		"pbdf-staging.pbdf.residencepermit": flow.DocumentKindResidencePermit,
		"pbdf-staging.sidn-pbdf.email":      "",
	} {
		if got := documentFromDisclosure(disclosureInfo{Credential: credential}).Kind; got != want {
			t.Errorf("documentFromDisclosure(%s).Kind = %q, want %q", credential, got, want)
		}
	}
}

// The issuing state is the document's "country", or a driving licence's
// "issuingMemberState", so a flow restricted to a country accepts either.
func TestDisclosureIssuingState(t *testing.T) {
	fd := &flow.FlowDefinition{AcceptedIssuingCountries: []string{"NLD"}}
	for credential, claim := range map[string]string{
		"pbdf.pbdf.passport": "country", "pbdf.pbdf.drivinglicence": "issuingMemberState",
	} {
		doc := documentFromDisclosure(disclosureInfo{Credential: credential, Attributes: map[string]string{claim: "NLD"}})
		if doc.IssuingState != "NLD" {
			t.Errorf("%s: issuing state = %q, want NLD", credential, doc.IssuingState)
		}
		if failed, code := disclosureComplianceFailure(fd, doc, time.Now()); failed {
			t.Errorf("%s: refused with %s, want accepted", credential, code)
		}
	}
}

// The BRP and the Yivi document credentials disclose DD-MM-YYYY; the result
// gives every date as YYYY-MM-DD, whatever the source.
func TestDisclosureDatesAreISO(t *testing.T) {
	for raw, want := range map[string]string{
		"24-10-2001": "2001-10-24",
		"2001-10-24": "2001-10-24",
		"":           "",
		"oct 2001":   "oct 2001",
	} {
		doc := documentFromDisclosure(disclosureInfo{Attributes: map[string]string{"dateOfBirth": raw, "dateOfExpiry": raw}})
		if doc.DateOfBirth != want || doc.DateOfExpiry != want {
			t.Errorf("dates disclosed as %q = %q and %q, want %q", raw, doc.DateOfBirth, doc.DateOfExpiry, want)
		}
	}
}

// A Yivi credential says whether its issuer ran the chip-copy check: a yes
// shows as a passed check, a no (a chip without one) as not performed. The
// chip's signature shows as checked either way: the issuer issues nothing
// without it.
func TestYiviDisclosureShowsTheChipCheck(t *testing.T) {
	fd := flow.FlowDefinition{
		ID: "flow", Version: 1, Name: "Chip",
		Steps:          []flow.Step{flow.StepDocumentCapture, flow.StepNFCRead},
		RequiredChecks: []flow.Check{flow.CheckNFCPassiveAuth, flow.CheckNFCChipAuth},
	}
	for answer, want := range map[string]string{"Yes": pp.CheckValid, "No": pp.CheckNotPerformed} {
		sess := session.Session{
			ID: "ps_" + answer, TenantID: "org", Token: "tok", Status: session.StatusCreated,
			Method: session.MethodBiometricBoundLogin, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
		}
		s, _ := documentPhotoServer(sess, fd)
		ref := pp.Reference{Credential: "pbdf-staging.pbdf.passport", Attributes: map[string]string{
			"firstName": "Anna", "lastName": "Jansen", "activeAuthentication": answer,
		}}
		if disclosure, err := s.SubmitReference(context.Background(), pp.Tenant{ID: "org"}, sess.ID, sess.Token, ref); err != nil || !disclosure.OK {
			t.Fatalf("%s: disclosure = %+v, %v, want OK", answer, disclosure, err)
		}
		id, err := s.SessionIdentity(context.Background(), pp.Tenant{ID: "org"}, sess.ID, sess.Token)
		if err != nil || id.Evidence == nil {
			t.Fatalf("%s: identity = %+v, %v", answer, id, err)
		}
		if id.Evidence.ActiveAuth != want {
			t.Errorf("activeAuthentication %s: chip check = %s, want %s", answer, id.Evidence.ActiveAuth, want)
		}
		if id.Evidence.PassiveAuth != pp.CheckValid {
			t.Errorf("activeAuthentication %s: chip signature = %s, want %s", answer, id.Evidence.PassiveAuth, pp.CheckValid)
		}
	}
}

// A flow that asks no document details still knows which document a Yivi
// session shared: the result names its kind and shows the chip check asked.
func TestYiviDisclosureWithoutDetailsKeepsTheDocumentKind(t *testing.T) {
	fd := flow.FlowDefinition{
		ID: "flow", Version: 1, Name: "Chip checks", Steps: []flow.Step{flow.StepDocumentCapture, flow.StepNFCRead},
		RequestedAttributes:   []string{attrChipChecks},
		AcceptedDocumentTypes: []string{flow.DocumentKindPassport, flow.DocumentKindPersonalData},
		RequiredChecks:        []flow.Check{flow.CheckNFCPassiveAuth, flow.CheckNFCChipAuth},
	}
	sess := session.Session{
		ID: "ps_kind", TenantID: "org", Token: "tok", Status: session.StatusCreated,
		Method: session.MethodBiometricBoundLogin, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
		RequestedAttributes: fd.RequestedAttributes,
	}
	s, _ := documentPhotoServer(sess, fd)
	ref := pp.Reference{Credential: "pbdf-staging.pbdf.passport", Attributes: map[string]string{
		"firstName": "Anna", "lastName": "Jansen", "activeAuthentication": "Yes", "dateOfExpiry": "2099-01-01",
	}}
	if disclosure, err := s.SubmitReference(context.Background(), pp.Tenant{ID: "org"}, sess.ID, sess.Token, ref); err != nil || !disclosure.OK {
		t.Fatalf("disclosure = %+v, %v, want OK", disclosure, err)
	}
	id, err := s.SessionIdentity(context.Background(), pp.Tenant{ID: "org"}, sess.ID, sess.Token)
	if err != nil || id.Evidence == nil || id.Asked == nil {
		t.Fatalf("identity = %+v, %v", id, err)
	}
	if id.Evidence.DocumentKind != flow.DocumentKindPassport {
		t.Errorf("document kind = %q, want passport", id.Evidence.DocumentKind)
	}
	if !id.Asked.ChipChecks || id.Asked.DutchNationality || id.Asked.BSN {
		t.Errorf("asked = %+v, want the chip checks and nothing only BRP data has", *id.Asked)
	}
	if id.GivenName != "" {
		t.Errorf("name = %q, want none: the flow asks no details", id.GivenName)
	}
}

// A driving licence has no nationality, whichever way it was read.
func TestLicenceIsNotAskedNationality(t *testing.T) {
	chip := flow.FlowDefinition{Steps: []flow.Step{flow.StepDocumentCapture, flow.StepNFCRead}, RequestedAttributes: []string{attrDocument}}
	photo := flow.FlowDefinition{Steps: []flow.Step{flow.StepDocumentPhoto}, RequestedAttributes: []string{attrDocument}}
	for name, tc := range map[string]struct {
		fd     flow.FlowDefinition
		method session.Method
	}{
		"idem":    {chip, session.MethodNFCPassport},
		"browser": {photo, session.MethodBrowser},
	} {
		sess := session.Session{Method: tc.method, RequestedAttributes: tc.fd.RequestedAttributes}
		if askedOf(tc.fd, sess, flow.DocumentTypeDrivingLicence).Nationality {
			t.Errorf("%s: a driving licence is asked its nationality", name)
		}
		if !askedOf(tc.fd, sess, flow.DocumentKindPassport).Nationality || !askedOf(tc.fd, sess, "").Nationality {
			t.Errorf("%s: a passport, or a document not read yet, is not asked its nationality", name)
		}
	}
}

// A Yivi document credential reaches substantial when it shows what an Idem
// session checks itself: issued once its issuer ran the face check, chip not a
// copy, an expiry date. Personal data reaches it on the DigiD level it was
// loaded with (Substantieel or Hoog). Anything short of that is low.
func TestYiviAssurance(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	checked := yiviFaceCheckSince.Add(24 * time.Hour)
	full := map[string]string{"activeAuthentication": "Yes", "dateOfExpiry": "01-01-2030"}
	without := func(key string) map[string]string {
		attrs := map[string]string{"activeAuthentication": "Yes", "dateOfExpiry": "01-01-2030"}
		delete(attrs, key)
		return attrs
	}
	for name, tc := range map[string]struct {
		credential string
		attrs      map[string]string
		issuedAt   time.Time
		want       flow.AssuranceLevel
	}{
		"passport, all checks":         {"pbdf.pbdf.passport", full, checked, flow.AssuranceLevelSubstantial},
		"id card, all checks":          {"pbdf.pbdf.idcard", full, checked, flow.AssuranceLevelSubstantial},
		"residence permit, all checks": {"pbdf.pbdf.residencepermit", full, checked, flow.AssuranceLevelSubstantial},
		"issued the day it started":    {"pbdf.pbdf.passport", full, yiviFaceCheckSince, flow.AssuranceLevelSubstantial},
		"issued before the face check": {"pbdf.pbdf.passport", full, yiviFaceCheckSince.Add(-time.Hour), flow.AssuranceLevelLow},
		"issue date unknown":           {"pbdf.pbdf.passport", full, time.Time{}, flow.AssuranceLevelLow},
		// The deploy that switched the face check on ended at 09:08 UTC.
		"issued that morning, before the deploy": {"pbdf.pbdf.passport", full, time.Date(2026, time.August, 24, 9, 0, 0, 0, time.UTC), flow.AssuranceLevelLow},
		"issuer's clock seconds ahead of ours":   {"pbdf.pbdf.passport", full, now.Add(30 * time.Second), flow.AssuranceLevelSubstantial},
		"issued an hour from now":                {"pbdf.pbdf.passport", full, now.Add(time.Hour), flow.AssuranceLevelLow},
		"chip check no":                          {"pbdf.pbdf.passport", map[string]string{"activeAuthentication": "No", "dateOfExpiry": "01-01-2030"}, checked, flow.AssuranceLevelLow},
		"chip check not shared":                  {"pbdf.pbdf.passport", without("activeAuthentication"), checked, flow.AssuranceLevelLow},
		"expiry not shared":                      {"pbdf.pbdf.passport", without("dateOfExpiry"), checked, flow.AssuranceLevelLow},
		"driving licence, all checks":            {"pbdf.pbdf.drivinglicence", full, checked, flow.AssuranceLevelSubstantial},
		"personal data":                          {"pbdf.gemeente.personalData", full, checked, flow.AssuranceLevelLow},
		"personal data, DigiD Substantieel":      {"pbdf.gemeente.personalData", map[string]string{"digidlevel": "Substantieel"}, time.Time{}, flow.AssuranceLevelSubstantial},
		"personal data, DigiD Hoog":              {"pbdf.gemeente.personalData", map[string]string{"digidlevel": "Hoog"}, time.Time{}, flow.AssuranceLevelSubstantial},
		"personal data, DigiD Midden":            {"pbdf.gemeente.personalData", map[string]string{"digidlevel": "Midden"}, time.Time{}, flow.AssuranceLevelLow},
		"personal data, an old number":           {"pbdf.gemeente.personalData", map[string]string{"digidlevel": "25"}, time.Time{}, flow.AssuranceLevelLow},
	} {
		info := disclosureInfo{Credential: tc.credential, Attributes: tc.attrs}
		got := yiviAssurance(info, documentFromDisclosure(info), tc.issuedAt, now)
		if got.EIDASLevel != tc.want || got.Level != "" {
			t.Errorf("%s: assurance = %+v, want eIDAS %s and no tier", name, got, tc.want)
		}
	}
}

// A Yivi share on a substantial flow reports the level its credential shows:
// a passport substantial once issued with the face check, low before it; the
// personal data substantial when loaded with DigiD Substantieel, low with
// Midden.
func TestYiviDisclosureReportsItsLevel(t *testing.T) {
	fd := flow.FlowDefinition{
		ID: "flow", Version: 1, Name: "Substantial",
		Steps:                  []flow.Step{flow.StepDocumentCapture, flow.StepNFCRead, flow.StepFaceVerification},
		RequiredChecks:         []flow.Check{flow.CheckNFCPassiveAuth, flow.CheckNFCChipAuth, flow.CheckFaceMatch, flow.CheckFaceLiveness},
		RequiredAssuranceLevel: flow.AssuranceLevelSubstantial,
	}
	passport := func(issuedAt time.Time) pp.Reference {
		return pp.Reference{Credential: "pbdf-staging.pbdf.passport", IssuedAt: issuedAt, Attributes: map[string]string{
			"firstName": "Anna", "lastName": "Jansen", "activeAuthentication": "Yes", "dateOfExpiry": "01-01-2099",
		}}
	}
	brp := func(digidLevel string) pp.Reference {
		return pp.Reference{Credential: "pbdf.gemeente.personalData", Attributes: map[string]string{
			"firstName": "Anna", "lastName": "Jansen", "dateOfBirth": "1990-04-12", "digidlevel": digidLevel,
		}}
	}
	for name, tc := range map[string]struct {
		ref  pp.Reference
		want flow.AssuranceLevel
	}{
		"passport issued with the face check":   {passport(yiviFaceCheckSince.Add(24 * time.Hour)), flow.AssuranceLevelSubstantial},
		"passport issued before the face check": {passport(yiviFaceCheckSince.Add(-24 * time.Hour)), flow.AssuranceLevelLow},
		"personal data, DigiD Substantieel":     {brp("Substantieel"), flow.AssuranceLevelSubstantial},
		"personal data, DigiD Midden":           {brp("Midden"), flow.AssuranceLevelLow},
	} {
		sess := session.Session{
			ID: "ps_level", TenantID: "org", Token: "tok", Status: session.StatusCreated,
			Method: session.MethodBiometricBoundLogin, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
		}
		s, _ := documentPhotoServer(sess, fd)
		ref := tc.ref
		if disclosure, err := s.SubmitReference(context.Background(), pp.Tenant{ID: "org"}, sess.ID, sess.Token, ref); err != nil || !disclosure.OK {
			t.Fatalf("%s: disclosure = %+v, %v, want OK", name, disclosure, err)
		}
		res, err := s.SessionStatus(context.Background(), pp.Tenant{ID: "org"}, sess.ID, sess.Token)
		if err != nil || res.EIDASLevel != string(tc.want) {
			t.Errorf("%s: eIDAS level = %q, %v; want %s", name, res.EIDASLevel, err, tc.want)
		}
	}
}

// The Yivi method serves a flow up to substantial, which a document credential
// can reach (yiviAssurance); the session itself is held to the level.
func TestYiviFitsUpToSubstantial(t *testing.T) {
	for level, fits := range map[flow.AssuranceLevel]bool{
		"": true, flow.AssuranceLevelLow: true, flow.AssuranceLevelSubstantial: true, flow.AssuranceLevelHigh: false,
	} {
		if err := yiviFits(&flow.FlowDefinition{RequiredAssuranceLevel: level}); (err == nil) != fits {
			t.Errorf("required %q: yiviFits = %v, want fits %v", level, err, fits)
		}
	}
}

// A Yivi document past its expiry date is rejected; one still valid passes.
func TestYiviDisclosureRefusesAnExpiredDocument(t *testing.T) {
	fd := flow.FlowDefinition{ID: "flow", Version: 1, Name: "Chip", Steps: []flow.Step{flow.StepDocumentCapture, flow.StepNFCRead}}
	for expiry, want := range map[string]session.Status{"01-01-2020": session.StatusRejected, "01-01-2099": session.StatusApproved} {
		sess := session.Session{
			ID: "ps_" + expiry, TenantID: "org", Token: "tok", Status: session.StatusCreated,
			Method: session.MethodBiometricBoundLogin, Flow: "flow", FlowVersion: 1, ExpiresAt: time.Now().Add(time.Hour),
		}
		s, store := documentPhotoServer(sess, fd)
		ref := pp.Reference{Credential: "pbdf-staging.pbdf.passport", Attributes: map[string]string{
			"firstName": "Anna", "lastName": "Jansen", "dateOfExpiry": expiry,
		}}
		if _, err := s.SubmitReference(context.Background(), pp.Tenant{ID: "org"}, sess.ID, sess.Token, ref); err != nil {
			t.Fatalf("%s: SubmitReference = %v", expiry, err)
		}
		decided, _ := store.Get("org", sess.ID)
		if decided.Status != want || (want == session.StatusRejected && decided.ErrorCode != errCodeDocExpired) {
			t.Errorf("expiry %s: status %s, error %q; want %s", expiry, decided.Status, decided.ErrorCode, want)
		}
	}
}

// A session stored before its disclosed dates were made YYYY-MM-DD reads
// them as YYYY-MM-DD too.
func TestStoredDisclosureDatesReadAsISO(t *testing.T) {
	sess := session.Session{
		ID: "old", TenantID: "org", Token: "tok-old", Status: session.StatusApproved,
		Result: map[string]any{"assurance": map[string]any{}, "document": documentInfo{DateOfBirth: "24-10-2001", DateOfExpiry: "19-11-2029"}},
	}
	s := &Server{sessions: newMemSessions(sess)}
	id, err := s.SessionIdentity(context.Background(), pp.Tenant{ID: "org"}, sess.ID, sess.Token)
	if err != nil {
		t.Fatal(err)
	}
	if id.BirthDate != "2001-10-24" || id.Evidence == nil || id.Evidence.ExpiryDate != "2029-11-19" {
		t.Errorf("birth date %q, evidence %+v; want both dates as YYYY-MM-DD", id.BirthDate, id.Evidence)
	}
}
