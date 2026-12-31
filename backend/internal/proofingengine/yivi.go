package proofingengine

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/diploma"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/flow"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/images"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/privacy"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/session"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

// The Yivi method: the wallet verifies the subject's OpenID4VP disclosure of a
// passport or ID-card credential and hands the engine its claims, with the
// photo only when the flow keeps it (SubmitReference). The disclosure decides
// the session: the Yivi app vouches for its holder, so no face check runs
// here. The session reaches eIDAS substantial when the credential shows its
// issuer's chip and face checks, else low (yiviAssurance).

// eventDisclosureReceived marks the engine accepting a disclosure as reference.
const eventDisclosureReceived = "proofing.disclosure.received"

// Limits and names of a Yivi-method disclosure.
const (
	yiviPhotoAttribute      = "photo"      // the passport/idcard credentials' photo claim
	attrDisclosedAttributes = "attributes" // requestedAttributes key releasing the disclosed values
	// yiviActiveAuthenticationClaim is a document credential's Yes or No: did
	// its issuer run the chip-copy check.
	yiviActiveAuthenticationClaim = "activeAuthentication"
	// yiviDigidLevelClaim is the personal data's DigiD level: Basis, Midden,
	// Substantieel or Hoog.
	yiviDigidLevelClaim       = "digidlevel"
	activeAuthMethod          = "active_authentication"
	maxDisclosedPhotoBytes    = 4 << 20 // a passport photo is tens of kB
	referenceSourceOpenID4VP  = "openid4vp"
	maxReferenceAttributes    = 20
	maxReferenceAttrKeyLen    = 40
	maxReferenceAttrValueLen  = 200
	maxReferenceCredentialLen = 200
)

// Codes SubmitReference refuses a disclosure with: the flow restricts the
// document type, issuing country or expiry and the disclosure does not show
// it complies, the flow checks the age and the disclosure does not answer
// it, or the face checked in the document scan did not verify the person.
const (
	disclosureCodeDocumentRefused = "document_not_accepted"
	disclosureCodeAgeNotDisclosed = "age_not_disclosed"
	disclosureCodeFaceNotVerified = "face_not_verified"
)

// disclosureInfo is the result's "disclosure": where the photo and claims came from.
type disclosureInfo struct {
	Source         string            `json:"source"`
	Credential     string            `json:"credential,omitempty"`
	Issuer         string            `json:"issuer,omitempty"`
	PhotoAttribute string            `json:"photoAttribute,omitempty"`
	ProofStatus    string            `json:"proofStatus,omitempty"`
	Attributes     map[string]string `json:"attributes,omitempty"`
	AttributeIDs   []string          `json:"attributeIds,omitempty"`
}

// boundLoginSession checks that sess is a Yivi-method session that can still take part.
func boundLoginSession(sess session.Session) error {
	if sess.Method != session.MethodBiometricBoundLogin {
		return &proofingprovider.RejectedError{Status: http.StatusConflict, Message: "not a Yivi-method session"}
	}
	if sess.Status == session.StatusExpired {
		return &proofingprovider.RejectedError{Status: http.StatusGone, Message: "session expired"}
	}
	if sess.Status.Terminal() {
		return &proofingprovider.RejectedError{Status: http.StatusConflict, Message: "session already finished (" + string(sess.Status) + ")"}
	}
	return nil
}

