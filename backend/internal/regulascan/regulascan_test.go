package regulascan

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/idscan"
)

// page is a white JPEG of w by h, as DocReader crops a document's page.
func page(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func b64(raw []byte) string { return base64.StdEncoding.EncodeToString(raw) }

// passport is DocReader's answer for a genuine passport's data page of 200
// by 100, with the given extra text fields.
func passport(t *testing.T, extra ...textField) processResponse {
	t.Helper()
	both := []comparison{{SourceLeft: sourceMRZ, SourceRight: sourceVisual, Status: new(checkPassed)}}
	fields := []textField{
		{FieldType: fieldSurname, Value: "MUSTERMANN", ValidityStatus: new(checkPassed), ComparisonList: both},
		{FieldType: fieldSurname, LCID: 1031, Value: "Mustermann"},
		{FieldType: fieldGivenNames, Value: "ERIKA", ValidityStatus: new(checkNotDone), ComparisonList: both},
		{FieldType: fieldDocumentNumber, Value: "C01X00T47", ValidityStatus: new(checkPassed), ComparisonList: both},
		{FieldType: fieldDateOfBirth, Value: "1964-08-12", ValidityStatus: new(checkPassed)},
		{FieldType: fieldDateOfExpiry, Value: "2027-02-28", ValidityStatus: new(checkPassed)},
		{FieldType: fieldSex, Value: "F"},
		{FieldType: fieldIssuingStateCode, Value: "D"},
		{FieldType: fieldNationalityCode, Value: "D"},
		{FieldType: fieldMRZStrings, Value: "P<D<<", ValueList: []textValue{
			{Source: sourceMRZ, FieldRect: &rect{Left: 0, Top: 80, Right: 200, Bottom: 100}},
		}},
	}
	var out processResponse
	out.ContainerList.List = []container{
		{Text: &textResult{FieldList: append(fields, extra...)}},
		{Images: &imagesResult{FieldList: []imageField{
			{FieldType: graphicDocumentFront, ValueList: []imageValue{{Value: b64(page(t, 200, 100))}}},
			{FieldType: graphicPortrait, ValueList: []imageValue{{Value: "x", FieldRect: &rect{Left: 0, Top: 0, Right: 50, Bottom: 50}}}},
		}}},
		{OneCandidate: &candidate{FDSIDList: &struct {
			DocumentType int `json:"dType"`
		}{DocumentType: 11}}},
		{Status: &status{}},
	}
	out.ContainerList.List[3].Status.DetailsOptical.DocType = new(checkPassed)
	out.ContainerList.List[3].Status.DetailsOptical.Security = new(checkPassed)
	return out
}

func pixel(t *testing.T, img idscan.Image, x, y int) color.Gray {
	t.Helper()
	decoded, _, err := image.Decode(bytes.NewReader(img.Data))
	if err != nil {
		t.Fatal(err)
	}
	return color.GrayModel.Convert(decoded.At(x, y)).(color.Gray)
}

func TestResultReadsThePassport(t *testing.T) {
	res, err := passport(t).reading().result(1, idscan.ScanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := idscan.Document{
		Type: "passport", IssuingState: "D", Nationality: "D", Number: "C01X00T47", Surname: "MUSTERMANN",
		GivenNames: "ERIKA", DateOfBirth: "1964-08-12", DateOfExpiry: "2027-02-28", Sex: "F",
	}
	if res.Document != want {
		t.Errorf("document = %+v, want %+v", res.Document, want)
	}
	if !res.Completed || res.Authenticity != idscan.Authentic || res.Back != nil || res.Face != nil {
		t.Errorf("result = completed %v, %q, back %v, face %v; want a completed authentic front", res.Completed, res.Authenticity, res.Back, res.Face)
	}
	if res.FieldsValid == nil || !*res.FieldsValid || res.ZonesMatch == nil || !*res.ZonesMatch || len(res.ZoneDiffs) != 0 {
		t.Errorf("fields valid %v, zones match %v, diffs %v; want both true and no diffs", res.FieldsValid, res.ZonesMatch, res.ZoneDiffs)
	}
	if res.Front.MimeType != mimeJPEG || pixel(t, res.Front, 100, 90).Y < 200 || pixel(t, res.Front, 25, 25).Y < 200 {
		t.Errorf("the front is covered without a redaction asked")
	}
}

func TestResultRedactsWhatTheFlowAsks(t *testing.T) {
	personal := textField{FieldType: fieldPersonalNumber, Value: "999999990", ValueList: []textValue{
		{Source: sourceVisual, FieldRect: &rect{Left: 100, Top: 10, Right: 180, Bottom: 30}},
	}}
	r := passport(t, personal).reading()

	res, err := r.result(1, idscan.ScanOptions{RedactBSN: true})
	if err != nil {
		t.Fatal(err)
	}
	if pixel(t, res.Front, 140, 20).Y > 60 || pixel(t, res.Front, 100, 90).Y > 60 {
		t.Errorf("RedactBSN left the personal number or the MRZ readable")
	}
	if pixel(t, res.Front, 25, 25).Y < 200 {
		t.Errorf("RedactBSN covered the portrait")
	}
	if res.Document.PersonalNumber != "999999990" {
		t.Errorf("personal number = %q: redacting the photo keeps what was read", res.Document.PersonalNumber)
	}

	res, err = r.result(1, idscan.ScanOptions{RedactPortrait: true})
	if err != nil {
		t.Fatal(err)
	}
	if pixel(t, res.Front, 25, 25).Y > 60 || pixel(t, res.Front, 140, 20).Y < 200 {
		t.Errorf("RedactPortrait covers the portrait and nothing else")
	}
}

func TestResultJudgesTheDocument(t *testing.T) {
	cases := map[string]struct {
		docType, security int
		want              idscan.Authenticity
	}{
		"known and secure":         {checkPassed, checkPassed, idscan.Authentic},
		"a security feature fails": {checkPassed, checkFailed, idscan.Fake},
		"security not checked":     {checkPassed, checkNotDone, idscan.Doubtful},
		"an unknown document":      {checkFailed, checkPassed, idscan.Doubtful},
	}
	for name, tc := range cases {
		r := passport(t).reading()
		r.docType, r.security = tc.docType, tc.security
		if got := r.authenticity(); got != tc.want {
			t.Errorf("%s: authenticity = %q, want %q", name, got, tc.want)
		}
	}
}

func TestResultReportsInvalidFieldsAndDifferingZones(t *testing.T) {
	differs := []comparison{{SourceLeft: sourceMRZ, SourceRight: sourceVisual, Status: new(checkFailed)}}
	r := passport(t,
		textField{FieldType: fieldPersonalNumber, Value: "1", ComparisonList: differs},
		textField{FieldType: 9999, Value: "SPECIMEN", ValidityStatus: new(checkFailed)},
	).reading()
	for i := range r.fields {
		if r.fields[i].FieldType == fieldSex {
			r.fields[i].ComparisonList = differs
			r.fields[i].ValueList = []textValue{{Source: sourceMRZ, Value: "F"}, {Source: sourceVisual, Value: "M"}}
		}
	}
	res, err := r.result(1, idscan.ScanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.FieldsValid == nil || *res.FieldsValid {
		t.Errorf("fields valid = %v, want false", res.FieldsValid)
	}
	if res.ZonesMatch == nil || *res.ZonesMatch || strings.Join(res.ZonesMismatch, ",") != "sex,personal_number" {
		t.Errorf("zones match = %v, mismatch %v; want false for sex and personal_number", res.ZonesMatch, res.ZonesMismatch)
	}
	// The personal number's values are never shown.
	if len(res.ZoneDiffs) != 1 || res.ZoneDiffs[0] != (idscan.ZoneDiff{Field: "sex", MRZ: "F", Printed: "M"}) {
		t.Errorf("zone diffs = %+v, want the sex alone", res.ZoneDiffs)
	}
}

// A failed field is named with what its zones read. One the scan has no name
// for (a specimen's document status) leaves none named, so it rejects.
func TestResultNamesInvalidFields(t *testing.T) {
	r := passport(t).reading()
	for i := range r.fields {
		if r.fields[i].FieldType == fieldDateOfBirth {
			r.fields[i].ValidityStatus = new(checkFailed)
			r.fields[i].ValueList = []textValue{{Source: sourceMRZ, Value: "2001-10-24"}, {Source: sourceVisual, Value: "?201-10-24"}}
		}
	}
	res, err := r.result(1, idscan.ScanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.FieldsInvalid, []string{"date_of_birth"}) {
		t.Errorf("fields invalid = %v, want the date of birth", res.FieldsInvalid)
	}
	if want := []idscan.ZoneDiff{{Field: "date_of_birth", MRZ: "2001-10-24", Printed: "?201-10-24"}}; !slices.Equal(res.ZoneDiffs, want) {
		t.Errorf("zone diffs = %+v, want %+v", res.ZoneDiffs, want)
	}

	r.fields = append(r.fields, textField{FieldType: 9999, Value: "SPECIMEN", ValidityStatus: new(checkFailed)})
	if res, err = r.result(1, idscan.ScanOptions{}); err != nil || res.FieldsInvalid != nil || res.FieldsValid == nil || *res.FieldsValid {
		t.Errorf("a specimen: %v, invalid %v, valid %v; want none named and not valid", err, res.FieldsInvalid, res.FieldsValid)
	}
}

func TestNeedsOtherSide(t *testing.T) {
	card := passport(t).reading()
	card.documentType = 12
	dutch := passport(t).reading()
	for i := range dutch.fields {
		if dutch.fields[i].FieldType == fieldIssuingStateCode {
			dutch.fields[i].Value = dutchIssuingState
		}
	}
	unknown := passport(t).reading()
	unknown.documentType = 0
	cases := map[string]struct {
		r    reading
		opts idscan.ScanOptions
		want bool
	}{
		"a passport has one page":               {passport(t).reading(), idscan.ScanOptions{}, false},
		"a card has a back":                     {card, idscan.ScanOptions{}, true},
		"a Dutch passport's BSN page when kept": {dutch, idscan.ScanOptions{PersonalNumber: true}, true},
		"a Dutch passport without the BSN kept": {dutch, idscan.ScanOptions{}, false},
		"a foreign passport with the BSN kept":  {passport(t).reading(), idscan.ScanOptions{PersonalNumber: true}, false},
		"a document DocReader does not know":    {unknown, idscan.ScanOptions{}, false},
	}
	for name, tc := range cases {
		if got := tc.r.needsOtherSide(tc.opts); got != tc.want {
			t.Errorf("%s: needsOtherSide = %v, want %v", name, got, tc.want)
		}
	}
}

// memory is the transactions of a test.
type memory struct {
	rows map[string]transaction
}

func (m *memory) create(_ context.Context, t transaction) error {
	t.State = statePending
	m.rows[t.ID] = t
	return nil
}

func (m *memory) get(_ context.Context, id string, now time.Time) (transaction, error) {
	t, ok := m.rows[id]
	if !ok || !t.ExpiresAt.After(now) {
		return transaction{}, errNotFound
	}
	return t, nil
}

func (m *memory) attempt(ctx context.Context, id string, limit int, now time.Time) (transaction, error) {
	t, err := m.get(ctx, id, now)
	if err != nil || t.State != statePending || t.Attempts >= limit {
		return transaction{}, errNotFound
	}
	t.Attempts++
	m.rows[id] = t
	return t, nil
}

func (m *memory) complete(_ context.Context, id, resultID string, sealed []byte) error {
	t := m.rows[id]
	t.State, t.ResultID, t.Result = stateCompleted, resultID, sealed
	m.rows[id] = t
	return nil
}

func (m *memory) fail(_ context.Context, id, code string) error {
	t := m.rows[id]
	t.State, t.FailureCode = stateFailed, code
	m.rows[id] = t
	return nil
}

func (m *memory) prune(_ context.Context, now time.Time) (int64, error) {
	var n int64
	for id, t := range m.rows {
		if !t.ExpiresAt.After(now) {
			delete(m.rows, id)
			n++
		}
	}
	return n, nil
}

// plain seals nothing but marks what it sealed, so a test sees a result is
// never stored as it is.
type plain struct{}

func (plain) Encrypt(p []byte) ([]byte, error) { return append([]byte("sealed:"), p...), nil }
func (plain) Decrypt(b []byte) ([]byte, error) { return bytes.TrimPrefix(b, []byte("sealed:")), nil }

// reader answers each read with the next of its readings.
type reader struct {
	readings []reading
	pages    []int
}

func (r *reader) process(_ context.Context, pages [][]byte) (reading, error) {
	r.pages = append(r.pages, len(pages))
	next := r.readings[0]
	if len(r.readings) > 1 {
		r.readings = r.readings[1:]
	}
	return next, nil
}

func scanner(readings ...reading) (*Scanner, *memory, *reader) {
	store, rd := &memory{rows: map[string]transaction{}}, &reader{readings: readings}
	return &Scanner{reader: rd, store: store, sealer: plain{}, pageURL: "https://wallet.example" + PagePath, now: time.Now}, store, rd
}

func TestScanCompletesAndHandsItsResultOver(t *testing.T) {
	s, store, _ := scanner(passport(t).reading())
	ctx := context.Background()
	trx, err := s.CreateTransaction(ctx, idscan.LocaleDutch, idscan.ScanOptions{RedactPortrait: true})
	if err != nil {
		t.Fatal(err)
	}
	if !s.Owns(trx.ID) || s.Owns("cm-transaction") || trx.URL != "https://wallet.example/document-scan/"+trx.ID {
		t.Fatalf("transaction = %+v", trx)
	}
	if v, err := s.View(ctx, trx.ID); err != nil || v.State != statePending || v.Locale != idscan.LocaleDutch {
		t.Fatalf("view = %+v, %v", v, err)
	}

	out, err := s.Submit(ctx, trx.ID, [][]byte{page(t, 10, 10)})
	if err != nil || out.ResultID == "" || out.Failed {
		t.Fatalf("submit = %+v, %v; want a result", out, err)
	}
	if bytes.Contains(store.rows[trx.ID].Result, []byte("MUSTERMANN")) && !bytes.HasPrefix(store.rows[trx.ID].Result, []byte("sealed:")) {
		t.Fatal("the result is stored unsealed")
	}
	again, err := s.Submit(ctx, trx.ID, [][]byte{page(t, 10, 10)})
	if err != nil || again.ResultID != out.ResultID {
		t.Fatalf("a second upload = %+v, %v; want the same result", again, err)
	}

	res, err := s.Result(ctx, trx.ID, out.ResultID)
	if err != nil || !res.Completed || res.Document.Surname != "MUSTERMANN" || pixel(t, res.Front, 10, 10).Y > 60 {
		t.Fatalf("result = %+v, %v; want the passport with its portrait covered", res.Document, err)
	}
	if status, err := s.TransactionStatus(ctx, trx.ID); err != nil || status.State != idscan.StateCompleted || status.Failure != nil {
		t.Fatalf("status = %+v, %v", status, err)
	}
}

func TestScanKeepsItsResultFromAnotherId(t *testing.T) {
	s, _, _ := scanner(passport(t).reading())
	ctx := context.Background()
	trx, _ := s.CreateTransaction(ctx, idscan.LocaleDutch, idscan.ScanOptions{})
	if out, err := s.Submit(ctx, trx.ID, [][]byte{page(t, 10, 10)}); err != nil || out.ResultID == "" {
		t.Fatalf("submit = %+v, %v; want a result", out, err)
	}
	if _, err := s.Result(ctx, trx.ID, "another"); !errors.Is(err, idscan.ErrNoDocumentImage) {
		t.Fatalf("result under another id: %v, want ErrNoDocumentImage", err)
	}
}

func TestScanAsksForACardsBack(t *testing.T) {
	card := passport(t).reading()
	card.documentType = 12
	both := card
	both.images = append([]imageField{}, card.images...)
	both.images[0] = imageField{FieldType: graphicDocumentFront, ValueList: []imageValue{
		{Value: b64(page(t, 200, 100))}, {Value: b64(page(t, 200, 100)), PageIndex: 1},
	}}
	s, _, rd := scanner(card, both)
	ctx := context.Background()
	trx, _ := s.CreateTransaction(ctx, idscan.LocaleEnglish, idscan.ScanOptions{})

	out, err := s.Submit(ctx, trx.ID, [][]byte{page(t, 10, 10)})
	if err != nil || !out.NeedsOtherSide || out.ResultID != "" {
		t.Fatalf("front alone = %+v, %v; want the other side asked", out, err)
	}
	out, err = s.Submit(ctx, trx.ID, [][]byte{page(t, 10, 10), page(t, 10, 10)})
	if err != nil || out.ResultID == "" {
		t.Fatalf("both sides = %+v, %v; want a result", out, err)
	}
	res, err := s.Result(ctx, trx.ID, out.ResultID)
	if err != nil || res.Back == nil || res.Document.Type != "identity_card" {
		t.Fatalf("result = %+v, %v; want an identity card with its back", res.Document, err)
	}
	if len(rd.pages) != 2 || rd.pages[1] != 2 {
		t.Fatalf("pages read = %v, want the front, then both", rd.pages)
	}
}

func TestScanFailsOnceItsUploadsAreSpent(t *testing.T) {
	s, _, _ := scanner(reading{})
	ctx := context.Background()
	trx, _ := s.CreateTransaction(ctx, idscan.LocaleEnglish, idscan.ScanOptions{})
	for i := 1; i <= maxUploads; i++ {
		out, err := s.Submit(ctx, trx.ID, [][]byte{page(t, 10, 10)})
		if err != nil || out.Problem != ProblemNoDocument || out.Failed != (i == maxUploads) {
			t.Fatalf("upload %d = %+v, %v", i, out, err)
		}
	}
	if _, err := s.Submit(ctx, trx.ID, [][]byte{page(t, 10, 10)}); !errors.Is(err, ErrTransactionOver) {
		t.Fatalf("an upload to a failed scan: %v, want ErrTransactionOver", err)
	}
	status, err := s.TransactionStatus(ctx, trx.ID)
	if err != nil || status.Failure == nil || status.Failure.State != idscan.StateMaximumAttemptsExceeded ||
		status.Failure.Task != idscan.TaskDocumentScan || status.Failure.Attempts != maxUploads {
		t.Fatalf("status = %+v (%+v), %v; want the attempts exceeded", status, status.Failure, err)
	}
}

func TestScanExpires(t *testing.T) {
	s, _, _ := scanner(passport(t).reading())
	ctx := context.Background()
	trx, _ := s.CreateTransaction(ctx, idscan.LocaleEnglish, idscan.ScanOptions{})
	s.now = func() time.Time { return time.Now().Add(transactionTTL + time.Second) }

	if _, err := s.Submit(ctx, trx.ID, [][]byte{page(t, 10, 10)}); !errors.Is(err, ErrTransactionNotFound) {
		t.Fatalf("an upload to an expired scan: %v, want ErrTransactionNotFound", err)
	}
	if _, err := s.View(ctx, trx.ID); !errors.Is(err, ErrTransactionNotFound) {
		t.Fatalf("view of an expired scan: %v", err)
	}
	// A new scan may be started: the old one failed without a reason.
	if status, err := s.TransactionStatus(ctx, trx.ID); err != nil || status.State != idscan.StateFailed || status.Failure != nil {
		t.Fatalf("status = %+v, %v", status, err)
	}
	if n, err := s.Prune(ctx); err != nil || n != 1 {
		t.Fatalf("prune = %d, %v; want the expired scan gone", n, err)
	}
	if _, err := s.Submit(ctx, trx.ID, nil); !errors.Is(err, ErrNoPhoto) {
		t.Fatalf("an upload without a photo: %v, want ErrNoPhoto", err)
	}
}

func TestClientSendsThePagesAndReadsTheAnswer(t *testing.T) {
	var got processRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/ping":
		case "/api/process":
			if r.Method != http.MethodPost || r.Header.Get(headerContentType) != contentTypeJSON {
				t.Errorf("request = %s (%s)", r.Method, r.Header.Get(headerContentType))
			}
			_ = json.NewDecoder(r.Body).Decode(&got)
			_ = json.NewEncoder(w).Encode(passport(t))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	c := NewClient(srv.URL+"/", "", srv.Client())
	ctx := context.Background()
	if err := c.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	r, err := c.process(ctx, [][]byte{[]byte("front"), []byte("back")})
	if err != nil {
		t.Fatal(err)
	}
	if got.ProcessParam.Scenario != DefaultScenario || got.ProcessParam.AuthParams.CheckLiveness || len(got.List) != 2 ||
		got.List[1].PageIndex != 1 || got.List[0].Light != lightWhite || got.List[1].ImageData.Image != b64([]byte("back")) {
		t.Errorf("request = %+v", got)
	}
	if !r.readable() || r.scanType() != "passport" || r.text(fieldSurname) != "MUSTERMANN" || r.security != checkPassed {
		t.Errorf("reading = %+v", r)
	}
}

func TestHandlerTakesAScansPhotos(t *testing.T) {
	s, _, _ := scanner(passport(t).reading())
	trx, _ := s.CreateTransaction(context.Background(), idscan.LocaleDutch, idscan.ScanOptions{})
	mux := http.NewServeMux()
	NewHandler(s).Register(mux)
	call := func(method, path, body string) (int, scanResponse) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		var out scanResponse
		_ = json.NewDecoder(rec.Body).Decode(&out)
		return rec.Code, out
	}

	if code, out := call(http.MethodGet, "/document-scans/"+trx.ID, ""); code != http.StatusOK || out.State != statePending || out.Locale != idscan.LocaleDutch {
		t.Fatalf("view = %d %+v", code, out)
	}
	if code, _ := call(http.MethodGet, "/document-scans/rds_unknown", ""); code != http.StatusNotFound {
		t.Fatalf("view of an unknown scan = %d, want 404", code)
	}
	for name, body := range map[string]string{
		"no photo":      `{}`,
		"not an image":  `{"front":"` + b64([]byte("hello")) + `"}`,
		"not base64":    `{"front":"***"}`,
		"a back alone":  `{"back":"` + b64(page(t, 10, 10)) + `"}`,
		"unknown field": `{"front":"` + b64(page(t, 10, 10)) + `","selfie":"x"}`,
	} {
		if code, _ := call(http.MethodPost, "/document-scans/"+trx.ID+"/photos", body); code != http.StatusBadRequest {
			t.Errorf("%s = %d, want 400", name, code)
		}
	}
	code, out := call(http.MethodPost, "/document-scans/"+trx.ID+"/photos", `{"front":"`+b64(page(t, 10, 10))+`"}`)
	if code != http.StatusOK || out.State != stateCompleted || out.ResultID == "" {
		t.Fatalf("upload = %d %+v; want a completed scan", code, out)
	}
	if code, out := call(http.MethodGet, "/document-scans/"+trx.ID, ""); code != http.StatusOK || out.ResultID == "" {
		t.Fatalf("view of a completed scan = %d %+v", code, out)
	}
}

// A customer's own page, or a hosted page inside it, frames the scan page.
func TestOnlyTheScanPageMayBeFramedAnywhere(t *testing.T) {
	h := NewHandler(nil)
	for path, want := range map[string]string{
		PagePath + "rds_1": "frame-ancestors *",
		"/acme":            "",
		// Pages of an organization whose slug is "document-scan".
		PagePath:                   "",
		PagePath + "members":       "",
		PagePath + "x/y":           "",
		PagePath + "rds_1/members": "",
	} {
		header := http.Header{}
		h.PageHeaders(httptest.NewRequest(http.MethodGet, path, nil), header)
		if got := header.Get("Content-Security-Policy"); got != want {
			t.Errorf("%s: CSP = %q, want %q", path, got, want)
		}
	}
}
