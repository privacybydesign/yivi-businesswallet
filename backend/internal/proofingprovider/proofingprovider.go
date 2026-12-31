// Package proofingprovider holds the value types between internal/proofing and
// the proofing engine (internal/proofingengine, in-process): flows, sessions,
// results. An org is the engine's tenant, under the org's own id.
//
// It imports no other internal package (a leaf, like signingprovider). Besides
// the types it has an in-memory Stub for tests; internal/proofing uses the
// engine through its own interface.
package proofingprovider

import (
	"errors"
	"fmt"
	"time"
)

// Tenant is which org a call is for.
type Tenant struct {
	ID string
}

// FlowSpec is everything an org admin sets on a flow: the body of both a new
// flow and a new version of one. The engine validates the combination (which steps need
// which checks, what an assurance level requires) and answers a *RejectedError.
// Empty optional fields fall back to the engine's defaults.
type FlowSpec struct {
	Name  string   `json:"name"`
	Steps []string `json:"steps"`
	// RequestedAttributes limits what a session result may carry (dg1, dg11, dg2,
	// selfie, chip_checks, biometrics, document_image, age_over). Empty releases everything
	// the steps collect, ["outcome_only"] the outcome only; a flow read back
	// always lists what it releases. The wallet never reads the data itself,
	// only the outcome.
	RequestedAttributes []string `json:"requestedAttributes,omitempty"`
	// AgeOver is the age, in years, age_over answers for; set exactly when
	// age_over is requested.
	AgeOver int `json:"ageOver,omitempty"`
	// AttributeReasons is why each requested attribute is collected, by
	// attribute and then language (en, nl): what the person reads before they
	// start. A flow saved before reasons existed has none.
	AttributeReasons map[string]map[string]string `json:"attributeReasons,omitempty"`
	// SelfieLocation is which client captures the face: "native" (the vcmrtd
	// app) or "browser". The engine defaults an empty value to browser.
	SelfieLocation string `json:"selfieLocation,omitempty"`
	// FaceProvider verifies the face step: "regula", "engine", "idscan" (in
	// the browser, with the document photo), or empty for the engine's
	// default (Regula when configured).
	FaceProvider string `json:"faceProvider,omitempty"`
	// DocumentProvider is the document scan service the document_photo step
	// is taken through: "idscan" (CM.com's ID Scan), "regula" (a self-hosted
	// Regula DocReader), or empty for the deployment's default.
	DocumentProvider string `json:"documentProvider,omitempty"`
	// Apps are the apps a session may run in ("idem", "yivi"); empty allows
	// every app the flow suits.
	Apps []string `json:"apps,omitempty"`
	// AcceptedDocumentTypes may list "personal_data", the registered personal
	// data the Yivi app shares in place of a document.
	AcceptedDocumentTypes    []string           `json:"acceptedDocumentTypes,omitempty"`
	AcceptedIssuingCountries []string           `json:"acceptedIssuingCountries,omitempty"`
	RequiredChecks           []string           `json:"requiredChecks,omitempty"`
	CheckThresholds          map[string]float64 `json:"checkThresholds,omitempty"`
	RequiredAssuranceLevel   string             `json:"requiredAssuranceLevel,omitempty"`
	// BSNPolicy is retrieve, mask or omit; empty is omit.
	BSNPolicy string `json:"bsnPolicy,omitempty"`
	// KeepFacePhotos keeps the face photos (portrait, selfie, the customer's
	// photo) in the result and the evidence; nil is off, so none are kept.
	// BlurBSN covers the BSN region of a document photo; nil is off.
	// BlurPortrait covers the printed portrait on one; nil covers it unless
	// KeepFacePhotos is on.
	KeepFacePhotos           *bool           `json:"keepFacePhotos,omitempty"`
	BlurBSN                  *bool           `json:"blurBsn,omitempty"`
	BlurPortrait             *bool           `json:"blurPortrait,omitempty"`
	RetentionOverrideSeconds int             `json:"retentionOverrideSeconds,omitempty"`
	AssuranceTiers           []AssuranceTier `json:"assuranceTiers,omitempty"`
	LegalBasis               string          `json:"legalBasis,omitempty"`
	ProcessingPurpose        string          `json:"processingPurpose,omitempty"`
	// SessionTTLSeconds is how long a session of this flow runs; 0 follows the
	// org's session lifetime.
	SessionTTLSeconds int `json:"sessionTtlSeconds,omitempty"`
	// AlwaysReview sends a session that would be approved to review instead.
	AlwaysReview bool `json:"alwaysReview,omitempty"`
	// Chosen is what the flow's maker picked themselves, so the editor tells it
	// from what the level or an item brought. It changes no check; nil is a
	// flow saved without.
	Chosen *FlowChosen `json:"chosen,omitempty"`
}