// acceptReference decides sess from its disclosure ref: approved with the
// result, or rejected when the document does not comply with the flow.
func (s *Server) acceptReference(ctx context.Context, sess session.Session, ref proofingprovider.Reference) (proofingprovider.YiviDisclosure, error) {
	if err := boundLoginSession(sess); err != nil {
		return proofingprovider.YiviDisclosure{}, err
	}

	credential, err := referenceCredential(ref)
	if err != nil {
		return proofingprovider.YiviDisclosure{}, err
	}

	info := referenceDisclosureInfo(credential, ref.Attributes)
	fd, err := s.resolveSessionFlow(ctx, sess)
	if err != nil {
		return proofingprovider.YiviDisclosure{}, fmt.Errorf("proofingengine: accept reference: %w", err)
	}
	var ageOver *ageOverInfo
	if asksAge(fd) {
		ageOver = disclosedAgeOver(info.Attributes, fd.AgeOver)
		withholdDisclosedBirthDate(&info)
	}

	bsnPolicy, redaction := effectivePrivacyPolicy(fd)
	doc, checksDocument := disclosedDocument(sess, info, bsnPolicy, time.Now())
	withholdDisclosedBSN(&info, bsnPolicy)
	docRedaction := redaction
	docRedaction.BlurBSN = coversDocumentBSN(redaction, flow.IssuingStateCode(doc.IssuingState))

	details := map[string]any{detailStage: "disclosure", "credential": info.Credential}
	if failed, errorCode := disclosureComplianceFailure(fd, doc, time.Now()); checksDocument && failed {
		details[detailReason] = disclosureCodeDocumentRefused
		s.boundLoginFinish(sess, session.StatusRejected, errorCode, nil, details, docRedaction)
		return proofingprovider.YiviDisclosure{OK: false, Code: disclosureCodeDocumentRefused}, nil
	}
	if asksAge(fd) && ageOver == nil {
		details[detailReason] = disclosureCodeAgeNotDisclosed
		s.boundLoginFinish(sess, session.StatusRejected, errCodeAgeNotDisclosed, nil, details, docRedaction)
		return proofingprovider.YiviDisclosure{OK: false, Code: disclosureCodeAgeNotDisclosed}, nil
	}
	decided, doubts, err := s.decideByDocumentPhoto(sess, fd, info, doc, details, docRedaction)
	switch {
	case err != nil:
		return proofingprovider.YiviDisclosure{}, err
	case decided == session.StatusRejected:
		return proofingprovider.YiviDisclosure{OK: false, Code: disclosureCodeDocumentRefused}, nil
	}

	// A face checked in the document scan is this session's face step too: it
	// must have verified the person, as on the other paths, and its selfie and
	// verdicts go in the result.
	selfie, biometrics := faceStepEvidence(sess.Steps.Selfie)
	if failed, code := scannedFaceFailure(fd, biometrics); failed {
		details[detailReason] = disclosureCodeFaceNotVerified
		s.boundLoginFinish(sess, session.StatusRejected, code, nil, details, docRedaction)
		return proofingprovider.YiviDisclosure{OK: false, Code: disclosureCodeFaceNotVerified}, nil
	}

	if sess.ReviewReasons = withFlowRule(doubts, fd); len(sess.ReviewReasons) > 0 {
		decided = session.StatusNeedsReview
		details[detailReason] = sess.ReviewReasons[0].Code
		sess.HolderDiffs = holderDiffs(sess, info)
	}

	result := buildBoundLoginResult(sess, info, doc, s.disclosedPhoto(sess, ref.Photo, redaction), ageOver)
	result["assurance"] = yiviAssurance(info, doc, ref.IssuedAt, time.Now())
	addDisclosedChipCheck(result, sess, info)
	addDocumentPhoto(result, sess, docRedaction)
	addDocumentCheck(result, sess)
	addSelfie(result, sess, selfie, redaction)
	addBiometrics(result, sess, biometrics)
	addFaceCheck(result, sess)

	if sess.Status == session.StatusCreated {
		opened := sess
		opened.Status = session.StatusOpened
		s.auditProofing(opened, eventSessionOpened, nil)
	}
	s.auditProofing(sess, eventDisclosureReceived, map[string]any{"credential": info.Credential})
	if _, ok := s.boundLoginFinish(sess, decided, "", result, details, docRedaction); !ok {
		return proofingprovider.YiviDisclosure{}, fmt.Errorf("proofingengine: accept reference: session %s not decided", sess.ID)
	}
	return proofingprovider.YiviDisclosure{OK: true}, nil
}

