package proofing

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/auth"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/email"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/openid4vpverifier"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/user"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/vog"
)

type fakeSettings struct {
	selection  FlowSelection
	flowEvents []string
}

func (f *fakeSettings) FlowSelection(context.Context, uuid.UUID) (FlowSelection, error) {
	return f.selection, nil
}

func (f *fakeSettings) SaveFlowSelection(_ context.Context, _ uuid.UUID, sel FlowSelection) error {
	f.selection = sel
	return nil
}

func (f *fakeSettings) RecordFlowEvent(_ context.Context, _ uuid.UUID, action string, _ proofingprovider.Flow) error {
	f.flowEvents = append(f.flowEvents, action)
	return nil
}

type fakeRequests struct {
	members  map[uuid.UUID]Member
	linkHash []byte
	// linkLookups counts GetByLinkToken reads.
	linkLookups int
	reviews     []string
	// apiReviewer is who the last decision's API key or review link named.
	apiReviewer string
	// stored is the last request created.
	stored *Request
	// registeredAddress is stored's registered address, until an address is added.
	registeredAddress *Address
	resultReads       int
	// page is what ListExternalPage answers from; pages records each cursor asked for.
	page     []Request
	pages    []*RequestCursor
	created  []NewStoredRequest
	attached []proofingprovider.Session
	outcomes []Status
	results  []proofingprovider.Result
	names    []string
	started  int
	ended    int
	methods  []proofingprovider.Method
	// handovers counts the new codes recorded.
	handovers int
	// scanFailures are the document scans audited as out of attempts.
	scanFailures []proofingprovider.DocumentScanFailure
	// employmentRejections are the reasons of the statements refused, and
	// vogRejections of the VOGs.
	employmentRejections []string
	vogRejections        []string
	// actors is the audit actor label of each start and outcome recorded, ""
	// for the system.
	actors []string
	// createErr fails storing a request; refuseAttach makes attaching a
	// session find the request moved on.
	createErr    error
	refuseAttach bool
	// purgeDeferrals counts DeferPurge calls; purgeDeferred hides the
	// request from ListPurgeDue until cleared.
	purgeDeferrals int
	purgeDeferred  bool
	// identitySessions is what IdentitySessions answers, heldUntil what
	// HeldUntil does.
	identitySessions map[time.Duration][]string
	heldUntil        *time.Time
}

// actorLabel is the audit actor label ctx carries, "" for none.
func actorLabel(ctx context.Context) string {
	a, _ := audit.ActorFromContext(ctx)
	return a.Label
}

func (f *fakeRequests) Create(_ context.Context, in NewStoredRequest) (Request, error) {
	if f.createErr != nil {
		return Request{}, f.createErr
	}
	f.created = append(f.created, in)
	req := Request{
		ID: in.ID, OrganizationID: in.OrgID, SubjectUserID: in.Subject.UserID, SubjectKind: in.Subject.Kind,
		SubjectName:  in.Subject.Name,
		SubjectEmail: in.Subject.Email, FlowID: in.Flow.ID, FlowName: in.Flow.Name, FlowVersion: in.Flow.Version,
		Status: StatusPending, LinkExpiresAt: in.LinkExpiresAt, Method: in.Method,
		Hosted:                 in.LinkTokenHash != nil,
		RequiredAssuranceLevel: in.Flow.RequiredAssuranceLevel,
		RedirectURL:            in.RedirectURL, Language: in.Language, Diplomas: in.Diplomas, Address: in.Address, Employment: in.Employment,
		VOG:            in.VOG,
		ExpectsSubject: in.Subject.BirthDate != "", expectedBirthDate: in.Subject.BirthDate,
		FlowKind: in.FlowKind, DocumentScan: takesDocumentPhoto(in.Flow), BrandID: in.BrandID,
	}
	f.stored = &req
	f.linkHash = in.LinkTokenHash
	return req, nil
}

func (f *fakeRequests) AttachSession(_ context.Context, req Request, sess proofingprovider.Session) (bool, error) {
	if f.stored.session != nil || f.refuseAttach {
		return false, nil
	}
	f.attached = append(f.attached, sess)
	f.stored.session = &ipsSession{ID: sess.ID, Token: sess.Token, ExpiresAt: sess.ExpiresAt, TTL: sess.TTL}
	f.stored.FlowVersion = sess.FlowVersion
	f.stored.Method = req.Method
	return true, nil
}

func (f *fakeRequests) ReferencePhoto(context.Context, Request) (*proofingprovider.Image, error) {
	if len(f.created) == 0 {
		return nil, nil
	}
	return f.created[len(f.created)-1].ReferencePhoto, nil
}

func (f *fakeRequests) LapseLinks(context.Context, time.Time, int) (int, error) {
	return 0, nil
}

func (f *fakeRequests) RecordReviewDecision(_ context.Context, _ Request, decided Status, reason, _, apiReviewer string) error {
	f.reviews = append(f.reviews, string(decided)+": "+reason)
	f.apiReviewer = apiReviewer
	return nil
}

func (f *fakeRequests) GetByLinkToken(_ context.Context, hash []byte) (Request, error) {
	f.linkLookups++
	if f.stored == nil || f.linkHash == nil || string(f.linkHash) != string(hash) {
		return Request{}, ErrRequestNotFound
	}
	return *f.stored, nil
}

func (f *fakeRequests) List(context.Context, uuid.UUID, RequestFilter) ([]Request, error) {
	if f.stored == nil {
		return []Request{}, nil
	}
	return []Request{*f.stored}, nil
}

func (f *fakeRequests) ListAllPage(_ context.Context, _ uuid.UUID, after *RequestCursor, _ int) ([]Request, error) {
	if f.stored == nil || after != nil {
		return []Request{}, nil
	}
	return []Request{*f.stored}, nil
}

func (f *fakeRequests) Overview(context.Context, uuid.UUID, OverviewScope) (Overview, error) {
	return Overview{}, nil
}

func (f *fakeRequests) ExtendSession(_ context.Context, _ Request, _ string, expiresAt time.Time) error {
	if f.stored.session != nil && expiresAt.After(f.stored.session.ExpiresAt) {
		f.stored.session.ExpiresAt = expiresAt
	}
	return nil
}

func (f *fakeRequests) MarkStarted(ctx context.Context, _ Request, _ string, method proofingprovider.Method) error {
	f.actors = append(f.actors, actorLabel(ctx))
	f.methods = append(f.methods, method)
	f.started++
	f.stored.Status = StatusInProgress
	return nil
}

func (f *fakeRequests) RecordHandover(context.Context, Request, time.Time) error {
	f.handovers++
	return nil
}

func (f *fakeRequests) EndSession(context.Context, Request, string, proofingprovider.Status, proofingprovider.Method) error {
	f.ended++
	now := time.Now()
	f.stored.session.EndedAt = &now
	return nil
}

func (f *fakeRequests) Cancel(ctx context.Context, _ Request, endSession func(context.Context) error) (bool, error) {
	if f.stored.CancelledAt != nil {
		return false, nil
	}
	if endSession != nil {
		if err := endSession(ctx); err != nil {
			return false, err
		}
	}
	now := time.Now()
	f.stored.CancelledAt = &now
	return true, nil
}

