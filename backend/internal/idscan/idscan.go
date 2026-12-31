// Package idscan is a client of CM.com's ID Scan: a hosted page where a person
// photographs their identity document in the browser. The wallet creates a
// transaction, sends the person to its page, and reads the photos back once
// the page returns them to the wallet.
package idscan

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// DefaultBaseURL is CM.com's ID Scan API.
const DefaultBaseURL = "https://api.cm.com/id-scan/v1"

const (
	// tokenLifetime is how long one call's bearer token holds.
	tokenLifetime = 5 * time.Minute
	// maxResponseBytes caps a JSON answer; maxImageBytes one document photo.
	maxResponseBytes = 1 << 20
	maxImageBytes    = 10 << 20

	taskDocumentScan = "document_scan"
	captureCamera    = "camera"
	// fieldPersonalNumber is the field the BSN is printed in on a Dutch
	// document, as redactFields and desiredFields name it.
	fieldPersonalNumber = "personal_number"
	// fieldMRZ is the MRZ's lines as redactFields names them: an older Dutch
	// document carries the BSN in the MRZ's optional data too.
	fieldMRZ = "mrz_strings"
	// fieldSignature is the holder's signature as redactFields names it,
	// covered with the BSN.
	fieldSignature = "signature"
	// fieldPortrait is the holder's printed portrait as redactFields names it,
	// fieldGhostPortrait its smaller, lighter copy.
	fieldPortrait      = "portrait"
	fieldGhostPortrait = "ghost_portrait"

	// stateCompleted is a transaction's and a task's state once it is done.
	stateCompleted = "completed"
	// fileCategoryDocument is a photo of the document as ID Scan hands it out:
	// cut to the document, and with the redactFields covered. The raw
	// camera images (fileTypeRaw) come only with includeRawImages, which is
	// never asked, and are skipped anyway, as they show the BSN.
	fileCategoryDocument = "document"
	fileTypeRaw          = "raw_document_image"
	// fileSideB is how ID Scan names a card's second side ("Netherlands -
	// Driving License (2022) Side B"), filePageB a passport's second page, the
	// one holding the personal number ("Netherlands - ePassport (2014) Page B",
	// of type fileTypePassportPage); fileSideBack is kept for a name that says
	// back.
	fileSideB            = "side b"
	filePageB            = "page b"
	fileSideBack         = "back"
	fileTypePassportPage = "passport_page"

	// The validity and comparison states of a result field.
	validityValid      = "valid"
	validityInvalid    = "invalid"
	comparisonMatch    = "match"
	comparisonMismatch = "no_match"

	headerAuthorization = "Authorization"
	headerContentType   = "Content-Type"
	mediaTypeJSON       = "application/json"
)

// ID Scan's recommended reading of a document_scan task's score, its
// confidence the document is genuine: below scoreDoubtful fake, from
// scoreAuthentic authentic, doubtful (manual review) between. scoreUnknown is
// ID Scan unable to tell.
const (
	scoreDoubtful  = 0.40
	scoreAuthentic = 0.90
	scoreUnknown   = -1
)

// Authenticity is ID Scan's judgement of the document, from its score.
type Authenticity string

const (
	Authentic Authenticity = "authentic"
	// Doubtful is a score between fake and authentic, or none ID Scan could
	// give: a person decides.
	Doubtful Authenticity = "doubtful"
	Fake     Authenticity = "fake"
)

// authenticity reads a document_scan task's score; no score is doubtful.
func authenticity(score *float64) Authenticity {
	switch {
	case score == nil || *score == scoreUnknown:
		return Doubtful
	case *score >= scoreAuthentic:
		return Authentic
	case *score < scoreDoubtful:
		return Fake
	}
	return Doubtful
}

// Locales ID Scan's page speaks; LocaleEnglish is its default.
const (
	LocaleDutch   = "nl-NL"
	LocaleEnglish = "en-US"
)