// FlowChosen is what a flow's maker picked in the editor: the name and document
// details, whether the holder's face is checked, how the document is shown (chip, photo, both, none, or
// empty when nobody picked) and the chip's copy check.
type FlowChosen struct {
	Details            bool   `json:"details"`
	Holder             bool   `json:"holder"`
	DocumentMethod     string `json:"documentMethod"`
	ChipAuthentication bool   `json:"chipAuthentication"`
}

// AssuranceTier maps a minimum score percentage to an assurance tier name.
type AssuranceTier struct {
	Level      string  `json:"level"`
	MinPercent float64 `json:"minPercent"`
}

// Flow is one flow version. The id is stable across versions; exactly one
// version of a flow is active, and a session pins the version active when it
// is created.
type Flow struct {
	FlowSpec
	ID        string    `json:"id"`
	Version   int       `json:"version"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"createdAt"`
	// BrowserOnly is the engine's answer to whether the browser runs every
	// step of the flow, so no app is chosen or needed.
	BrowserOnly bool `json:"browserOnly"`
}

// SessionInput starts a proofing session. ClientReference is echoed back by the engine
// on every read; the wallet sets it to its own request id. TTL is
// how long the session may live; the engine caps it at its own maximum (15 minutes).
type SessionInput struct {
	FlowID          string
	ClientReference string
	Language        string
	TTL             time.Duration
	// Method is the app the subject proofs with: MethodIdem (the default when
	// empty) or MethodYivi. MethodBrowser cannot be asked for.
	Method Method
	// Retention is how long the engine keeps the session (its evidence) once it
	// ended; 0 is the flow's own retention, else the engine's default.
	Retention time.Duration
	// ReferencePhoto is the relying party's own photo of the subject's face,
	// for a flow whose face step runs without reading the chip: the live
	// face is matched against it instead of the chip's DG2. Required exactly
	// for such a flow, refused for any other.
	ReferencePhoto *Image
}

// Session is a created proofing session. Token is the relying-party bearer token every
// later read needs; the engine returns it only here.
type Session struct {
	ID        string
	Token     string
	ExpiresAt time.Time
	// TTL is the lifetime the provider gave the session when it created it:
	// the SessionInput's within the provider's bounds. 0 when it does not say.
	TTL time.Duration
	// FlowVersion is the flow version the engine pinned the session to; 0 when unknown.
	FlowVersion int
	// Claim is the vcmrtd link for the subject's phone, nil when the engine offered none
	// (always for MethodYivi, whose page starts the Yivi disclosure instead).
	Claim *Claim
}

// Claim is a single-use link that binds the subject's phone to a session. It is
// short-lived (minutes), so the page showing it asks for a fresh one when it lapses.
type Claim struct {
	DeepLink  string
	ExpiresAt time.Time
	// Handover is set when a phone already held the session, so the link moves
	// it to another phone; unset, it is a fresh claim nobody has scanned yet.
	Handover bool
}

// Status is a proofing session status.
type Status string

const (
	StatusCreated     Status = "created"
	StatusOpened      Status = "opened"
	StatusInProgress  Status = "in_progress"
	StatusNeedsReview Status = "needs_review"
	StatusApproved    Status = "approved"
	StatusRejected    Status = "rejected"
	StatusExpired     Status = "expired"
	StatusCancelled   Status = "cancelled"
)

// Result is a session's outcome, reduced to the assurance summary and the
// subject's name. The engine's result also carries the other document fields, the BSN
// and images; they are never decoded.
type Result struct {
	// Method is how the subject took part: MethodIdem, MethodYivi or
	// MethodBrowser; "" while no device has claimed the session.
	Method    Method
	Status    Status
	ErrorCode string
	// ReviewReasons is every reason a session in review waits; nil otherwise.
	// SessionStatus only.
	ReviewReasons  []ReviewReason
	AssuranceLevel string
	EIDASLevel     string
	CompletedAt    *time.Time
	// Name is the holder's name as read off the document: its DG11 display name
	// when the chip has one, else the MRZ first and last name. Empty when the flow did
	// not request the document data (dg1) or the session has no result yet.
	Name string
	// App is where the Idem app's phone is; SessionStatus only.
	App App
	// AppDone is an Idem session whose app did every step it runs while a
	// browser step (the document scan) is still to come; SessionStatus only.
	AppDone bool
	// ExpiresAt is when the session lapses as the engine holds it now:
	// opening a session moves it later than the expiry it was created with.
	// SessionStatus only; zero when the provider does not say.
	ExpiresAt time.Time
}

