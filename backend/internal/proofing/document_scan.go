package proofing

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/idscan"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/bsn"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

var (
	// ErrDocumentScanNeedsPage is a flow that photographs the document sent
	// where its subject gets no page to scan it on: by mail, or as a bare deep
	// link.
	ErrDocumentScanNeedsPage = errors.New("proofing: a flow that photographs the document runs on a page: show it on screen or send a hosted link")
	// ErrNoDocumentScanner is a flow that photographs the document on a
	// deployment without its document scan service: ID Scan (ID_SCAN_KEY_ID
	// unset) or Regula DocReader (REGULA_DOCREADER_URL unset).
	ErrNoDocumentScanner = errors.New("proofing: no document scan service configured")
	// ErrDocumentScanNotAsked is a scan on a request whose flow takes no
	// document photo.
	ErrDocumentScanNotAsked = errors.New("proofing: the request takes no document photo")
	// ErrDocumentScanDone is a scan started once the photos are in.
	ErrDocumentScanDone = errors.New("proofing: the document photo is in already")
	// ErrDocumentScanMismatch is a finished scan that is not the one the
	// request's page started last.
	ErrDocumentScanMismatch = errors.New("proofing: the document scan is not this request's")
	// ErrDocumentScanFailed is a scan the person did not finish, or that gave
	// no photo: the page offers another.
	ErrDocumentScanFailed = errors.New("proofing: the document scan did not finish")
	// ErrDocumentScanPending is a Yivi disclosure before the document photo is
	// in.
	ErrDocumentScanPending = errors.New("proofing: the document photo is not in yet")
	// ErrDocumentScanUnavailable is the scan service failing to hand over a
	// scan's result: the person scans again.
	ErrDocumentScanUnavailable = errors.New("proofing: the scan service could not give the scan's result")
	// ErrSessionNotStarted is a step of an org's own page on a hosted request
	// it has not started in an app yet (StartHeadless).
	ErrSessionNotStarted = errors.New("proofing: the session is not started yet")
)

// documentScanner is a document scan service the browser takes a document
// photo through (implemented by *idscan.Client and *regulascan.Scanner, which
// answers in ID Scan's terms).
type documentScanner interface {
	CreateTransaction(ctx context.Context, locale string, opts idscan.ScanOptions) (idscan.Transaction, error)
	Result(ctx context.Context, transactionID, resultID string) (idscan.Result, error)
	TransactionStatus(ctx context.Context, transactionID string) (idscan.Status, error)
}

// transactionOwner is a document scanner that knows its own transactions by
// their id. One that does not is ID Scan, whose ids are CM.com's.
type transactionOwner interface {
	Owns(transactionID string) bool
}

// SetDocumentScanner gives the service the document scan service of provider
// (DocumentProviderIDScan or DocumentProviderRegula); nil takes it away.
func (s *Service) SetDocumentScanner(provider string, scanner documentScanner) {
	if scanner == nil {
		delete(s.documentScanners, provider)
		return
	}
	if s.documentScanners == nil {
		s.documentScanners = map[string]documentScanner{}
	}
	s.documentScanners[provider] = scanner
}

// DocumentProviders are the document scan services this deployment has, the
// one a flow that names none is scanned through first.
func (s *Service) DocumentProviders() []string {
	var out []string
	for _, provider := range documentProviders {
		if s.documentScanners[provider] != nil {
			out = append(out, provider)
		}
	}
	return out
}

// flowScanner is the document scan service flow f's photo is taken through:
// the one it names, else the deployment's first. ErrNoDocumentScanner when
// the deployment lacks it.
func (s *Service) flowScanner(f proofingprovider.Flow) (documentScanner, error) {
	provider := f.DocumentProvider
	if provider == "" {
		if providers := s.DocumentProviders(); len(providers) > 0 {
			provider = providers[0]
		}
	}
	scanner := s.documentScanners[provider]
	if scanner == nil {
		return nil, ErrNoDocumentScanner
	}
	return scanner, nil
}