func (f *fakeRequests) ListExternalPage(_ context.Context, _ uuid.UUID, after *RequestCursor, limit int) ([]Request, error) {
	f.pages = append(f.pages, after)
	out := []Request{}
	for _, r := range f.page {
		if len(out) < limit && r.External() {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakeRequests) RecordResultRead(context.Context, Request) error {
	f.resultReads++
	return nil
}

func (f *fakeRequests) Purge(ctx context.Context, req Request, endSession func(context.Context) error) error {
	if endSession != nil {
		if err := endSession(ctx); err != nil {
			return err
		}
	}
	// A matched session's purge leaves the stored request alone.
	if f.stored == nil || f.stored.ID != req.ID {
		return nil
	}
	now := time.Now()
	f.stored.PurgedAt, f.stored.ProofedName = &now, ""
	f.stored.SubjectName, f.stored.SubjectEmail = "", ""
	return nil
}

func (f *fakeRequests) ClearExpiredProofedNames(context.Context) (int64, error) { return 0, nil }

func (f *fakeRequests) ListOpenReviews(context.Context, uuid.UUID) ([]Request, error) {
	if f.stored == nil || f.stored.Status != StatusNeedsReview {
		return nil, nil
	}
	return []Request{*f.stored}, nil
}

func (f *fakeRequests) AddAddress(_ context.Context, req Request, addr Address) (bool, error) {
	if f.stored == nil || f.stored.ID != req.ID || f.stored.SubjectAddress != nil {
		return false, nil
	}
	f.stored.SubjectAddress, f.registeredAddress = &addr, nil
	if review := addressReviewOf(addr, f.stored.Address); review != nil {
		f.stored.AddressReview = *review
	}
	return true, nil
}

func (f *fakeRequests) DecideStepReviewBy(_ context.Context, req Request, kind ReviewKind, by stepDecider, decided ReviewState, _ string) (*time.Time, error) {
	f.apiReviewer = by.APIReviewer
	if f.stored == nil || f.stored.ID != req.ID || f.stored.stepReview(kind) != ReviewPending {
		return nil, nil
	}
	now := time.Now()
	f.stored.setStepReview(kind, decided, &now)
	return &now, nil
}

func (f *fakeRequests) RejectPendingReviewItems(context.Context, uuid.UUID, string, string) error {
	if f.stored == nil {
		return nil
	}
	for _, kind := range []ReviewKind{ReviewKindAddress, ReviewKindEmployment} {
		if f.stored.stepReview(kind) == ReviewPending {
			now := time.Now()
			f.stored.setStepReview(kind, ReviewRejected, &now)
		}
	}
	return nil
}

func (f *fakeRequests) AddEmployment(_ context.Context, req Request, emp Employment) (bool, error) {
	if f.stored == nil || f.stored.ID != req.ID || f.stored.SubjectEmployment != nil ||
		(f.stored.Status != StatusApproved && f.stored.Status != StatusNeedsReview) {
		return false, nil
	}
	now := time.Now()
	f.stored.SubjectEmployment, f.stored.EmploymentAddedAt = &emp, &now
	f.stored.ReviewReason = emp.reviewReason()
	if emp.reviewed(f.stored.Employment) {
		f.stored.EmploymentReview = ReviewPending
	}
	return true, nil
}

func (f *fakeRequests) LapseReviewItems(context.Context, time.Time, int) (int, error) {
	return 0, nil
}

func (f *fakeRequests) NextReviewItemDue(context.Context) (time.Time, error) {
	return time.Time{}, nil
}

func (f *fakeRequests) ReviewCounts(context.Context, uuid.UUID) (ReviewTally, error) {
	return ReviewTally{}, nil
}

func (f *fakeRequests) RecordEmploymentRejected(_ context.Context, _ Request, reason, _ string) error {
	f.employmentRejections = append(f.employmentRejections, reason)
	return nil
}

func (f *fakeRequests) AddVOG(_ context.Context, req Request, v VOG) (bool, error) {
	if f.stored == nil || f.stored.ID != req.ID || f.stored.SubjectVOG != nil ||
		(f.stored.Status != StatusApproved && f.stored.Status != StatusNeedsReview) {
		return false, nil
	}
	now := time.Now()
	f.stored.SubjectVOG, f.stored.VOGAddedAt = &v, &now
	return true, nil
}

func (f *fakeRequests) RecordVOGRejected(_ context.Context, _ Request, reason string, _ *vog.ResponseCode) error {
	f.vogRejections = append(f.vogRejections, reason)
	return nil
}

func (f *fakeRequests) SetRegisteredAddress(_ context.Context, req Request, addr *Address) error {
	if f.stored != nil && f.stored.ID == req.ID && f.stored.SubjectAddress == nil {
		f.registeredAddress = addr
	}
	return nil
}

func (f *fakeRequests) RegisteredAddress(context.Context, uuid.UUID) (*Address, error) {
	return f.registeredAddress, nil
}

func (f *fakeRequests) LockReview(context.Context, uuid.UUID) (func(), error) {
	return func() {}, nil
}

func (f *fakeRequests) ListPurgeDue(context.Context, int) ([]Request, error) {
	if f.stored == nil || f.stored.PurgedAt != nil || f.stored.PurgeAt == nil || f.stored.PurgeAt.After(time.Now()) || f.purgeDeferred {
		return nil, nil
	}
	return []Request{*f.stored}, nil
}

func (f *fakeRequests) DeferPurge(context.Context, uuid.UUID) error {
	f.purgeDeferrals++
	f.purgeDeferred = true
	return nil
}

func (f *fakeRequests) IdentitySessions(context.Context, uuid.UUID) (map[time.Duration][]string, error) {
	return f.identitySessions, nil
}

func (f *fakeRequests) HeldUntil(context.Context, uuid.UUID, uuid.UUID) (*time.Time, error) {
	return f.heldUntil, nil
}

func (f *fakeRequests) Member(_ context.Context, _, userID uuid.UUID) (Member, error) {
	m, ok := f.members[userID]
	if !ok {
		return Member{}, ErrMemberNotFound
	}
	return m, nil
}

// RecordOutcome is the engine's outcome: an approval after its review opens
// the wallet's review of a statement kept meanwhile, as recordOutcome does.
func (f *fakeRequests) RecordOutcome(ctx context.Context, req Request, sessionID string, status Status, res proofingprovider.Result) error {
	reviewed := f.stored.Status == StatusNeedsReview
	if err := f.recordOutcome(ctx, status, res); err != nil {
		return err
	}
	if emp := f.stored.SubjectEmployment; reviewed && status == StatusApproved && emp != nil {
		if reason := emp.reviewReason(); reason != "" {
			f.stored.Status, f.stored.ReviewReason = StatusNeedsReview, reason
		}
	}
	return nil
}

func (f *fakeRequests) recordOutcome(ctx context.Context, status Status, res proofingprovider.Result) error {
	f.actors = append(f.actors, actorLabel(ctx))
	f.outcomes = append(f.outcomes, status)
	f.results = append(f.results, res)
	f.names = append(f.names, res.Name)
	f.stored.Status = status
	if f.stored.CheckedAt == nil && (status == StatusApproved || status == StatusNeedsReview) {
		checked := time.Now()
		f.stored.CheckedAt = &checked
	}
	f.stored.ProofedName, f.stored.CheckReviewReasons = res.Name, res.ReviewReasons
	f.stored.AssuranceLevel, f.stored.EIDASLevel, f.stored.ErrorCode = res.AssuranceLevel, res.EIDASLevel, res.ErrorCode
	if status == StatusApproved || status == StatusRejected {
		f.stored.expectedBirthDate = ""
	}
	return nil
}

func (f *fakeRequests) GetExternal(_ context.Context, _, id uuid.UUID) (Request, error) {
	if f.stored == nil || f.stored.ID != id || !f.stored.External() {
		return Request{}, ErrRequestNotFound
	}
	return *f.stored, nil
}

func (f *fakeRequests) Get(_ context.Context, _, id uuid.UUID) (Request, error) {
	if f.stored == nil || f.stored.ID != id {
		return Request{}, ErrRequestNotFound
	}
	return *f.stored, nil
}

func (f *fakeRequests) Reread(ctx context.Context, req Request) (Request, error) {
	return f.Get(ctx, req.OrganizationID, req.ID)
}

func (f *fakeRequests) ListDue(_ context.Context, now time.Time, _ int) ([]Request, error) {
	if f.stored == nil || !f.stored.stillOpen() || now.Before(f.stored.session.ExpiresAt) {
		return []Request{}, nil
	}
	return []Request{*f.stored}, nil
}

func (f *fakeRequests) ListWithoutReviewReasons(context.Context, int) ([]Request, error) {
	if f.stored == nil || f.stored.Status != StatusNeedsReview || f.stored.CheckReviewReasons != nil {
		return nil, nil
	}
	return []Request{*f.stored}, nil
}

func (f *fakeRequests) FillReviewReasons(_ context.Context, _ Request, reasons []proofingprovider.ReviewReason) error {
	f.stored.CheckReviewReasons = append([]proofingprovider.ReviewReason{}, reasons...)
	return nil
}

func (f *fakeRequests) NextDeadline(_ context.Context, now time.Time) (time.Time, error) {
	if f.stored == nil || !f.stored.stillOpen() || !now.Before(f.stored.session.ExpiresAt) {
		return time.Time{}, nil
	}
	return f.stored.session.ExpiresAt, nil
}

func (f *fakeRequests) GetBySession(_ context.Context, sessionID string) (Request, error) {
	if f.stored == nil || f.stored.session == nil || f.stored.session.ID != sessionID {
		return Request{}, ErrRequestNotFound
	}
	return *f.stored, nil
}

// testBrowser is the key the test subject's browser sends.
const testBrowser = "test-browser-key-0123456789"

func (f *fakeRequests) SetYiviTransaction(_ context.Context, _ Request, _, transactionID string, browser []byte) error {
	f.stored.yiviBrowser = browser
	f.stored.yiviTransactions = append([]string{transactionID}, f.stored.yiviTransactions...)
	return nil
}

func (f *fakeRequests) ClearYiviTransactions(_ context.Context, _ Request) error {
	f.stored.yiviTransactions = nil
	return nil
}

func (f *fakeRequests) SetDocumentScanTransaction(_ context.Context, _ Request, _, transactionID string) error {
	f.stored.documentScanTransactionID = transactionID
	return nil
}

func (f *fakeRequests) MarkDocumentScanned(_ context.Context, _ Request, _, transactionID string) error {
	if f.stored.documentScanTransactionID != transactionID {
		return ErrSessionOver
	}
	at := time.Now()
	f.stored.DocumentScannedAt = &at
	return nil
}

func (f *fakeRequests) RecordDocumentScanFailed(_ context.Context, _ Request, failure proofingprovider.DocumentScanFailure) error {
	f.scanFailures = append(f.scanFailures, failure)
	return nil
}

func (f *fakeRequests) SetMethod(_ context.Context, _ Request, _ string, method proofingprovider.Method) error {
	if f.stored.Method != "" {
		return ErrSessionOver
	}
	f.stored.Method = method
	return nil
}

func (f *fakeRequests) Stats(context.Context, uuid.UUID, *uuid.UUID, time.Time) ([]StatsRow, error) {
	return []StatsRow{}, nil
}

// fakeAPIKeys stores nothing: Create answers the key it was asked for.
type fakeAPIKeys struct{}

func (fakeAPIKeys) Create(_ context.Context, orgID, _ uuid.UUID, name string, scopes []string) (APIKey, string, error) {
	return APIKey{ID: uuid.New(), OrganizationID: orgID, Name: name, Scopes: scopes}, "yp_live_x", nil
}

func (fakeAPIKeys) List(context.Context, uuid.UUID) ([]APIKey, error) { return nil, nil }

func (fakeAPIKeys) Revoke(context.Context, uuid.UUID, uuid.UUID) (APIKey, error) {
	return APIKey{}, ErrAPIKeyNotFound
}

func (fakeAPIKeys) Secret(context.Context, uuid.UUID, uuid.UUID) (string, error) {
	return "", ErrAPIKeyNotFound
}

func (fakeAPIKeys) Authenticate(context.Context, string) (APIKeyCaller, error) {
	return APIKeyCaller{}, ErrAPIKeyInvalid
}

func (fakeAPIKeys) Touch(context.Context, APIKeyCaller) error { return nil }

// fakeOrgSettings holds the org's settings in memory, and counts the saves of
// the session settings and redirect origins.
type fakeOrgSettings struct {
	settings Settings
	saves    int
	// stale is engine_retention_stale; syncs counts the syncs that ran.
	stale bool
	syncs int
}

func (f *fakeOrgSettings) Get(context.Context, uuid.UUID) (Settings, error) { return f.settings, nil }

func (f *fakeOrgSettings) Save(_ context.Context, _ uuid.UUID, change SessionSettingsChange, legal *LegalRetention, origins *[]string) (Settings, error) {
	f.saves++
	f.settings.Session = change.apply(f.settings.Session)
	if legal != nil {
		if f.settings.LegalRetention != *legal {
			f.stale = true
		}
		f.settings.LegalRetention = *legal
	}
	if origins != nil {
		f.settings.RedirectOrigins = *origins
	}
	return f.settings, nil
}

func (f *fakeOrgSettings) SaveBranding(_ context.Context, _ uuid.UUID, b Branding) (Settings, error) {
	f.settings.Branding = b
	return f.settings, nil
}

func (f *fakeOrgSettings) SyncEngineRetention(ctx context.Context, _ uuid.UUID, sync func(context.Context, Settings) error) error {
	f.syncs++
	if err := sync(ctx, f.settings); err != nil {
		return err
	}
	f.stale = false
	return nil
}

func (f *fakeOrgSettings) MarkEngineRetentionStale(context.Context, uuid.UUID) error {
	f.stale = true
	return nil
}

func (f *fakeOrgSettings) StaleEngineRetention(context.Context) ([]uuid.UUID, error) {
	if !f.stale {
		return nil, nil
	}
	return []uuid.UUID{testOrg.ID}, nil
}

type fakeIPS struct {
	// identity is who SessionIdentity reads off the document; Anna Jansen,
	// born testBirthDate, when unset.
	identity    proofingprovider.Identity
	flows       []proofingprovider.Flow
	flowLists   int
	decisions   []proofingprovider.ReviewDecision
	sessionKeys []proofingprovider.Tenant
	statusReads int
	resultReads int
	result      proofingprovider.Result
	resultErr   error
	// flowVersions answers ListFlowVersions when set.
	flowVersions []proofingprovider.Flow
	// identityErr fails SessionIdentity alone, after a status read succeeded.
	identityErr    error
	identityReads  int
	sessions       []proofingprovider.SessionInput
	sessionExpires time.Time
	createdFlows   []proofingprovider.FlowSpec
	versions       []string
	// noClaim makes a created session come without a vcmrtd link.
	noClaim bool
	// references are the Yivi disclosures handed to IPS as face references.
	references []proofingprovider.Reference
	// documentPhotos are the document photos handed to IPS; referenceErr and
	// documentPhotoErr fail those calls.
	documentPhotos   []proofingprovider.DocumentPhoto
	referenceErr     error
	documentPhotoErr error
	// scanFailures are the scans FailDocumentScan failed the session on.
	scanFailures []proofingprovider.DocumentScanFailure
	// chosen are the apps ChooseMethod set.
	chosen []proofingprovider.Method
	// handovers counts fresh claim links asked for; handoverErr fails them.
	// slotClaimed makes the link a handover from a phone that held the session.
	handovers   int
	handoverErr error
	slotClaimed bool
	// cancels and deletes count the sessions ended and erased at IPS.
	cancels   int
	cancelErr error
	deletes   int
	deleteErr error
	// decideErr fails a review decision.
	decideErr error
	// retentions records each SetSessionsRetention; retentionErr fails them.
	retentions   []engineRetentionCall
	retentionErr error
	// onCreate runs as a session is created: what happens meanwhile.
	onCreate func()
}

// engineRetentionCall is one SetSessionsRetention.
type engineRetentionCall struct {
	ids       []string
	retention time.Duration
}

func (f *fakeIPS) SetSessionsRetention(_ context.Context, _ proofingprovider.Tenant, ids []string, retention time.Duration) error {
	f.retentions = append(f.retentions, engineRetentionCall{ids: ids, retention: retention})
	return f.retentionErr
}

func (f *fakeIPS) SessionIdentity(_ context.Context, _ proofingprovider.Tenant, _, _ string) (proofingprovider.Identity, error) {
	f.resultReads++
	f.identityReads++
	id := proofingprovider.Identity{GivenName: "Anna", FamilyName: "Jansen", BirthDate: testBirthDate}
	if f.identity.FamilyName != "" {
		id = f.identity
	}
	id.Result = f.result
	return id, cmp.Or(f.identityErr, f.resultErr)
}

func (f *fakeIPS) CancelSession(context.Context, proofingprovider.Tenant, string, string) error {
	f.cancels++
	return f.cancelErr
}

func (f *fakeIPS) DeleteSession(context.Context, proofingprovider.Tenant, string, string) error {
	f.deletes++
	return f.deleteErr
}

func (f *fakeIPS) SessionHandover(_ context.Context, _ proofingprovider.Tenant, sessionID, _ string) (proofingprovider.Claim, error) {
	f.handovers++
	if f.handoverErr != nil {
		return proofingprovider.Claim{}, f.handoverErr
	}
	return proofingprovider.Claim{DeepLink: "vcmrtd://verify?handover=fresh-" + sessionID, ExpiresAt: time.Now().Add(time.Minute), Handover: f.slotClaimed}, nil
}

func (f *fakeIPS) ChooseMethod(_ context.Context, _ proofingprovider.Tenant, sessionID, _ string, method proofingprovider.Method) (proofingprovider.Session, error) {
	f.chosen = append(f.chosen, method)
	sess := proofingprovider.Session{ID: sessionID, ExpiresAt: f.sessionExpires}
	if method == proofingprovider.MethodIdem {
		sess.Claim = &proofingprovider.Claim{DeepLink: "vcmrtd://verify?handover=" + sessionID, ExpiresAt: time.Now().Add(time.Minute)}
	}
	return sess, nil
}

func (f *fakeIPS) ListFlows(context.Context, proofingprovider.Tenant) ([]proofingprovider.Flow, error) {
	f.flowLists++
	return f.flows, nil
}

func (f *fakeIPS) CreateFlow(_ context.Context, _ proofingprovider.Tenant, in proofingprovider.FlowSpec) (proofingprovider.Flow, error) {
	f.createdFlows = append(f.createdFlows, in)
	return proofingprovider.Flow{FlowSpec: in, ID: "new", Version: 1, Active: true}, nil
}

func (*fakeIPS) CheckFlow(_ context.Context, _ proofingprovider.Tenant, in proofingprovider.FlowSpec) (proofingprovider.Flow, error) {
	return proofingprovider.Flow{FlowSpec: in, BrowserOnly: proofingprovider.BrowserOnly(in)}, nil
}

func (f *fakeIPS) CreateFlowVersion(_ context.Context, _ proofingprovider.Tenant, id string, in proofingprovider.FlowSpec) (proofingprovider.Flow, error) {
	if !slices.ContainsFunc(f.flows, func(fl proofingprovider.Flow) bool { return fl.ID == id }) {
		return proofingprovider.Flow{}, proofingprovider.ErrNotFound
	}
	f.versions = append(f.versions, id)
	f.createdFlows = append(f.createdFlows, in)
	return proofingprovider.Flow{FlowSpec: in, ID: id, Version: 2, Active: true}, nil
}

func (f *fakeIPS) ListFlowVersions(_ context.Context, _ proofingprovider.Tenant, id string) ([]proofingprovider.Flow, error) {
	if f.flowVersions != nil {
		return f.flowVersions, nil
	}
	return []proofingprovider.Flow{{ID: id, Version: 1}, {ID: id, Version: 2, Active: true}}, nil
}

func (*fakeIPS) ActivateFlowVersion(_ context.Context, _ proofingprovider.Tenant, id string, version int) (proofingprovider.Flow, error) {
	return proofingprovider.Flow{ID: id, Version: version, Active: true}, nil
}

func (f *fakeIPS) CreateSession(_ context.Context, tenant proofingprovider.Tenant, in proofingprovider.SessionInput) (proofingprovider.Session, error) {
	if f.onCreate != nil {
		f.onCreate()
	}
	f.sessions = append(f.sessions, in)
	f.sessionKeys = append(f.sessionKeys, tenant)
	id := "ses-" + in.ClientReference
	sess := proofingprovider.Session{ID: id, Token: "tok", ExpiresAt: f.sessionExpires, FlowVersion: testPinnedVersion}
	if !f.noClaim {
		sess.Claim = &proofingprovider.Claim{DeepLink: "vcmrtd://verify?handover=" + id, ExpiresAt: time.Now().Add(time.Minute)}
	}
	return sess, nil
}

func (f *fakeIPS) SessionStatus(context.Context, proofingprovider.Tenant, string, string) (proofingprovider.Result, error) {
	f.statusReads++
	res := f.result
	res.Name = ""
	return res, f.resultErr
}

func (f *fakeIPS) SessionResult(context.Context, proofingprovider.Tenant, string, string) (proofingprovider.Result, error) {
	f.resultReads++
	return f.result, f.resultErr
}

func (f *fakeIPS) SubmitReference(_ context.Context, _ proofingprovider.Tenant, _, _ string, ref proofingprovider.Reference) (proofingprovider.YiviDisclosure, error) {
	if f.referenceErr != nil {
		return proofingprovider.YiviDisclosure{}, f.referenceErr
	}
	f.references = append(f.references, ref)
	return proofingprovider.YiviDisclosure{OK: true}, nil
}

func (f *fakeIPS) FailDocumentScan(_ context.Context, _ proofingprovider.Tenant, _, _ string, failure proofingprovider.DocumentScanFailure) error {
	f.scanFailures = append(f.scanFailures, failure)
	return nil
}

func (f *fakeIPS) SubmitDocumentPhoto(_ context.Context, _ proofingprovider.Tenant, _, _ string, photo proofingprovider.DocumentPhoto) error {
	if f.documentPhotoErr != nil {
		return f.documentPhotoErr
	}
	f.documentPhotos = append(f.documentPhotos, photo)
	return nil
}

// fakeVerifier is the OpenID4VP verifier: a presentation stays pending until
// presentation is set.
var errUnusable = errors.New("unusable presentation")

type fakeVerifier struct {
	started      int
	presentation *openid4vpverifier.Presentation
	// finished is the one transaction presentation answers; empty for any.
	finished string
	// failed is the one transaction that cannot be used.
	failed string
	polled []string
	// claims are each start's extra claims, requests each start.
	claims   [][]string
	requests []openid4vpverifier.ProofingRequest
}

func (f *fakeVerifier) StartProofing(_ context.Context, req openid4vpverifier.ProofingRequest) (openid4vpverifier.Session, error) {
	f.started++
	f.claims = append(f.claims, req.Claims)
	f.requests = append(f.requests, req)
	return openid4vpverifier.Session{TransactionID: "tx-" + strconv.Itoa(f.started), WalletLink: "openid4vp://?request_uri=x"}, nil
}

func (f *fakeVerifier) Result(_ context.Context, transactionID string) (openid4vpverifier.Presentation, error) {
	f.polled = append(f.polled, transactionID)
	if transactionID == f.failed {
		return openid4vpverifier.Presentation{}, errUnusable
	}
	if f.presentation == nil || (f.finished != "" && f.finished != transactionID) {
		return openid4vpverifier.Presentation{}, openid4vpverifier.ErrPending
	}
	return *f.presentation, nil
}

// DecideReview settles the session the way IPS does: the next read has the outcome.
func (f *fakeIPS) DecideReview(_ context.Context, _ proofingprovider.Tenant, _, _ string, d proofingprovider.ReviewDecision) error {
	if f.decideErr != nil {
		return f.decideErr
	}
	f.decisions = append(f.decisions, d)
	if f.result.Status != proofingprovider.StatusNeedsReview {
		return &proofingprovider.RejectedError{Status: 409, Message: "not under review"}
	}
	f.result = proofingprovider.Result{Status: proofingprovider.StatusRejected, ErrorCode: d.ErrorCode}
	if d.Approve {
		f.result = proofingprovider.Result{Status: proofingprovider.StatusApproved, EIDASLevel: eidasSubstantial}
	}
	return nil
}

type sentMail struct {
	to, orgName, requester, deepLink string
	validFor                         time.Duration
	mail                             email.ProofingMail
}

type fakeMailer struct {
	sent []sentMail
	err  error
}

func (f *fakeMailer) SendIdentityProofingRequested(_ context.Context, _ uuid.UUID, m email.ProofingMail) error {
	f.sent = append(f.sent, sentMail{
		to: m.To, orgName: m.OrgName, requester: m.RequesterName, deepLink: m.DeepLink, validFor: m.ValidFor, mail: m,
	})
	return f.err
}

// testFlow is a flow on steps that requests the document data when its steps
// scan the document, as a flow the editor saves with everything ticked.
func testFlow(id, name string, steps []string, selfieLocation string) proofingprovider.Flow {
	var attributes []string
	if slices.Contains(steps, "document_capture") {
		attributes = []string{attributeDocument}
	}
	return proofingprovider.Flow{
		Name: name, Steps: steps, SelfieLocation: selfieLocation, RequestedAttributes: attributes,
		ID: id, Version: 1, Active: true,
	}
}

func withFaceProvider(f proofingprovider.Flow, provider string) proofingprovider.Flow {
	f.FaceProvider = provider
	return f
}

var (
	// appFlow's face check runs on Regula, so the Yivi app can run it too.
	appFlow  = withFaceProvider(testFlow("f-app", "Passport + face", []string{"nfc_read", "face_match"}, "native"), faceProviderRegula)
	chipFlow = testFlow("f-chip", "Passport only", []string{"document_capture", "nfc_read"}, "native")
	// browserFlow captures the face in a browser a recipient cannot reach.
	browserFlow = testFlow("f-web", "Web selfie", []string{"selfie"}, selfieLocationBrowser)

	testOrg     = Org{ID: uuid.New(), Name: "Acme BV"}
	alex        = Member{UserID: uuid.New(), Name: "Alex Jansen", Email: "alex@example.org", Role: "admin", MemberType: "employee"}
	testSession = SessionTTL
	// sam is an org admin, who may send an external person any flow.
	sam = Requester{UserID: uuid.New(), Name: "Sam", Admin: true}
)

// testPinnedVersion is the flow version the fake IPS pins a session to, newer
// than the listed one a request is sent on.
const testPinnedVersion = 2

type fixture struct {
	svc         *Service
	settings    *fakeSettings
	requests    *fakeRequests
	orgSettings *fakeOrgSettings
	ips         *fakeIPS
	verifier    *fakeVerifier
	mailer      *fakeMailer
}

// newFixture builds a service over fakes: appFlow is made available to
// members as the org's default; alex is a member.
func newFixture() fixture {
	f := fixture{
		settings: &fakeSettings{selection: FlowSelection{FlowIDs: []string{appFlow.ID}, DefaultFlowID: appFlow.ID}},
		requests: &fakeRequests{members: map[uuid.UUID]Member{alex.UserID: alex}},
		ips: &fakeIPS{
			flows: []proofingprovider.Flow{appFlow, chipFlow, browserFlow}, sessionExpires: time.Now().Add(testSession),
			result: proofingprovider.Result{Status: proofingprovider.StatusCreated},
		},
		orgSettings: &fakeOrgSettings{settings: defaultSettings(testOrg.ID)},
		verifier:    &fakeVerifier{},
		mailer:      &fakeMailer{},
	}
	f.orgSettings.settings.OrgName = testOrg.Name
	f.svc = NewService(Stores{Settings: f.settings, Requests: f.requests, OrgSettings: f.orgSettings, APIKeys: fakeAPIKeys{}},
		f.ips, f.verifier, f.mailer)
	return f
}

func (f fixture) send(t *testing.T) Sent {
	t.Helper()
	sent, err := f.svc.CreateRequest(context.Background(), testOrg, Requester{UserID: uuid.New(), Name: "Sam"},
		NewRequest{SubjectUserID: alex.UserID, FlowID: appFlow.ID})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	return sent
}

// reconcile is IPS reporting a change to the sent request's session, then a
// list read of the request.
func (f fixture) reconcile(t *testing.T) Request {
	t.Helper()
	if f.requests.stored == nil || f.requests.stored.session == nil {
		t.Fatal("reconcile: no request with a session was sent")
	}
	f.svc.SessionChanged(context.Background(), f.requests.stored.session.ID)
	reqs, err := f.svc.Requests(context.Background(), testOrg.ID, RequestFilter{})
	if err != nil || len(reqs) != 1 {
		t.Fatalf("Requests = %+v, %v; want the one request", reqs, err)
	}
	return reqs[0]
}

func TestFlowsAppliesSelection(t *testing.T) {
	f := newFixture()
	all, err := f.svc.Flows(context.Background(), testOrg, FlowsAll)
	if err != nil {
		t.Fatalf("Flows(all): %v", err)
	}
	if len(all) != 3 || !all[0].Allowed || !all[0].Default || all[1].Allowed || all[1].Default {
		t.Errorf("admin view = %+v; want every flow with only appFlow allowed and default", all)
	}
	members, err := f.svc.Flows(context.Background(), testOrg, FlowsAllowed)
	if err != nil {
		t.Fatalf("Flows(members): %v", err)
	}
	if len(members) != 1 || members[0].ID != appFlow.ID {
		t.Errorf("member view = %+v; want only appFlow", members)
	}
}

// The org's default flow is not one of the flows members may use.
func TestFlowsDefaultIsIndependent(t *testing.T) {
	f := newFixture()
	f.settings.selection = FlowSelection{FlowIDs: []string{appFlow.ID}, DefaultFlowID: chipFlow.ID}
	all, err := f.svc.Flows(context.Background(), testOrg, FlowsAll)
	if err != nil {
		t.Fatalf("Flows: %v", err)
	}
	if all[0].Default || !all[0].Allowed || !all[1].Default || all[1].Allowed {
		t.Errorf("flows = %+v; want appFlow allowed, chipFlow the default", all)
	}
}

func TestConfigureFlowsValidates(t *testing.T) {
	cases := map[string]struct {
		sel  FlowSelection
		want error
	}{
		"allowed with default": {FlowSelection{FlowIDs: []string{appFlow.ID, chipFlow.ID}, DefaultFlowID: chipFlow.ID}, nil},
		"none":                 {FlowSelection{}, nil},
		"no default":           {FlowSelection{FlowIDs: []string{appFlow.ID}}, nil},
		"default not allowed":  {FlowSelection{FlowIDs: []string{appFlow.ID}, DefaultFlowID: chipFlow.ID}, nil},
		"default without any":  {FlowSelection{DefaultFlowID: appFlow.ID}, nil},
		"unknown flow":         {FlowSelection{FlowIDs: []string{"nope"}}, ErrFlowNotFound},
		"unknown default":      {FlowSelection{DefaultFlowID: "nope"}, ErrFlowNotFound},
		"browser selfie":       {FlowSelection{FlowIDs: []string{browserFlow.ID}}, ErrFlowNotCompletable},
		"browser default":      {FlowSelection{DefaultFlowID: browserFlow.ID}, ErrFlowNotCompletable},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture()
			before := f.settings.selection
			err := f.svc.ConfigureFlows(context.Background(), testOrg, tc.sel)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if tc.want != nil && !slices.Equal(f.settings.selection.FlowIDs, before.FlowIDs) {
				t.Errorf("a refused selection was saved: %+v", f.settings.selection)
			}
		})
	}
}