// App is where an Idem session's phone is: none scanned yet, holding the
// session, or away (closed or silent), when a claim link hands it over; or
// finished, its part done, so it no longer holds the session.
type App string

const (
	AppWaiting   App = "waiting"
	AppConnected App = "connected"
	AppAway      App = "away"
	AppFinished  App = "finished"
)

// Identity is a session's outcome with who was proofed and on what evidence,
// for a customer's result read. Only these fields are read from the engine: never
// the document number or place of birth.
type Identity struct {
	Result
	// GivenName and FamilyName are the MRZ's: a long name is cut off there.
	GivenName  string
	FamilyName string
	// FullGivenName and FullFamilyName are the chip's DG11 name, never cut
	// off; empty when the chip has no DG11.
	FullGivenName  string
	FullFamilyName string
	BirthDate      string
	Nationality    string
	// PersonalNumber is the BSN as the flow's BSN policy releases it; empty
	// when it omits it or none was read.
	PersonalNumber string
	// DutchNationality is whether the registered personal data says the
	// holder is Dutch; nil when it was not disclosed.
	DutchNationality *bool
	// AgeOver is whether the holder is the flow's age or older, derived from
	// the chip's date of birth; nil when the flow did not request age_over.
	AgeOver *AgeOver
	// Asked is what the session's flow asked for beyond name and date of
	// birth; nil when its flow is no longer known.
	Asked *Asked
	// Evidence is what the identity rests on; nil while there is no result.
	Evidence *Evidence
	// Photo is the document's portrait (the chip's DG2, or the disclosed
	// credential's photo) and Selfie the live face matched against it; nil
	// when the flow did not request them or the engine released none a browser shows.
	Photo  *Image
	Selfie *Image
	// ReferencePhoto is the relying party's own photo the live face was
	// matched against, for a flow without the chip read; nil otherwise.
	ReferencePhoto *Image
	// ZoneDiffs is what the document scan's zones read of the fields that
	// differ or are invalid, for a reviewer: while the session waits for one,
	// or released with the document data.
	ZoneDiffs []ZoneDiff
	// HolderDiffs are the fields of the photographed document a session waiting
	// for a reviewer could not match to what was shared from the Yivi app.
	HolderDiffs []HolderDiff
	// ReadOffPhoto is whether approving a session that waits for a reviewer
	// takes the document's data from its photo, not the chip or the Yivi app.
	ReadOffPhoto bool
	// ReviewImage and ReviewImageBack are the document's photos while the
	// session waits for a reviewer, whether or not its flow releases them:
	// for the wallet only, never the API.
	ReviewImage     *Image
	ReviewImageBack *Image
	// DocumentImage and DocumentImageBack are the photos of the document's
	// front and back (the document_photo step; a passport's back is its
	// personal number page), the printed BSN blurred under the tenant's policy.
	DocumentImage     *Image
	DocumentImageBack *Image
}

// HolderDiff is Field as the document scan read it (Document) and as it was
// shared (Compared), from the registered personal data or a document
// (ComparedWith, as in ReviewReason). A value nobody read or shared is empty.
type HolderDiff struct {
	Field        string
	Document     string
	Compared     string
	ComparedWith string
}

// Asked is which parts of a result its flow asks for, so a part it asked for
// but did not get shows as empty and one it never asked for not at all.
type Asked struct {
	Nationality      bool
	DutchNationality bool
	BSN              bool
	ChipChecks       bool
	Face             bool
	FaceScore        bool
	DocumentCheck    bool
}

// AgeOver answers age_over: whether the holder is Age or older, without the
// date of birth it comes from.
type AgeOver struct {
	Age  int  `json:"age"`
	Over bool `json:"over"`
}

// Image is a face image as the engine releases it: already converted to a format a
// browser renders, and blurred when the tenant's policy says so. Base64 is
// the standard-encoded bytes.
type Image struct {
	MimeType string
	Base64   string
}

// The scan service's tasks a DocumentScanFailure names.
const (
	DocumentScanTaskDocument     = "document_scan"
	DocumentScanTaskFaceLiveness = "face_liveness"
	DocumentScanTaskFaceMatch    = "face_match"
)

// DocumentScanFailure is a document scan that used up the scan service's own
// attempts at Task (FailDocumentScan). Code is the service's code for the
// document's last attempt, if any (such as expiration_criteria_not_met).
type DocumentScanFailure struct {
	Task     string
	Code     string
	Attempts int
}