// transactionScanner is the document scan service that started
// transactionID: the one that owns it, else ID Scan.
func (s *Service) transactionScanner(transactionID string) (documentScanner, error) {
	for _, scanner := range s.documentScanners {
		if owner, ok := scanner.(transactionOwner); ok && owner.Owns(transactionID) {
			return scanner, nil
		}
	}
	if scanner := s.documentScanners[DocumentProviderIDScan]; scanner != nil {
		return scanner, nil
	}
	return nil, ErrNoDocumentScanner
}

// documentScanLanguageDutch is the page language the scan service speaks
// Dutch for; any other gets its English.
const documentScanLanguageDutch = "nl"

// documentScanLocale is the scan service's locale for a page in language.
func documentScanLocale(language string) string {
	if strings.HasPrefix(strings.ToLower(language), documentScanLanguageDutch) {
		return idscan.LocaleDutch
	}
	return idscan.LocaleEnglish
}

// StartDocumentScan starts (or, after a failed one, restarts) the document
// photo of an on-screen request in the scan service's page, in language,
// which the wallet's page embeds. It answers the page's URL; the transaction
// stays on the request, server-side.
func (s *Service) StartDocumentScan(ctx context.Context, orgID, id uuid.UUID, requestedBy *uuid.UUID, language string) (string, error) {
	req, err := s.sentRequest(ctx, orgID, id, requestedBy)
	if err != nil {
		return "", err
	}
	return s.startDocumentScan(ctx, req, language)
}

// HostedStartDocumentScan is StartDocumentScan for a hosted request.
func (s *Service) HostedStartDocumentScan(ctx context.Context, token, language string) (string, error) {
	req, err := s.hostedRequest(ctx, token)
	if err != nil {
		return "", err
	}
	return s.startDocumentScan(ctx, req, language)
}

// APIStartDocumentScan is StartDocumentScan for an org's own page, which
// embeds the scan service's page itself: one of its external requests.
func (s *Service) APIStartDocumentScan(ctx context.Context, orgID, id uuid.UUID, language string) (string, error) {
	req, err := s.startedExternalRequest(ctx, orgID, id)
	if err != nil {
		return "", err
	}
	return s.startDocumentScan(ctx, req, language)
}

// startedExternalRequest is one of the org's external requests, refusing a
// hosted one still waiting to be started: ErrSessionNotStarted says what to
// do, where the missing session would read as one that ended. A cancelled or
// purged one is ErrSessionOver, as on the hosted page.
func (s *Service) startedExternalRequest(ctx context.Context, orgID, id uuid.UUID) (Request, error) {
	req, err := s.requests.GetExternal(ctx, orgID, id)
	if err != nil {
		return Request{}, err
	}
	if req.CancelledAt != nil || req.PurgedAt != nil {
		return Request{}, ErrSessionOver
	}
	if req.awaitingStart(s.now()) {
		return Request{}, ErrSessionNotStarted
	}
	return req, nil
}

func (s *Service) startDocumentScan(ctx context.Context, req Request, language string) (string, error) {
	sess, err := s.documentScanSession(req)
	if err != nil {
		return "", err
	}
	if req.DocumentScannedAt != nil {
		return "", ErrDocumentScanDone
	}
	f, err := s.sessionFlow(ctx, req)
	if err != nil {
		return "", err
	}
	scanner, err := s.flowScanner(f)
	if err != nil {
		return "", err
	}
	trx, err := scanner.CreateTransaction(ctx, documentScanLocale(language), documentScanOptions(f))
	if err != nil {
		return "", fmt.Errorf("proofing: start document scan request %s: %w", req.ID, err)
	}
	if err := s.requests.SetDocumentScanTransaction(ctx, req, sess.ID, trx.ID); err != nil {
		return "", err
	}
	return trx.URL, nil
}