func TestConfigureFlowsDedupes(t *testing.T) {
	f := newFixture()
	sel := FlowSelection{FlowIDs: []string{chipFlow.ID, chipFlow.ID}, DefaultFlowID: chipFlow.ID}
	if err := f.svc.ConfigureFlows(context.Background(), testOrg, sel); err != nil {
		t.Fatalf("ConfigureFlows: %v", err)
	}
	if !slices.Equal(f.settings.selection.FlowIDs, []string{chipFlow.ID}) {
		t.Errorf("saved = %v, want the flow once", f.settings.selection.FlowIDs)
	}
}

func TestCreateRequestValidates(t *testing.T) {
	cases := map[string]struct {
		in   NewRequest
		want error
	}{
		"not a member":   {NewRequest{SubjectUserID: uuid.New(), FlowID: appFlow.ID}, ErrMemberNotFound},
		"unknown flow":   {NewRequest{SubjectUserID: alex.UserID, FlowID: "nope"}, ErrFlowNotFound},
		"browser selfie": {NewRequest{SubjectUserID: alex.UserID, FlowID: browserFlow.ID}, ErrFlowNotCompletable},
		"not allowed":    {NewRequest{SubjectUserID: alex.UserID, FlowID: chipFlow.ID}, ErrFlowNotAllowed},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) { assertRequestRefused(t, Requester{UserID: uuid.New()}, tc.in, tc.want) })
	}
}

// assertRequestRefused sends in as by and wants it refused with want, before
// any session is opened or mail sent.
func assertRequestRefused(t *testing.T, by Requester, in NewRequest, want error) {
	t.Helper()
	f := newFixture()
	_, err := f.svc.CreateRequest(context.Background(), testOrg, by, in)
	if !errors.Is(err, want) {
		t.Errorf("err = %v, want %v", err, want)
	}
	if len(f.ips.sessions) != 0 || len(f.mailer.sent) != 0 {
		t.Errorf("a refused request created a session or sent mail")
	}
}

// Sending creates the IPS session on the request's id and flow, with the
// session TTL, and mails its vcmrtd deep link: the mail is the session.
func TestCreateRequestMailsDeepLink(t *testing.T) {
	f := newFixture()
	sent := f.send(t)

	if len(f.ips.sessions) != 1 || f.ips.sessions[0].TTL != SessionTTL ||
		f.ips.sessions[0].ClientReference != sent.Request.ID.String() || f.ips.sessions[0].FlowID != appFlow.ID {
		t.Fatalf("sessions = %+v, want one on the request id and flow, with the session TTL", f.ips.sessions)
	}
	stored := f.requests.created[0]
	if !stored.LinkExpiresAt.Equal(f.ips.sessionExpires) || stored.Subject.Email != alex.Email || stored.Flow.Version != 1 {
		t.Errorf("stored = %+v; want it to end with the session, sent to alex on the listed version", stored)
	}
	if len(f.requests.attached) != 1 {
		t.Errorf("attached = %+v, want the new session on the new request", f.requests.attached)
	}
	if at := sent.Request.SessionExpiresAt(time.Now()); at == nil || !at.Equal(f.ips.sessionExpires) ||
		sent.Request.FlowVersion != testPinnedVersion {
		t.Errorf("sent = %+v; want the session's deadline, on the pinned version", sent.Request)
	}
	if !sent.MailSent || len(f.mailer.sent) != 1 {
		t.Fatalf("mail sent = %v (%d mails), want one", sent.MailSent, len(f.mailer.sent))
	}
	mail := f.mailer.sent[0]
	if mail.to != alex.Email || mail.deepLink != "vcmrtd://verify?handover=ses-"+sent.Request.ID.String() || mail.validFor != SessionTTL {
		t.Errorf("mail = %+v, want the session's deep link, valid for the session TTL", mail)
	}
}

// A session IPS offers no vcmrtd link for cannot be mailed, so nothing is stored.
func TestNoDeepLinkStoresNothing(t *testing.T) {
	f := newFixture()
	f.ips.noClaim = true
	_, err := f.svc.CreateRequest(context.Background(), testOrg, Requester{UserID: uuid.New()},
		NewRequest{SubjectUserID: alex.UserID, FlowID: appFlow.ID})
	if err == nil || len(f.requests.created) != 0 || len(f.mailer.sent) != 0 {
		t.Errorf("err = %v, created = %d, mails = %d; want an error and nothing stored or sent",
			err, len(f.requests.created), len(f.mailer.sent))
	}
}

func TestCreateRequestFailedMail(t *testing.T) {
	f := newFixture()
	f.mailer.err = errors.New("smtp down")
	if sent := f.send(t); sent.MailSent {
		t.Error("a failed mail reported as sent")
	}
	if len(f.requests.created) != 1 {
		t.Error("the request was not stored")
	}
}

// A session IPS ends undecided (expired, or cancelled) ends the request with
// it: the mail was the session, so there is nothing to start again.
func TestUndecidedEndExpiresRequest(t *testing.T) {
	for _, status := range []proofingprovider.Status{proofingprovider.StatusExpired, proofingprovider.StatusCancelled} {
		t.Run(string(status), func(t *testing.T) {
			f := newFixture()
			f.send(t)
			f.ips.result = proofingprovider.Result{Status: status}
			req := f.reconcile(t)
			if f.requests.ended != 1 || req.SessionExpiresAt(time.Now()) != nil || req.EffectiveStatus(time.Now()) != StatusExpired {
				t.Errorf("ended = %d, request = %+v; want the session ended and the request expired", f.requests.ended, req)
			}
			f.reconcile(t)
			if f.requests.ended != 1 || len(f.ips.sessions) != 1 {
				t.Errorf("ended = %d, sessions = %d; want the end recorded once and no new session", f.requests.ended, len(f.ips.sessions))
			}
		})
	}
}