// ErrNoDocumentImage is a completed scan whose result holds no document photo.
var ErrNoDocumentImage = errors.New("idscan: the result holds no document photo")

// imageTypes are the photo types a document image may be, sniffed from its
// bytes.
var imageTypes = []string{"image/jpeg", "image/png"}

// Client calls ID Scan with an API key: its id (the token's kid) and secret.
type Client struct {
	keyID   string
	secret  []byte
	baseURL string
	http    *http.Client
	now     func() time.Time
}

// QualityChecks are ID Scan's image quality checks. They are set for the
// whole CM account, not per transaction: one that is on refuses a photo that
// fails it, and the person is asked to take it again.
var QualityChecks = []string{
	"glare", "focus", "resolution", "color", "perspective", "bounds",
	"moire", "portrait", "handwritten", "brightness", "occlusion",
}

type accountConfig struct {
	DocumentScan struct {
		ImageQualityChecks map[string]bool `json:"imageQualityChecks"`
	} `json:"documentScan"`
}

// SetQualityChecks turns on exactly the checks in on, and every other one of
// QualityChecks off, for the whole CM account.
func (c *Client) SetQualityChecks(ctx context.Context, on []string) error {
	var config accountConfig
	config.DocumentScan.ImageQualityChecks = make(map[string]bool, len(QualityChecks))
	for _, check := range QualityChecks {
		config.DocumentScan.ImageQualityChecks[check] = slices.Contains(on, check)
	}
	body, err := json.Marshal(config)
	if err != nil {
		return err
	}
	var saved accountConfig
	if err := c.call(ctx, http.MethodPut, c.baseURL+"/config", body, http.StatusOK, &saved); err != nil {
		return fmt.Errorf("idscan: set quality checks: %w", err)
	}
	return nil
}

// New builds a client of the ID Scan API at baseURL.
func New(keyID, secret, baseURL string, httpClient *http.Client) *Client {
	return &Client{keyID: keyID, secret: []byte(secret), baseURL: strings.TrimSuffix(baseURL, "/"), http: httpClient, now: time.Now}
}

// Transaction is a started scan: its id and the page the person scans on.
type Transaction struct {
	ID  string
	URL string
}

// Image is one photo of the document.
type Image struct {
	MimeType string
	Data     []byte
}

// Result is a scan's outcome: whether the person finished it, ID Scan's
// judgement of the document, what it read off it, and the document's front
// and, for a document that has one, its back.
type Result struct {
	Completed    bool
	Authenticity Authenticity
	// Score is ID Scan's confidence the document is genuine, 0 to 1 (-1 when
	// it could not tell); nil when it gave none.
	Score *float64
	// FieldsValid is whether every field ID Scan validated was valid, and
	// ZonesMatch whether every field it read from two zones (MRZ, printed
	// text, barcode) read the same; nil when it validated or compared none.
	FieldsValid *bool
	ZonesMatch  *bool
	// FieldsInvalid names the fields that were not valid.
	FieldsInvalid []string
	// ZonesMismatch names the fields whose zones read differently, and
	// ZoneDiffs holds what each zone read of them and of the invalid fields,
	// the personal number left out.
	ZonesMismatch []string
	ZoneDiffs     []ZoneDiff
	Document      Document
	Front         Image
	Back          *Image
	// Face is the face checks' outcome; nil when the scan asked none.
	Face *Face
}