// FinishDocumentScan hands the photos of the scan the page started last to
// the engine, as the request's document_photo step: transactionID and
// resultID are what the scan service sent the person back with. A scan the
// person did not finish is ErrDocumentScanFailed. Finishing it again (a
// reload) changes nothing.
func (s *Service) FinishDocumentScan(ctx context.Context, orgID, id uuid.UUID, requestedBy *uuid.UUID, transactionID, resultID string) error {
	req, err := s.sentRequest(ctx, orgID, id, requestedBy)
	if err != nil {
		return err
	}
	return s.finishDocumentScan(ctx, req, transactionID, resultID)
}

// HostedFinishDocumentScan is FinishDocumentScan for a hosted request.
func (s *Service) HostedFinishDocumentScan(ctx context.Context, token, transactionID, resultID string) error {
	req, err := s.hostedRequest(ctx, token)
	if err != nil {
		return err
	}
	return s.finishDocumentScan(ctx, req, transactionID, resultID)
}

// APIFinishDocumentScan is FinishDocumentScan for an org's own page.
func (s *Service) APIFinishDocumentScan(ctx context.Context, orgID, id uuid.UUID, transactionID, resultID string) error {
	req, err := s.startedExternalRequest(ctx, orgID, id)
	if err != nil {
		return err
	}
	return s.finishDocumentScan(ctx, req, transactionID, resultID)
}

// completedScan is the scan service's result of a finished scan: a scan that
// did not complete, or has no document image, is ErrDocumentScanFailed, and a
// result the service refuses to hand over is ErrDocumentScanUnavailable.
func (s *Service) completedScan(ctx context.Context, req Request, transactionID, resultID string) (idscan.Result, error) {
	scanner, err := s.transactionScanner(transactionID)
	if err != nil {
		return idscan.Result{}, err
	}
	res, err := scanner.Result(ctx, transactionID, resultID)
	if errors.Is(err, idscan.ErrNoDocumentImage) {
		return idscan.Result{}, fmt.Errorf("%w: %w", ErrDocumentScanFailed, err)
	}
	if cmErr, ok := errors.AsType[*idscan.APIError](err); ok {
		slog.ErrorContext(ctx, "identity proofing: the scan service refused a scan's result",
			slog.String("request_id", req.ID.String()), slog.String("transaction_id", transactionID),
			slog.String("result_id", resultID), slog.Int("idscan_status", cmErr.Status), slog.String("idscan_message", cmErr.Message))
		return idscan.Result{}, fmt.Errorf("%w: %w", ErrDocumentScanUnavailable, cmErr)
	}
	if err != nil {
		return idscan.Result{}, fmt.Errorf("proofing: document scan result request %s: %w", req.ID, err)
	}
	if !res.Completed {
		return idscan.Result{}, ErrDocumentScanFailed
	}
	return res, nil
}

// documentPhotoOf is a completed scan res as the engine takes it for flow f.
func documentPhotoOf(res idscan.Result, f proofingprovider.Flow) proofingprovider.DocumentPhoto {
	photo := proofingprovider.DocumentPhoto{
		Front: providerImage(res.Front), BSNRedacted: redactsDocumentBSN(f), Check: documentCheck(res, f),
	}
	// ID Scan may still send the facing page of a passport photographed open.
	if res.Back != nil && (keepsBSN(f) || !isPassport(res.Document.Type)) {
		back := providerImage(*res.Back)
		photo.Back = &back
	}
	if res.Face != nil {
		// A completed scan's liveness check passed: a failed one fails the scan.
		photo.Face = &proofingprovider.FaceCheck{LivenessPassed: true, MatchScore: res.Face.MatchScore}
		if res.Face.Selfie != nil {
			selfie := providerImage(*res.Face.Selfie)
			photo.Face.Selfie = &selfie
		}
	}
	return photo
}