// Why the engine sent a check to review shows while it waits, not after.
func TestCheckReviewReasonsShownWhileInReview(t *testing.T) {
	f := newFixture()
	f.send(t)
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusNeedsReview, ReviewReasons: []proofingprovider.ReviewReason{{Code: "document_zones_mismatch", Fields: []string{"surname"}}}}
	req := f.reconcile(t)
	if got := newRequestResponse(req, time.Now()).CheckReviewReasons; len(got) != 1 || got[0].Code != "document_zones_mismatch" || !slices.Equal(got[0].Fields, []string{"surname"}) {
		t.Errorf("in review: reasons %+v, want the engine's", got)
	}
	req.Status = StatusApproved
	if got := newRequestResponse(req, time.Now()).CheckReviewReasons; got != nil {
		t.Errorf("approved: reasons %+v, want none", got)
	}
}

func TestReviewEndExpiresRequest(t *testing.T) {
	f := newFixture()
	f.send(t)
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusNeedsReview}
	if req := f.reconcile(t); req.Status != StatusNeedsReview || !req.needsReconcile() {
		t.Fatalf("request = %+v; want needs_review, still reconciled", req)
	}
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusExpired}
	req := f.reconcile(t)
	if f.requests.ended != 1 || req.EffectiveStatus(time.Now()) != StatusExpired || req.needsReconcile() {
		t.Errorf("ended = %d, request = %+v; want the review ended, expired and no longer reconciled", f.requests.ended, req)
	}
}

func TestReconcileOutcomeOnce(t *testing.T) {
	f := newFixture()
	f.send(t)

	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusOpened}
	for range 2 {
		f.reconcile(t)
	}
	if f.requests.started != 1 {
		t.Errorf("started = %d, want once", f.requests.started)
	}

	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusApproved, AssuranceLevel: "high", EIDASLevel: "substantial"}
	for range 2 {
		if req := f.reconcile(t); req.Status != StatusApproved {
			t.Fatalf("status = %s, want approved", req.Status)
		}
	}
	if len(f.requests.outcomes) != 1 {
		t.Errorf("outcomes recorded = %v, want one", f.requests.outcomes)
	}
}

func withRequiredAssurance(f proofingprovider.Flow, level string) proofingprovider.Flow {
	f.RequiredAssuranceLevel = level
	return f
}

// IPS approves on its checks alone; the wallet holds the approval to the
// level the flow demanded and rejects one that falls short.
func TestApprovalBelowLevelRejected(t *testing.T) {
	for name, tc := range map[string]struct {
		required, achieved string
		want               Status
		wantCode           string
	}{
		"no requirement":      {"", "", StatusApproved, ""},
		"met exactly":         {"substantial", "substantial", StatusApproved, ""},
		"exceeded":            {"low", "substantial", StatusApproved, ""},
		"below":               {"substantial", "low", StatusRejected, errorAssuranceNotMet},
		"no level achieved":   {"low", "", StatusRejected, errorAssuranceNotMet},
		"unknown requirement": {"extreme", "substantial", StatusRejected, errorAssuranceNotMet},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture()
			f.ips.flows[0] = withRequiredAssurance(appFlow, tc.required)
			f.send(t)
			f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusApproved, EIDASLevel: tc.achieved, Name: "Anna Jansen"}
			req := f.reconcile(t)
			if req.Status != tc.want || req.ErrorCode != tc.wantCode {
				t.Errorf("status = %s, code = %q; want %s, %q", req.Status, req.ErrorCode, tc.want, tc.wantCode)
			}
			if len(f.requests.outcomes) != 1 || f.requests.outcomes[0] != tc.want {
				t.Errorf("outcomes recorded = %v, want [%s]", f.requests.outcomes, tc.want)
			}
		})
	}
}

// A Yivi session reaches only yiviEIDASLevel: IPS does not score it, so the
// wallet records that level.
func TestYiviAssurance(t *testing.T) {
	f := newFixture()
	f.ips.flows[0] = withRequiredAssurance(appFlow, eidasLow)
	f.sendYivi(t)
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusApproved, Method: proofingprovider.MethodYivi}
	if req := f.reconcile(t); req.Status != StatusApproved || req.EIDASLevel != yiviEIDASLevel {
		t.Errorf("status = %s, eIDAS = %q; want approved at %q", req.Status, req.EIDASLevel, yiviEIDASLevel)
	}
	if got := f.requests.results[0].EIDASLevel; got != yiviEIDASLevel {
		t.Errorf("recorded eIDAS level = %q, want %q", got, yiviEIDASLevel)
	}
}

func TestMeetsAssurance(t *testing.T) {
	for _, tc := range []struct {
		achieved, required string
		want               bool
	}{
		{"", "", true},
		{"low", "", true},
		{"low", "low", true},
		{"substantial", "low", true},
		{"high", "substantial", true},
		{"low", "substantial", false},
		{"", "low", false},
		{"bogus", "low", false},
		{"high", "bogus", false},
	} {
		if got := meetsAssurance(tc.achieved, tc.required); got != tc.want {
			t.Errorf("MeetsAssurance(%q, %q) = %v, want %v", tc.achieved, tc.required, got, tc.want)
		}
	}
}

func TestRequestsSurviveIPSOutage(t *testing.T) {
	f := newFixture()
	f.send(t)
	f.ips.resultErr = errors.New("unreachable")
	if req := f.reconcile(t); req.Status != StatusPending {
		t.Errorf("status = %s; want the last known status and no error", req.Status)
	}
}

func TestEffectiveStatusExpiry(t *testing.T) {
	over := &ipsSession{ID: "s", ExpiresAt: time.Now().Add(-time.Minute)}
	for status, want := range map[Status]Status{
		StatusPending: StatusExpired, StatusInProgress: StatusExpired,
		StatusApproved: StatusApproved, StatusNeedsReview: StatusNeedsReview,
	} {
		if got := (Request{Status: status, session: over}).EffectiveStatus(time.Now()); got != want {
			t.Errorf("%s past its session = %s, want %s", status, got, want)
		}
	}
	ended := time.Now()
	gaveUp := Request{Status: StatusNeedsReview, session: &ipsSession{ID: "s", ExpiresAt: time.Now().Add(-time.Minute), EndedAt: &ended}}
	if got := gaveUp.EffectiveStatus(time.Now()); got != StatusExpired {
		t.Errorf("a review IPS ended = %s, want expired", got)
	}
	running := Request{Status: StatusInProgress, session: &ipsSession{ID: "s", ExpiresAt: time.Now().Add(time.Minute)}}
	if got := running.EffectiveStatus(time.Now()); got != StatusInProgress {
		t.Errorf("a running session = %s, want in_progress", got)
	}
}

// A list narrows to any status a request can read in, the derived expired and
// cancelled included, and to no other.
func TestStatusKnown(t *testing.T) {
	for status, want := range map[Status]bool{
		StatusPending: true, StatusInProgress: true, StatusApproved: true,
		StatusRejected: true, StatusNeedsReview: true,
		StatusExpired: true, StatusCancelled: true, Status("done"): false, Status(""): false,
	} {
		if got := status.known(); got != want {
			t.Errorf("%q.known() = %v, want %v", status, got, want)
		}
	}
}

func TestCompletable(t *testing.T) {
	if !flowCompletable(testFlow("a", "a", []string{"document_capture", "nfc_read"}, selfieLocationBrowser)) {
		t.Error("a flow without face steps needs no browser")
	}
	if flowCompletable(testFlow("b", "b", []string{"nfc_read", "face_match"}, selfieLocationBrowser)) {
		t.Error("a browser face step cannot be reached by a recipient")
	}
	if flowCompletable(testFlow("c", "c", []string{"face_verification"}, selfieLocationNative)) {
		t.Error("a face step without the chip needs a reference photo the wallet does not have")
	}
	if !flowCompletable(testFlow("d", "d", []string{"document_capture", "nfc_read", "document_photo"}, "")) {
		t.Error("the Idem app photographs the document")
	}
}

func TestFlowCaptureFaceInApp(t *testing.T) {
	f := newFixture()
	face := proofingprovider.FlowSpec{Name: "Face", Steps: []string{"document_capture", "nfc_read", "face_verification"}, SelfieLocation: selfieLocationBrowser}
	if _, err := f.svc.CreateFlow(context.Background(), testOrg, face); err != nil {
		t.Fatalf("CreateFlow: %v", err)
	}
	chip := proofingprovider.FlowSpec{Name: "Chip", Steps: []string{"document_capture", "nfc_read"}}
	edited, err := f.svc.EditFlow(context.Background(), testOrg, chipFlow.ID, chip)
	if err != nil || edited.Version != 2 {
		t.Fatalf("EditFlow = %+v, %v", edited, err)
	}
	if got := f.ips.createdFlows[0].SelfieLocation; got != selfieLocationNative {
		t.Errorf("face flow selfieLocation = %q, want native", got)
	}
	if got := f.ips.createdFlows[1].SelfieLocation; got != "" {
		t.Errorf("chip-only flow selfieLocation = %q, want none", got)
	}
	want := []string{audit.IdentityProofingFlowCreated, audit.IdentityProofingFlowVersionCreated}
	if !slices.Equal(f.settings.flowEvents, want) {
		t.Errorf("flow audits = %v, want %v", f.settings.flowEvents, want)
	}
}

func TestCreateFlowFaceProvider(t *testing.T) {
	f := newFixture()
	face := proofingprovider.FlowSpec{Name: "Face", Steps: []string{"document_capture", "nfc_read", "face_verification"}, FaceProvider: faceProviderRegula}
	chip := proofingprovider.FlowSpec{Name: "Chip", Steps: []string{"document_capture", "nfc_read"}, FaceProvider: "regula"}
	for _, spec := range []proofingprovider.FlowSpec{face, chip} {
		if _, err := f.svc.CreateFlow(context.Background(), testOrg, spec); err != nil {
			t.Fatalf("CreateFlow(%s): %v", spec.Name, err)
		}
	}
	if got := f.ips.createdFlows[0].FaceProvider; got != faceProviderRegula {
		t.Errorf("face flow faceProvider = %q, want regula", got)
	}
	if got := f.ips.createdFlows[1].FaceProvider; got != "" {
		t.Errorf("chip-only flow faceProvider = %q, want none", got)
	}
	unset := face
	unset.FaceProvider = ""
	if _, err := f.svc.CreateFlow(context.Background(), testOrg, unset); err != nil {
		t.Fatalf("CreateFlow(no provider): %v", err)
	}
	if got := f.ips.createdFlows[2].FaceProvider; got != faceProviderRegula {
		t.Errorf("face flow without a provider = %q, want regula", got)
	}
	// The wallet runs no face engine of its own.
	for _, provider := range []string{"iris", "Iris", faceProviderEngine} {
		bad := face
		bad.FaceProvider = provider
		if _, err := f.svc.CreateFlow(context.Background(), testOrg, bad); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("CreateFlow(%s) = %v, want ErrInvalidInput", provider, err)
		}
	}
}

// A flow's own session lifetime replaces the org's, in the session and in the
// mail's validity; a flow without one follows the org's.
func TestFlowSessionLifetime(t *testing.T) {
	f := newFixture()
	f.orgSettings.settings.Session.SessionTTL = 5 * time.Minute
	f.ips.flows[0].SessionTTLSeconds = int((2 * time.Minute) / time.Second)

	f.send(t)
	f.sendExternal(t, "anna@example.org", "")

	if got := f.ips.sessions[0].TTL; got != 2*time.Minute {
		t.Errorf("session of a flow with its own lifetime = %v, want 2m0s", got)
	}
	if got := f.mailer.sent[0].validFor; got != 2*time.Minute {
		t.Errorf("mail valid for %v, want the flow's 2m0s", got)
	}
	if got := f.ips.sessions[1].TTL; got != 5*time.Minute {
		t.Errorf("session of a flow without one = %v, want the org's 5m0s", got)
	}
}

func TestHostedFlowSessionLifetime(t *testing.T) {
	f := newFixture()
	f.orgSettings.settings.Session.SessionTTL = 5 * time.Minute
	f.ips.flows[0].SessionTTLSeconds = int((2 * time.Minute) / time.Second)
	_, token := f.sendHosted(t)

	started, err := f.svc.StartHosted(context.Background(), token, proofingprovider.MethodIdem)
	if err != nil {
		t.Fatalf("StartHosted: %v", err)
	}
	if got := f.ips.sessions[0].TTL; got != 2*time.Minute {
		t.Errorf("hosted session = %v, want the flow's 2m0s", got)
	}
	if got := f.requests.stored.session.TTL; got != 2*time.Minute || started.Request.session.TTL != got {
		t.Errorf("kept session lifetime = %v (start %v), want the flow's 2m0s", got, started.Request.session.TTL)
	}
}

// The lifetime a request keeps for its session is the one the provider gave
// it, else the one it was asked for.
func TestWithSessionTTL(t *testing.T) {
	asked := 10 * time.Minute
	if got := withSessionTTL(proofingprovider.Session{TTL: 15 * time.Minute}, asked).TTL; got != 15*time.Minute {
		t.Errorf("provider's lifetime = %v, want 15m0s", got)
	}
	if got := withSessionTTL(proofingprovider.Session{}, asked).TTL; got != asked {
		t.Errorf("unsaid lifetime = %v, want the asked %v", got, asked)
	}
}

func TestFlowSessionTTLAllowed(t *testing.T) {
	spec := proofingprovider.FlowSpec{Name: "Chip", Steps: []string{"document_capture", "nfc_read"}}
	for seconds, want := range map[int]bool{
		0: true, 120: true, 300: true, 600: true,
		-120: false, 60: false, 900: false,
		// Multiplied by time.Second this wraps to two minutes.
		1<<55 + 120: false,
	} {
		f := newFixture()
		spec.SessionTTLSeconds = seconds
		_, err := f.svc.CreateFlow(context.Background(), testOrg, spec)
		if (err == nil) != want {
			t.Errorf("CreateFlow(sessionTtlSeconds %d) = %v, want accepted %v", seconds, err, want)
		}
		if err != nil && !errors.Is(err, ErrInvalidInput) {
			t.Errorf("CreateFlow(sessionTtlSeconds %d) = %v, want ErrInvalidInput", seconds, err)
		}
	}
}

func TestEditUnknownFlowIsNotFound(t *testing.T) {
	f := newFixture()
	_, err := f.svc.EditFlow(context.Background(), testOrg, "nope", proofingprovider.FlowSpec{Name: "x", Steps: []string{"nfc_read"}})
	if !errors.Is(err, ErrFlowNotFound) {
		t.Errorf("EditFlow = %v, want ErrFlowNotFound", err)
	}
}

func (f fixture) sendExternal(t *testing.T, email, name string) Sent {
	t.Helper()
	sent, err := f.svc.CreateRequest(context.Background(), testOrg, sam,
		NewRequest{SubjectEmail: email, SubjectName: name, FlowID: chipFlow.ID})
	if err != nil {
		t.Fatalf("CreateRequest for an external person: %v", err)
	}
	return sent
}

