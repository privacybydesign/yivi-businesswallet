package regulascan

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/idscan"
)

// TransactionPrefix starts every transaction id of a Scanner, which tells
// its transactions from ID Scan's (Owns).
const TransactionPrefix = "rds_"

// PagePath is the wallet page a scan is taken on, followed by the
// transaction's id.
const PagePath = "/document-scan/"

// transactionTTL is how long a scan's page may upload, and how long its
// result waits for the proofing request to take it. A proofing session lasts
// ten minutes at most.
const transactionTTL = 30 * time.Minute

// maxUploads is how many times a scan's page may have its photos read: the
// front and the back of a document are two, and a photo DocReader found no
// document in is tried again.
const maxUploads = 8

// maxPages is the photos of one document: its front and its back.
const maxPages = 2

// idBytes is the random part of a transaction's or a result's id: neither
// can be guessed.
const idBytes = 16

// ProblemNoDocument is a photo DocReader found no document in: the person
// takes another.
const ProblemNoDocument = "no_document"

var (
	// ErrTransactionNotFound is a scan that was never started, or expired.
	ErrTransactionNotFound = errors.New("regulascan: no such scan")
	// ErrTransactionOver is an upload to a scan that failed.
	ErrTransactionOver = errors.New("regulascan: the scan is over")
	// ErrNoPhoto is an upload without a photo, or with more than a
	// document's two sides.
	ErrNoPhoto = errors.New("regulascan: a scan takes one or two photos")
)

// transactions is where a Scanner keeps its scans (implemented by *Store).
type transactions interface {
	create(ctx context.Context, t transaction) error
	get(ctx context.Context, id string, now time.Time) (transaction, error)
	attempt(ctx context.Context, id string, limit int, now time.Time) (transaction, error)
	complete(ctx context.Context, id, resultID string, sealed []byte) error
	fail(ctx context.Context, id, code string) error
	prune(ctx context.Context, now time.Time) (int64, error)
}

// processor reads a document's photos (implemented by *Client).
type processor interface {
	process(ctx context.Context, pages [][]byte) (reading, error)
}

// Sealer seals a scan's result at rest (implemented by *crypto.Cipher).
type Sealer interface {
	Encrypt(plaintext []byte) ([]byte, error)
	Decrypt(blob []byte) ([]byte, error)
}

// Scanner is the document scan a flow takes through Regula DocReader. It
// runs no face check: the document photo only.
type Scanner struct {
	reader  processor
	store   transactions
	sealer  Sealer
	pageURL string
	now     func() time.Time
}

// NewScanner returns a scanner that reads with client, keeps its scans in
// store sealed by sealer, and sends the person to the scan page of the
// wallet at appBaseURL.
func NewScanner(client *Client, store *Store, sealer Sealer, appBaseURL string) *Scanner {
	return &Scanner{
		reader: client, store: store, sealer: sealer,
		pageURL: strings.TrimSuffix(appBaseURL, "/") + PagePath, now: time.Now,
	}
}

// Owns reports whether transactionID is one of this scanner's.
func (s *Scanner) Owns(transactionID string) bool {
	return strings.HasPrefix(transactionID, TransactionPrefix)
}