func (s *Service) finishDocumentScan(ctx context.Context, req Request, transactionID, resultID string) error {
	sess, err := s.documentScanSession(req)
	if err != nil {
		return err
	}
	if req.documentScanTransactionID == "" || transactionID != req.documentScanTransactionID {
		return ErrDocumentScanMismatch
	}
	if req.DocumentScannedAt != nil {
		return nil
	}
	if resultID == "" {
		if err := s.documentScanUnfinished(ctx, req, sess, transactionID, true); err != nil {
			return err
		}
		s.reconcile(ctx, requestTenant(req), req)
		return nil
	}
	res, err := s.completedScan(ctx, req, transactionID, resultID)
	if err != nil {
		return err
	}
	f, err := s.sessionFlow(ctx, req)
	if err != nil {
		return err
	}
	if err := s.ips.SubmitDocumentPhoto(ctx, requestTenant(req), sess.ID, sess.Token, documentPhotoOf(res, f)); err != nil {
		return documentScanStepError(err)
	}
	if err := s.requests.MarkDocumentScanned(ctx, req, sess.ID, transactionID); err != nil {
		return err
	}
	return s.decideAfterDocumentScan(ctx, req, sess)
}

// decideAfterDocumentScan settles req once its scan is in. The scan comes
// after the app's part: a Yivi disclosure that waited for it decides the
// session now; the engine decides any other itself.
func (s *Service) decideAfterDocumentScan(ctx context.Context, req Request, sess *ipsSession) error {
	if req.Method == proofingprovider.MethodYivi && len(req.yiviTransactions) > 0 {
		if _, err := s.yiviDisclosure(ctx, req, sess); err != nil && !errors.Is(err, ErrDisclosurePending) {
			return err
		}
	}
	s.reconcile(ctx, requestTenant(req), req)
	return nil
}

// documentScanUnfinished is a scan that ended without a result. One that used
// up the scan service's own attempts fails the session, as a new transaction
// would give the person new ones. So does one the scan service's page reports
// (reported) ended at a face check: its page posts only once a task is over,
// but its API leaves a face check out of attempts pending. Any other the
// person may try again (ErrDocumentScanFailed).
func (s *Service) documentScanUnfinished(ctx context.Context, req Request, sess *ipsSession, transactionID string, reported bool) error {
	scanner, err := s.transactionScanner(transactionID)
	if err != nil {
		return err
	}
	status, err := scanner.TransactionStatus(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("proofing: document scan status request %s: %w", req.ID, err)
	}
	var failure proofingprovider.DocumentScanFailure
	switch f, running := status.Failure, status.Running; {
	case f != nil && f.State == idscan.StateMaximumAttemptsExceeded:
		failure = proofingprovider.DocumentScanFailure{Task: f.Task, Code: f.Code, Attempts: f.Attempts}
	case reported && running != nil && slices.Contains(faceScanTasks, running.Task):
		failure = proofingprovider.DocumentScanFailure{Task: running.Task, Attempts: running.Attempts}
	default:
		return ErrDocumentScanFailed
	}
	if err := s.ips.FailDocumentScan(ctx, requestTenant(req), sess.ID, sess.Token, failure); err != nil {
		return documentScanStepError(err)
	}
	// The scan service's doing, not that of whoever's poll noticed it. The
	// session is rejected either way, and its rejection audited on reconcile.
	if err := s.requests.RecordDocumentScanFailed(audit.WithoutActor(ctx), req, failure); err != nil {
		slog.WarnContext(ctx, "identity proofing: audit a failed document scan",
			slog.String("request_id", req.ID.String()), slog.Any("error", err))
	}
	return nil
}

// withSpentDocumentScan fails req's session, on a poll of its page, once its
// running document scan used up the scan service's own attempts. CM's page
// does not post the page then: it offers to go on on another device, so the
// poll asks CM itself.
func (s *Service) withSpentDocumentScan(ctx context.Context, req Request) Request {
	if req.documentScanTransactionID == "" || req.DocumentScannedAt != nil {
		return req
	}
	sess, err := s.documentScanSession(req)
	if err != nil {
		// No scan to watch: not asked, no scanner, or the session is over.
		return req
	}
	switch err := s.documentScanUnfinished(ctx, req, sess, req.documentScanTransactionID, false); {
	case err == nil:
		return s.reconcile(ctx, requestTenant(req), req)
	case errors.Is(err, ErrDocumentScanFailed), errors.Is(err, ErrSessionOver):
		// Still running, or ended with attempts left: the page handles it.
	default:
		// The next poll asks again.
		slog.WarnContext(ctx, "identity proofing: could not read a document scan's status",
			slog.String("request_id", req.ID.String()), slog.Any("error", err))
	}
	return req
}