// An external person is not a member: it is reached by the address the sender
// typed, on any flow when the sender is an admin, even one members may not use.
func TestRequestForExternalPerson(t *testing.T) {
	f := newFixture()
	sent := f.sendExternal(t, "  Anna@Example.ORG ", "  ")

	stored := f.requests.created[0].Subject
	if stored.UserID != nil || stored.Kind != SubjectExternal || !sent.Request.External() {
		t.Errorf("subject = %+v, want an external person and no member", stored)
	}
	if stored.Email != "anna@example.org" || stored.Name != "" {
		t.Errorf("subject = %q <%s>, want no name and the normalised address", stored.Name, stored.Email)
	}
	if !sent.MailSent || f.mailer.sent[0].to != "anna@example.org" {
		t.Errorf("mail = %+v, want one to the subject", f.mailer.sent)
	}
}

func TestExternalRequestValidates(t *testing.T) {
	cases := map[string]struct {
		by   Requester
		in   NewRequest
		want error
	}{
		"bad address":     {sam, NewRequest{SubjectEmail: "not-an-address", FlowID: chipFlow.ID}, ErrInvalidInput},
		"unknown flow":    {sam, NewRequest{SubjectEmail: "a@example.org", FlowID: "nope"}, ErrFlowNotFound},
		"not completable": {sam, NewRequest{SubjectEmail: "a@example.org", FlowID: browserFlow.ID}, ErrFlowNotCompletable},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) { assertRequestRefused(t, tc.by, tc.in, tc.want) })
	}
}

// A member may send an external person only a flow members may use; an admin
// and an API key may send any flow a recipient can finish.
func TestExternalFlowsByRole(t *testing.T) {
	member := Requester{UserID: uuid.New()}
	key := Requester{Name: "key", APIKeyID: new(uuid.UUID)}
	cases := map[string]struct {
		by   Requester
		flow string
		want error
	}{
		"member, allowed flow":  {member, appFlow.ID, nil},
		"member, other flow":    {member, chipFlow.ID, ErrFlowNotAllowed},
		"admin, other flow":     {sam, chipFlow.ID, nil},
		"API key, other flow":   {key, chipFlow.ID, nil},
		"admin, browser selfie": {sam, browserFlow.ID, ErrFlowNotCompletable},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture()
			_, err := f.svc.CreateRequest(context.Background(), testOrg, tc.by,
				NewRequest{SubjectEmail: "a@example.org", FlowID: tc.flow})
			if !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

// A request that names no flow runs the org's default flow, which an admin
// may send whether or not members may use it; with no default there is none.
func TestExternalDefaultFlow(t *testing.T) {
	f := newFixture()
	f.settings.selection = FlowSelection{FlowIDs: []string{appFlow.ID}, DefaultFlowID: chipFlow.ID}
	if _, err := f.svc.CreateRequest(context.Background(), testOrg, sam, NewRequest{SubjectEmail: "a@example.org"}); err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	if got := f.requests.created[0].Flow.ID; got != chipFlow.ID {
		t.Errorf("flow = %s, want the org's default %s", got, chipFlow.ID)
	}

	f = newFixture()
	f.settings.selection = FlowSelection{FlowIDs: []string{appFlow.ID}}
	if _, err := f.svc.CreateRequest(context.Background(), testOrg, sam, NewRequest{SubjectEmail: "a@example.org"}); !errors.Is(err, ErrNoDefaultFlow) {
		t.Errorf("no default flow: err = %v, want %v", err, ErrNoDefaultFlow)
	}
}

// The app a subject used is carried from IPS's first report of the session
// opening onto the request, and kept once a later read no longer lists it.
func TestReconcileRecordsTheMethod(t *testing.T) {
	f := newFixture()
	f.send(t)
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusInProgress, Method: proofingprovider.MethodIdem}
	if got := f.reconcile(t); got.Method != proofingprovider.MethodIdem {
		t.Errorf("method after start = %q, want %q", got.Method, proofingprovider.MethodIdem)
	}
	if len(f.requests.methods) != 1 || f.requests.methods[0] != proofingprovider.MethodIdem {
		t.Errorf("stored methods = %v, want the Idem app once", f.requests.methods)
	}
}

// What the subject's app causes (joining the session, the outcome its evidence
// led to) is audited with that app as actor, whoever's read triggered it; an
// outcome after review is not the app's.
func TestReconcileAuditsAppActor(t *testing.T) {
	f := newFixture()
	f.send(t)
	ctx := audit.ContextWithActor(context.Background(), audit.Actor{UserID: uuid.New()})
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusInProgress, Method: proofingprovider.MethodIdem}
	f.svc.SessionChanged(ctx, f.requests.stored.session.ID)
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusNeedsReview, Method: proofingprovider.MethodIdem}
	f.svc.SessionChanged(ctx, f.requests.stored.session.ID)
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusRejected, Method: proofingprovider.MethodIdem}
	f.svc.SessionChanged(ctx, f.requests.stored.session.ID)
	idem := SubjectAppActorPrefix + string(proofingprovider.MethodIdem)
	if want := []string{idem, idem, ""}; !slices.Equal(f.requests.actors, want) {
		t.Errorf("actors = %q, want %q", f.requests.actors, want)
	}
}

// On a flow without a lifetime of its own, the org's fixed one is what IPS is
// asked for and what the mail says.
func TestExternalRequestLifetime(t *testing.T) {
	f := newFixture()
	f.sendExternal(t, "anna@example.org", "")
	if got := f.ips.sessions[0].TTL; got != SessionTTL {
		t.Errorf("session TTL = %v, want %v", got, SessionTTL)
	}
	if got := f.mailer.sent[0].validFor; got != SessionTTL {
		t.Errorf("mail validFor = %v, want %v", got, SessionTTL)
	}
}

// The org's session lifetime and data retention are fixed defaults, which a
// flow overrides: a change to either is refused, even to the value it has, and
// so is an erasure handling that is none of the options.
func TestSaveSettingsOwnOptionsOnly(t *testing.T) {
	f := newFixture()
	ttl, retention := SessionTTL, defaultDataRetentionDays
	shorter, longer := 2*time.Minute, 90
	sometimes := ErasureHandling("sometimes")
	for name, change := range map[string]SettingsChange{
		"the lifetime it has":  {SessionTTL: &ttl},
		"a shorter lifetime":   {SessionTTL: &shorter},
		"the retention it has": {DataRetentionDays: &retention},
		"a longer retention":   {DataRetentionDays: &longer},
		"no erasure option":    {ErasureHandling: &sometimes},
	} {
		if _, err := f.svc.UpdateSettings(context.Background(), testOrg.ID, change); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("UpdateSettings(%s) = %v, want ErrInvalidInput", name, err)
		}
	}
}

func TestUpdateSettingsAtomic(t *testing.T) {
	f := newFixture()
	before := f.orgSettings.settings
	automatic := ErasureAutomatic
	sometimes := ErasureHandling("sometimes")
	validOrigins := []string{"https://portal.example.org"}
	badOrigins := []string{"https://portal.example.org/a"}

	for name, change := range map[string]SettingsChange{
		"valid session with a bad origin": {ErasureHandling: &automatic, RedirectOrigins: &badOrigins},
		"bad session with a valid origin": {ErasureHandling: &sometimes, RedirectOrigins: &validOrigins},
	} {
		if _, err := f.svc.UpdateSettings(context.Background(), testOrg.ID, change); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: UpdateSettings = %v, want ErrInvalidInput", name, err)
		}
		if !reflect.DeepEqual(f.orgSettings.settings, before) {
			t.Errorf("%s: settings = %+v, want %+v untouched", name, f.orgSettings.settings, before)
		}
	}

	if f.orgSettings.saves != 0 {
		t.Errorf("saves after rejected updates = %d, want none", f.orgSettings.saves)
	}

	// Both parts go to the store in one save, which is one transaction.
	saved, err := f.svc.UpdateSettings(context.Background(), testOrg.ID,
		SettingsChange{ErasureHandling: &automatic, RedirectOrigins: &validOrigins})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if saved.Session.ErasureHandling != automatic || !slices.Equal(saved.RedirectOrigins, validOrigins) {
		t.Errorf("saved = %+v, want erasure %q and origins %v", saved, automatic, validOrigins)
	}
	if f.orgSettings.saves != 1 {
		t.Errorf("saves = %d, want the session settings and the origins in one", f.orgSettings.saves)
	}
}

// An external person's mail is signed as the org's branding, in the org's
// theme; a member's stays the org's.
func TestExternalMailBranding(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	if _, err := f.svc.SaveBranding(ctx, testOrg.ID, Branding{
		DisplayName:    " Acme Verzekeringen ",
		SupportContact: "help@acme.example", PrivacyURL: "https://acme.example/privacy",
	}); err != nil {
		t.Fatalf("SaveBranding: %v", err)
	}
	f.sendExternal(t, "anna@example.org", "")
	f.send(t)

	external, member := f.mailer.sent[0].mail, f.mailer.sent[1].mail
	if external.OrgName != "Acme Verzekeringen" || external.RequesterName != "Acme Verzekeringen" ||
		external.SupportContact != "help@acme.example" || external.PrivacyURL != "https://acme.example/privacy" ||
		external.Brand == nil || external.Brand.PrimaryColor != "" || len(external.Brand.Logo.Bytes) != 0 {
		t.Errorf("external mail = %+v; want the branded name, contact and privacy statement in the theme's look", external)
	}
	if member.OrgName != testOrg.Name || member.Brand != nil || member.SupportContact != "" {
		t.Errorf("member mail = %+v; want the org's, unbranded", member)
	}
}

func TestSaveBrandingValidates(t *testing.T) {
	f := newFixture()
	for name, b := range map[string]Branding{
		"http privacy": {PrivacyURL: "http://acme.example/privacy"},
		"relative":     {PrivacyURL: "/privacy"},
	} {
		if _, err := f.svc.SaveBranding(context.Background(), testOrg.ID, b); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: err = %v, want ErrInvalidInput", name, err)
		}
	}
}

// The proofed name is kept for an approved external person only: a member has
// a name already, and a rejected document's name is not the subject's.
func TestReconcileKeepsProofedName(t *testing.T) {
	cases := map[string]struct {
		external bool
		outcome  proofingprovider.Status
		want     string
	}{
		"external approved": {true, proofingprovider.StatusApproved, "Anna Jansen"},
		"external rejected": {true, proofingprovider.StatusRejected, ""},
		"member approved":   {false, proofingprovider.StatusApproved, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture()
			if tc.external {
				f.sendExternal(t, "anna@example.org", "")
			} else {
				f.send(t)
			}
			f.ips.result = proofingprovider.Result{Status: tc.outcome, Name: "Anna Jansen"}
			req := f.reconcile(t)
			if !slices.Equal(f.requests.names, []string{tc.want}) || req.ProofedName != tc.want {
				t.Errorf("stored names = %q, shown %q; want %q", f.requests.names, req.ProofedName, tc.want)
			}
		})
	}
}

func (f fixture) sendYivi(t *testing.T) Sent {
	t.Helper()
	f.ips.noClaim = true
	sent, err := f.svc.CreateRequest(context.Background(), testOrg, Requester{UserID: uuid.New(), Name: "Sam"},
		NewRequest{SubjectUserID: alex.UserID, FlowID: appFlow.ID, Method: proofingprovider.MethodYivi, Channel: ChannelOnScreen})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	return sent
}

// The external list pages newest first: a full page carries the cursor that
// continues after its last row, the last page none, a bad cursor is refused.
func TestExternalRequestPage(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	base := time.Now()
	for i := range 3 {
		f.requests.page = append(f.requests.page, Request{ID: uuid.New(), SubjectKind: SubjectExternal, CreatedAt: base.Add(-time.Duration(i) * time.Minute)})
	}
	page, next, err := f.svc.ExternalRequestPage(ctx, testOrg.ID, "", 2)
	if err != nil || len(page) != 2 || next == "" {
		t.Fatalf("first page = %d rows, %q, %v; want 2 and a cursor", len(page), next, err)
	}
	if _, _, err := f.svc.ExternalRequestPage(ctx, testOrg.ID, next, 2); err != nil {
		t.Fatalf("next page: %v", err)
	}
	if got := f.requests.pages[1]; got == nil || got.ID != page[1].ID || !got.CreatedAt.Equal(page[1].CreatedAt) {
		t.Errorf("next page asked after %+v, want the first page's last row", got)
	}
	if _, next, _ := f.svc.ExternalRequestPage(ctx, testOrg.ID, "", 10); next != "" {
		t.Errorf("last page cursor = %q, want none", next)
	}
	if _, _, err := f.svc.ExternalRequestPage(ctx, testOrg.ID, "not-a-cursor", 2); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("bad cursor = %v, want %v", err, ErrInvalidInput)
	}
}

// A session the caller shows its own QR for needs no address; a mailed one does.
func TestNoMailNeedsNoAddress(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	in := NewRequest{FlowID: chipFlow.ID, SkipMail: true}
	key := Requester{Name: "key", APIKeyID: new(uuid.UUID)}
	sent, err := f.svc.CreateRequest(ctx, testOrg, key, in)
	if err != nil || sent.DeepLink == "" || sent.MailSent {
		t.Fatalf("CreateRequest without mail = %+v, %v; want a deep link and no mail", sent, err)
	}
	in.SkipMail = false
	if _, err := f.svc.CreateRequest(ctx, testOrg, key, in); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("mailed request without an address = %v, want %v", err, ErrInvalidInput)
	}
}

// An external request's result is read from IPS once settled, audited each
// time, and gone once erased.
func TestRequestResult(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	sent, err := f.svc.CreateRequest(ctx, testOrg, sam,
		NewRequest{SubjectEmail: "a@example.org", FlowID: chipFlow.ID})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	if _, _, err := f.svc.RequestResult(ctx, testOrg.ID, sent.Request.ID); !errors.Is(err, ErrResultNotReady) {
		t.Errorf("RequestResult while pending = %v, want %v", err, ErrResultNotReady)
	}
	f.requests.stored.Status = StatusApproved
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusApproved}
	_, identity, err := f.svc.RequestResult(ctx, testOrg.ID, sent.Request.ID)
	if err != nil || identity.FamilyName != "Jansen" || f.requests.resultReads != 1 {
		t.Fatalf("RequestResult = %+v, %v (%d audited); want IPS's identity, audited", identity, err, f.requests.resultReads)
	}
	now := time.Now()
	f.requests.stored.PurgedAt = &now
	if _, _, err := f.svc.RequestResult(ctx, testOrg.ID, sent.Request.ID); !errors.Is(err, ErrRequestNotFound) {
		t.Errorf("RequestResult after erasure = %v, want %v", err, ErrRequestNotFound)
	}
}