// DocumentPhoto is the document_photo step's photos, taken in the browser by
// a document scan service rather than by an app: the front and, for a
// document that has one, the back. BSNRedacted is the scan service having
// blacked out the printed BSN (its personal number) itself, so no BSN policy
// needs a region to cover. Check is what the scan service found, which the
// engine decides on and keeps in the session's result.
type DocumentPhoto struct {
	Front       Image
	Back        *Image
	BSNRedacted bool
	Check       DocumentCheck
	// Face is the scan service's face checks, for a flow whose face step it
	// runs (FaceProvider idscan); nil otherwise.
	Face *FaceCheck
}

// ZoneDiff is a document field whose zones read differently: what the MRZ
// and the printed text read.
type ZoneDiff struct {
	Field   string `json:"field"`
	MRZ     string `json:"mrz"`
	Printed string `json:"printed"`
}

// FaceCheck is a document scan service's face checks, in the engine's terms:
// whether its liveness check passed, its score for the live face against the
// document's portrait (nil when it gave none), and the live face.
type FaceCheck struct {
	LivenessPassed bool
	MatchScore     *float64
	Selfie         *Image
}

// ReviewReason is one reason a session waits for review: the engine's code
// and what it is about, never the values read.
type ReviewReason struct {
	Code string `json:"code"`
	// Fields are the fields it is about, as the document scan names them.
	Fields []string `json:"fields,omitempty"`
	// ComparedWith is what they were compared with: "personal_data" (BRP) or
	// "document" (the one shared from the Yivi app).
	ComparedWith string `json:"comparedWith,omitempty"`
	// Score is the document scan's, 0 to 1.
	Score *float64 `json:"score,omitempty"`
}

// DocumentCheck is a document scan service's result, in the engine's terms
// rather than the service's.
type DocumentCheck struct {
	// Verdict is its judgement of whether the document is genuine, and Score
	// the service's own score behind it (nil when it gave none).
	Verdict DocumentVerdict
	Score   *float64
	// FieldsValid is whether every field it validated was valid, ZonesMatch
	// whether every field it read from two zones (MRZ, printed text,
	// barcode) read the same; nil when it validated or compared none.
	FieldsValid *bool
	ZonesMatch  *bool
	// FieldsInvalid names the fields that were not valid.
	FieldsInvalid []string
	// ZonesMismatch names the fields whose zones read differently, and
	// ZoneDiffs what each zone read of them and of the invalid fields (never
	// the BSN).
	ZonesMismatch []string
	ZoneDiffs     []ZoneDiff
	// Document is what it read off the document.
	Document ScannedDocument
}

// ScannedDocument is what a document scan service read off a document. Kind
// is DocumentKindPassport, DocumentKindIdentityCard,
// DocumentKindResidencePermit or DocumentKindDrivingLicence, empty when
// unknown; dates are YYYY-MM-DD and states ICAO alpha-3 codes. A field it
// did not read is empty, and PersonalNumber is only set for a flow that keeps
// the BSN.
type ScannedDocument struct {
	Kind           string
	IssuingState   string
	Nationality    string
	Number         string
	Surname        string
	GivenNames     string
	DateOfBirth    string
	DateOfExpiry   string
	Sex            string
	PersonalNumber string
}

// The kinds of document a ScannedDocument can be, as the engine's flows
// accept them.
const (
	DocumentKindPassport        = "passport"
	DocumentKindIdentityCard    = "identity_card"
	DocumentKindResidencePermit = "residence_permit"
	DocumentKindDrivingLicence  = "drivers_license"
)

// DocumentVerdict is a document scan service's judgement of whether a
// document is genuine, in the engine's terms rather than the service's.
type DocumentVerdict string

const (
	DocumentAuthentic DocumentVerdict = "authentic"
	// DocumentDoubtful is a document the service could not call either way:
	// a person decides.
	DocumentDoubtful DocumentVerdict = "doubtful"
	DocumentFake     DocumentVerdict = "fake"
)