// faceScanTasks are the scan service's face checks.
var faceScanTasks = []string{idscan.TaskFaceLiveness, idscan.TaskFaceMatch}

func isPassport(documentType string) bool {
	return strings.EqualFold(documentType, proofingprovider.DocumentKindPassport)
}

// documentScanOptions are the rules of flow f the scan service enforces: the
// BSN and the portrait blacked out when f says so, the passport's BSN page only
// when f keeps the BSN, and f's age check.
func documentScanOptions(f proofingprovider.Flow) idscan.ScanOptions {
	opts := idscan.ScanOptions{
		RedactBSN: redactsDocumentBSN(f), RedactPortrait: redactsDocumentPortrait(f), Face: scansFace(f),
		PersonalNumber: keepsBSN(f),
	}
	if slices.Contains(f.RequestedAttributes, attributeAgeOver) {
		opts.MinimumAge = f.AgeOver
	}
	return opts
}

// documentCheck is the scan service's result res in the engine's terms. The
// personal number goes along only for a flow that keeps the BSN, masked
// before it is stored when the flow masks it.
func documentCheck(res idscan.Result, f proofingprovider.Flow) proofingprovider.DocumentCheck {
	doc := res.Document
	scanned := proofingprovider.ScannedDocument{
		Kind: documentKinds[doc.Type], IssuingState: doc.IssuingState, Nationality: doc.Nationality, Number: doc.Number,
		Surname: doc.Surname, GivenNames: doc.GivenNames, DateOfBirth: doc.DateOfBirth, DateOfExpiry: doc.DateOfExpiry, Sex: doc.Sex,
	}
	switch f.BSNPolicy {
	case bsnPolicyRetrieve:
		scanned.PersonalNumber = doc.PersonalNumber
	case bsnPolicyMask:
		if bsn.Valid(doc.PersonalNumber) {
			scanned.PersonalNumber = bsn.Mask(doc.PersonalNumber)
		}
	}
	return proofingprovider.DocumentCheck{
		Verdict: documentVerdicts[res.Authenticity], Score: res.Score,
		FieldsValid: res.FieldsValid, ZonesMatch: res.ZonesMatch,
		FieldsInvalid: res.FieldsInvalid, ZonesMismatch: res.ZonesMismatch,
		ZoneDiffs: zoneDiffs(res.ZoneDiffs, f), Document: scanned,
	}
}

// zoneDiffs are diffs in the engine's terms, the date of birth left out of a
// flow whose age check withholds it.
func zoneDiffs(diffs []idscan.ZoneDiff, f proofingprovider.Flow) []proofingprovider.ZoneDiff {
	var out []proofingprovider.ZoneDiff
	for _, d := range diffs {
		if d.Field == idscanFieldDateOfBirth && slices.Contains(f.RequestedAttributes, attributeAgeOver) {
			continue
		}
		out = append(out, proofingprovider.ZoneDiff{Field: d.Field, MRZ: d.MRZ, Printed: d.Printed})
	}
	return out
}

// idscanFieldDateOfBirth is how ID Scan names the date of birth.
const idscanFieldDateOfBirth = "date_of_birth"

// documentKinds are ID Scan's document types the engine's flows accept,
// as the engine's kinds; any other type has no kind.
var documentKinds = map[string]string{
	"passport":                       proofingprovider.DocumentKindPassport,
	"identity_card":                  proofingprovider.DocumentKindIdentityCard,
	"national_identity_card":         proofingprovider.DocumentKindIdentityCard,
	"residence_permit":               proofingprovider.DocumentKindResidencePermit,
	"residence_permit_identity_card": proofingprovider.DocumentKindResidencePermit,
	"driving_license":                proofingprovider.DocumentKindDrivingLicence,
}