// referenceCredential is ref's credential, trimmed; a blank or oversized one,
// or too many attributes, is refused.
func referenceCredential(ref proofingprovider.Reference) (string, error) {
	credential := strings.TrimSpace(ref.Credential)
	if credential == "" || len(credential) > maxReferenceCredentialLen {
		return "", &proofingprovider.RejectedError{Status: http.StatusBadRequest, Message: "credential is required"}
	}
	if len(ref.Attributes) > maxReferenceAttributes {
		return "", &proofingprovider.RejectedError{Status: http.StatusBadRequest, Message: "too many attributes"}
	}
	return credential, nil
}

// addBiometrics releases the face step's biometrics in result, when asked.
func addBiometrics(result map[string]any, sess session.Session, biometrics *biometricsInfo) {
	if biometrics != nil && attrRequested(sess, attrBiometrics) {
		result["biometrics"] = biometrics
	}
}

// referenceDisclosureInfo is the disclosure of credential's attributes, minus
// the photo and any blank or oversized one.
func referenceDisclosureInfo(credential string, attributes map[string]string) disclosureInfo {
	info := disclosureInfo{
		Source: referenceSourceOpenID4VP, Credential: credential,
		PhotoAttribute: credential + "." + yiviPhotoAttribute, Attributes: map[string]string{},
	}
	if parts := strings.Split(credential, "."); len(parts) == 3 {
		info.Issuer = parts[0] + "." + parts[1]
	}
	for k, v := range attributes {
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if k == "" || v == "" || k == yiviPhotoAttribute || len(k) > maxReferenceAttrKeyLen || len(v) > maxReferenceAttrValueLen {
			continue
		}
		info.Attributes[k] = v
		info.AttributeIDs = append(info.AttributeIDs, credential+"."+k)
	}
	return info
}

// scannedFaceFailure is faceStepFailure for the face the document scan
// checked, with its biometrics; no failure when it checked none.
func scannedFaceFailure(fd *flow.FlowDefinition, biometrics *biometricsInfo) (bool, string) {
	if biometrics == nil {
		return false, ""
	}
	return faceStepFailure(fd, appResultRequest{Biometrics: biometrics}, nil)
}

// decideByDocumentPhoto checks the disclosed document doc against the
// browser's document photo: an error while the photo is not in yet, rejected
// (sess is decided so) when the scanned document is refused or its holder is
// not doc's (scannedHolderOf) or, for personal data, not the registered
// person (personalDataMatch), else approved, with every doubt that sends it to
// a reviewer (a doubtful scan, a holder that could not be compared). The holder, not the document number, binds the
// two: the disclosure carries no number, and a holder may photograph another
// document of theirs than the one in the Yivi app.
func (s *Server) decideByDocumentPhoto(sess session.Session, fd *flow.FlowDefinition, info disclosureInfo, doc documentInfo, details map[string]any, docRedaction privacy.RedactionPolicy) (session.Status, []session.ReviewReason, error) {
	if fd != nil && slices.Contains(fd.Steps, flow.StepDocumentPhoto) && sess.Steps.DocumentPhoto == nil {
		return "", nil, &proofingprovider.RejectedError{
			Status: http.StatusConflict, Code: proofingprovider.CodeDocumentPhotoMissing,
			Message: "the document photo is taken in the browser and has not come in yet",
		}
	}
	scanCode, doubts := documentPhotoOutcome(sess, "")
	if scanCode == "" && disclosesPersonalData(info) {
		var holder []session.ReviewReason
		scanCode, holder = personalDataMatch(sess, info)
		doubts = append(doubts, holder...)
	} else if p := sess.Steps.DocumentPhoto; scanCode == "" && p != nil && p.Check != nil {
		same, uncompared := scannedHolderOf(doc, *p.Check)
		switch {
		case !same:
			scanCode = errCodeDocMismatch
		case len(uncompared) > 0:
			doubts = append(doubts, session.ReviewReason{
				Code: reasonDocumentHolderUnread, Fields: uncompared, ComparedWith: comparedDocument,
			})
		}
	}
	if scanCode != "" {
		details[detailReason] = disclosureCodeDocumentRefused
		s.boundLoginFinish(sess, session.StatusRejected, scanCode, nil, details, docRedaction)
		return session.StatusRejected, nil, nil
	}
	return session.StatusApproved, doubts, nil
}