// Evidence is the checks behind an Identity. Type is EvidenceEMRTD (the chip,
// read by the Idem app), EvidenceYivi (a Yivi disclosure) or
// EvidenceReferencePhoto (a live face against the relying party's photo). PassiveAuth and
// ActiveAuth are CheckValid, CheckInvalid or CheckNotPerformed.
type Evidence struct {
	Type         string
	DocumentType string
	// DocumentKind is passport, identity_card or residence_permit; empty when
	// the document does not tell.
	DocumentKind string
	IssuingState string
	ExpiryDate   string
	PassiveAuth  string
	ActiveAuth   string
	// FaceMatch is the score, only of a flow that asks for it; FaceMatched is
	// whether the face matched.
	FaceMatch   *float64
	FaceMatched *bool
	// Liveness is passed, failed or not_performed.
	Liveness string
	// DocumentVerdict is the document scan service's judgement of the
	// photographed document (authentic, doubtful or fake) and DocumentScore
	// its score; DocumentFields and DocumentZones are CheckValid, CheckInvalid
	// or CheckNotPerformed (DocumentCheck). Empty without a scanned document.
	DocumentVerdict string
	DocumentScore   *float64
	DocumentFields  string
	DocumentZones   string
	// DocumentFieldsInvalid names the fields that were not valid.
	DocumentFieldsInvalid []string
	// DocumentZonesMismatch names the fields whose zones read differently.
	DocumentZonesMismatch []string
}

const (
	EvidenceEMRTD = "emrtd"
	EvidenceYivi  = "yivi_disclosure"
	// EvidenceReferencePhoto is a live face matched against the relying
	// party's own photo: no document was read.
	EvidenceReferencePhoto = "reference_photo"
	// EvidenceDocumentPhoto is a document photographed, its chip not read.
	EvidenceDocumentPhoto = "document_photo"

	CheckValid        = "valid"
	CheckInvalid      = "invalid"
	CheckNotPerformed = "not_performed"
)

// ReviewDecision is a reviewer's decision on a session in needs_review:
// Approve, or a rejection with ErrorCode (MANUAL_REVIEW_REJECTED when
// empty). Reason and Reviewer are checked but not kept by the engine.
type ReviewDecision struct {
	Approve   bool
	ErrorCode string
	Reason    string
	Reviewer  string
}

// Method is the app a subject proofed with, as the wallet shows it.
type Method string

const (
	// MethodIdem is the Idem app (vcmrtd), the native device: it reads the
	// document's chip over NFC.
	MethodIdem Method = "idem_app"
	// MethodYivi is a disclosure of existing identity credentials from the Yivi
	// app, over OpenID4VP at the wallet's verifier, which decides the session
	// (biometric_bound_login).
	MethodYivi Method = "yivi_app"
	// MethodBrowser is the web device alone, with no app involved.
	MethodBrowser Method = "browser"
	// MethodPending starts a session with its flow, before the app is chosen:
	// ChooseMethod sets the app and gives its QR code.
	MethodPending Method = "pending"
)

// Reference is the subject's verified OpenID4VP disclosure, which decides a
// MethodYivi session. Credential is the credential's vct (e.g.
// pbdf-staging.pbdf.passport), Photo its photo claim as base64 when it was
// asked, Attributes the identity claims disclosed with it, by claim name.
// IssuedAt is when the document credential was issued, zero when unknown.
type Reference struct {
	Credential string
	Photo      string
	Attributes map[string]string
	IssuedAt   time.Time
}

// AttributeDutchNationality is the Reference attribute holding the registered
// personal data's yes/no on whether the holder is Dutch.
const AttributeDutchNationality = "dutchNationality"

// YiviDisclosure is the engine taking a Reference: OK approved the session,
// OK false rejected it (Code says why: document_not_accepted, age_not_disclosed,
// face_not_verified).
type YiviDisclosure struct {
	OK   bool
	Code string
}

// ErrNoEncryptionKey is a deployment without IDENTITY_PROOFING_ENCRYPTION_KEY:
// no session (whose evidence is sealed under it) can be stored.
var ErrNoEncryptionKey = errors.New("proofing: no identity proofing encryption key configured")

// ErrNotFound is an unknown session or flow.
var ErrNotFound = errors.New("proofingprovider: not found")

// RejectedError is the engine refusing a request as invalid (400/409/422), or a
// subject-facing call on a session that is over (410). Message is
// the engine's own explanation (e.g. which check a flow step requires) and is safe to
// show to the org admin who made the request.
type RejectedError struct {
	Status  int
	Message string
	// Code is the machine-readable reason, when it sent one.
	Code string
}

// CodeDeviceActive is the engine refusing a handover while the app holding the
// session is still active: the subject carries on there.
const CodeDeviceActive = "device_active"

// CodeAppFinished is the engine refusing a handover once the Idem app did
// every step it runs: there is nothing left for a phone to take over.
const CodeAppFinished = "app_finished"

// CodeDocumentPhotoMissing is the engine refusing to decide a session whose
// flow takes a document photo before the browser submitted it
// (SubmitDocumentPhoto).
const CodeDocumentPhotoMissing = "document_photo_missing"

func (e *RejectedError) Error() string {
	return fmt.Sprintf("proofingprovider: rejected (status %d): %s", e.Status, e.Message)
}