// A new key gets every scope.
func TestCreateAPIKeyScopes(t *testing.T) {
	f := newFixture()
	key, _, err := f.svc.CreateAPIKey(context.Background(), testOrg.ID, uuid.New(), "CI")
	if err != nil || !slices.Equal(key.Scopes, APIKeyScopes) {
		t.Errorf("scopes = %v, %v; want every scope", key.Scopes, err)
	}
}

// An external request without an outcome is cancelled at IPS and here, once;
// purging it erases it at IPS and marks it.
func TestCancelAndPurgeRequest(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	sent, err := f.svc.CreateRequest(ctx, testOrg, sam,
		NewRequest{SubjectEmail: "a@example.org", FlowID: chipFlow.ID})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	req, err := f.svc.CancelRequest(ctx, testOrg.ID, sent.Request.ID)
	if err != nil || req.EffectiveStatus(time.Now()) != StatusCancelled || f.ips.cancels != 1 {
		t.Fatalf("CancelRequest = %v, %v (%d IPS cancels); want cancelled at IPS once", req.EffectiveStatus(time.Now()), err, f.ips.cancels)
	}
	if _, err := f.svc.CancelRequest(ctx, testOrg.ID, sent.Request.ID); !errors.Is(err, ErrSessionOver) || f.ips.cancels != 1 {
		t.Errorf("second CancelRequest = %v, want %v without IPS", err, ErrSessionOver)
	}
	if err := f.svc.PurgeRequest(ctx, testOrg.ID, sent.Request.ID); err != nil || f.ips.deletes != 1 || f.requests.stored.PurgedAt == nil {
		t.Fatalf("PurgeRequest = %v (%d IPS deletes); want erased at IPS and marked", err, f.ips.deletes)
	}
	if err := f.svc.PurgeRequest(ctx, testOrg.ID, sent.Request.ID); err != nil || f.ips.deletes != 1 {
		t.Errorf("second PurgeRequest = %v (%d deletes); want a no-op", err, f.ips.deletes)
	}
}

// A request past its retention is erased at IPS and here by the pruner; one
// IPS fails to erase is kept and deferred, not retried until its wait passed.
func TestPurgeDue(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	sent, err := f.svc.CreateRequest(ctx, testOrg, sam,
		NewRequest{SubjectName: "Anna", SubjectEmail: "a@example.org", FlowID: chipFlow.ID})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	if n, err := f.svc.PurgeDue(ctx); err != nil || n != 0 || f.ips.deletes != 0 {
		t.Fatalf("PurgeDue before retention = %d, %v (%d deletes); want nothing", n, err, f.ips.deletes)
	}
	past := time.Now().Add(-time.Minute)
	f.requests.stored.PurgeAt = &past
	f.ips.deleteErr = errors.New("ips down")
	if n, err := f.svc.PurgeDue(ctx); err != nil || n != 0 || f.requests.stored.PurgedAt != nil || f.requests.purgeDeferrals != 1 {
		t.Fatalf("PurgeDue with IPS down = %d, %v (%d deferrals); want it kept and deferred once", n, err, f.requests.purgeDeferrals)
	}
	f.ips.deleteErr = nil
	deletes := f.ips.deletes
	if n, err := f.svc.PurgeDue(ctx); err != nil || n != 0 || f.ips.deletes != deletes {
		t.Fatalf("PurgeDue while deferred = %d, %v (%d deletes); want it left alone", n, err, f.ips.deletes-deletes)
	}
	f.requests.purgeDeferred = false
	if n, err := f.svc.PurgeDue(ctx); err != nil || n != 1 || f.requests.stored.PurgedAt == nil {
		t.Fatalf("PurgeDue = %d, %v; want the request purged", n, err)
	}
	if got := f.requests.stored; got.SubjectName != "" || got.SubjectEmail != "" || got.ID != sent.Request.ID {
		t.Errorf("purged request = %+v; want no subject left", got)
	}
}

// A running Idem request gets a fresh app link from IPS, recorded as a handover
// only once a phone held the session; an app still holding the session, a Yivi
// request and a test request get none.
func TestClaimLink(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	sent, err := f.svc.CreateRequest(ctx, testOrg, Requester{UserID: uuid.New(), Name: "Sam"},
		NewRequest{SubjectUserID: alex.UserID, FlowID: appFlow.ID, Method: proofingprovider.MethodIdem, Channel: ChannelOnScreen})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	claim, err := f.svc.ClaimLink(ctx, testOrg.ID, sent.Request.ID, nil)
	if err != nil || !strings.Contains(claim.DeepLink, "fresh-") || f.ips.handovers != 1 {
		t.Fatalf("ClaimLink = %+v, %v (%d calls); want IPS's fresh link", claim, err, f.ips.handovers)
	}
	if f.requests.handovers != 0 {
		t.Errorf("ClaimLink for an unscanned session recorded %d handovers, want 0", f.requests.handovers)
	}
	f.ips.slotClaimed = true
	if _, err := f.svc.ClaimLink(ctx, testOrg.ID, sent.Request.ID, nil); err != nil || f.requests.handovers != 1 {
		t.Errorf("ClaimLink after the phone left = %v, recorded %d handovers, want 1", err, f.requests.handovers)
	}
	f.ips.handoverErr = &proofingprovider.RejectedError{Status: http.StatusConflict, Code: proofingprovider.CodeDeviceActive}
	if _, err := f.svc.ClaimLink(ctx, testOrg.ID, sent.Request.ID, nil); !errors.Is(err, ErrDeviceActive) {
		t.Errorf("ClaimLink while the app is active = %v, want %v", err, ErrDeviceActive)
	}
	f.ips.handoverErr = &proofingprovider.RejectedError{Status: http.StatusConflict, Code: proofingprovider.CodeAppFinished}
	if _, err := f.svc.ClaimLink(ctx, testOrg.ID, sent.Request.ID, nil); !errors.Is(err, ErrAppFinished) {
		t.Errorf("ClaimLink once the app did its part = %v, want %v", err, ErrAppFinished)
	}
	f.ips.handoverErr = &proofingprovider.RejectedError{Status: http.StatusGone, Code: "session_expired"}
	if _, err := f.svc.ClaimLink(ctx, testOrg.ID, sent.Request.ID, nil); !errors.Is(err, ErrSessionOver) {
		t.Errorf("ClaimLink after IPS ended it = %v, want %v", err, ErrSessionOver)
	}

	yivi := f.sendYivi(t)
	calls := f.ips.handovers
	if _, err := f.svc.ClaimLink(ctx, testOrg.ID, yivi.Request.ID, nil); !errors.Is(err, ErrWrongMethod) || f.ips.handovers != calls {
		t.Errorf("ClaimLink(Yivi) = %v, want %v without asking IPS", err, ErrWrongMethod)
	}
}

// A running Idem request's phone is read live from IPS, each time; a Yivi
// request has none.
func TestApp(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	sent, err := f.svc.CreateRequest(ctx, testOrg, Requester{UserID: uuid.New(), Name: "Sam"},
		NewRequest{SubjectUserID: alex.UserID, FlowID: appFlow.ID, Method: proofingprovider.MethodIdem, Channel: ChannelOnScreen})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusInProgress, App: proofingprovider.AppAway}
	reads := f.ips.statusReads
	for range 2 {
		if app, err := f.svc.App(ctx, testOrg.ID, sent.Request.ID, nil); err != nil || app != proofingprovider.AppAway {
			t.Fatalf("App = %q, %v; want away", app, err)
		}
	}
	if f.ips.statusReads != reads+2 {
		t.Errorf("App read IPS %d times, want 2", f.ips.statusReads-reads)
	}
	f.ips.resultErr = errors.New("ips down")
	if _, err := f.svc.App(ctx, testOrg.ID, sent.Request.ID, nil); err == nil {
		t.Error("App with IPS down = nil error")
	}

	yivi := f.sendYivi(t)
	if _, err := f.svc.App(ctx, testOrg.ID, yivi.Request.ID, nil); !errors.Is(err, ErrWrongMethod) {
		t.Errorf("App(Yivi) = %v, want %v", err, ErrWrongMethod)
	}
}

// An age check's Yivi disclosure asks for the age claim instead of the date
// of birth.
func TestYiviAgeCheckAsksAgeClaim(t *testing.T) {
	f := newFixture()
	sent := f.sendYivi(t)
	f.ips.flowVersions = []proofingprovider.Flow{{
		RequestedAttributes: []string{attributeDocument, attributeAgeOver}, AgeOver: 18,
		ID: sent.Request.FlowID, Version: sent.Request.FlowVersion, Active: true,
	}}
	if _, err := f.svc.StartYivi(context.Background(), testOrg.ID, sent.Request.ID, nil, testBrowser); err != nil {
		t.Fatalf("StartYivi: %v", err)
	}
	if got := f.verifier.claims[len(f.verifier.claims)-1]; !slices.Equal(got, []string{"over18"}) {
		t.Errorf("claims = %v, want over18", got)
	}
}

// A flow with the chip-copy check asks the Yivi app whether the issuer ran it;
// one without does not.
func TestYiviChipCheckAsksActiveAuthentication(t *testing.T) {
	for name, tc := range map[string]struct {
		checks []string
		attrs  []string
		want   []string
	}{
		"chip-copy check":         {[]string{"nfc.passive_auth", "nfc.chip_auth"}, []string{attributeDocument}, []string{openid4vpverifier.ClaimActiveAuthentication}},
		"chip check results kept": {[]string{"nfc.passive_auth"}, []string{attributeDocument, attributeChipChecks}, []string{openid4vpverifier.ClaimActiveAuthentication}},
		"without either":          {[]string{"nfc.passive_auth"}, []string{attributeDocument}, nil},
	} {
		f := newFixture()
		sent := f.sendYivi(t)
		f.ips.flowVersions = []proofingprovider.Flow{{
			RequestedAttributes: tc.attrs, RequiredChecks: tc.checks,
			ID: sent.Request.FlowID, Version: sent.Request.FlowVersion, Active: true,
		}}
		if _, err := f.svc.StartYivi(context.Background(), testOrg.ID, sent.Request.ID, nil, testBrowser); err != nil {
			t.Fatalf("%s: StartYivi: %v", name, err)
		}
		if got := f.verifier.claims[len(f.verifier.claims)-1]; !slices.Equal(got, tc.want) {
			t.Errorf("%s: claims = %v, want %v", name, got, tc.want)
		}
	}
}

// AlwaysReviewed answers for the flow version a request in review pinned,
// not the flow's active one.
func TestAlwaysReviewed(t *testing.T) {
	f := newFixture()
	sent := f.sendYivi(t)
	req := sent.Request
	req.Status = StatusNeedsReview
	pinned := proofingprovider.Flow{AlwaysReview: true, ID: req.FlowID, Version: req.FlowVersion}
	later := proofingprovider.Flow{ID: req.FlowID, Version: req.FlowVersion + 1, Active: true}
	laterReviews := proofingprovider.Flow{FlowSpec: pinned.FlowSpec, ID: req.FlowID, Version: req.FlowVersion + 2}
	for name, tc := range map[string]struct {
		versions []proofingprovider.Flow
		version  int
		status   Status
		want     bool
	}{
		"pinned version reviews": {[]proofingprovider.Flow{pinned, later}, req.FlowVersion, StatusNeedsReview, true},
		"later version reviews":  {[]proofingprovider.Flow{later, laterReviews}, req.FlowVersion, StatusNeedsReview, false},
		"version unknown":        {[]proofingprovider.Flow{pinned}, 0, StatusNeedsReview, false},
		"pinned version missing": {[]proofingprovider.Flow{later}, req.FlowVersion, StatusNeedsReview, false},
		"not in review":          {[]proofingprovider.Flow{pinned}, req.FlowVersion, StatusApproved, false},
	} {
		f.ips.flowVersions = tc.versions
		req.FlowVersion, req.Status = tc.version, tc.status
		got, err := f.svc.AlwaysReviewed(context.Background(), []Request{req}, time.Now())
		if err != nil || got[req.ID] != tc.want {
			t.Errorf("%s: AlwaysReviewed = %v, %v; want %v", name, got[req.ID], err, tc.want)
		}
	}
}

// The Yivi disclosure asks for the photo only when the flow keeps it.
func TestYiviAsksPhotoOnlyWhenKept(t *testing.T) {
	keep := true
	for name, tc := range map[string]struct {
		spec proofingprovider.FlowSpec
		want []string
	}{
		"photo not kept":  {proofingprovider.FlowSpec{RequestedAttributes: []string{attributeDocument, attributeFacePhoto}}, nil},
		"photo kept":      {proofingprovider.FlowSpec{RequestedAttributes: []string{attributeDocument, attributeFacePhoto}, KeepFacePhotos: &keep}, []string{"photo"}},
		"kept, not asked": {proofingprovider.FlowSpec{RequestedAttributes: []string{attributeDocument}, KeepFacePhotos: &keep}, nil},
	} {
		f := newFixture()
		sent := f.sendYivi(t)
		f.ips.flowVersions = []proofingprovider.Flow{{FlowSpec: tc.spec, ID: sent.Request.FlowID, Version: sent.Request.FlowVersion, Active: true}}
		if _, err := f.svc.StartYivi(context.Background(), testOrg.ID, sent.Request.ID, nil, testBrowser); err != nil {
			t.Fatalf("%s: StartYivi: %v", name, err)
		}
		if got := f.verifier.claims[len(f.verifier.claims)-1]; !slices.Equal(got, tc.want) {
			t.Errorf("%s: claims = %v, want %v", name, got, tc.want)
		}
	}
}

// The Yivi disclosure asks the registered BSN whenever the flow keeps it, in
// full or masked.
func TestYiviAsksBSNOnlyWhenKept(t *testing.T) {
	for policy, want := range map[string]bool{"": false, "omit": false, bsnPolicyMask: true, bsnPolicyRetrieve: true} {
		f := newFixture()
		sent := f.sendYivi(t)
		spec := proofingprovider.FlowSpec{RequestedAttributes: []string{attributeDocument}, BSNPolicy: policy}
		f.ips.flowVersions = []proofingprovider.Flow{{FlowSpec: spec, ID: sent.Request.FlowID, Version: sent.Request.FlowVersion, Active: true}}
		if _, err := f.svc.StartYivi(context.Background(), testOrg.ID, sent.Request.ID, nil, testBrowser); err != nil {
			t.Fatalf("%q: StartYivi: %v", policy, err)
		}
		if got := f.verifier.requests[len(f.verifier.requests)-1].BSN; got != want {
			t.Errorf("policy %q: asks the BSN = %v, want %v", policy, got, want)
		}
	}
}