// scannedHolderOf compares the holder of the disclosed document doc with the
// one the scan read: the same full name (diploma.SameName), and the same date
// of birth when both carry one. An age check withholds the date on both
// sides, so the name alone decides there. A field that was not read, or that
// differs where the scan doubts it, is in uncompared; any other difference is
// another person.
func scannedHolderOf(doc documentInfo, check session.DocumentCheck) (same bool, uncompared []string) {
	scanned := check.Document
	if same, uncompared = scannedNamesOf(doc, check); !same {
		return false, nil
	}
	if doc.DateOfBirth == "" || scanned.DateOfBirth == "" {
		return true, uncompared
	}
	disclosed, errDisclosed := diploma.ParseDate(doc.DateOfBirth)
	read, errRead := diploma.ParseDate(scanned.DateOfBirth)
	if errDisclosed == nil && errRead == nil {
		if disclosed.Equal(read) {
			return true, uncompared
		}
		if !scanDoubts(check, fieldDateOfBirth) {
			return false, nil
		}
	}
	return true, append(uncompared, fieldDateOfBirth)
}

// scannedNamesOf is scannedHolderOf for the name: the surname and the given
// names each on their own, unless the full names are the same.
func scannedNamesOf(doc documentInfo, check session.DocumentCheck) (same bool, uncompared []string) {
	scanned := check.Document
	unread := func(disclosed, read string) bool {
		return strings.TrimSpace(disclosed) == "" || strings.TrimSpace(read) == ""
	}
	if !unread(doc.LastName, scanned.Surname) && diploma.SameName(doc.FirstName+" "+doc.LastName, scanned.GivenNames+" "+scanned.Surname) {
		return true, nil
	}
	for _, name := range []struct{ field, disclosed, read string }{
		{fieldSurname, doc.LastName, scanned.Surname},
		{fieldGivenNames, doc.FirstName, scanned.GivenNames},
	} {
		switch {
		case !unread(name.disclosed, name.read) && diploma.SameName(name.disclosed, name.read):
		case unread(name.disclosed, name.read), scanDoubts(check, name.field), scanDoubts(check, fieldFullName):
			uncompared = append(uncompared, name.field)
		default:
			return false, nil
		}
	}
	return true, uncompared
}

// scanDoubts is whether the scan found its own reading of field invalid, or
// read it differently in the MRZ and the printed text.
func scanDoubts(check session.DocumentCheck, field string) bool {
	return slices.Contains(check.FieldsInvalid, field) || slices.Contains(check.ZonesMismatch, field)
}

// disclosedPhoto is the disclosed photo as the result releases it: only when
// the flow keeps the face photos and asks for one, as in buildResult. A photo
// that cannot be read is left out.
func (s *Server) disclosedPhoto(sess session.Session, photo string, redaction privacy.RedactionPolicy) *photoInfo {
	if strings.TrimSpace(photo) == "" || !redaction.KeepFacePhotos || !attrRequested(sess, attrDG2, attrFaceImage) {
		return nil
	}
	raw, mime, err := decodeImageBase64(photo, defaultImageMime)
	if err != nil || len(raw) > maxDisclosedPhotoBytes {
		slog.Warn("identity proofing: could not read the disclosed photo; leaving it out", slog.String("session_id", sess.ID))
		return nil
	}
	image := base64.StdEncoding.EncodeToString(raw)
	// A chip-derived photo may be JPEG2000, which browsers need as PNG.
	if converted, convertedMime, err := images.ToDisplayablePNG(image, mime); err == nil && converted != "" {
		image, mime = converted, convertedMime
	}
	return &photoInfo{ImageBase64: image, MimeType: mime}
}