func randomID() (string, error) {
	raw := make([]byte, idBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

// CreateTransaction starts a scan under opts and answers the wallet page, in
// locale, the person takes it on. The age check (MinimumAge) is left to the
// proofing engine, which answers it from the date of birth the scan read,
// and the face checks (Face) are not run: a flow that takes them through the
// scan is refused Regula DocReader when it is saved.
func (s *Scanner) CreateTransaction(ctx context.Context, locale string, opts idscan.ScanOptions) (idscan.Transaction, error) {
	random, err := randomID()
	if err != nil {
		return idscan.Transaction{}, err
	}
	id := TransactionPrefix + random
	if err := s.store.create(ctx, transaction{ID: id, Locale: locale, Options: opts, ExpiresAt: s.now().Add(transactionTTL)}); err != nil {
		return idscan.Transaction{}, err
	}
	return idscan.Transaction{ID: id, URL: s.pageURL + id}, nil
}

// Result is the completed scan transactionID, as its page was told it
// (resultID). A scan that is unknown, expired, not completed or named with
// another result is idscan.ErrNoDocumentImage: the person scans again.
func (s *Scanner) Result(ctx context.Context, transactionID, resultID string) (idscan.Result, error) {
	t, err := s.store.get(ctx, transactionID, s.now())
	if errors.Is(err, errNotFound) || (err == nil && (t.State != stateCompleted || resultID == "" || t.ResultID != resultID)) {
		return idscan.Result{}, fmt.Errorf("%w: regula scan %s has no such result", idscan.ErrNoDocumentImage, transactionID)
	}
	if err != nil {
		return idscan.Result{}, err
	}
	raw, err := s.sealer.Decrypt(t.Result)
	if err != nil {
		return idscan.Result{}, fmt.Errorf("regulascan: open result of %s: %w", transactionID, err)
	}
	var res idscan.Result
	if err := json.Unmarshal(raw, &res); err != nil {
		return idscan.Result{}, fmt.Errorf("regulascan: result of %s: %w", transactionID, err)
	}
	return res, nil
}

// TransactionStatus is transactionID's state. A failed one used up its
// uploads; an unknown or expired one failed without a reason, so the person
// may scan again.
func (s *Scanner) TransactionStatus(ctx context.Context, transactionID string) (idscan.Status, error) {
	t, err := s.store.get(ctx, transactionID, s.now())
	if errors.Is(err, errNotFound) {
		return idscan.Status{State: stateFailed}, nil
	}
	if err != nil {
		return idscan.Status{}, err
	}
	status := idscan.Status{State: t.State}
	if t.State == stateFailed {
		status.Failure = &idscan.Failure{
			Task: idscan.TaskDocumentScan, State: idscan.StateMaximumAttemptsExceeded, Attempts: t.Attempts, Code: t.FailureCode,
		}
	}
	return status, nil
}

// View is a scan as its page reads it.
type View struct {
	// State is pending, completed or failed.
	State string
	// Locale is the language the scan was started in.
	Locale string
	// ResultID is a completed scan's result, which its page hands on.
	ResultID string
}

// View is the scan id; ErrTransactionNotFound when unknown or expired.
func (s *Scanner) View(ctx context.Context, id string) (View, error) {
	t, err := s.store.get(ctx, id, s.now())
	if errors.Is(err, errNotFound) {
		return View{}, ErrTransactionNotFound
	}
	if err != nil {
		return View{}, err
	}
	return View{State: t.State, Locale: t.Locale, ResultID: t.ResultID}, nil
}

// Outcome is what an upload came to: a completed scan (ResultID), a document
// whose other side is still to be photographed (NeedsOtherSide), or a photo
// to take again (Problem). Failed is a scan that used up its uploads.
type Outcome struct {
	ResultID       string
	NeedsOtherSide bool
	Problem        string
	Failed         bool
}

// Submit has DocReader read pages, the photos the page of scan id took: the
// document's front, and with it its back once the page was told it needs
// one. An upload to a completed scan answers its result again.
func (s *Scanner) Submit(ctx context.Context, id string, pages [][]byte) (Outcome, error) {
	if len(pages) == 0 || len(pages) > maxPages {
		return Outcome{}, ErrNoPhoto
	}
	t, err := s.store.attempt(ctx, id, maxUploads, s.now())
	if errors.Is(err, errNotFound) {
		return s.settled(ctx, id)
	}
	if err != nil {
		return Outcome{}, err
	}
	out, err := s.read(ctx, t, pages)
	if err != nil {
		return Outcome{}, err
	}
	if out.ResultID == "" && t.Attempts >= maxUploads {
		if err := s.store.fail(ctx, id, out.Problem); err != nil {
			return Outcome{}, err
		}
		out.Failed = true
	}
	return out, nil
}

// settled answers an upload to a scan that takes none: its result when
// completed, else why not.
func (s *Scanner) settled(ctx context.Context, id string) (Outcome, error) {
	t, err := s.store.get(ctx, id, s.now())
	switch {
	case errors.Is(err, errNotFound):
		return Outcome{}, ErrTransactionNotFound
	case err != nil:
		return Outcome{}, err
	case t.State == stateCompleted:
		return Outcome{ResultID: t.ResultID}, nil
	}
	return Outcome{}, ErrTransactionOver
}

// read has DocReader read pages for t and, when they are the whole
// document, completes t with the sealed result.
func (s *Scanner) read(ctx context.Context, t transaction, pages [][]byte) (Outcome, error) {
	r, err := s.reader.process(ctx, pages)
	if err != nil {
		return Outcome{}, err
	}
	switch {
	case !r.readable(), len(pages) > 1 && r.page(1) == "":
		return Outcome{Problem: ProblemNoDocument}, nil
	case len(pages) == 1 && r.needsOtherSide(t.Options):
		return Outcome{NeedsOtherSide: true}, nil
	}
	res, err := r.result(len(pages), t.Options)
	if err != nil {
		return Outcome{}, err
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return Outcome{}, err
	}
	sealed, err := s.sealer.Encrypt(raw)
	if err != nil {
		return Outcome{}, fmt.Errorf("regulascan: seal result of %s: %w", t.ID, err)
	}
	resultID, err := randomID()
	if err != nil {
		return Outcome{}, err
	}
	if err := s.store.complete(ctx, t.ID, resultID, sealed); err != nil {
		return Outcome{}, err
	}
	return Outcome{ResultID: resultID}, nil
}

// Prune deletes the expired scans, their results with them.
func (s *Scanner) Prune(ctx context.Context) (int64, error) {
	return s.store.prune(ctx, s.now())
}