// documentVerdicts are ID Scan's judgements in the engine's terms.
var documentVerdicts = map[idscan.Authenticity]proofingprovider.DocumentVerdict{
	idscan.Authentic: proofingprovider.DocumentAuthentic,
	idscan.Doubtful:  proofingprovider.DocumentDoubtful,
	idscan.Fake:      proofingprovider.DocumentFake,
}

// documentScanSession is req's running engine session, if req takes a
// document photo and the deployment has the scan service.
func (s *Service) documentScanSession(req Request) (*ipsSession, error) {
	if !req.DocumentScan {
		return nil, ErrDocumentScanNotAsked
	}
	if len(s.documentScanners) == 0 {
		return nil, ErrNoDocumentScanner
	}
	sess := req.liveSession(s.now())
	if sess == nil || req.Status.Settled() {
		return nil, ErrSessionOver
	}
	return sess, nil
}

func providerImage(img idscan.Image) proofingprovider.Image {
	return proofingprovider.Image{MimeType: img.MimeType, Base64: base64.StdEncoding.EncodeToString(img.Data)}
}

// documentScanStepError reads the engine refusing the photos as the scan
// failing, and it no longer knowing the session, or answering it gone or
// decided, as the session being over.
func documentScanStepError(err error) error {
	if rejected, ok := errors.AsType[*proofingprovider.RejectedError](err); ok {
		switch rejected.Status {
		case http.StatusBadRequest:
			return fmt.Errorf("%w: %w", ErrDocumentScanFailed, err)
		case http.StatusConflict:
			return fmt.Errorf("%w: %w", ErrSessionOver, err)
		}
	}
	return yiviStepError(err)
}

// storedMethod is method as a request keeps it: none while the app is still
// to be chosen (proofingprovider.MethodPending).
func storedMethod(method proofingprovider.Method) proofingprovider.Method {
	if method == proofingprovider.MethodPending {
		return ""
	}
	return method
}

// ChooseMethod sets the app of an on-screen request whose session started
// without one, once its document photo is in. It answers the request with an
// Idem session's deep link.
func (s *Service) ChooseMethod(ctx context.Context, orgID, id uuid.UUID, requestedBy *uuid.UUID, method proofingprovider.Method) (Sent, error) {
	req, err := s.sentRequest(ctx, orgID, id, requestedBy)
	if err != nil {
		return Sent{}, err
	}
	return s.chooseMethod(ctx, req, method)
}

// HostedChooseMethod is ChooseMethod for a hosted request.
func (s *Service) HostedChooseMethod(ctx context.Context, token string, method proofingprovider.Method) (Sent, error) {
	req, err := s.hostedRequest(ctx, token)
	if err != nil {
		return Sent{}, err
	}
	return s.chooseMethod(ctx, req, method)
}

func (s *Service) chooseMethod(ctx context.Context, req Request, method proofingprovider.Method) (Sent, error) {
	sess := req.liveSession(s.now())
	if sess == nil || req.Status.Settled() {
		return Sent{}, ErrSessionOver
	}
	if req.Method != "" {
		return Sent{}, ErrLinkStarted
	}
	f, err := s.sessionFlow(ctx, req)
	if err != nil {
		return Sent{}, err
	}
	if method != proofingprovider.MethodIdem && method != proofingprovider.MethodYivi {
		return Sent{}, fmt.Errorf("%w: choose the Idem app or the Yivi app", ErrInvalidInput)
	}
	if method, err = sessionMethod(f, method); err != nil {
		return Sent{}, err
	}
	chosen, err := s.ips.ChooseMethod(ctx, requestTenant(req), sess.ID, sess.Token, method)
	if err != nil {
		return Sent{}, documentScanStepError(err)
	}
	if err := s.requests.SetMethod(ctx, req, sess.ID, method); err != nil {
		return Sent{}, err
	}
	req.Method = method
	out := Sent{Request: req}
	if chosen.Claim != nil {
		out.DeepLink, out.DeepLinkExpiresAt = chosen.Claim.DeepLink, chosen.Claim.ExpiresAt
	}
	return out, nil
}