// The Yivi disclosure runs over OpenID4VP at the wallet's verifier; its photo
// goes to IPS as the face reference, apart from the other claims.
func TestYiviDisclosureOpenID4VP(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	sent := f.sendYivi(t)

	started, err := f.svc.StartYivi(ctx, testOrg.ID, sent.Request.ID, nil, testBrowser)
	if err != nil {
		t.Fatalf("StartYivi: %v", err)
	}
	if !strings.HasPrefix(started.WalletLink, "openid4vp://") || !started.ExpiresAt.Equal(f.ips.sessionExpires) {
		t.Fatalf("started = %+v", started)
	}
	if got := f.requests.stored.yiviTransactions; !slices.Equal(got, []string{"tx-1"}) {
		t.Fatalf("transactions = %q, want it kept on the request", got)
	}

	if _, err := f.svc.YiviDisclosure(ctx, testOrg.ID, sent.Request.ID, nil, testBrowser); !errors.Is(err, ErrDisclosurePending) {
		t.Fatalf("before the subject finished: %v, want ErrDisclosurePending", err)
	}
	if len(f.ips.references) != 0 {
		t.Fatal("a pending disclosure reached IPS")
	}

	issuedAt := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	f.verifier.presentation = &openid4vpverifier.Presentation{ByCredential: map[string]map[string]string{
		"idcard": {openid4vpverifier.ClaimGivenNames: "Anna", openid4vpverifier.ClaimPhoto: "cGhvdG8="},
	}, IdentityIssuedAt: issuedAt}
	disclosure, err := f.svc.YiviDisclosure(ctx, testOrg.ID, sent.Request.ID, nil, testBrowser)
	if err != nil || !disclosure.OK {
		t.Fatalf("YiviDisclosure = %+v, %v", disclosure, err)
	}
	if got := f.verifier.polled[len(f.verifier.polled)-1]; got != "tx-1" {
		t.Fatalf("polled %q, want the request's transaction", got)
	}
	want := proofingprovider.Reference{
		Credential: "pbdf-staging.pbdf.idcard", Photo: "cGhvdG8=",
		Attributes: map[string]string{openid4vpverifier.ClaimGivenNames: "Anna"}, IssuedAt: issuedAt,
	}
	if len(f.ips.references) != 1 || f.ips.references[0].Credential != want.Credential ||
		f.ips.references[0].Photo != want.Photo || !maps.Equal(f.ips.references[0].Attributes, want.Attributes) ||
		!f.ips.references[0].IssuedAt.Equal(want.IssuedAt) {
		t.Fatalf("references = %+v, want %+v", f.ips.references, want)
	}
}

// A page refresh starts a new transaction; the one the subject already scanned
// still counts.
func TestYiviRestartKeepsTheRunningDisclosure(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	sent := f.sendYivi(t)
	for range 2 {
		if _, err := f.svc.StartYivi(ctx, testOrg.ID, sent.Request.ID, nil, testBrowser); err != nil {
			t.Fatalf("StartYivi: %v", err)
		}
	}
	f.verifier.finished = "tx-1"
	f.verifier.presentation = &openid4vpverifier.Presentation{ByCredential: map[string]map[string]string{
		"idcard": {openid4vpverifier.ClaimGivenNames: "Anna"},
	}}

	disclosure, err := f.svc.YiviDisclosure(ctx, testOrg.ID, sent.Request.ID, nil, testBrowser)
	if err != nil || !disclosure.OK {
		t.Fatalf("YiviDisclosure = %+v, %v; want the first transaction's", disclosure, err)
	}
	if got := f.requests.stored.yiviTransactions; len(got) != 0 {
		t.Errorf("transactions = %q, want none kept once the disclosure was handed on", got)
	}
}

// An unusable disclosure is reported, but no longer once a retry runs.
func TestYiviRetryOutlivesAnUnusableDisclosure(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	sent := f.sendYivi(t)
	f.verifier.failed = "tx-1"
	for _, want := range []error{errUnusable, ErrDisclosurePending} {
		if _, err := f.svc.StartYivi(ctx, testOrg.ID, sent.Request.ID, nil, testBrowser); err != nil {
			t.Fatalf("StartYivi: %v", err)
		}
		if _, err := f.svc.YiviDisclosure(ctx, testOrg.ID, sent.Request.ID, nil, testBrowser); !errors.Is(err, want) {
			t.Errorf("YiviDisclosure = %v, want %v", err, want)
		}
	}
}

// Only the browser that started a disclosure gets its result.
func TestYiviDisclosureRefusesAnotherBrowser(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	sent := f.sendYivi(t)
	if _, err := f.svc.StartYivi(ctx, testOrg.ID, sent.Request.ID, nil, testBrowser); err != nil {
		t.Fatalf("StartYivi: %v", err)
	}
	f.verifier.presentation = &openid4vpverifier.Presentation{ByCredential: map[string]map[string]string{
		"idcard": {openid4vpverifier.ClaimGivenNames: "Anna"},
	}}
	if _, err := f.svc.YiviDisclosure(ctx, testOrg.ID, sent.Request.ID, nil, "another-browser-key-0123456789"); !errors.Is(err, ErrYiviElsewhere) {
		t.Errorf("another browser: %v, want ErrYiviElsewhere", err)
	}
	if len(f.ips.references) != 0 {
		t.Error("another browser's poll handed the disclosure on")
	}
	if _, err := f.svc.StartYivi(ctx, testOrg.ID, sent.Request.ID, nil, ""); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("a start without a browser key: %v, want ErrInvalidInput", err)
	}
}

func TestYiviStepsRefuseIdem(t *testing.T) {
	f := newFixture()
	sent := f.send(t)
	if _, err := f.svc.StartYivi(context.Background(), testOrg.ID, sent.Request.ID, nil, testBrowser); !errors.Is(err, ErrWrongMethod) {
		t.Fatalf("StartYivi on an Idem request: %v, want ErrWrongMethod", err)
	}
	if f.verifier.started != 0 {
		t.Fatal("a presentation was started for an Idem request")
	}
}

func TestListReadsNeverCallIPS(t *testing.T) {
	f := newFixture()
	f.send(t)
	for range 3 {
		if _, err := f.svc.Requests(context.Background(), testOrg.ID, RequestFilter{}); err != nil {
			t.Fatalf("Requests: %v", err)
		}
	}
	if f.ips.statusReads+f.ips.resultReads != 0 {
		t.Errorf("IPS reads = %d, want none: outcomes are pushed", f.ips.statusReads+f.ips.resultReads)
	}
}

func TestReadRechecksAtMostOnce(t *testing.T) {
	f := newFixture()
	sent := f.send(t)
	now := time.Now()
	f.svc.now = func() time.Time { return now }
	read := func() {
		t.Helper()
		if _, err := f.svc.Request(context.Background(), testOrg.ID, sent.Request.ID, nil); err != nil {
			t.Fatalf("Request: %v", err)
		}
	}
	read()
	read()
	if f.ips.statusReads != 1 {
		t.Fatalf("status reads = %d, want 1 within the interval", f.ips.statusReads)
	}
	now = now.Add(readReconcileEvery)
	read()
	if f.ips.statusReads != 2 {
		t.Errorf("status reads = %d, want 2 after the interval", f.ips.statusReads)
	}
}

func TestRequestIfSkipsRecheck(t *testing.T) {
	f := newFixture()
	sent := f.send(t)
	refuse := func(Request) bool { return false }
	accept := func(Request) bool { return true }
	if _, err := f.svc.RequestIf(context.Background(), testOrg.ID, sent.Request.ID, refuse); !errors.Is(err, ErrRequestNotFound) {
		t.Fatalf("RequestIf refused = %v, want ErrRequestNotFound", err)
	}
	if f.ips.statusReads != 0 {
		t.Fatalf("status reads = %d, want none for a request the caller may not open", f.ips.statusReads)
	}
	if _, err := f.svc.RequestIf(context.Background(), testOrg.ID, sent.Request.ID, accept); err != nil {
		t.Fatalf("RequestIf allowed: %v", err)
	}
	if f.ips.statusReads != 1 {
		t.Errorf("status reads = %d, want 1: the refused read took no slot", f.ips.statusReads)
	}
}

func TestCreateRequestResolvesOnce(t *testing.T) {
	f := newFixture()
	_, err := f.svc.CreateRequest(context.Background(), testOrg, sam,
		NewRequest{SubjectEmail: "anna@example.org"})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	if f.ips.flowLists != 1 || len(f.ips.sessions) != 1 {
		t.Errorf("flow lists = %d, sessions = %d; want 1 each", f.ips.flowLists, len(f.ips.sessions))
	}
}

// Reconciling reads the status only; the full result, with personal data, is
// read just for an approved external person, whose name is kept.
func TestReconcileFullResultForName(t *testing.T) {
	for name, tc := range map[string]struct {
		external bool
		status   proofingprovider.Status
		want     int
	}{
		"member approved":   {false, proofingprovider.StatusApproved, 0},
		"external rejected": {true, proofingprovider.StatusRejected, 0},
		"external approved": {true, proofingprovider.StatusApproved, 1},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture()
			if tc.external {
				if _, err := f.svc.CreateRequest(context.Background(), testOrg, sam,
					NewRequest{SubjectEmail: "anna@example.org"}); err != nil {
					t.Fatalf("CreateRequest: %v", err)
				}
			} else {
				f.send(t)
			}
			f.ips.result = proofingprovider.Result{Status: tc.status, Name: "Anna Jansen"}
			f.reconcile(t)
			if f.ips.resultReads != tc.want {
				t.Errorf("full result reads = %d, want %d", f.ips.resultReads, tc.want)
			}
		})
	}
}

const testHostedBase = "https://wallet.test/p/"

// sendHosted creates a hosted request for an external person, on the org's
// default flow, and returns its link's token.
func (f fixture) sendHosted(t *testing.T) (Sent, string) {
	t.Helper()
	f.svc.SetHostedBaseURL(testHostedBase)
	sent, err := f.svc.CreateRequest(context.Background(), testOrg, Requester{Name: "Portal key", APIKeyID: new(uuid.UUID)},
		NewRequest{Channel: ChannelHosted})
	if err != nil {
		t.Fatalf("CreateRequest(hosted): %v", err)
	}
	token, ok := strings.CutPrefix(sent.HostedURL, testHostedBase)
	if !ok || len(token) < linkTokenBytes {
		t.Fatalf("hosted url = %q, want %s<token>", sent.HostedURL, testHostedBase)
	}
	return sent, token
}

func TestHostedLinkStartsOneSession(t *testing.T) {
	f := newFixture()
	sent, token := f.sendHosted(t)
	if len(f.ips.sessions) != 0 || len(f.mailer.sent) != 0 || sent.DeepLink != "" {
		t.Fatalf("a hosted request made %d sessions and %d mails; want none until the subject starts",
			len(f.ips.sessions), len(f.mailer.sent))
	}
	if got := sent.Request.EffectiveStatus(time.Now()); got != StatusPending {
		t.Errorf("unstarted link status = %s, want pending", got)
	}
	view, err := f.svc.HostedRequest(context.Background(), token)
	if err != nil || view.Flow.ID != appFlow.ID || view.Settings.OrganizationID != testOrg.ID {
		t.Fatalf("HostedRequest = %+v, %v; want the flow and the org's settings", view, err)
	}
	started, err := f.svc.StartHosted(context.Background(), token, proofingprovider.MethodIdem)
	if err != nil || started.DeepLink == "" || len(f.ips.sessions) != 1 {
		t.Fatalf("StartHosted = %+v, %v; want one session with its deep link", started, err)
	}
	if in := f.ips.sessions[0]; in.FlowID != appFlow.ID || in.ClientReference != sent.Request.ID.String() {
		t.Errorf("session input = %+v; want the request's flow and id", in)
	}
	if _, err := f.svc.StartHosted(context.Background(), token, proofingprovider.MethodIdem); !errors.Is(err, ErrLinkStarted) {
		t.Errorf("second start = %v, want ErrLinkStarted", err)
	}
	if _, err := f.svc.HostedRequest(context.Background(), token+"x"); !errors.Is(err, ErrRequestNotFound) {
		t.Errorf("unknown token = %v, want ErrRequestNotFound", err)
	}
}

func TestExpiredHostedLinkNoStart(t *testing.T) {
	f := newFixture()
	sent, token := f.sendHosted(t)
	later := time.Now().Add(hostedLinkTTL + time.Minute)
	f.svc.now = func() time.Time { return later }
	if _, err := f.svc.StartHosted(context.Background(), token, proofingprovider.MethodIdem); !errors.Is(err, ErrSessionOver) {
		t.Errorf("start after the link expired = %v, want ErrSessionOver", err)
	}
	if got := sent.Request.EffectiveStatus(later); got != StatusExpired {
		t.Errorf("status after the link expired = %s, want expired", got)
	}
}

func TestHostedLinkRunsYiviApp(t *testing.T) {
	f := newFixture()
	_, token := f.sendHosted(t)
	if _, err := f.svc.StartHosted(context.Background(), token, proofingprovider.MethodYivi); err != nil {
		t.Fatalf("StartHosted(yivi): %v", err)
	}
	started, err := f.svc.HostedStartYivi(context.Background(), token, testBrowser)
	if err != nil || started.WalletLink == "" || f.verifier.started != 1 {
		t.Errorf("HostedStartYivi = %+v, %v; want a started presentation", started, err)
	}
	if _, err := f.svc.HostedYiviDisclosure(context.Background(), token, "another-browser-key-0123456789"); !errors.Is(err, ErrYiviElsewhere) {
		t.Errorf("another browser's HostedYiviDisclosure = %v, want ErrYiviElsewhere", err)
	}
	if _, err := f.svc.HostedYiviDisclosure(context.Background(), token, testBrowser); !errors.Is(err, ErrDisclosurePending) {
		t.Errorf("HostedYiviDisclosure = %v, want ErrDisclosurePending", err)
	}
}

func TestHostedNeedsExternalPerson(t *testing.T) {
	f := newFixture()
	f.svc.SetHostedBaseURL(testHostedBase)
	in := NewRequest{SubjectUserID: alex.UserID, FlowID: appFlow.ID, Channel: ChannelHosted}
	if _, err := f.svc.CreateRequest(context.Background(), testOrg, Requester{Name: "x"}, in); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("a member's hosted request: %v, want ErrInvalidInput", err)
	}
}

func TestReviewDecisionSettles(t *testing.T) {
	f := newFixture()
	sent := f.send(t)
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusNeedsReview}
	if req := f.reconcile(t); req.Status != StatusNeedsReview {
		t.Fatalf("status = %s, want needs_review", req.Status)
	}
	for name, in := range map[string]ReviewInput{
		"no reason":           {Approve: true},
		"code on an approval": {Approve: true, Reason: "ok", ErrorCode: "X"},
		"malformed code":      {Reason: "no", ErrorCode: "not ok"},
	} {
		if _, err := f.svc.DecideReview(context.Background(), testOrg.ID, sent.Request.ID, "sam@acme.test", in); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: %v, want ErrInvalidInput", name, err)
		}
	}
	req, err := f.svc.DecideReview(context.Background(), testOrg.ID, sent.Request.ID, "sam@acme.test",
		ReviewInput{Approve: true, Reason: "document checked by hand"})
	if err != nil || req.Status != StatusApproved {
		t.Fatalf("DecideReview = %+v, %v; want approved", req, err)
	}
	if len(f.ips.decisions) != 1 || f.ips.decisions[0].Reviewer != "sam@acme.test" ||
		len(f.requests.reviews) != 1 || f.requests.reviews[0] != "approved: document checked by hand" {
		t.Errorf("decisions = %+v, audited %v; want one, by sam, with its reason", f.ips.decisions, f.requests.reviews)
	}
	if _, err := f.svc.DecideReview(context.Background(), testOrg.ID, sent.Request.ID, "sam@acme.test",
		ReviewInput{Reason: "again"}); !errors.Is(err, ErrNotUnderReview) {
		t.Errorf("a second decision = %v, want ErrNotUnderReview", err)
	}
}