// Document is what ID Scan read off the document. Dates are YYYY-MM-DD and
// states ID Scan's codes; a field it did not read, or read in a form not
// understood, is empty.
type Document struct {
	// Type is ID Scan's document type, e.g. passport, identity_card,
	// residence_permit or driving_license.
	Type           string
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

// ZoneDiff is a field whose zones read differently: what the MRZ read and
// what the printed text (or barcode) read.
type ZoneDiff struct {
	Field   string
	MRZ     string
	Printed string
}

// ScanOptions are the rules ID Scan enforces during the scan, from the flow.
type ScanOptions struct {
	// RedactBSN covers the personal number (a Dutch document's BSN), the MRZ
	// and the signature in the photos.
	RedactBSN bool
	// RedactPortrait covers the printed portrait and its ghost copy in the
	// photos.
	RedactPortrait bool
	// MinimumAge, when above 0, has ID Scan refuse a holder younger than it.
	MinimumAge int
	// Face adds the face checks: a liveness check of the person, and a match
	// of their face against the document's portrait.
	Face bool
	// PersonalNumber asks for the page holding the personal number of a
	// document whose data page lacks it: a Dutch passport's BSN page.
	PersonalNumber bool
}

type createRequest struct {
	Tasks    []string       `json:"tasks"`
	Locale   string         `json:"locale"`
	Settings createSettings `json:"settings"`
}

type createSettings struct {
	DocumentScan documentScanSettings `json:"documentScan"`
}

type documentScanSettings struct {
	CaptureSources []string `json:"captureSources"`
	DesiredFields  []string `json:"desiredFields,omitempty"`
	RedactFields   []string `json:"redactFields,omitempty"`
	MinimumAge     *int     `json:"minimumAge,omitempty"`
}

type createResponse struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

// CreateTransaction starts a document scan in locale, whose page the wallet
// embeds: it posts the parent page the transaction's id, state and result id
// when done. Only the camera counts, so no stored picture stands in for the
// document. requireBothSides is left out: ID Scan then asks both sides of a
// card and a passport's front, and with opts.PersonalNumber the page holding
// the personal number of one whose data page lacks it (a Dutch passport's BSN
// is on the back). With opts.MinimumAge ID Scan refuses a holder too young.
// allowedExpiration and validateFields are left out: with them ID Scan stopped
// recognising a document it otherwise reads (unknown_type_front), so the engine
// refuses an expired document or an invalid field from the result instead.
func (c *Client) CreateTransaction(ctx context.Context, locale string, opts ScanOptions) (Transaction, error) {
	settings := documentScanSettings{
		CaptureSources: []string{captureCamera},
	}
	if opts.PersonalNumber {
		settings.DesiredFields = []string{fieldPersonalNumber}
	}
	if opts.RedactBSN {
		settings.RedactFields = []string{fieldPersonalNumber, fieldMRZ, fieldSignature}
	}
	if opts.RedactPortrait {
		settings.RedactFields = append(settings.RedactFields, fieldPortrait, fieldGhostPortrait)
	}
	if opts.MinimumAge > 0 {
		settings.MinimumAge = &opts.MinimumAge
	}
	tasks := []string{taskDocumentScan}
	if opts.Face {
		tasks = append(tasks, faceTasks...)
	}
	body, err := json.Marshal(createRequest{
		Tasks: tasks, Locale: locale,
		Settings: createSettings{DocumentScan: settings},
	})
	if err != nil {
		return Transaction{}, fmt.Errorf("idscan: encode transaction: %w", err)
	}
	var out createResponse
	if err := c.call(ctx, http.MethodPost, c.baseURL+"/transactions", body, http.StatusCreated, &out); err != nil {
		return Transaction{}, fmt.Errorf("idscan: create transaction: %w", err)
	}
	if out.ID == "" || out.URL == "" {
		return Transaction{}, errors.New("idscan: create transaction: no id or url in the answer")
	}
	return Transaction(out), nil
}

type resultResponse struct {
	State string       `json:"state"`
	Tasks []taskResult `json:"tasks"`
}

type taskResult struct {
	Type   string        `json:"type"`
	State  string        `json:"state"`
	Score  *float64      `json:"score"`
	Result []resultField `json:"result"`
	Files  []file        `json:"files"`
}

// resultField is one field ID Scan read: its value per zone, whether it is
// valid, and whether the zones agree.
type resultField struct {
	Field      string `json:"field"`
	Validity   string `json:"validity"`
	Comparison string `json:"comparison"`
	Values     []struct {
		Source string `json:"source"`
		Value  string `json:"value"`
	} `json:"values"`
}

// The fields ID Scan reads that Result carries.
const (
	fieldDocumentNumber   = "document_number"
	fieldSurname          = "surname"
	fieldGivenNames       = "given_names"
	fieldFullName         = "surname_and_given_names"
	fieldDateOfBirth      = "date_of_birth"
	fieldDateOfExpiry     = "date_of_expiry"
	fieldIssuingStateCode = "issuing_state_code"
	fieldNationalityCode  = "nationality_code"
	fieldSex              = "sex"
)

// sourcePreference is the order a field's zones are read in: the MRZ first,
// as ID Scan recommends, then the printed text, then a barcode.
var sourcePreference = []string{sourceMRZ, "visual", "barcode"}

type file struct {
	Category string `json:"category"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	URL      string `json:"url"`
}

type scanTasks struct {
	completed    bool
	files        []file
	fields       []resultField
	authenticity Authenticity
	score        *float64
}

// readScan collects the document scan tasks' fields and document photos, and
// whether every task completed.
func readScan(out resultResponse) scanTasks {
	scan := scanTasks{completed: out.State == stateCompleted}
	for _, task := range out.Tasks {
		scan.completed = scan.completed && task.State == stateCompleted
		if task.Type != taskDocumentScan {
			continue
		}
		scan.authenticity, scan.score = authenticity(task.Score), task.Score
		scan.fields = append(scan.fields, task.Result...)
		for _, f := range task.Files {
			if f.Category == fileCategoryDocument && f.Type != fileTypeRaw {
				scan.files = append(scan.files, f)
			}
		}
	}
	return scan
}

// Result reads transactionID's result resultID, the ids the page's return URL
// carries, and downloads the document's photos, and the liveness check's
// still when the face was checked, once every task completed.
func (c *Client) Result(ctx context.Context, transactionID, resultID string) (Result, error) {
	var out resultResponse
	target := c.baseURL + "/transactions/" + url.PathEscape(transactionID) + "/results/" + url.PathEscape(resultID)
	if err := c.call(ctx, http.MethodGet, target, nil, http.StatusOK, &out); err != nil {
		return Result{}, fmt.Errorf("idscan: result %s of transaction %s: %w", resultID, transactionID, err)
	}
	scan := readScan(out)
	files, fields, scanned, score := scan.files, scan.fields, scan.authenticity, scan.score
	if !scan.completed {
		return Result{}, nil
	}
	face, selfie := readFace(out.Tasks)
	front, back := sides(files)
	if front == nil {
		return Result{}, ErrNoDocumentImage
	}
	res := Result{
		Completed: true, Authenticity: scanned, Score: score,
		FieldsValid:   fieldsAgree(fields, func(f resultField) string { return f.Validity }, validityValid, validityInvalid),
		ZonesMatch:    fieldsAgree(fields, func(f resultField) string { return f.Comparison }, comparisonMatch, comparisonMismatch),
		FieldsInvalid: invalidFields(fields),
		ZonesMismatch: mismatchedFields(fields),
		ZoneDiffs:     zoneDiffs(fields),
		Document:      readDocument(fields, front.Type),
	}
	// A passport page whose personal number was not read is another page,
	// such as the blank one before the data page, not the back.
	if back != nil && back.Type == fileTypePassportPage && res.Document.PersonalNumber == "" {
		back = nil
	}
	var err error
	if res.Front, err = c.download(ctx, *front); err != nil {
		return Result{}, err
	}
	if back != nil {
		img, err := c.download(ctx, *back)
		if err != nil {
			return Result{}, err
		}
		res.Back = &img
	}
	if face != nil {
		if face.Selfie, err = c.downloadSelfie(ctx, selfie); err != nil {
			return Result{}, err
		}
		res.Face = face
	}
	return res, nil
}

// fieldsAgree is whether every field's state (of) is good: false when one
// is bad, true when one is good and none bad, nil when none says either.
func fieldsAgree(fields []resultField, of func(resultField) string, good, bad string) *bool {
	var seen bool
	for _, f := range fields {
		switch of(f) {
		case bad:
			return new(false)
		case good:
			seen = true
		}
	}
	if !seen {
		return nil
	}
	return new(true)
}

// mismatchedFields names the fields whose zones read differently, each once;
// nil when none.
func mismatchedFields(fields []resultField) []string {
	return fieldNames(fields, func(f resultField) bool { return f.Comparison == comparisonMismatch })
}

// invalidFields names the fields that were not valid, each once; nil when
// none.
func invalidFields(fields []resultField) []string {
	return fieldNames(fields, func(f resultField) bool { return f.Validity == validityInvalid })
}

func fieldNames(fields []resultField, in func(resultField) bool) []string {
	var names []string
	for _, f := range fields {
		if in(f) && !slices.Contains(names, f.Field) {
			names = append(names, f.Field)
		}
	}
	return names
}

// shownFields are the fields whose readings zoneDiffs keeps. The personal
// number is a Dutch document's BSN, and the raw MRZ may hold it too.
var shownFields = []string{
	fieldDocumentNumber, fieldSurname, fieldGivenNames, fieldFullName, fieldDateOfBirth, fieldDateOfExpiry,
	fieldIssuingStateCode, fieldNationalityCode, fieldSex,
}

// zoneDiffs is what each zone read of the shownFields that are invalid or
// whose zones differ, once each.
func zoneDiffs(fields []resultField) []ZoneDiff {
	var diffs []ZoneDiff
	for _, f := range fields {
		if (f.Comparison != comparisonMismatch && f.Validity != validityInvalid) || !slices.Contains(shownFields, f.Field) ||
			slices.ContainsFunc(diffs, func(d ZoneDiff) bool { return d.Field == f.Field }) {
			continue
		}
		d := ZoneDiff{Field: f.Field}
		for _, v := range f.Values {
			value := strings.TrimSpace(v.Value)
			switch {
			case v.Source == sourceMRZ && d.MRZ == "":
				d.MRZ = value
			case v.Source != sourceMRZ && d.Printed == "":
				d.Printed = value
			}
		}
		diffs = append(diffs, d)
	}
	return diffs
}

// sourceMRZ is the zone ID Scan names the MRZ.
const sourceMRZ = "mrz"

// readDocument is the document's data in fields, typed by the front photo's
// document type.
func readDocument(fields []resultField, documentType string) Document {
	values := make(map[string]string, len(fields))
	for _, f := range fields {
		if _, ok := values[f.Field]; !ok {
			values[f.Field] = fieldValue(f)
		}
	}
	return Document{
		Type: strings.ToLower(documentType), IssuingState: values[fieldIssuingStateCode], Nationality: values[fieldNationalityCode],
		Number: values[fieldDocumentNumber], Surname: values[fieldSurname], GivenNames: values[fieldGivenNames],
		DateOfBirth: isoDate(values[fieldDateOfBirth]), DateOfExpiry: isoDate(values[fieldDateOfExpiry]),
		Sex: values[fieldSex], PersonalNumber: values[fieldPersonalNumber],
	}
}

// fieldValue is f's value from the most trusted zone that read it.
func fieldValue(f resultField) string {
	for _, source := range sourcePreference {
		for _, v := range f.Values {
			if v.Source == source && strings.TrimSpace(v.Value) != "" {
				return strings.TrimSpace(v.Value)
			}
		}
	}
	return ""
}

// dateLayouts are the forms ID Scan may give a date in.
var dateLayouts = []string{time.DateOnly, "02-01-2006", "02.01.2006", "02/01/2006", "2006/01/02"}

// isoDate is raw as YYYY-MM-DD, or empty when it is in no known form.
func isoDate(raw string) string {
	for _, layout := range dateLayouts {
		if d, err := time.Parse(layout, raw); err == nil {
			return d.Format(time.DateOnly)
		}
	}
	return ""
}

// sides picks the front and back photo out of a result's document files: the
// back is a card's side B or a passport's page B (the page ID Scan asks for the
// personal number on); the first other file is the front.
func sides(files []file) (front, back *file) {
	for _, f := range files {
		name := strings.ToLower(f.Name)
		switch {
		case back == nil && (f.Type == fileTypePassportPage || strings.Contains(name, fileSideB) ||
			strings.Contains(name, filePageB) || strings.Contains(name, fileSideBack)):
			back = &f
		case front == nil:
			front = &f
		}
	}
	return front, back
}

// download fetches one file. Its url is the API's own: the bearer token never
// goes to another host.
func (c *Client) download(ctx context.Context, f file) (Image, error) {
	if !c.sameHost(f.URL) {
		return Image{}, fmt.Errorf("idscan: file url %q is not on the API's host", f.URL)
	}
	resp, err := c.do(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return Image{}, fmt.Errorf("idscan: download file: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return Image{}, fmt.Errorf("idscan: download file: status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxImageBytes+1))
	if err != nil {
		return Image{}, fmt.Errorf("idscan: download file: %w", err)
	}
	if len(data) > maxImageBytes {
		return Image{}, fmt.Errorf("idscan: download file: over %d bytes", maxImageBytes)
	}
	mime := http.DetectContentType(data)
	if slices.Contains(imageTypes, mime) {
		return Image{MimeType: mime, Data: data}, nil
	}
	return Image{}, fmt.Errorf("idscan: download file: %s is not a photo", mime)
}

func (c *Client) sameHost(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	base, err := url.Parse(c.baseURL)
	return err == nil && u.Scheme == base.Scheme && strings.EqualFold(u.Host, base.Host)
}

// APIError is an answer ID Scan gave other than the one asked for, with its
// documented error body (status, message) when it sent one.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("ID Scan answered %d: %s", e.Status, e.Message)
}

// maxErrorMessage bounds the message an APIError keeps of a body that is not
// ID Scan's error JSON.
const maxErrorMessage = 200

// apiError reads an unexpected answer: its status, and the message of ID
// Scan's error body, else the start of the body itself.
func apiError(status int, raw []byte) *APIError {
	var body struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &body) == nil && body.Message != "" {
		return &APIError{Status: status, Message: body.Message}
	}
	text := string(bytes.TrimSpace(raw))
	if len(text) > maxErrorMessage {
		text = text[:maxErrorMessage]
	}
	if text == "" {
		text = http.StatusText(status)
	}
	return &APIError{Status: status, Message: text}
}

// call sends one JSON request and decodes its answer into out.
func (c *Client) call(ctx context.Context, method, target string, body []byte, wantStatus int, out any) error {
	resp, err := c.do(ctx, method, target, body)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return err
	}
	if resp.StatusCode != wantStatus {
		return apiError(resp.StatusCode, raw)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode answer: %w", err)
	}
	return nil
}

func (c *Client) do(ctx context.Context, method, target string, body []byte) (*http.Response, error) {
	token, err := c.token()
	if err != nil {
		return nil, err
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set(headerAuthorization, "Bearer "+token)
	if body != nil {
		req.Header.Set(headerContentType, mediaTypeJSON)
	}
	return c.http.Do(req)
}

// token is a fresh bearer token: an HS256 JWT, kid the key id, signed with
// the secret.
func (c *Client) token() (string, error) {
	now := c.now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		IssuedAt: jwt.NewNumericDate(now), NotBefore: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(tokenLifetime)),
	})
	token.Header["kid"] = c.keyID
	signed, err := token.SignedString(c.secret)
	if err != nil {
		return "", fmt.Errorf("idscan: sign token: %w", err)
	}
	return signed, nil
}