// disclosureComplianceFailure is flowComplianceFailure for a disclosed
// document: a flow restricting the type or issuing country refuses one that
// does not show it, and a disclosed expiry in the past is refused.
func disclosureComplianceFailure(fd *flow.FlowDefinition, doc documentInfo, now time.Time) (failed bool, errorCode string) {
	if fd == nil {
		return false, ""
	}
	if !fd.AcceptsDocumentType(doc.Type, doc.Kind) {
		return true, errCodeDocTypeRefused
	}
	if len(fd.AcceptedIssuingCountries) > 0 &&
		(doc.IssuingState == "" || !slices.Contains(fd.AcceptedIssuingCountries, flow.IssuingStateCode(doc.IssuingState))) {
		return true, errCodeCountryRefused
	}
	if expiry, ok := disclosedDate(doc.DateOfExpiry); ok && expiry.Before(now.UTC().Truncate(day)) {
		return true, errCodeDocExpired
	}
	return false, ""
}

// disclosedDateLayouts are the date formats a disclosed credential uses.
var disclosedDateLayouts = []string{time.DateOnly, "02-01-2006"}

// disclosedDate parses a disclosed date; ok is false when absent or in no
// known format, the credential's own validity then standing for it.
func disclosedDate(raw string) (time.Time, bool) {
	for _, layout := range disclosedDateLayouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// boundLoginAssurance is an approved Yivi-method session's assurance: the Yivi
// app vouches for the holder, with no chip check and no face check here,
// which is eIDAS low. It is not scored on the tier ladder, which needs checks
// this method does not run.
func boundLoginAssurance() assuranceInfo {
	return assuranceInfo{EIDASLevel: flow.AssuranceLevelLow}
}

// yiviFaceCheckSince is when the Yivi passport issuer began refusing to issue
// without a passed face check: the end of the prod deploy of go-passport-issuer
// 2.0.1 with Regula (go-passport-issuer-ops c2fca6a, run ended 09:08 UTC). The
// credential does not say it ran (YIV-458), so its issue date stands in for
// that.
var yiviFaceCheckSince = time.Date(2026, time.August, 24, 9, 9, 0, 0, time.UTC)

// yiviIssuedAtSkew is how far the issuer's clock may run ahead of ours: the
// Yivi app can add a document and share it seconds later.
const yiviIssuedAtSkew = time.Minute

// yiviSubstantialKinds are the document credentials whose issuer checks the
// chip and the face before issuing.
var yiviSubstantialKinds = []string{
	flow.DocumentKindPassport, flow.DocumentKindIdentityCard, flow.DocumentKindResidencePermit, flow.DocumentTypeDrivingLicence,
}

// yiviSubstantialDigidLevels are the DigiD levels notified at eIDAS
// substantial or high. Basis and Midden are low.
var yiviSubstantialDigidLevels = []string{"substantieel", "hoog"}

// yiviAssurance is an approved Yivi-method session's assurance. A document
// credential shows the checks an Idem session runs itself: issued once its
// issuer ran the face check (issuedAt), the chip proven not a copy, and an
// expiry date, which acceptReference has already refused when past. The
// personal data was loaded with DigiD, whose level carries over when it is
// substantial or high (2015/1502 annex 2.1.2, substantial point 4). That is
// substantial; anything less is low (boundLoginAssurance).
func yiviAssurance(info disclosureInfo, doc documentInfo, issuedAt, now time.Time) assuranceInfo {
	if disclosesPersonalData(info) {
		if slices.Contains(yiviSubstantialDigidLevels, strings.ToLower(strings.TrimSpace(info.Attributes[yiviDigidLevelClaim]))) {
			return assuranceInfo{EIDASLevel: flow.AssuranceLevelSubstantial}
		}
		return boundLoginAssurance()
	}
	_, hasExpiry := disclosedDate(doc.DateOfExpiry)
	if !slices.Contains(yiviSubstantialKinds, doc.Kind) || !hasExpiry ||
		!strings.EqualFold(info.Attributes[yiviActiveAuthenticationClaim], "yes") ||
		issuedAt.IsZero() || issuedAt.Before(yiviFaceCheckSince) || issuedAt.After(now.Add(yiviIssuedAtSkew)) {
		return boundLoginAssurance()
	}
	return assuranceInfo{EIDASLevel: flow.AssuranceLevelSubstantial}
}

// buildBoundLoginResult is the released result, gated by requestedAttributes:
// the session's document (disclosedDocument) and the disclosed claims, the age answer, and photo when the flow
// keeps it (disclosedPhoto).
func buildBoundLoginResult(sess session.Session, info disclosureInfo, doc documentInfo, photo *photoInfo, ageOver *ageOverInfo) map[string]any {
	result := map[string]any{}
	if attrRequested(sess, attrDisclosedAttributes, attrDocument) {
		result["document"] = doc
	} else {
		info.Attributes = nil
	}
	result["disclosure"] = info
	if ageOver != nil && attrRequested(sess, attrAgeOver) {
		result["ageOver"] = ageOver
	}
	if photo != nil {
		result["photo"] = photo
	}
	result["assurance"] = boundLoginAssurance()
	return result
}

// addDisclosedChipCheck adds the document credential's chip checks to result
// as chip_checks, when its chip-copy check is shared and they are released.
// These are its issuer's checks, not run here: the issuer issues nothing
// unless the chip's signature verifies against its master list, and refuses a
// chip that has the copy check and fails it, so a no is a chip without one.
func addDisclosedChipCheck(result map[string]any, sess session.Session, info disclosureInfo) {
	ran, ok := info.Attributes[yiviActiveAuthenticationClaim]
	if !ok || !attrRequested(sess, attrChipChecks) {
		return
	}
	verified := true
	attempted := strings.EqualFold(ran, "yes")
	aa := &activeAuthInfo{Attempted: &attempted, Method: activeAuthMethod}
	if attempted {
		aa.Passed = &attempted
	}
	result["chipChecks"] = chipChecksInfo{
		PassiveAuthentication: &passiveAuthInfo{SODSignatureValid: &verified, DataGroupHashesValid: &verified, CSCATrustChainValid: &verified},
		ActiveAuthentication:  aa,
	}
}

// addDocumentPhoto adds the browser's document photo to result as buildResult
// releases it: only when asked, with the BSN covered under docRedaction.
func addDocumentPhoto(result map[string]any, sess session.Session, docRedaction privacy.RedactionPolicy) {
	p := sess.Steps.DocumentPhoto
	if p == nil || !attrRequested(sess, attrDocumentImage) {
		return
	}
	if img := releasedDocumentImage(sess, documentImageFromSide(&p.Front), docRedaction); img != nil {
		result["documentImage"] = img
	}
	if img := releasedDocumentImage(sess, documentImageFromSide(p.Back), docRedaction); img != nil {
		result["documentImageBack"] = img
	}
}

// boundLoginFinish settles sess as to (stepping through opened and
// in_progress), stores result and error code, and reports it. The stored
// evidence takes docRedaction (heldForReview) in the same write: the BSN
// covered in the document photo, and the selfie dropped unless kept.
func (s *Server) boundLoginFinish(sess session.Session, to session.Status, errorCode string, result map[string]any, details map[string]any, docRedaction privacy.RedactionPolicy) (session.Session, bool) {
	reviewReasons, compared := sess.ReviewReasons, sess.HolderDiffs
	updated, err := s.sessions.Update(sess.TenantID, sess.ID, func(sess *session.Session) error {
		if err := settleBoundLogin(sess, to, time.Now().UTC()); err != nil {
			return err
		}
		sess.ErrorCode = errorCode
		if to == session.StatusNeedsReview {
			sess.ReviewReasons, sess.HolderDiffs = reviewReasons, compared
		}
		if result != nil {
			sess.Result = result
		}
		redaction := heldForReview(to, docRedaction)
		if redaction.BlurBSN {
			redactStoredDocumentPhoto(sess)
		}
		if !redaction.KeepFacePhotos {
			dropStoredSelfie(sess)
		}
		return nil
	})
	if err != nil {
		if !errors.Is(err, errSessionComplete) {
			slog.Error("identity proofing: could not finish a Yivi-method session",
				slog.String("session_id", sess.ID), slog.String("status", string(to)), slog.Any("error", err))
		}
		return session.Session{}, false
	}
	if details == nil {
		details = map[string]any{}
	}
	if updated.ErrorCode != "" {
		details[detailErrorCode] = updated.ErrorCode
	}
	s.auditProofing(updated, eventTypeForStatus(updated.Status), details)
	return updated, true
}

// settleBoundLogin steps sess to status to, through opened and in_progress.
func settleBoundLogin(sess *session.Session, to session.Status, now time.Time) error {
	if sess.Status.Terminal() {
		return errSessionComplete
	}
	if sess.Status == session.StatusCreated {
		if err := sess.SetStatus(session.StatusOpened, now); err != nil {
			return err
		}
	}
	if sess.Status == session.StatusOpened && to != session.StatusCancelled && to != session.StatusExpired {
		if err := sess.SetStatus(session.StatusInProgress, now); err != nil {
			return err
		}
	}
	return sess.SetStatus(to, now)
}

// yiviDocumentKinds are the kinds of the identity credentials, by the last
// segment of their vct (pbdf-staging.pbdf.residencepermit).
var yiviDocumentKinds = map[string]string{
	"passport":        flow.DocumentKindPassport,
	"idcard":          flow.DocumentKindIdentityCard,
	"residencepermit": flow.DocumentKindResidencePermit,
	"drivinglicence":  flow.DocumentTypeDrivingLicence,
}

// isoDisclosedDate is a disclosed date as YYYY-MM-DD, the form every other
// source gives the result in; one in no known format stays as disclosed.
func isoDisclosedDate(raw string) string {
	if t, ok := disclosedDate(raw); ok {
		return t.Format(time.DateOnly)
	}
	return raw
}

// documentFromDisclosure maps the passport, idcard or residencepermit claims
// onto documentInfo; a driving licence names its issuing state differently.
func documentFromDisclosure(info disclosureInfo) documentInfo {
	a := info.Attributes
	doc := documentInfo{
		Type: a["documentType"], Kind: yiviDocumentKinds[info.Credential[strings.LastIndex(info.Credential, ".")+1:]],
		Number: a["documentNumber"], IssuingState: firstNonEmpty(a["country"], a["issuingMemberState"]), Nationality: a["nationality"],
		FirstName: a["firstName"], LastName: a["lastName"], Sex: a["gender"],
		DateOfBirth: isoDisclosedDate(a["dateOfBirth"]), DateOfExpiry: isoDisclosedDate(a["dateOfExpiry"]),
	}
	if doc.FirstName == "" && doc.LastName == "" {
		doc.DisplayName = firstNonEmpty(a["displayName"], a["name"], a["fullName"])
	} else {
		doc.DisplayName = strings.TrimSpace(doc.FirstName + " " + doc.LastName)
	}
	return doc
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// decodeImageBase64 accepts a data URL or bare (standard or raw) base64 and
// returns the bytes plus the MIME type: the data URL's, else defaultMime.
func decodeImageBase64(input, defaultMime string) ([]byte, string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, "", errors.New("image is empty")
	}
	mime := defaultMime
	if strings.HasPrefix(input, "data:") {
		idx := strings.Index(input, ",")
		if idx < 0 {
			return nil, "", errors.New("image data URL has no payload")
		}
		if meta := input[len("data:"):idx]; meta != "" {
			mime = strings.TrimSpace(strings.Split(meta, ";")[0])
		}
		input = input[idx+1:]
	}

	raw, err := base64.StdEncoding.DecodeString(input)
	if err != nil {
		raw, err = base64.RawStdEncoding.DecodeString(input)
		if err != nil {
			return nil, "", fmt.Errorf("image is not valid base64: %w", err)
		}
	}
	return raw, mime, nil
}