// A reviewer's rejection names one of the reviewer's own codes, never one the
// wallet sets for another reason: IDENTITY_MISMATCH would hide the session from
// a later data request. The wallet deciding on its own names its own.
func TestReviewerRejectCodes(t *testing.T) {
	reviewer := uuid.New()
	for code, want := range map[string]bool{
		errorReviewNotHolder: true, errorReviewAltered: true, errorEvidenceNotAsRequested: true,
		ErrorReviewRejected: true, "": true,
		errorIdentityMismatch: false, "DOC_TAMPERED": false, ErrorOrgPaused: false,
	} {
		f := newFixture()
		sent := f.send(t)
		f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusNeedsReview}
		f.reconcile(t)
		_, err := f.svc.DecideReview(context.Background(), testOrg.ID, sent.Request.ID, "anna@acme.test",
			ReviewInput{Reason: "Not her payslip", ErrorCode: code, ReviewerID: reviewer})
		if errors.Is(err, ErrInvalidInput) == want {
			t.Errorf("a reviewer rejecting with %q: %v, want allowed %v", code, err, want)
		}
	}
	f := newFixture()
	sent := f.send(t)
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusNeedsReview}
	f.reconcile(t)
	if _, err := f.svc.DecideReview(context.Background(), testOrg.ID, sent.Request.ID, orgPausedReviewer,
		ReviewInput{Reason: orgPausedReason, ErrorCode: ErrorOrgPaused}); err != nil {
		t.Errorf("the wallet rejecting with %s: %v, want it decided", ErrorOrgPaused, err)
	}
}

// A reviewer does not decide an identity check they sent or one about
// themselves: another reviewer does.
func TestOwnReviewRefused(t *testing.T) {
	f := newFixture()
	sent := f.send(t)
	sender := uuid.New()
	f.requests.stored.RequestedBy = &sender
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusNeedsReview}
	f.reconcile(t)
	for name, reviewer := range map[string]uuid.UUID{"sender": sender, "subject": alex.UserID} {
		_, err := f.svc.DecideReview(context.Background(), testOrg.ID, sent.Request.ID, "x@acme.test",
			ReviewInput{Approve: true, Reason: "looks fine", ReviewerID: reviewer})
		if !errors.Is(err, ErrOwnReview) {
			t.Errorf("the %s deciding: %v, want ErrOwnReview", name, err)
		}
	}
	if len(f.ips.decisions) != 0 {
		t.Fatalf("decisions = %+v, want none sent to the engine", f.ips.decisions)
	}
	if req, err := f.svc.DecideReview(context.Background(), testOrg.ID, sent.Request.ID, "anna@acme.test",
		ReviewInput{Approve: true, Reason: "looks fine", ReviewerID: uuid.New()}); err != nil || req.Status != StatusApproved {
		t.Errorf("another reviewer deciding = %+v, %v; want approved", req, err)
	}
}

// A reviewer SelfReview allows (a platform admin on a dev stack) decides a
// check they sent.
func TestOwnReviewAllowed(t *testing.T) {
	f := newFixture()
	sent := f.send(t)
	sender := uuid.New()
	f.requests.stored.RequestedBy = &sender
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusNeedsReview}
	f.reconcile(t)
	if req, err := f.svc.DecideReview(context.Background(), testOrg.ID, sent.Request.ID, "root@acme.test",
		ReviewInput{Approve: true, Reason: "looks fine", ReviewerID: sender, OwnAllowed: true}); err != nil || req.Status != StatusApproved {
		t.Errorf("the sender deciding, allowed = %+v, %v; want approved", req, err)
	}
}

// A reviewer who is not an admin reaches what the Reviews page shows: a
// request waiting for review, and a data request in any status. An identity
// check that is not waiting is an admin's alone.
func TestReviewScopeReaches(t *testing.T) {
	for name, tc := range map[string]struct {
		req  Request
		want bool
	}{
		"a check waiting":         {Request{FlowKind: FlowIdentity, Status: StatusNeedsReview}, true},
		"an approved check":       {Request{FlowKind: FlowIdentity, Status: StatusApproved}, false},
		"a rejected check":        {Request{FlowKind: FlowIdentity, Status: StatusRejected}, false},
		"a pending check":         {Request{FlowKind: FlowIdentity, Status: StatusPending}, false},
		"a data request waiting":  {Request{FlowKind: FlowDataErasure, Status: StatusNeedsReview}, true},
		"an approved access":      {Request{FlowKind: FlowDataAccess, Status: StatusApproved}, true},
		"a pending data request":  {Request{FlowKind: FlowDataAccess, Status: StatusPending}, true},
		"a rejected data request": {Request{FlowKind: FlowDataErasure, Status: StatusRejected}, true},
	} {
		if got := ReviewScopeReviews.reaches(tc.req); got != tc.want {
			t.Errorf("%s: a reviewer reaches it = %v, want %v", name, got, tc.want)
		}
		if !ReviewScopeAll.reaches(tc.req) {
			t.Errorf("%s: an admin does not reach it", name)
		}
	}
}

// An address in review, waiting or decided, opens the request and its address
// to a reviewer, never the result of the check it came with. A check without
// one stays closed.
func TestReviewScopeReachesAddress(t *testing.T) {
	pending := Request{FlowKind: FlowIdentity, Status: StatusApproved, AddressReview: AddressReviewPending}
	decided := pending
	decided.AddressReview = AddressReviewConfirmed
	unreviewed := pending
	unreviewed.AddressReview = ""
	if ReviewScopeReviews.reaches(pending) || ReviewScopeReviews.reaches(decided) {
		t.Error("a reviewer reaches the result of an approved check whose address is reviewed")
	}
	if !ReviewScopeReviews.reachesStepReview(pending) {
		t.Error("a reviewer does not reach an address that waits")
	}
	if !ReviewScopeReviews.reachesStepReview(decided) {
		t.Error("a reviewer does not reach an address that was decided")
	}
	if ReviewScopeReviews.reachesStepReview(unreviewed) {
		t.Error("a reviewer reaches an approved check whose address was never reviewed")
	}
}

// A reviewer who reaches a check only for its pending address reads it
// without the person's proofed name, employment or diplomas. An admin and the
// sender read all of it.
func TestAddressOnlyResponseLeavesOutThePerson(t *testing.T) {
	sender, reviewer := uuid.New(), uuid.New()
	req := Request{
		FlowKind: FlowIdentity, Status: StatusApproved, AddressReview: AddressReviewPending, RequestedBy: &sender,
		ProofedName: "Anna Jansen", SubjectEmployment: &Employment{},
	}
	diplomas := []Diploma{{}}
	as := func(id uuid.UUID, role string) context.Context {
		return auth.ContextWithUser(organization.ContextWithRole(context.Background(), role), user.User{ID: id})
	}

	got := requestResponseFor(as(reviewer, organization.RoleMember), req, diplomas, time.Now())
	if got.ProofedName != "" || got.Employment != nil || len(got.Diplomas) != 0 {
		t.Errorf("address-only reviewer reads proofed name %q, employment %v, %d diplomas; want none",
			got.ProofedName, got.Employment, len(got.Diplomas))
	}
	for name, ctx := range map[string]context.Context{
		"admin":  as(reviewer, organization.RoleAdmin),
		"sender": as(sender, organization.RoleMember),
	} {
		got := requestResponseFor(ctx, req, diplomas, time.Now())
		if got.ProofedName == "" || got.Employment == nil || len(got.Diplomas) != 1 {
			t.Errorf("%s reads proofed name %q, employment %v, %d diplomas; want all of it",
				name, got.ProofedName, got.Employment, len(got.Diplomas))
		}
	}
}

func TestOwnReview(t *testing.T) {
	sender, subject, other := uuid.New(), uuid.New(), uuid.New()
	check := Request{FlowKind: FlowIdentity, RequestedBy: &sender, SubjectUserID: &subject}
	erasure := Request{FlowKind: FlowDataErasure, RequestedBy: &sender}
	for name, tc := range map[string]struct {
		req      Request
		reviewer uuid.UUID
		want     bool
	}{
		"the check's sender":           {check, sender, true},
		"the check's subject":          {check, subject, true},
		"another reviewer":             {check, other, false},
		"the wallet itself":            {check, uuid.Nil, false},
		"a data request's link sender": {erasure, sender, false},
		"an API request":               {Request{FlowKind: FlowIdentity}, other, false},
	} {
		if got := ownReview(tc.req, tc.reviewer); got != tc.want {
			t.Errorf("%s: ownReview = %v, want %v", name, got, tc.want)
		}
	}
}

// A review reason is held to its length in characters, not bytes: 500
// accented characters are fine, 501 are not.
func TestReviewReasonCountsChars(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	if _, err := f.svc.DecideReview(ctx, testOrg.ID, uuid.New(), "r", ReviewInput{Reason: strings.Repeat("é", maxReviewReasonLength+1)}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("501 characters = %v, want %v", err, ErrInvalidInput)
	}
	if _, err := f.svc.DecideReview(ctx, testOrg.ID, uuid.New(), "r", ReviewInput{Reason: strings.Repeat("é", maxReviewReasonLength)}); errors.Is(err, ErrInvalidInput) {
		t.Errorf("500 characters refused as invalid: %v", err)
	}
}

// A session is kept for its flow's own retention when the flow set one, else
// the org's data retention, plus the grace that lets the wallet purge first.
func TestEngineRetentionPrefersFlow(t *testing.T) {
	settings := Settings{Session: SessionSettings{DataRetentionDays: 30}}
	week, year := 7*24*time.Hour, 365*24*time.Hour
	if got := engineRetention(&settings, FlowIdentity, week); got != week+retentionGrace {
		t.Errorf("a week's override = %v, want a week plus grace", got)
	}
	if got := engineRetention(&settings, FlowIdentity, year); got != year+retentionGrace {
		t.Errorf("a year's override = %v, want a year plus grace", got)
	}
	if got := engineRetention(&settings, FlowIdentity, 0); got != settings.Session.DataRetention()+retentionGrace {
		t.Errorf("no override = %v, want the org's retention plus grace", got)
	}
	if got := engineRetention(nil, FlowIdentity, 0); got != proofedNameRetention+retentionGrace {
		t.Errorf("a member's = %v, want proofedNameRetention plus grace", got)
	}
	if got := engineRetention(nil, FlowIdentity, week); got != week+retentionGrace {
		t.Errorf("a member's with a week's override = %v, want a week plus grace", got)
	}
}

func TestSubjectRetentionDays(t *testing.T) {
	settings := Settings{Session: SessionSettings{DataRetentionDays: 30}}
	cases := map[string]struct {
		override time.Duration
		want     int
	}{
		// The engine keeps its copy a day past the wallet's: that day counts.
		"the org's":     {0, 31},
		"a week's flow": {7 * 24 * time.Hour, 8},
		// Part of a day is told as a whole one.
		"an hour's flow": {time.Hour, 2},
	}
	for name, tc := range cases {
		if got := subjectRetentionDays(settings, FlowIdentity, tc.override, time.Now()); got != tc.want {
			t.Errorf("%s: %d days, want %d", name, got, tc.want)
		}
	}
}

func TestFlowsRetention(t *testing.T) {
	f := newFixture()
	f.orgSettings.settings.Session.DataRetentionDays = 30
	week := 7 * 24 * time.Hour
	f.ips.flows[1].RetentionOverrideSeconds = int(week.Seconds())
	flows, err := f.svc.Flows(context.Background(), testOrg, FlowsAll)
	if err != nil {
		t.Fatalf("Flows: %v", err)
	}
	settings := f.orgSettings.settings
	want := map[string]int{
		appFlow.ID:  subjectRetentionDays(settings, FlowIdentity, 0, f.svc.now()),
		chipFlow.ID: subjectRetentionDays(settings, FlowIdentity, week, f.svc.now()),
	}
	seen := 0
	for _, fl := range flows {
		days, ok := want[fl.ID]
		if !ok {
			continue
		}
		seen++
		if fl.RetentionDays != days {
			t.Errorf("%s: %d days, want %d", fl.ID, fl.RetentionDays, days)
		}
	}
	if seen != len(want) {
		t.Errorf("listed %d of the %d flows checked", seen, len(want))
	}
}

// A session whose request fails to store, or to attach it, is erased at the
// engine again: it may hold the reference photo.
func TestFailedSendErasesSession(t *testing.T) {
	for _, tc := range []struct {
		name    string
		breakIt func(fixture)
	}{
		{"store fails", func(f fixture) { f.requests.createErr = errors.New("db down") }},
		{"attach refused", func(f fixture) { f.requests.refuseAttach = true }},
		{"no vcmrtd link", func(f fixture) { f.ips.noClaim = true }},
	} {
		f := newFixture()
		tc.breakIt(f)
		if _, err := f.svc.CreateRequest(context.Background(), testOrg, Requester{UserID: uuid.New()},
			NewRequest{SubjectUserID: alex.UserID, FlowID: appFlow.ID}); err == nil {
			t.Fatalf("%s: CreateRequest succeeded", tc.name)
		}
		if len(f.ips.sessions) != 1 || f.ips.deletes != 1 {
			t.Errorf("%s: sessions %d, erased %d; want the one erased", tc.name, len(f.ips.sessions), f.ips.deletes)
		}
	}
}

// A hosted start that loses the race to attach erases its session, and a
// failure to erase it is reported with the refusal.
func TestLostHostedStartErases(t *testing.T) {
	f := newFixture()
	_, token := f.sendHosted(t)
	f.requests.refuseAttach = true
	if _, err := f.svc.StartHosted(context.Background(), token, proofingprovider.MethodIdem); !errors.Is(err, ErrLinkStarted) {
		t.Fatalf("StartHosted = %v, want %v", err, ErrLinkStarted)
	}
	if f.ips.deletes != 1 {
		t.Errorf("erased %d sessions, want the lost one", f.ips.deletes)
	}
	f.ips.deleteErr = errors.New("engine down")
	_, err := f.svc.StartHosted(context.Background(), token, proofingprovider.MethodIdem)
	if !errors.Is(err, ErrLinkStarted) || !errors.Is(err, f.ips.deleteErr) {
		t.Errorf("StartHosted with the erase failing = %v, want both errors", err)
	}
}
