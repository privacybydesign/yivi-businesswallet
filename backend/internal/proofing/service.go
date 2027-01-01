package proofing

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/email"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/openid4vpverifier"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/safehttp"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/user"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/vog"
)

// Provider is the proofing engine the service drives (implemented by
// *proofingengine.Engine, and by *proofingprovider.Stub in tests). Every call
// names the org it is for as the engine's tenant.
type Provider interface {
	ListFlows(ctx context.Context, t proofingprovider.Tenant) ([]proofingprovider.Flow, error)
	CreateFlow(ctx context.Context, t proofingprovider.Tenant, in proofingprovider.FlowSpec) (proofingprovider.Flow, error)
	CreateFlowVersion(ctx context.Context, t proofingprovider.Tenant, id string, in proofingprovider.FlowSpec) (proofingprovider.Flow, error)
	// CheckFlow is CreateFlow without saving: the same checks, and the flow
	// as it would be kept.
	CheckFlow(ctx context.Context, t proofingprovider.Tenant, in proofingprovider.FlowSpec) (proofingprovider.Flow, error)
	ListFlowVersions(ctx context.Context, t proofingprovider.Tenant, id string) ([]proofingprovider.Flow, error)
	ActivateFlowVersion(ctx context.Context, t proofingprovider.Tenant, id string, version int) (proofingprovider.Flow, error)
	CreateSession(ctx context.Context, t proofingprovider.Tenant, in proofingprovider.SessionInput) (proofingprovider.Session, error)
	SessionStatus(ctx context.Context, t proofingprovider.Tenant, sessionID, sessionToken string) (proofingprovider.Result, error)
	SessionResult(ctx context.Context, t proofingprovider.Tenant, sessionID, sessionToken string) (proofingprovider.Result, error)
	SubmitReference(ctx context.Context, t proofingprovider.Tenant, sessionID, sessionToken string, ref proofingprovider.Reference) (proofingprovider.YiviDisclosure, error)
	SubmitDocumentPhoto(ctx context.Context, t proofingprovider.Tenant, sessionID, sessionToken string, photo proofingprovider.DocumentPhoto) error
	FailDocumentScan(ctx context.Context, t proofingprovider.Tenant, sessionID, sessionToken string, f proofingprovider.DocumentScanFailure) error
	DecideReview(ctx context.Context, t proofingprovider.Tenant, sessionID, sessionToken string, d proofingprovider.ReviewDecision) error
	SessionHandover(ctx context.Context, t proofingprovider.Tenant, sessionID, sessionToken string) (proofingprovider.Claim, error)
	ChooseMethod(ctx context.Context, t proofingprovider.Tenant, sessionID, sessionToken string, method proofingprovider.Method) (proofingprovider.Session, error)
	SessionIdentity(ctx context.Context, t proofingprovider.Tenant, sessionID, sessionToken string) (proofingprovider.Identity, error)
	CancelSession(ctx context.Context, t proofingprovider.Tenant, sessionID, sessionToken string) error
	DeleteSession(ctx context.Context, t proofingprovider.Tenant, sessionID, sessionToken string) error
	// SetSessionsRetention changes how long the engine keeps sessions once
	// they ended, from what each was created with (SessionInput.Retention).
	SetSessionsRetention(ctx context.Context, t proofingprovider.Tenant, sessionIDs []string, retention time.Duration) error
}

// verifier is the OpenID4VP verifier a Yivi request's disclosure runs at
// (implemented by *openid4vpverifier.Client), the one auth uses.
type verifier interface {
	StartProofing(ctx context.Context, req openid4vpverifier.ProofingRequest) (openid4vpverifier.Session, error)
	Result(ctx context.Context, transactionID string) (openid4vpverifier.Presentation, error)
}

type settingsStore interface {
	FlowSelection(ctx context.Context, orgID uuid.UUID) (FlowSelection, error)
	SaveFlowSelection(ctx context.Context, orgID uuid.UUID, sel FlowSelection) error
	RecordFlowEvent(ctx context.Context, orgID uuid.UUID, action string, flow proofingprovider.Flow) error
}

type requestStore interface {
	Create(ctx context.Context, in NewStoredRequest) (Request, error)
	AttachSession(ctx context.Context, req Request, sess proofingprovider.Session) (bool, error)
	List(ctx context.Context, orgID uuid.UUID, filter RequestFilter) ([]Request, error)
	ListAllPage(ctx context.Context, orgID uuid.UUID, after *RequestCursor, limit int) ([]Request, error)
	Overview(ctx context.Context, orgID uuid.UUID, scope OverviewScope) (Overview, error)
	MarkStarted(ctx context.Context, req Request, sessionID string, method proofingprovider.Method) error
	ExtendSession(ctx context.Context, req Request, sessionID string, expiresAt time.Time) error
	EndSession(ctx context.Context, req Request, sessionID string, ipsStatus proofingprovider.Status, method proofingprovider.Method) error
	ListExternalPage(ctx context.Context, orgID uuid.UUID, after *RequestCursor, limit int) ([]Request, error)
	Cancel(ctx context.Context, req Request, endSession func(context.Context) error) (bool, error)
	RecordResultRead(ctx context.Context, req Request) error
	Purge(ctx context.Context, req Request, endSession func(context.Context) error) error
	Member(ctx context.Context, orgID, userID uuid.UUID) (Member, error)
	RecordOutcome(ctx context.Context, req Request, sessionID string, status Status, res proofingprovider.Result) error
	SetYiviTransaction(ctx context.Context, req Request, sessionID, transactionID string, browser []byte) error
	ClearYiviTransactions(ctx context.Context, req Request) error
	SetDocumentScanTransaction(ctx context.Context, req Request, sessionID, transactionID string) error
	MarkDocumentScanned(ctx context.Context, req Request, sessionID, transactionID string) error
	RecordDocumentScanFailed(ctx context.Context, req Request, failure proofingprovider.DocumentScanFailure) error
	SetMethod(ctx context.Context, req Request, sessionID string, method proofingprovider.Method) error
	ReferencePhoto(ctx context.Context, req Request) (*proofingprovider.Image, error)
	Stats(ctx context.Context, orgID uuid.UUID, requestedBy *uuid.UUID, since time.Time) ([]StatsRow, error)
	GetExternal(ctx context.Context, orgID, id uuid.UUID) (Request, error)
	Get(ctx context.Context, orgID, id uuid.UUID) (Request, error)
	Reread(ctx context.Context, req Request) (Request, error)
	ListDue(ctx context.Context, now time.Time, limit int) ([]Request, error)
	ListWithoutReviewReasons(ctx context.Context, limit int) ([]Request, error)
	FillReviewReasons(ctx context.Context, req Request, reasons []proofingprovider.ReviewReason) error
	NextDeadline(ctx context.Context, now time.Time) (time.Time, error)
	GetBySession(ctx context.Context, sessionID string) (Request, error)
	GetByLinkToken(ctx context.Context, hash []byte) (Request, error)
	LapseLinks(ctx context.Context, now time.Time, limit int) (int, error)
	RecordReviewDecision(ctx context.Context, req Request, decided Status, reason, errorCode, apiReviewer string) error
	RecordHandover(ctx context.Context, req Request, expiresAt time.Time) error
	ListPurgeDue(ctx context.Context, limit int) ([]Request, error)
	DeferPurge(ctx context.Context, id uuid.UUID) error
	IdentitySessions(ctx context.Context, orgID uuid.UUID) (map[time.Duration][]string, error)
	HeldUntil(ctx context.Context, orgID, id uuid.UUID) (*time.Time, error)
	ClearExpiredProofedNames(ctx context.Context) (int64, error)
	ListOpenReviews(ctx context.Context, orgID uuid.UUID) ([]Request, error)
	LockReview(ctx context.Context, id uuid.UUID) (func(), error)
	AddAddress(ctx context.Context, req Request, addr Address) (bool, error)
	AddEmployment(ctx context.Context, req Request, emp Employment) (bool, error)
	RecordEmploymentRejected(ctx context.Context, req Request, reason, failedCheck string) error
	AddVOG(ctx context.Context, req Request, v VOG) (bool, error)
	RecordVOGRejected(ctx context.Context, req Request, reason string, responseCode *vog.ResponseCode) error
	SetRegisteredAddress(ctx context.Context, req Request, addr *Address) error
	DecideStepReviewBy(ctx context.Context, req Request, kind ReviewKind, by stepDecider, decided ReviewState, reason string) (*time.Time, error)
	RejectPendingReviewItems(ctx context.Context, orgID uuid.UUID, code, reason string) error
	LapseReviewItems(ctx context.Context, now time.Time, limit int) (int, error)
	NextReviewItemDue(ctx context.Context) (time.Time, error)
	ReviewCounts(ctx context.Context, orgID uuid.UUID) (ReviewTally, error)
	RegisteredAddress(ctx context.Context, id uuid.UUID) (*Address, error)
}

// eventReader reads the audit trail (implemented by *audit.Reader).
type eventReader interface {
	ListForTarget(ctx context.Context, orgID uuid.UUID, targetType, targetID string, after *audit.Cursor, limit int) (audit.Page, error)
}

type webhookStore interface {
	Get(ctx context.Context, orgID uuid.UUID) (Webhook, error)
	Save(ctx context.Context, orgID uuid.UUID, url string, events []string) (Webhook, string, error)
	RotateSecret(ctx context.Context, orgID uuid.UUID) (Webhook, string, error)
	Remove(ctx context.Context, orgID uuid.UUID) error
	SendTest(ctx context.Context, orgID uuid.UUID) error
	Deliveries(ctx context.Context, orgID uuid.UUID) ([]Delivery, error)
	Health(ctx context.Context, orgID uuid.UUID) (WebhookHealth, error)
}

type apiKeyStore interface {
	Create(ctx context.Context, orgID, createdBy uuid.UUID, name string, scopes []string) (APIKey, string, error)
	List(ctx context.Context, orgID uuid.UUID) ([]APIKey, error)
	Revoke(ctx context.Context, orgID, id uuid.UUID) (APIKey, error)
	Secret(ctx context.Context, orgID, id uuid.UUID) (string, error)
	Authenticate(ctx context.Context, raw string) (APIKeyCaller, error)
	Touch(ctx context.Context, caller APIKeyCaller) error
}

type orgSettingsStore interface {
	Get(ctx context.Context, orgID uuid.UUID) (Settings, error)
	Save(ctx context.Context, orgID uuid.UUID, change SessionSettingsChange, legal *LegalRetention, origins *[]string) (Settings, error)
	SaveBranding(ctx context.Context, orgID uuid.UUID, b Branding) (Settings, error)
	SyncEngineRetention(ctx context.Context, orgID uuid.UUID, sync func(context.Context, Settings) error) error
	MarkEngineRetentionStale(ctx context.Context, orgID uuid.UUID) error
	StaleEngineRetention(ctx context.Context) ([]uuid.UUID, error)
}

type pauseStore interface {
	Get(ctx context.Context, orgID uuid.UUID) (OrgPause, error)
	List(ctx context.Context) ([]OrgPause, error)
	Set(ctx context.Context, orgID uuid.UUID, state PauseState, by *uuid.UUID) (OrgPause, error)
}

type flowHostedStore interface {
	Get(ctx context.Context, orgID uuid.UUID, flowID string) (FlowHosted, error)
	Disabled(ctx context.Context, orgID uuid.UUID) ([]string, error)
	ReturnURLs(ctx context.Context, orgID uuid.UUID) (map[string]string, error)
	Save(ctx context.Context, orgID uuid.UUID, flowID string, f FlowHosted) (FlowHosted, error)
}

// Mailer sends the proofing-request e-mail (implemented by *email.Service).
type Mailer interface {
	SendIdentityProofingRequested(ctx context.Context, orgID uuid.UUID, m email.ProofingMail) error
}

// Service orchestrates the engine, the settings and request stores, and the mailer.
type Service struct {
	settings    settingsStore
	requests    requestStore
	orgSettings orgSettingsStore
	apiKeys     apiKeyStore
	webhooks    webhookStore
	events      eventReader
	pauses      pauseStore
	// flowHostedSettings is each flow's hosted page settings; nil the defaults.
	flowHostedSettings flowHostedStore
	// flowBrands is the brand each flow's requests wear by default; nil has
	// none.
	flowBrands flowBrandStore
	// brands is the org's brands a request may wear; nil has none.
	brands brandStore
	// flowDiplomaSettings is each flow's DiplomaMode, diplomas the extracts
	// requests hold; nil asks for none.
	flowDiplomaSettings flowDiplomaStore
	diplomas            diplomaStore
	diplomaChecker      diplomaChecker
	// unchecked keeps the files whose seal could not be checked at upload;
	// nil fails such an upload.
	unchecked uncheckedDocumentStore
	// reviewLinks holds the links to the hosted review page.
	reviewLinks reviewLinkStore
	// reviewBaseURL is the hosted review page a review link's token is
	// appended to.
	reviewBaseURL string
	// sealRetryDelay is the wait between tries of an unreachable seal check.
	sealRetryDelay time.Duration
	// flowAddressSettings is each flow's AddressMode; nil asks for none.
	flowAddressSettings flowAddressStore
	// flowEmploymentSettings is each flow's EmploymentMode; nil asks for none.
	flowEmploymentSettings flowEmploymentStore
	employmentChecker      employmentChecker
	// flowVOGSettings is each flow's VOGMode; nil asks for none.
	flowVOGSettings flowVOGStore
	vogReader       vogReader
	vogValidator    vog.Validator
	ips             Provider
	verifier        verifier
	mailer          Mailer
	now             func() time.Time
	// readChecks throttles the engine re-check of a single-request read.
	readChecks *readThrottle
	// hostedBaseURL is the public page a hosted link's token is appended to.
	hostedBaseURL string
	// documentScanners take a document photo in the browser, by provider; a
	// flow whose provider is missing is not sent.
	documentScanners map[string]documentScanner
	// dataRequests holds each flow's kind and a data request's matches; nil
	// makes every flow an identity check.
	dataRequests dataRequestStore
	// addressLookup is the Dutch address register; nil checks no address.
	addressLookup addressFinder
	// detectDocument tells which document an upload is; nil reads its seal
	// (sealedDocument).
	detectDocument func(pdf []byte) DocumentKind
}

// Stores are the service's persistence, one store per concern.
type Stores struct {
	Settings    settingsStore
	Requests    requestStore
	OrgSettings orgSettingsStore
	APIKeys     apiKeyStore
	Webhooks    webhookStore
	Events      eventReader
	// Pauses holds whether a platform admin paused an org's proofing; nil never pauses.
	Pauses pauseStore
	// FlowHosted holds each flow's hosted page settings; nil is the defaults.
	FlowHosted flowHostedStore
	// FlowBrands holds the brand each flow's requests wear by default; nil
	// has none.
	FlowBrands flowBrandStore
	// Brands holds the org's brands; nil has none.
	Brands brandStore
	// FlowDiplomas holds each flow's DiplomaMode and Diplomas the extracts
	// requests hold; nil asks for none.
	FlowDiplomas flowDiplomaStore
	Diplomas     diplomaStore
	// Unchecked keeps the files whose seal could not be checked at upload;
	// nil fails such an upload.
	Unchecked uncheckedDocumentStore
	// FlowAddresses holds each flow's AddressMode; nil asks for none.
	FlowAddresses flowAddressStore
	// FlowEmployment holds each flow's EmploymentMode; nil asks for none.
	FlowEmployment flowEmploymentStore
	// FlowVOG holds each flow's VOGMode; nil asks for none.
	FlowVOG flowVOGStore
	// DataRequests holds each flow's kind and a data request's matches; nil
	// makes every flow an identity check.
	DataRequests dataRequestStore
	// ReviewLinks holds the links to the hosted review page; nil makes none.
	ReviewLinks reviewLinkStore
}

// NewService builds the proofing service. A nil mailer skips the e-mail (tests).
func NewService(stores Stores, ips Provider, verifier verifier, mailer Mailer) *Service {
	return &Service{
		settings: stores.Settings, requests: stores.Requests, orgSettings: stores.OrgSettings, apiKeys: stores.APIKeys,
		webhooks: stores.Webhooks, events: stores.Events, pauses: stores.Pauses, flowHostedSettings: stores.FlowHosted,
		flowBrands: stores.FlowBrands, brands: stores.Brands,
		flowDiplomaSettings: stores.FlowDiplomas, diplomas: stores.Diplomas, dataRequests: stores.DataRequests,
		unchecked: stores.Unchecked, sealRetryDelay: sealCheckRetryDelay, reviewLinks: stores.ReviewLinks,
		flowAddressSettings: stores.FlowAddresses, flowEmploymentSettings: stores.FlowEmployment,
		flowVOGSettings: stores.FlowVOG,
		ips:             ips, verifier: verifier, mailer: mailer, now: time.Now,
		readChecks: newReadThrottle(readReconcileEvery),
	}
}

// orgTenant is the org as the engine's tenant: its own id. An org needs no
// enable step before it can proof.
func orgTenant(orgID uuid.UUID) proofingprovider.Tenant {
	return proofingprovider.Tenant{ID: orgID.String()}
}

// retentionGrace is how much longer the engine keeps an external person's
// session than the org's data retention, so PurgeDue (which erases it in the
// engine too) always runs first.
const retentionGrace = 24 * time.Hour

// baseRetention is how long a session is kept once it ended, apart from the
// law: the flow's own override when it set one, else the org's data retention.
func (s Settings) baseRetention(override time.Duration) time.Duration {
	if override > 0 {
		return override
	}
	return s.Session.DataRetention()
}

// engineRetention is how long the engine keeps a session once it ended: the
// flow's own override when it set one, else the org's data retention for an
// external person's request, or proofedNameRetention for a member's (settings
// nil); for an external identity check never less than the legal retention;
// plus grace: the retention setPurgeAt purges the request after.
func engineRetention(settings *Settings, kind FlowKind, override time.Duration) time.Duration {
	retention := proofedNameRetention
	if settings != nil {
		retention = settings.baseRetention(override)
	} else if override > 0 {
		retention = override
	}
	if settings != nil && kind == FlowIdentity {
		retention = max(retention, settings.LegalRetention.longest())
	}
	return retention + retentionGrace
}

// engineSessionBatch bounds how many sessions one SetSessionsRetention names.
const engineSessionBatch = 500

// syncEngineRetention gives the engine the retention of the org's unpurged
// identity checks as the settings say now (engineRetention). The engine fixes a
// session's retention when it creates it and deletes the finished one at that,
// so a check sent before the legal retention was set would lose its evidence
// long before the law allows. It runs under the settings write lock, with the
// settings read under it (OrgSettingsStore.SyncEngineRetention): two saves at
// once cannot leave the engine at the first one's retention, since the second
// sync waits for the first and reads what was saved last. The engine changes
// only what differs, so a run repeats one that failed part-way; the org stays
// marked (engine_retention_stale) until one succeeds, and the pruner retries
// it (syncStaleEngineRetention).
func (s *Service) syncEngineRetention(ctx context.Context, orgID uuid.UUID) error {
	return s.orgSettings.SyncEngineRetention(ctx, orgID, func(ctx context.Context, settings Settings) error {
		groups, err := s.requests.IdentitySessions(ctx, orgID)
		if err != nil {
			return err
		}
		tenant := orgTenant(orgID)
		for override, ids := range groups {
			retention := engineRetention(&settings, FlowIdentity, override)
			for batch := range slices.Chunk(ids, engineSessionBatch) {
				if err := s.ips.SetSessionsRetention(ctx, tenant, batch, retention); err != nil {
					return fmt.Errorf("proofing: set engine retention org %s: %w", orgID, err)
				}
			}
		}
		return nil
	})
}

// syncStaleEngineRetention syncs the engine retention of every org still
// marked for it, for the pruner: a sync that failed, or a session attached
// after one ran (markIfRetentionMoved). One org's failure leaves it marked for
// the next run and does not hold up the others.
func (s *Service) syncStaleEngineRetention(ctx context.Context) error {
	orgs, err := s.orgSettings.StaleEngineRetention(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, orgID := range orgs {
		if err := s.syncEngineRetention(ctx, orgID); err != nil {
			slog.WarnContext(ctx, "identity proofing: engine retention sync failed",
				slog.String("org_id", orgID.String()), slog.Any("error", err))
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// markIfRetentionMoved marks the org for the next engine retention sync when
// the retention an external identity check's session was created with is no
// longer what the settings give it: they changed between the read it was
// created from and its attach, so a sync that ran in between did not see it.
// A sync that runs after the attach sees it, so between the two none is
// missed. Its own failure is logged, not returned: the session is attached
// and the request stands.
func (s *Service) markIfRetentionMoved(ctx context.Context, orgID uuid.UUID, kind FlowKind, override, created time.Duration) {
	if kind != FlowIdentity {
		return
	}
	settings, err := s.orgSettings.Get(ctx, orgID)
	if err == nil && engineRetention(&settings, kind, override) != created {
		err = s.orgSettings.MarkEngineRetentionStale(ctx, orgID)
	}
	if err != nil {
		slog.ErrorContext(ctx, "identity proofing: engine retention of a new session not checked",
			slog.String("org_id", orgID.String()), slog.Any("error", err))
	}
}

// subjectRetentionDays is what an external person is told about their
// session's data on a flow: how long it is kept anywhere at most, the retention
// that applies (the flow's override, else the org's, never less than the legal
// retention of an identity check) with the engine's grace, rounded up to whole
// days.
func subjectRetentionDays(settings Settings, kind FlowKind, override time.Duration, now time.Time) int {
	retention := settings.baseRetention(override)
	if kind == FlowIdentity {
		retention = max(retention, settings.LegalRetention.lasts(now))
	}
	day := hoursPerDay * time.Hour
	return int((retention + retentionGrace + day - 1) / day)
}

// requestTenant is the tenant req's session runs under.
func requestTenant(req Request) proofingprovider.Tenant {
	return orgTenant(req.OrganizationID)
}

// Flows returns the org's active flows with the admin's selection applied:
// every flow for FlowsAll, else only the ones members may send a request on.
// A flow reads Allowed (members may use it) and Default independently.
func (s *Service) Flows(ctx context.Context, org Org, view FlowView) ([]OrgFlow, error) {
	tenant := orgTenant(org.ID)
	return s.orgFlows(ctx, org, tenant, view)
}

// orgFlows is Flows with the org's engine key already resolved.
func (s *Service) orgFlows(ctx context.Context, org Org, tenant proofingprovider.Tenant, view FlowView) ([]OrgFlow, error) {
	flows, err := s.ips.ListFlows(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("proofing: list flows org %s: %w", org.ID, err)
	}
	sel, err := s.settings.FlowSelection(ctx, org.ID)
	if err != nil {
		return nil, err
	}
	diplomas, err := s.allFlowDiplomas(ctx, org.ID)
	if err != nil {
		return nil, err
	}
	addresses, err := s.allFlowAddresses(ctx, org.ID)
	if err != nil {
		return nil, err
	}
	employment, err := s.allFlowEmployment(ctx, org.ID)
	if err != nil {
		return nil, err
	}
	vogs, err := s.allFlowVOG(ctx, org.ID)
	if err != nil {
		return nil, err
	}
	kinds, err := s.allFlowKinds(ctx, org.ID)
	if err != nil {
		return nil, err
	}
	unhosted, err := s.hostedDisabledFlows(ctx, org.ID)
	if err != nil {
		return nil, err
	}
	returnURLs, err := s.flowReturnURLs(ctx, org.ID)
	if err != nil {
		return nil, err
	}
	brands, err := s.allFlowBrands(ctx, org.ID)
	if err != nil {
		return nil, err
	}
	settings, err := s.orgSettings.Get(ctx, org.ID)
	if err != nil {
		return nil, err
	}
	out := make([]OrgFlow, 0, len(flows))
	for _, f := range flows {
		of := OrgFlow{
			Flow: f, Allowed: slices.Contains(sel.FlowIDs, f.ID) && flowCompletable(f), Default: f.ID == sel.DefaultFlowID,
			Diplomas: DiplomasOff, Address: AddressOff, Employment: EmploymentOff, VOG: VOGOff, Kind: FlowIdentity,
			HostedEnabled: !slices.Contains(unhosted, f.ID), HostedReturnURL: returnURLs[f.ID],
		}
		if kind, ok := kinds[f.ID]; ok {
			of.Kind = kind
		}
		if brandID, ok := brands[f.ID]; ok {
			of.BrandID = &brandID
		}
		of.RetentionDays = subjectRetentionDays(settings, of.Kind, time.Duration(f.RetentionOverrideSeconds)*time.Second, s.now())
		if mode, ok := diplomas[f.ID]; ok {
			of.Diplomas = mode
		}
		if mode, ok := addresses[f.ID]; ok {
			of.Address = mode
		}
		if mode, ok := employment[f.ID]; ok {
			of.Employment = mode
		}
		if mode, ok := vogs[f.ID]; ok {
			of.VOG = mode
		}
		if view == FlowsAll || of.Allowed {
			out = append(out, of)
		}
	}
	return out, nil
}

// ConfigureFlows replaces the org's selection. Every flow members may use must
// be an active the engine flow a recipient can finish, and the default an
// identity flow that can be sent to an external person.
func (s *Service) ConfigureFlows(ctx context.Context, org Org, sel FlowSelection) error {
	if err := s.checkMemberFlowKinds(ctx, org.ID, sel.FlowIDs); err != nil {
		return err
	}
	sel, err := s.validSelection(ctx, org, sel)
	if err != nil {
		return err
	}
	return s.settings.SaveFlowSelection(ctx, org.ID, sel)
}

// validSelection deduplicates sel and checks it: every flow members may use an
// active the engine flow of the org a recipient can finish, and the default an
// active identity flow that can be sent to an external person, whether or not
// members may use it.
func (s *Service) validSelection(ctx context.Context, org Org, sel FlowSelection) (FlowSelection, error) {
	ids := make([]string, 0, len(sel.FlowIDs))
	for _, id := range sel.FlowIDs {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	sel.FlowIDs = ids
	flows, err := s.Flows(ctx, org, FlowsAll)
	if err != nil {
		return sel, err
	}
	for _, id := range ids {
		i := slices.IndexFunc(flows, func(f OrgFlow) bool { return f.ID == id })
		if i < 0 {
			return sel, ErrFlowNotFound
		}
		if !flowCompletable(flows[i].Flow) {
			return sel, ErrFlowNotCompletable
		}
	}
	if sel.DefaultFlowID == "" {
		return sel, nil
	}
	i := slices.IndexFunc(flows, func(f OrgFlow) bool { return f.ID == sel.DefaultFlowID })
	if i < 0 {
		return sel, ErrFlowNotFound
	}
	if !externalCompletable(flows[i].Flow) {
		return sel, ErrFlowNotCompletable
	}
	if flows[i].Kind.dataRequest() {
		return sel, fmt.Errorf("%w: the default flow must be an identity check", ErrInvalidInput)
	}
	return sel, nil
}

// CreateFlow defines a flow in the engine (version 1) and audits it. The engine validates the
// combination of steps, checks and assurance level; its refusal comes back as a
// *proofingprovider.RejectedError.
func (s *Service) CreateFlow(ctx context.Context, org Org, in proofingprovider.FlowSpec) (proofingprovider.Flow, error) {
	in, err := s.prepareFlow(ctx, org, "", in)
	if err != nil {
		return proofingprovider.Flow{}, err
	}
	flow, err := s.ips.CreateFlow(ctx, orgTenant(org.ID), in)
	if err != nil {
		return proofingprovider.Flow{}, err
	}
	if err := s.settings.RecordFlowEvent(ctx, org.ID, audit.IdentityProofingFlowCreated, flow); err != nil {
		return proofingprovider.Flow{}, err
	}
	return flow, nil
}

// EditFlow saves in as the next version of flow id. The engine makes it the active
// version at once; requests already sent keep the version their session pinned.
// A flow that must read the name and date of birth (identityRequired) keeps
// naming dg1: an empty list would leave what it releases to the engine. A data
// request flow is the wallet's, and not edited (ErrDataRequestFlow).
func (s *Service) EditFlow(ctx context.Context, org Org, id string, in proofingprovider.FlowSpec) (proofingprovider.Flow, error) {
	in, err := s.prepareFlow(ctx, org, id, in)
	if err != nil {
		return proofingprovider.Flow{}, err
	}
	flow, err := s.ips.CreateFlowVersion(ctx, orgTenant(org.ID), id, in)
	if errors.Is(err, proofingprovider.ErrNotFound) {
		return proofingprovider.Flow{}, ErrFlowNotFound
	}
	if err != nil {
		return proofingprovider.Flow{}, err
	}
	if err := s.settings.RecordFlowEvent(ctx, org.ID, audit.IdentityProofingFlowVersionCreated, flow); err != nil {
		return proofingprovider.Flow{}, err
	}
	return flow, nil
}

// FlowCheck is what saving a flow would do: the flow as the engine would
// keep it, and the apps that can run it. Neither app with BrowserOnly is a
// flow the browser runs alone.
type FlowCheck struct {
	Flow    proofingprovider.Flow
	YiviApp bool
	IdemApp bool
}

// CheckFlow runs every check CreateFlow (id "") or EditFlow would, and saves
// nothing: the editor shows its answer, so the rules live here alone.
func (s *Service) CheckFlow(ctx context.Context, org Org, id string, in proofingprovider.FlowSpec) (FlowCheck, error) {
	in, err := s.prepareFlow(ctx, org, id, in)
	if err != nil {
		return FlowCheck{}, err
	}
	flow, err := s.ips.CheckFlow(ctx, orgTenant(org.ID), in)
	if err != nil {
		return FlowCheck{}, err
	}
	return FlowCheck{Flow: flow, YiviApp: yiviAppAvailable(flow), IdemApp: idemAppAvailable(flow)}, nil
}

// prepareFlow is in as a new flow (id "") or a new version of flow id is
// saved: the level's needs added, the editor's choices checked, and its
// hosted page's reasons; or why it cannot be.
func (s *Service) prepareFlow(ctx context.Context, org Org, id string, in proofingprovider.FlowSpec) (proofingprovider.FlowSpec, error) {
	in, err := withLevelNeeds(in)
	if err != nil {
		return in, err
	}
	if in, err = normalizeFlow(in); err != nil {
		return in, err
	}
	if id == "" {
		if in, err = checkEditorChoices(in, nil); err != nil {
			return in, err
		}
		// A new flow's hosted page has the defaults until its admin sets it.
		return withReasons(in, DefaultFlowHosted())
	}
	if err := s.refuseDataRequestFlow(ctx, org, id); err != nil {
		return in, err
	}
	current, err := s.orgFlow(ctx, org, id)
	if err != nil {
		return in, err
	}
	if in, err = checkEditorChoices(in, &current.FlowSpec); err != nil {
		return in, err
	}
	required, err := s.identityRequired(ctx, org.ID, id)
	if err != nil {
		return in, err
	}
	if required && !releasesIdentity(in.RequestedAttributes) {
		return in, ErrFlowNoIdentity
	}
	hosted, err := s.flowHosted(ctx, org.ID, id)
	if err != nil {
		return in, err
	}
	return withReasons(in, hosted)
}

// FlowVersions returns every version of flow id, oldest first.
func (s *Service) FlowVersions(ctx context.Context, org Org, id string) ([]proofingprovider.Flow, error) {
	tenant := orgTenant(org.ID)
	versions, err := s.ips.ListFlowVersions(ctx, tenant, id)
	if errors.Is(err, proofingprovider.ErrNotFound) {
		return nil, ErrFlowNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("proofing: list flow versions org %s: %w", org.ID, err)
	}
	return versions, nil
}

// ActivateFlowVersion makes an earlier (or later) version of flow id the one new
// requests run, and audits it. A flow that must read the name and date of
// birth (identityRequired) only goes back to a version that reads them.
func (s *Service) ActivateFlowVersion(ctx context.Context, org Org, id string, version int) (proofingprovider.Flow, error) {
	if err := s.refuseDataRequestFlow(ctx, org, id); err != nil {
		return proofingprovider.Flow{}, err
	}
	tenant := orgTenant(org.ID)
	required, err := s.identityRequired(ctx, org.ID, id)
	if err != nil {
		return proofingprovider.Flow{}, err
	}
	if required {
		versions, err := s.FlowVersions(ctx, org, id)
		if err != nil {
			return proofingprovider.Flow{}, err
		}
		i := slices.IndexFunc(versions, func(f proofingprovider.Flow) bool { return f.Version == version })
		if i >= 0 && !readsIdentity(versions[i]) {
			return proofingprovider.Flow{}, ErrFlowNoIdentity
		}
	}
	flow, err := s.ips.ActivateFlowVersion(ctx, tenant, id, version)
	if errors.Is(err, proofingprovider.ErrNotFound) {
		return proofingprovider.Flow{}, ErrFlowNotFound
	}
	if err != nil {
		return proofingprovider.Flow{}, err
	}
	if err := s.settings.RecordFlowEvent(ctx, org.ID, audit.IdentityProofingFlowVersionActivated, flow); err != nil {
		return proofingprovider.Flow{}, err
	}
	return flow, nil
}

// checkDocumentProvider refuses a document scan service the wallet does not
// know, or Regula DocReader for a flow that checks the face in the scan: only
// ID Scan's page does. A flow without the document photo names none.
func checkDocumentProvider(in *proofingprovider.FlowSpec) error {
	if !slices.Contains(in.Steps, stepDocumentPhoto) {
		in.DocumentProvider = ""
		return nil
	}
	if in.DocumentProvider != "" && !slices.Contains(documentProviders, in.DocumentProvider) {
		return fmt.Errorf("%w: unknown document provider %q", ErrInvalidInput, in.DocumentProvider)
	}
	if in.DocumentProvider == DocumentProviderRegula && in.FaceProvider == faceProviderIDScan {
		return fmt.Errorf("%w: the face is checked in the document scan only by ID Scan", ErrInvalidInput)
	}
	return nil
}

// normalizeFlow checks what the wallet itself requires of a flow and fixes the
// face capture to the app: a recipient only has vcmrtd/idem (the engine has no end-user
// web page yet), while the engine's own default is the browser.
func normalizeFlow(in proofingprovider.FlowSpec) (proofingprovider.FlowSpec, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Steps) == 0 {
		return in, fmt.Errorf("%w: a flow needs a name and at least one step", ErrInvalidInput)
	}
	if !sessionTTLAllowed(in.SessionTTLSeconds) {
		return in, fmt.Errorf("%w: the session lifetime must be 2, 5 or 10 minutes", ErrInvalidInput)
	}
	steps, err := editorSteps(in.Steps)
	if err != nil {
		return in, err
	}
	in.Steps = steps
	if err := checkRequestedAttributes(in); err != nil {
		return in, err
	}
	if err := checkFaceMatchThreshold(in); err != nil {
		return in, err
	}
	if err := checkDocumentProvider(&in); err != nil {
		return in, err
	}
	if in.Chosen != nil && !slices.Contains(documentMethods, in.Chosen.DocumentMethod) {
		return in, fmt.Errorf("%w: unknown document method %q", ErrInvalidInput, in.Chosen.DocumentMethod)
	}
	in.SelfieLocation = ""
	if !hasFaceStep(in.Steps) {
		in.FaceProvider = ""
		return in, checkYiviOnly(in)
	}
	in.SelfieLocation = selfieLocationNative
	if in.FaceProvider == "" {
		in.FaceProvider = faceProviderRegula
	}
	if !slices.Contains(faceProviders, in.FaceProvider) {
		return in, fmt.Errorf("%w: unknown face provider %q", ErrInvalidInput, in.FaceProvider)
	}
	if in.FaceProvider == faceProviderIDScan {
		// ID Scan checks the face on its page in the browser, right after the
		// document photo.
		if !slices.Contains(in.Steps, stepDocumentPhoto) {
			return in, fmt.Errorf("%w: the face is checked in the document scan only with the document photo", ErrInvalidInput)
		}
		in.SelfieLocation = selfieLocationBrowser
		// ID Scan matches only a face its liveness check passed.
		if !slices.Contains(in.RequiredChecks, checkFaceLiveness) {
			in.RequiredChecks = append(slices.Clone(in.RequiredChecks), checkFaceLiveness)
		}
	}
	return in, checkYiviOnly(in)
}

// documentMethods are how the editor lets a person show their document
// (FlowChosen.DocumentMethod); empty is none picked.
var documentMethods = []string{"", "chip", "photo", "both", "none"}

// editorStepOrder is every step the flow editor offers, in the order it sends
// them: the order the Idem app runs them in.
var editorStepOrder = []string{stepDocumentCapture, stepDocumentPhoto, stepNFCRead, stepFaceVerification}

// editorSteps is steps in editorStepOrder; a step the editor does not offer,
// or one named twice, is refused.
func editorSteps(steps []string) ([]string, error) {
	for i, step := range steps {
		if !slices.Contains(editorStepOrder, step) {
			return nil, fmt.Errorf("%w: unknown step %q: a flow takes %s", ErrInvalidInput, step, strings.Join(editorStepOrder, ", "))
		}
		if slices.Contains(steps[:i], step) {
			return nil, fmt.Errorf("%w: step %q is named twice", ErrInvalidInput, step)
		}
	}
	return slices.DeleteFunc(slices.Clone(editorStepOrder), func(step string) bool { return !slices.Contains(steps, step) }), nil
}

// attributeSteps are the requested items the editor offers, each with the
// steps that produce it; an item is only requested next to one of them.
var attributeSteps = map[string][]string{
	attributeDocument:      {stepDocumentCapture, stepDocumentPhoto},
	attributeAgeOver:       {stepNFCRead, stepDocumentPhoto},
	attributeChipChecks:    {stepNFCRead},
	attributeDG11:          {stepNFCRead},
	attributeFacePhoto:     {stepNFCRead},
	attributeBiometrics:    {stepFaceVerification},
	attributeSelfie:        {stepFaceVerification},
	attributeDocumentImage: {stepDocumentPhoto},
}

// checkRequestedAttributes refuses an item the editor does not offer, and one
// none of in's steps produces. outcome_only stands alone.
func checkRequestedAttributes(in proofingprovider.FlowSpec) error {
	for _, attribute := range in.RequestedAttributes {
		if attribute == attributeOutcomeOnly {
			if len(in.RequestedAttributes) > 1 {
				return fmt.Errorf("%w: %q releases nothing else, so it stands alone", ErrInvalidInput, attributeOutcomeOnly)
			}
			continue
		}
		steps, ok := attributeSteps[attribute]
		if !ok {
			return fmt.Errorf("%w: unknown requested attribute %q", ErrInvalidInput, attribute)
		}
		if !slices.ContainsFunc(steps, func(step string) bool { return slices.Contains(in.Steps, step) }) {
			return fmt.Errorf("%w: %q needs one of the steps %s", ErrInvalidInput, attribute, strings.Join(steps, ", "))
		}
	}
	return nil
}

// faceMatchThresholdSteps is how many steps the editor's face match slider
// has from 0 to 1: a threshold is a whole hundredth.
const faceMatchThresholdSteps = 100

// checkFaceMatchThreshold refuses a face match threshold the editor's slider
// cannot set.
func checkFaceMatchThreshold(in proofingprovider.FlowSpec) error {
	threshold, ok := in.CheckThresholds[checkFaceMatch]
	if !ok {
		return nil
	}
	scaled := threshold * faceMatchThresholdSteps
	if math.Abs(scaled-math.Round(scaled)) > faceMatchThresholdTolerance {
		return fmt.Errorf("%w: the face match threshold is a whole hundredth, such as 0.75", ErrInvalidInput)
	}
	return nil
}

// faceMatchThresholdTolerance absorbs the float error of a hundredth sent as
// JSON (0.29 * 100 is 28.999999999999996).
const faceMatchThresholdTolerance = 1e-9

// flowRetentionDays are the retentions the editor offers a flow, besides
// following the org's (0).
var flowRetentionDays = []int{1, 30, 90}

// checkEditorChoices refuses what the flow editor offers no choice for, unless
// current, the active version being edited (nil for a new flow), already has
// it: the editor keeps a stored value as it is. A setting the editor does not
// show is carried over from current when in leaves it out.
func checkEditorChoices(in proofingprovider.FlowSpec, current *proofingprovider.FlowSpec) (proofingprovider.FlowSpec, error) {
	var was proofingprovider.FlowSpec
	if current != nil {
		was = *current
	}
	if err := checkAgeChoice(in, was); err != nil {
		return in, err
	}
	if err := checkRetentionChoice(in, was); err != nil {
		return in, err
	}
	types, err := editorDocumentTypesChoice(in.AcceptedDocumentTypes, was.AcceptedDocumentTypes)
	if err != nil {
		return in, err
	}
	in.AcceptedDocumentTypes = types
	return carryUnshownSettings(in, was)
}

func checkAgeChoice(in, was proofingprovider.FlowSpec) error {
	if !slices.Contains(in.RequestedAttributes, attributeAgeOver) || in.AgeOver == was.AgeOver {
		return nil
	}
	if _, ok := openid4vpverifier.AgeClaim(in.AgeOver); !ok {
		return fmt.Errorf("%w: the age check asks one of the ages %v", ErrInvalidInput, openid4vpverifier.AgeClaimAges())
	}
	return nil
}

func checkRetentionChoice(in, was proofingprovider.FlowSpec) error {
	if in.RetentionOverrideSeconds == 0 || in.RetentionOverrideSeconds == was.RetentionOverrideSeconds ||
		slices.ContainsFunc(flowRetentionDays, func(days int) bool { return in.RetentionOverrideSeconds == days*secondsPerDay }) {
		return nil
	}
	return fmt.Errorf("%w: a flow keeps its data for %v days, or follows the organisation", ErrInvalidInput, flowRetentionDays)
}

// editorDocumentTypesChoice is types as the editor stores them, refusing a
// type it does not offer unless was already has it.
func editorDocumentTypesChoice(types, was []string) ([]string, error) {
	for _, t := range types {
		if !slices.Contains(editorDocumentTypes, t) && !slices.Contains(was, t) {
			return types, fmt.Errorf("%w: unknown accepted document type %q: a flow takes %s", ErrInvalidInput, t, strings.Join(editorDocumentTypes, ", "))
		}
	}
	// Every kind and nothing else is any document, which an empty list says.
	if !slices.Equal(types, was) && len(types) == len(documentKindNames) &&
		!slices.ContainsFunc(documentKindNames, func(kind string) bool { return !slices.Contains(types, kind) }) {
		return nil, nil
	}
	return types, nil
}

// carryUnshownSettings carries the settings the editor does not show over from
// was when in leaves them all out, and refuses a change to them.
func carryUnshownSettings(in, was proofingprovider.FlowSpec) (proofingprovider.FlowSpec, error) {
	if in.LegalBasis == "" && in.ProcessingPurpose == "" && in.AssuranceTiers == nil {
		in.LegalBasis, in.ProcessingPurpose, in.AssuranceTiers = was.LegalBasis, was.ProcessingPurpose, was.AssuranceTiers
	}
	if in.LegalBasis != was.LegalBasis || in.ProcessingPurpose != was.ProcessingPurpose || !slices.Equal(in.AssuranceTiers, was.AssuranceTiers) {
		return in, fmt.Errorf("%w: legalBasis, processingPurpose and assuranceTiers are not set on a flow", ErrInvalidInput)
	}
	return in, nil
}

// documentKindNames are the document kinds the editor offers; editorDocumentTypes
// adds the registered personal data.
var (
	documentKindNames = []string{
		proofingprovider.DocumentKindPassport, proofingprovider.DocumentKindIdentityCard,
		proofingprovider.DocumentKindResidencePermit, proofingprovider.DocumentKindDrivingLicence,
	}
	editorDocumentTypes = append(slices.Clone(documentKindNames), openid4vpverifier.SourcePersonalData)
)

// checkYiviOnly refuses a flow locked to the Yivi app that the Yivi app cannot
// run: no app could start it. A flow no step needs an app for runs in the
// browser, whatever its apps.
func checkYiviOnly(in proofingprovider.FlowSpec) error {
	if proofingprovider.BrowserOnly(in) {
		return nil
	}
	if len(in.Apps) == 1 && in.Apps[0] == appYivi && !yiviAppAvailable(proofingprovider.Flow{FlowSpec: in}) {
		return fmt.Errorf("%w: the Yivi app cannot run this flow (a face check without the chip read, or a level above substantial), so it cannot be its only app", ErrInvalidInput)
	}
	return nil
}

// flowSessionTTL is how long a session of f runs: the flow's own lifetime when
// it sets one, else orgTTL.
func flowSessionTTL(f proofingprovider.Flow, orgTTL time.Duration) time.Duration {
	if f.SessionTTLSeconds == 0 {
		return orgTTL
	}
	return time.Duration(f.SessionTTLSeconds) * time.Second
}

// sessionTTL is how long a session of f runs under s: the flow's own lifetime
// when it sets one, else the org's, else SessionTTL.
func (s Settings) sessionTTL(f proofingprovider.Flow) time.Duration {
	orgTTL := SessionTTL
	if s.Session.SessionTTL != 0 {
		orgTTL = s.Session.SessionTTL
	}
	return flowSessionTTL(f, orgTTL)
}

// withSessionTTL is sess with the lifetime it was created with: the one the
// provider gave it, or for a provider that does not say, the one asked for.
func withSessionTTL(sess proofingprovider.Session, asked time.Duration) proofingprovider.Session {
	if sess.TTL == 0 {
		sess.TTL = asked
	}
	return sess
}

// Requester is who sends a request: a member, or the org's software calling
// the API.
type Requester struct {
	UserID uuid.UUID
	Name   string
	// Admin is an org admin, who may send an external person any flow.
	Admin bool
	// APIKeyID is set, and UserID nil, for the org's software calling the API.
	APIKeyID *uuid.UUID
}

// mayUseAnyFlow reports a sender who is not held to the flows members may use.
func (r Requester) mayUseAnyFlow() bool { return r.Admin || r.APIKeyID != nil }

func (r Requester) userID() *uuid.UUID {
	if r.UserID == uuid.Nil {
		return nil
	}
	return &r.UserID
}

// Sent is a stored request and whether its e-mail went out. A request whose mail
// failed still stands (and is audited), but the sender needs to know the
// recipient never got the link, so the failure is reported rather than only
// logged.
type Sent struct {
	Request  Request
	MailSent bool
	// DeepLink is the session's vcmrtd link, for an API caller to show itself;
	// DeepLinkExpiresAt is when it can no longer be scanned.
	DeepLink          string
	DeepLinkExpiresAt time.Time
	// HostedURL is a hosted request's link to its public page.
	HostedURL string
}

// CreateRequest sends a proofing request: to a member, on one of the flows the
// org admin made available to members, or to an external person, on any flow of
// the org an admin or an API key may send and a member only if members may use
// it; a data request from an admin or an API key runs on the org's standard
// flow of its kind (requestFlowID). It creates the request's engine session
// for the chosen app, stores the request with it, and, for a mailed request,
// mails the subject the session's vcmrtd deep link: SessionTTL runs from the
// send. An on-screen request is created only once the subject accepted what is
// collected, so its session starts then. A session whose request then fails to
// store is erased again (discardSession). Nothing is sent while the org's
// proofing is paused.
func (s *Service) CreateRequest(ctx context.Context, org Org, by Requester, in NewRequest) (Sent, error) {
	if err := s.checkActive(ctx, org.ID); err != nil {
		return Sent{}, err
	}
	in, err := normalizeRequest(in)
	if err != nil {
		return Sent{}, err
	}
	if err := s.sendBrand(ctx, org, in.BrandID); err != nil {
		return Sent{}, err
	}
	subject, settings, err := s.subject(ctx, org, in)
	if err != nil {
		return Sent{}, err
	}
	tenant := orgTenant(org.ID)
	plan, err := s.planRequest(ctx, org, tenant, in, by, subject, settings)
	if err != nil {
		return Sent{}, err
	}
	if err := s.checkPlan(plan, in.Channel); err != nil {
		return Sent{}, err
	}
	if in.BrandID, err = s.requestBrandID(ctx, org.ID, in, plan.flow.ID); err != nil {
		return Sent{}, err
	}
	if in.Channel == ChannelHosted {
		return s.createHosted(ctx, org, by, in, subject, *settings, plan)
	}

	flow := plan.flow
	// A member's request reads no org settings: the defaults' lifetime, else
	// the flow's.
	var lifetimes Settings
	if settings != nil {
		lifetimes = *settings
	}
	ttl := lifetimes.sessionTTL(flow)
	id := uuid.New()
	override := time.Duration(flow.RetentionOverrideSeconds) * time.Second
	input := proofingprovider.SessionInput{
		FlowID: flow.ID, ClientReference: id.String(), TTL: ttl, Method: plan.method,
		Language: string(in.Language), Retention: engineRetention(settings, plan.kind, override), ReferencePhoto: plan.photo,
	}
	sess, err := s.ips.CreateSession(ctx, tenant, input)
	if err != nil {
		return Sent{}, fmt.Errorf("proofing: create session request %s: %w", id, err)
	}
	sess = withSessionTTL(sess, ttl)
	// An Idem session is the vcmrtd link; a Yivi one is started from the screen.
	if plan.method == proofingprovider.MethodIdem && sess.Claim == nil {
		return Sent{}, s.discardSession(ctx, tenant, sess,
			fmt.Errorf("proofing: create session request %s: IPS offered no vcmrtd link", id))
	}
	req, err := s.requests.Create(ctx, NewStoredRequest{
		ID: id, OrgID: org.ID, RequestedBy: by.userID(), APIKeyID: by.APIKeyID, Subject: subject,
		Flow: flow, LinkExpiresAt: sess.ExpiresAt, Method: storedMethod(plan.method), Channel: in.Channel,
		Diplomas: plan.diplomas, Address: plan.address, Employment: plan.employment, VOG: plan.vog, FlowKind: plan.kind,
		BrandID: in.BrandID,
	})
	if err != nil {
		return Sent{}, s.discardSession(ctx, tenant, sess, err)
	}
	attached, err := s.requests.AttachSession(ctx, req, sess)
	if err != nil {
		return Sent{}, s.discardSession(ctx, tenant, sess, err)
	}
	if !attached {
		return Sent{}, s.discardSession(ctx, tenant, sess,
			fmt.Errorf("proofing: attach session request %s: the new request moved on", id))
	}
	if settings != nil {
		s.markIfRetentionMoved(ctx, org.ID, plan.kind, override, input.Retention)
	}
	if sess.FlowVersion != 0 {
		req.FlowVersion = sess.FlowVersion
	}
	req.session = &ipsSession{ID: sess.ID, Token: sess.Token, ExpiresAt: sess.ExpiresAt, TTL: sess.TTL}
	out := Sent{Request: req}
	if sess.Claim == nil {
		return out, nil
	}
	out.DeepLink, out.DeepLinkExpiresAt = sess.Claim.DeepLink, sess.Claim.ExpiresAt
	if s.mailer != nil && !in.SkipMail && in.Channel == ChannelEmail {
		mail, err := s.proofingMail(ctx, org, settings, mailSend{
			brandID: in.BrandID, subject: subject, by: by, deepLink: sess.Claim.DeepLink, ttl: ttl,
			locale: in.Language,
		})
		if err == nil {
			err = s.mailer.SendIdentityProofingRequested(ctx, org.ID, mail)
		}
		if err != nil {
			slog.WarnContext(ctx, "identity proofing: request e-mail not sent",
				slog.String("org_id", org.ID.String()), slog.String("request_id", req.ID.String()), slog.Any("error", err))
		}
		out.MailSent = err == nil
	}
	return out, nil
}

// requestPlan is what a new request runs and collects, read from its flow at
// send.
type requestPlan struct {
	flow       proofingprovider.Flow
	method     proofingprovider.Method
	diplomas   DiplomaMode
	address    AddressMode
	employment EmploymentMode
	vog        VOGMode
	kind       FlowKind
	photo      *proofingprovider.Image
}

// planRequest is the flow a new request runs, if it can run it as asked, and
// what that flow collects.
func (s *Service) planRequest(ctx context.Context, org Org, tenant proofingprovider.Tenant, in NewRequest, by Requester,
	subject Subject, settings *Settings,
) (requestPlan, error) {
	flowID, err := s.requestFlowID(ctx, org, by, in)
	if err != nil {
		return requestPlan{}, err
	}
	flow, err := s.sendableFlow(ctx, org, tenant, flowID, by, subject)
	if err != nil {
		return requestPlan{}, err
	}
	method, err := sessionMethod(flow, in.Method)
	if err != nil {
		return requestPlan{}, err
	}
	if method == proofingprovider.MethodYivi && in.Channel == ChannelEmail {
		return requestPlan{}, fmt.Errorf("%w: this flow runs in the Yivi app only, on this screen or a link, and cannot be e-mailed", ErrInvalidInput)
	}
	if subject.BirthDate != "" && !readsIdentity(flow) {
		return requestPlan{}, fmt.Errorf("%w: this flow does not read the name and date of birth, so it cannot check for one person", ErrInvalidInput)
	}
	photo, err := referencePhotoFor(flow, in.ReferencePhoto)
	if err != nil {
		return requestPlan{}, err
	}
	plan, err := s.flowCollects(ctx, org.ID, flow.ID)
	if err != nil {
		return requestPlan{}, err
	}
	// A data request is an external person asking for their data; it
	// collects no diplomas, address, employment or VOG.
	if plan.kind.dataRequest() {
		if settings == nil {
			return requestPlan{}, ErrDataFlowForMember
		}
		plan.diplomas, plan.address, plan.employment, plan.vog = DiplomasOff, AddressOff, EmploymentOff, VOGOff
	}
	plan.flow, plan.method, plan.photo = flow, method, photo
	return plan, nil
}

// flowCollects is what the org's flow collects beyond the identity, and its kind.
func (s *Service) flowCollects(ctx context.Context, orgID uuid.UUID, flowID string) (requestPlan, error) {
	var plan requestPlan
	var err error
	if plan.diplomas, err = s.flowDiplomas(ctx, orgID, flowID); err != nil {
		return requestPlan{}, err
	}
	if plan.address, err = s.flowAddress(ctx, orgID, flowID); err != nil {
		return requestPlan{}, err
	}
	if plan.employment, err = s.flowEmployment(ctx, orgID, flowID); err != nil {
		return requestPlan{}, err
	}
	if plan.vog, err = s.flowVOG(ctx, orgID, flowID); err != nil {
		return requestPlan{}, err
	}
	if plan.kind, err = s.flowKind(ctx, orgID, flowID); err != nil {
		return requestPlan{}, err
	}
	return plan, nil
}

// checkPlan refuses a plan on channel this deployment cannot carry out.
func (s *Service) checkPlan(plan requestPlan, channel Channel) error {
	if err := plan.checkChannel(channel); err != nil {
		return err
	}
	// A flow set to required before the checker was switched off: its subject
	// could not upload, and the sweep would reject them after the window.
	if plan.employment.asked() && s.employmentChecker == nil {
		return ErrNoEmploymentChecker
	}
	if plan.vog.asked() && !s.checksVOG() {
		return ErrNoVOGChecker
	}
	if takesDocumentPhoto(plan.flow) {
		if _, err := s.flowScanner(plan.flow); err != nil {
			return err
		}
	}
	return nil
}

// checkChannel refuses a mailed request that collects more than the identity:
// that is asked on a page.
func (p requestPlan) checkChannel(channel Channel) error {
	if channel == ChannelHosted || channel == ChannelOnScreen {
		return nil
	}
	switch {
	case p.diplomas.asked():
		return ErrDiplomasNeedPage
	case p.address.asked():
		return ErrAddressNeedsPage
	case p.employment.asked():
		return ErrEmploymentNeedsPage
	case p.vog.asked():
		return ErrVOGNeedsPage
	case takesDocumentPhoto(p.flow):
		return ErrDocumentScanNeedsPage
	}
	return nil
}

// discardSession erases sess, an engine session no request holds (its
// request failed to store, or to attach it): it may carry the reference
// photo. It runs to the end even when ctx was cancelled (a client timeout is
// one way to get here). Its own failure is logged and joined to cause, which
// it returns.
func (s *Service) discardSession(ctx context.Context, tenant proofingprovider.Tenant, sess proofingprovider.Session, cause error) error {
	err := s.ips.DeleteSession(context.WithoutCancel(ctx), tenant, sess.ID, sess.Token)
	if err == nil {
		return cause
	}
	slog.ErrorContext(ctx, "identity proofing: unattached engine session not erased",
		slog.String("session_id", sess.ID), slog.Any("error", err))
	return errors.Join(cause, fmt.Errorf("proofing: erase unattached session %s: %w", sess.ID, err))
}

// createHosted stores a hosted request with its link and no the engine session yet:
// the subject starts one from the page (StartHosted) until hostedLinkTTL. Its
// redirect, else the flow's return page unless NoRedirect, must be on one of
// the org's allowed origins.
func (s *Service) createHosted(ctx context.Context, org Org, by Requester, in NewRequest, subject Subject,
	settings Settings, plan requestPlan,
) (Sent, error) {
	flow := plan.flow
	if s.hostedBaseURL == "" {
		return Sent{}, errors.New("proofing: no hosted page URL configured")
	}
	hosted, err := s.flowHosted(ctx, org.ID, flow.ID)
	if err != nil {
		return Sent{}, err
	}
	if !hosted.Enabled {
		return Sent{}, ErrHostedDisabled
	}
	if in.Language != "" && !hosted.Offers(in.Language) {
		return Sent{}, fmt.Errorf("%w: this flow's hosted page is not offered in %q", ErrInvalidInput, in.Language)
	}
	redirect := in.RedirectURL
	if redirect == "" && !in.NoRedirect {
		redirect = hosted.ReturnURL
	}
	if redirect != "" {
		if hosted.Completion == CompletionDone {
			return Sent{}, fmt.Errorf("%w: this flow's hosted page ends on its own thank-you page, without a redirect", ErrInvalidInput)
		}
		if err := checkRedirect(redirect, settings); err != nil {
			return Sent{}, err
		}
	}
	token, hash, err := newLinkToken()
	if err != nil {
		return Sent{}, err
	}
	req, err := s.requests.Create(ctx, NewStoredRequest{
		ID: uuid.New(), OrgID: org.ID, RequestedBy: by.userID(), APIKeyID: by.APIKeyID, Subject: subject,
		Flow: flow, LinkExpiresAt: s.now().Add(hostedLinkTTL), Method: plan.method, Channel: in.Channel,
		LinkTokenHash: hash, RedirectURL: redirect, Language: in.Language,
		Diplomas: plan.diplomas, Address: plan.address, Employment: plan.employment, VOG: plan.vog, FlowKind: plan.kind,
		ReferencePhoto: plan.photo, BrandID: in.BrandID,
	})
	if err != nil {
		return Sent{}, err
	}
	return Sent{Request: req, HostedURL: s.hostedBaseURL + token}, nil
}

// normalizeRequest fills in the default delivery and refuses a combination
// that cannot run: the Yivi app's session starts from a QR code shown in the
// browser, and a mailed subject has no such page. The method's default
// follows the flow (sessionMethod).
func normalizeRequest(in NewRequest) (NewRequest, error) {
	if in.Channel == "" {
		in.Channel = ChannelEmail
	}
	if in.Language != "" {
		locale, ok := email.ParseLocale(string(in.Language))
		if !ok {
			return NewRequest{}, fmt.Errorf("%w: unsupported language %q", ErrInvalidInput, in.Language)
		}
		in.Language = locale
	}
	switch {
	case !slices.Contains(sessionMethods, in.Method):
		return NewRequest{}, fmt.Errorf("%w: choose the Idem app or the Yivi app", ErrInvalidInput)
	case in.Channel != ChannelEmail && in.Channel != ChannelOnScreen && in.Channel != ChannelHosted:
		return NewRequest{}, fmt.Errorf("%w: send the request by e-mail, show it on screen or as a link", ErrInvalidInput)
	case in.Method == proofingprovider.MethodPending && in.Channel != ChannelOnScreen:
		return NewRequest{}, fmt.Errorf("%w: only a session on this screen starts before its app is chosen", ErrInvalidInput)
	case in.Method == proofingprovider.MethodYivi && in.Channel == ChannelEmail:
		return NewRequest{}, fmt.Errorf("%w: a Yivi app session runs on this screen and cannot be e-mailed", ErrInvalidInput)
	case in.Channel == ChannelHosted && !in.external():
		return NewRequest{}, fmt.Errorf("%w: a link goes to an external person", ErrInvalidInput)
	case in.FlowKind != "" && !in.FlowKind.valid():
		return NewRequest{}, fmt.Errorf("%w: flowKind is identity, data_access or data_erasure", ErrInvalidInput)
	case in.FlowKind.dataRequest() && !in.external():
		return NewRequest{}, ErrDataFlowForMember
	case (in.RedirectURL != "" || in.NoRedirect) && in.Channel != ChannelHosted:
		return NewRequest{}, fmt.Errorf("%w: only a hosted session redirects its subject", ErrInvalidInput)
	case in.RedirectURL != "" && in.NoRedirect:
		return NewRequest{}, fmt.Errorf("%w: a request without a redirect names no redirectUrl", ErrInvalidInput)
	case in.BrandID != nil && !in.external():
		return NewRequest{}, fmt.Errorf("%w: only an external person's request wears a brand", ErrInvalidInput)
	}
	return in, nil
}

// subject resolves who a new request goes to: the member, or an external
// person by the address and optional name the sender gave, with the org's
// settings. An on-screen request's subject is in front of the sender and needs
// no address.
func (s *Service) subject(ctx context.Context, org Org, in NewRequest) (Subject, *Settings, error) {
	if !in.external() {
		if strings.TrimSpace(in.SubjectBirthDate) != "" {
			return Subject{}, nil, fmt.Errorf("%w: only an external person's request can be for one known person", ErrInvalidInput)
		}
		m, err := s.requests.Member(ctx, org.ID, in.SubjectUserID)
		if err != nil {
			return Subject{}, nil, err
		}
		return Subject{Kind: SubjectMember, UserID: &m.UserID, Name: m.Name, Email: m.Email}, nil, nil
	}
	settings, err := s.orgSettings.Get(ctx, org.ID)
	if err != nil {
		return Subject{}, nil, err
	}
	name := strings.TrimSpace(in.SubjectName)
	if len(name) > maxSubjectNameLength {
		return Subject{}, nil, fmt.Errorf("%w: the name is too long", ErrInvalidInput)
	}
	birthDate, err := expectedBirthDate(in.SubjectBirthDate, name, s.now())
	if err != nil {
		return Subject{}, nil, err
	}
	subject := Subject{Kind: SubjectExternal, Name: name, BirthDate: birthDate}
	// No address is needed when nothing is mailed: on screen, a hosted link,
	// or a session the caller shows its own QR for (SkipMail).
	if (in.Channel != ChannelEmail || in.SkipMail) && strings.TrimSpace(in.SubjectEmail) == "" {
		return subject, &settings, nil
	}
	email, err := user.ParseEmail(in.SubjectEmail)
	if err != nil {
		return Subject{}, nil, fmt.Errorf("%w: enter a valid e-mail address", ErrInvalidInput)
	}
	subject.Email = string(email)
	return subject, &settings, nil
}

// referencePhotoFor checks the reference photo a request on flow carries: one
// is required exactly when the flow flowNeedsReferencePhoto, so a chip flow is
// never matched against anything but the chip. It must be a PNG, JPEG or WebP
// image (sniffed, not trusted from the caller) of at most
// maxReferencePhotoBytes; nil for a flow that takes none.
func referencePhotoFor(flow proofingprovider.Flow, raw string) (*proofingprovider.Image, error) {
	raw = strings.TrimSpace(raw)
	switch needs := flowNeedsReferencePhoto(flow); {
	case needs && raw == "":
		return nil, ErrReferencePhotoRequired
	case !needs && raw != "":
		return nil, fmt.Errorf("%w: this flow matches the face against the document's chip and takes no reference photo", ErrInvalidInput)
	case !needs:
		return nil, nil
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: the reference photo is not standard base64", ErrInvalidInput)
	}
	if len(data) > maxReferencePhotoBytes {
		return nil, fmt.Errorf("%w: the reference photo is larger than %d KiB", ErrInvalidInput, maxReferencePhotoBytes>>10)
	}
	mime := http.DetectContentType(data)
	if !slices.Contains(referencePhotoTypes, mime) {
		return nil, fmt.Errorf("%w: the reference photo must be a PNG, JPEG or WebP image", ErrInvalidInput)
	}
	return &proofingprovider.Image{MimeType: mime, Base64: base64.StdEncoding.EncodeToString(data)}, nil
}

// expectedBirthDate checks the birth date a request for one known person is
// sent with (YYYY-MM-DD, in the past) and returns it in that form; empty is a
// request for anyone. The person is the name sent with it, so it needs one.
func expectedBirthDate(raw, name string, now time.Time) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if name == "" {
		return "", fmt.Errorf("%w: a request for one person needs their name with the date of birth", ErrInvalidInput)
	}
	date, err := time.Parse(birthDateLayout, raw)
	if err != nil || !date.Before(now) {
		return "", fmt.Errorf("%w: the date of birth is a past date written YYYY-MM-DD", ErrInvalidInput)
	}
	return date.Format(birthDateLayout), nil
}

// identityRequired reports whether flow flowID must read the name and date of
// birth: a required diploma's, Verzekeringsbericht's or VOG's holder is
// checked against them. (A data request flow must too, but it is the wallet's and
// never edited.)
func (s *Service) identityRequired(ctx context.Context, orgID uuid.UUID, flowID string) (bool, error) {
	mode, err := s.flowDiplomas(ctx, orgID, flowID)
	if err != nil {
		return false, err
	}
	employment, err := s.flowEmployment(ctx, orgID, flowID)
	if err != nil {
		return false, err
	}
	vogMode, err := s.flowVOG(ctx, orgID, flowID)
	if err != nil {
		return false, err
	}
	return mode.asked() || employment.asked() || vogMode.asked(), nil
}

// readsIdentity reports whether flow f's result carries the holder's name and
// date of birth (the document data, dg1): what a request for one known person
// is matched against. The engine hands a flow back listing what it releases.
func readsIdentity(f proofingprovider.Flow) bool {
	return releasesIdentity(f.RequestedAttributes)
}

// releasesIdentity reports whether attrs release the name and date of birth:
// dg1 without the age check, which withholds the date.
func releasesIdentity(attrs []string) bool {
	return slices.Contains(attrs, attributeDocument) && !slices.Contains(attrs, attributeAgeOver)
}

// mailSend is what one proofing mail is about: the request's flow, its
// subject and sender, the session's deep link and how long it is valid, and
// the language the mail is in.
type mailSend struct {
	brandID  *uuid.UUID
	subject  Subject
	by       Requester
	deepLink string
	ttl      time.Duration
	locale   email.Locale
}

// proofingMail is the mail a request sends. A member's is the org's; an
// external person's is signed with and styled as the brand it wears over the
// org's branding, with its support contact and privacy statement. A logo that
// cannot be read is left out (the org's shows): a cosmetic loss must not block
// the send. A brand that cannot be read blocks it, since the mail would
// otherwise go out in another look than the admin set.
func (s *Service) proofingMail(ctx context.Context, org Org, settings *Settings, send mailSend) (email.ProofingMail, error) {
	m := email.ProofingMail{
		To: send.subject.Email, OrgName: org.Name, RequesterName: send.by.Name, DeepLink: send.deepLink,
		ValidFor: send.ttl, Locale: send.locale,
	}
	if settings == nil {
		return m, nil
	}
	brand, err := s.requestBrand(ctx, org.ID, send.brandID)
	if err != nil {
		return email.ProofingMail{}, err
	}
	branded := settings.wearing(brand)
	m.OrgName, m.RequesterName = branded.SignedAs(), branded.SignedAs()
	m.SupportContact, m.PrivacyURL = branded.Branding.SupportContact, branded.Branding.PrivacyURL
	m.Brand = &email.ProofingBrand{PrimaryColor: branded.Branding.PrimaryColor}
	if brand != nil {
		m.Brand.Seeds = brand.mailSeeds()
	}
	if branded.Branding.HasLogo {
		logo, err := s.brandedLogo(ctx, org.ID, brand)
		if err != nil {
			slog.WarnContext(ctx, "identity proofing: logo not read, mailing the wordmark",
				slog.String("org_id", org.ID.String()), slog.Any("error", err))
		} else {
			m.Brand.Logo = email.Logo{Bytes: logo.Bytes, ContentType: logo.ContentType}
		}
	}
	return m, nil
}

// sendableFlow is the flow a new request runs, if the sender may use it: for a
// member, a flow the admin made available to members; for an external person,
// any flow a recipient can finish when the sender is an admin or an API key,
// else one members may use, the org's default when flowID is empty.
func (s *Service) sendableFlow(ctx context.Context, org Org, tenant proofingprovider.Tenant, flowID string,
	by Requester, subject Subject,
) (proofingprovider.Flow, error) {
	if subject.Kind == SubjectMember {
		flows, err := s.orgFlows(ctx, org, tenant, FlowsAll)
		if err != nil {
			return proofingprovider.Flow{}, err
		}
		i := slices.IndexFunc(flows, func(f OrgFlow) bool { return f.ID == flowID })
		if i < 0 {
			return proofingprovider.Flow{}, ErrFlowNotFound
		}
		if !flowCompletable(flows[i].Flow) {
			return proofingprovider.Flow{}, ErrFlowNotCompletable
		}
		if !flows[i].Allowed {
			return proofingprovider.Flow{}, ErrFlowNotAllowed
		}
		return flows[i].Flow, nil
	}
	if flowID == "" {
		// A caller that names no flow gets the org's default.
		sel, err := s.settings.FlowSelection(ctx, org.ID)
		if err != nil {
			return proofingprovider.Flow{}, err
		}
		if flowID = sel.DefaultFlowID; flowID == "" {
			return proofingprovider.Flow{}, ErrNoDefaultFlow
		}
	}
	flows, err := s.orgFlows(ctx, org, tenant, FlowsAll)
	if err != nil {
		return proofingprovider.Flow{}, err
	}
	i := slices.IndexFunc(flows, func(f OrgFlow) bool { return f.ID == flowID })
	if i < 0 {
		return proofingprovider.Flow{}, ErrFlowNotFound
	}
	if !externalCompletable(flows[i].Flow) {
		return proofingprovider.Flow{}, ErrFlowNotCompletable
	}
	if !by.mayUseAnyFlow() && !flows[i].Allowed {
		return proofingprovider.Flow{}, ErrFlowNotAllowed
	}
	return flows[i].Flow, nil
}

// Requests lists the org's requests narrowed by filter, as stored: outcomes
// land by the engine's notice and the deadline job, so a list read never calls the engine.
func (s *Service) Requests(ctx context.Context, orgID uuid.UUID, filter RequestFilter) ([]Request, error) {
	return s.requests.List(ctx, orgID, filter)
}

// reconcile reads the request's engine session and records what the engine decided,
// with no actor: the audit trail shows it as the system's. An the engine
// failure is logged and the row is shown as last known: a read must not fail
// because the engine is briefly away.
func (s *Service) reconcile(ctx context.Context, tenant proofingprovider.Tenant, req Request) Request {
	req, _ = s.tryReconcile(ctx, tenant, req)
	return req
}

// tryReconcile is reconcile that also returns the (already logged) failure.
func (s *Service) tryReconcile(ctx context.Context, tenant proofingprovider.Tenant, req Request) (Request, error) {
	// What the engine reports is the subject's doing and the wallet's record of it, not
	// that of whoever's read happened to trigger the check.
	ctx = audit.WithoutActor(ctx)
	// A rejection for a missing Verzekeringsbericht, from before the step had
	// its own outcome, is the wallet's alone: the engine still reports the
	// approval.
	if req.ErrorCode == ErrorEmploymentNotProvided {
		return req, nil
	}
	req, res, ok, err := s.readSession(ctx, tenant, req)
	if !ok || err != nil {
		return req, err
	}
	next, decided := engineDecisions[res.Status]
	if !decided {
		return s.followSession(ctx, req, res)
	}
	if next, res, err = s.judgeApproval(ctx, tenant, req, next, res); err != nil {
		return req, err
	}
	if req.FlowKind.dataRequest() {
		var release func()
		var done *Request
		if next, release, done, err = s.routeDataRequest(ctx, tenant, req, next); done != nil {
			return *done, err
		}
		if release != nil {
			defer release()
		}
	}
	if next == req.Status {
		return req, nil
	}
	req, err = s.recordDecision(ctx, tenant, req, next, res)
	if err != nil || next != StatusNeedsReview {
		return req, err
	}
	return s.settleReview(ctx, req)
}

// readSession reads the request's engine session status. ok is false when the
// reconcile ends with req as it is. A session opened for longer than it was
// created with moves the stored cap along.
func (s *Service) readSession(ctx context.Context, tenant proofingprovider.Tenant, req Request) (Request, proofingprovider.Result, bool, error) {
	sess := req.session
	res, err := s.ips.SessionStatus(ctx, tenant, sess.ID, sess.Token)
	if errors.Is(err, proofingprovider.ErrNotFound) {
		// A data request the wallet holds in review, or decided, outlives
		// the engine's copy: the person was proven, and the review is the
		// wallet's own.
		if req.FlowKind.dataRequest() && req.Status.Settled() {
			return req, res, false, nil
		}
		// The engine purged or erased the session: treat it like a lapsed one.
		res, err = proofingprovider.Result{Status: proofingprovider.StatusExpired}, nil
	}
	if err != nil {
		slog.WarnContext(ctx, "identity proofing: reconcile failed",
			slog.String("request_id", req.ID.String()), slog.Any("error", err))
		return req, res, false, err
	}
	// Opening a session gives it more time in the engine than it was created
	// with: the stored cap follows, or the request would read expired while
	// its subject is still at it, and then flip to their outcome.
	if res.ExpiresAt.After(sess.ExpiresAt) {
		if err := s.requests.ExtendSession(ctx, req, sess.ID, res.ExpiresAt); err != nil {
			slog.WarnContext(ctx, "identity proofing: extend session failed",
				slog.String("request_id", req.ID.String()), slog.Any("error", err))
			return req, res, false, err
		}
		extended := *sess
		extended.ExpiresAt = res.ExpiresAt
		req.session = &extended
	}
	return req, res, true, nil
}

// engineDecisions is the request status each of the engine's decisions lands as.
var engineDecisions = map[proofingprovider.Status]Status{
	proofingprovider.StatusApproved:    StatusApproved,
	proofingprovider.StatusRejected:    StatusRejected,
	proofingprovider.StatusNeedsReview: StatusNeedsReview,
}

// followSession records a session the engine has not decided: started, or
// ended undecided.
func (s *Service) followSession(ctx context.Context, req Request, res proofingprovider.Result) (Request, error) {
	sess := req.session
	switch res.Status {
	case proofingprovider.StatusOpened, proofingprovider.StatusInProgress:
		if req.Status != StatusPending {
			return req, nil
		}
		if err := s.requests.MarkStarted(subjectAppContext(ctx, methodOr(res.Method, req.Method)), req, sess.ID, res.Method); err != nil {
			slog.WarnContext(ctx, "identity proofing: mark started failed",
				slog.String("request_id", req.ID.String()), slog.Any("error", err))
			return req, err
		}
		req.Status = StatusInProgress
		req.Method = methodOr(res.Method, req.Method)
		return req, nil
	case proofingprovider.StatusExpired, proofingprovider.StatusCancelled:
		// needs_review is still open in the engine, so it can end there too.
		if req.Status == StatusApproved || req.Status == StatusRejected {
			return req, nil
		}
		// The session ended undecided, and with it the request: a new one means
		// a new mail.
		if err := s.requests.EndSession(ctx, req, sess.ID, res.Status, res.Method); err != nil {
			slog.WarnContext(ctx, "identity proofing: end session failed",
				slog.String("request_id", req.ID.String()), slog.Any("error", err))
			return req, err
		}
		ended, now := *sess, s.now()
		ended.EndedAt = &now
		req.session = &ended
		req.Method = methodOr(res.Method, req.Method)
		return req, nil
	default:
		return req, nil
	}
}

// judgeApproval holds an approval to the request's assurance level and, when
// it expects a subject, to that person.
func (s *Service) judgeApproval(ctx context.Context, tenant proofingprovider.Tenant, req Request, next Status,
	res proofingprovider.Result,
) (Status, proofingprovider.Result, error) {
	if next != StatusApproved {
		return next, res, nil
	}
	if next, res = enforceAssurance(req, res); next != StatusApproved || !req.ExpectsSubject {
		return next, res, nil
	}
	next, res, err := s.matchSubject(ctx, tenant, req, res)
	if err != nil {
		slog.WarnContext(ctx, "identity proofing: read the identity to match failed",
			slog.String("request_id", req.ID.String()), slog.Any("error", err))
	}
	return next, res, err
}

// routeDataRequest is where a data request's outcome goes: a proven person's
// goes to review with the org's sessions of that person, found once. done
// is set, with what the reconcile returns, when it ends here; release, when
// set, frees the matching lock once the outcome is recorded.
func (s *Service) routeDataRequest(ctx context.Context, tenant proofingprovider.Tenant, req Request, next Status) (
	routed Status, release func(), done *Request, err error,
) {
	// A data request's decision is the wallet reviewer's alone, whatever
	// the engine reports after it.
	if req.Status == StatusApproved || req.Status == StatusRejected {
		return next, nil, &req, nil
	}
	if next != StatusApproved && next != StatusNeedsReview {
		return next, nil, nil, nil
	}
	if req.Status == StatusNeedsReview || s.dataRequests == nil {
		return StatusNeedsReview, nil, nil, nil
	}
	release, done, err = s.matchDataRequest(ctx, tenant, req)
	return StatusNeedsReview, release, done, err
}

// matchDataRequest finds a data request's matches under its matching lock,
// which release frees. done is set, with what the reconcile returns, when it
// ends here, and then no lock is held.
func (s *Service) matchDataRequest(ctx context.Context, tenant proofingprovider.Tenant, req Request) (
	release func(), done *Request, err error,
) {
	// One reconcile matches at a time, across replicas: the hosted
	// page's status polls would otherwise each search while the
	// first is still at it.
	release, ok, err := s.dataRequests.TryLockMatching(ctx, req.ID)
	if err != nil {
		slog.WarnContext(ctx, "identity proofing: lock data request matching failed",
			slog.String("request_id", req.ID.String()), slog.Any("error", err))
		return nil, &req, err
	}
	if !ok {
		return nil, &req, nil
	}
	// Another reconcile may have finished between this one's read
	// and the lock.
	fresh, err := s.requests.Reread(ctx, req)
	if err != nil {
		release()
		slog.WarnContext(ctx, "identity proofing: read the data request to match failed",
			slog.String("request_id", req.ID.String()), slog.Any("error", err))
		return nil, &req, err
	}
	if fresh.Status != req.Status {
		release()
		return nil, &fresh, nil
	}
	if err := s.findDataMatches(ctx, tenant, req); err != nil {
		release()
		slog.WarnContext(ctx, "identity proofing: find data request matches failed",
			slog.String("request_id", req.ID.String()), slog.Any("error", err))
		return nil, &req, err
	}
	return release, nil, nil
}

// recordDecision records the engine's decision next on req and returns req
// as it now reads; on failure, req as it was.
func (s *Service) recordDecision(ctx context.Context, tenant proofingprovider.Tenant, req Request, next Status,
	res proofingprovider.Result,
) (Request, error) {
	sess := req.session
	if err := s.recordIdentityKey(ctx, tenant, req, sess, next, res); err != nil {
		slog.WarnContext(ctx, "identity proofing: record the identity match key failed",
			slog.String("request_id", req.ID.String()), slog.Any("error", err))
		return req, err
	}
	// The name read off the document is kept only for an external person the
	// sender may know only by address, and only once the document is approved
	// (or, for a data request, the person is proven): only then is the full
	// result, with its personal data, read at all.
	if req.External() && (next == StatusApproved || (req.FlowKind.dataRequest() && next == StatusNeedsReview)) {
		full, err := s.ips.SessionResult(ctx, tenant, sess.ID, sess.Token)
		if err != nil {
			slog.WarnContext(ctx, "identity proofing: read the approved result failed",
				slog.String("request_id", req.ID.String()), slog.Any("error", err))
			return req, err
		}
		res.Name = full.Name
	}
	// The outcome is the app's doing, from the evidence it sent; one decided
	// after review is the reviewer's, audited as review_decided.
	outcomeCtx := ctx
	if req.Status != StatusNeedsReview {
		outcomeCtx = subjectAppContext(ctx, methodOr(res.Method, req.Method))
	}
	if err := s.requests.RecordOutcome(outcomeCtx, req, sess.ID, next, res); err != nil {
		slog.WarnContext(ctx, "identity proofing: record outcome failed",
			slog.String("request_id", req.ID.String()), slog.Any("error", err))
		return req, err
	}
	req.Status, req.AssuranceLevel, req.EIDASLevel, req.ErrorCode = next, res.AssuranceLevel, res.EIDASLevel, res.ErrorCode
	if len(res.ReviewReasons) > 0 {
		req.CheckReviewReasons = res.ReviewReasons
	}
	req.ProofedName = res.Name
	req.Method = methodOr(res.Method, req.Method)
	completedAt := s.now()
	if res.CompletedAt != nil {
		completedAt = *res.CompletedAt
	}
	req.CompletedAt = &completedAt
	if req.CheckedAt == nil && (next == StatusApproved || next == StatusNeedsReview) {
		req.CheckedAt = &completedAt
	}
	return req, nil
}

// settleReview decides at once a review its org cannot: a paused org's is
// rejected, an erasure goes as the org set.
func (s *Service) settleReview(ctx context.Context, req Request) (Request, error) {
	// A paused org can decide nothing, so a review it reaches is rejected at once.
	decided, err := s.rejectIfPaused(ctx, req)
	if err != nil {
		slog.WarnContext(ctx, "identity proofing: reject the review of a paused org failed",
			slog.String("request_id", req.ID.String()), slog.Any("error", err))
		return req, err
	}
	if decided.Status != StatusNeedsReview {
		return decided, nil
	}
	// The legal retention declines an erasure that holds every session found;
	// the org's erasure handling decides the rest.
	declined, err := s.declineHeldErasure(ctx, decided)
	if err != nil {
		slog.WarnContext(ctx, "identity proofing: decline the erasure the legal retention holds failed",
			slog.String("request_id", req.ID.String()), slog.Any("error", err))
		return decided, err
	}
	if declined.Status != StatusNeedsReview {
		return declined, nil
	}
	handled, err := s.handleErasure(ctx, declined)
	if err != nil {
		// Left in review: a reviewer decides it as any other.
		slog.WarnContext(ctx, "identity proofing: decide an erasure as the org set failed",
			slog.String("request_id", req.ID.String()), slog.Any("error", err))
		return declined, nil
	}
	return handled, nil
}

// enforceAssurance holds an approval the engine reported to the level the
// request's flow demanded at send. The engine's Idem flow already rejects a
// session below its flow's level; the Yivi method's sessions are approved
// without that comparison. An approval that falls short is a rejection
// with errorAssuranceNotMet. A Yivi session an older the engine did not score counts
// as yiviEIDASLevel.
func enforceAssurance(req Request, res proofingprovider.Result) (Status, proofingprovider.Result) {
	if res.EIDASLevel == "" && methodOr(res.Method, req.Method) == proofingprovider.MethodYivi {
		res.EIDASLevel = yiviEIDASLevel
	}
	if meetsAssurance(res.EIDASLevel, req.RequiredAssuranceLevel) {
		return StatusApproved, res
	}
	res.ErrorCode = errorAssuranceNotMet
	return StatusRejected, res
}

// matchSubject holds an approval of a request for one known person to that
// person: the identity read off the document must be the request's full name,
// every word in order (samePerson), born on its birth date, or the request is
// rejected with errorIdentityMismatch. The chip's DG11 name counts as well as
// the MRZ's, which cuts a long name off at its field's width. A request
// already decided holds no birth date any more, and is never matched again.
func (s *Service) matchSubject(ctx context.Context, tenant proofingprovider.Tenant, req Request, res proofingprovider.Result) (Status, proofingprovider.Result, error) {
	if req.expectedBirthDate == "" {
		return StatusApproved, res, nil
	}
	identity, err := s.ips.SessionIdentity(ctx, tenant, req.session.ID, req.session.Token)
	if err != nil {
		return "", res, fmt.Errorf("proofing: identity to match request %s: %w", req.ID, err)
	}
	if samePerson(identity.GivenName, identity.FamilyName, identity.BirthDate, req.SubjectName, req.expectedBirthDate) ||
		samePerson(identity.FullGivenName, identity.FullFamilyName, identity.BirthDate, req.SubjectName, req.expectedBirthDate) {
		return StatusApproved, res, nil
	}
	res.ErrorCode = errorIdentityMismatch
	return StatusRejected, res, nil
}

// SubjectAppActorPrefix starts the actor label of the app a subject proofed
// with (`app:idem_app`, `app:yivi_app`, `app:browser`): what that app caused is
// audited as its doing, not the system's.
const SubjectAppActorPrefix = "app:"

// subjectAppContext makes the subject's app the actor of what ctx records
// next; with no app known it leaves ctx as it is.
func subjectAppContext(ctx context.Context, method proofingprovider.Method) context.Context {
	if method == "" {
		return ctx
	}
	return audit.ContextWithActor(ctx, audit.Actor{Label: SubjectAppActorPrefix + string(method)})
}

// methodOr is the method the engine reported, or the one already known: a later read
// that no longer lists the devices does not forget it.
func methodOr(reported, known proofingprovider.Method) proofingprovider.Method {
	if reported != "" {
		return reported
	}
	return known
}

// ExternalRequest is one of the org's external requests; see readReconciled.
func (s *Service) ExternalRequest(ctx context.Context, orgID, id uuid.UUID) (Request, error) {
	req, err := s.requests.GetExternal(ctx, orgID, id)
	if err != nil {
		return Request{}, err
	}
	return s.readReconciled(ctx, req)
}

// ExternalRequestPage is a page of the org's external requests, newest first,
// from stored state (no the engine call), and the cursor of the next page ("" at
// the end). A cursor that does not decode is ErrInvalidInput.
func (s *Service) ExternalRequestPage(ctx context.Context, orgID uuid.UUID, cursor string, limit int) ([]Request, string, error) {
	if limit <= 0 {
		limit = defaultPageSize
	}
	limit = min(limit, maxPageSize)
	var after *RequestCursor
	if cursor != "" {
		c, ok := decodeRequestCursor(cursor)
		if !ok {
			return nil, "", fmt.Errorf("%w: the cursor is not one this API gave", ErrInvalidInput)
		}
		after = &c
	}
	// One extra row tells whether a next page exists.
	reqs, err := s.requests.ListExternalPage(ctx, orgID, after, limit+1)
	if err != nil {
		return nil, "", err
	}
	if len(reqs) <= limit {
		return reqs, "", nil
	}
	reqs = reqs[:limit]
	last := reqs[limit-1]
	return reqs, encodeRequestCursor(RequestCursor{CreatedAt: last.CreatedAt, ID: last.ID}), nil
}

// CancelRequest ends an external request that has no outcome yet, in the engine too,
// and marks it cancelled. One that has an outcome or ended is ErrSessionOver.
func (s *Service) CancelRequest(ctx context.Context, orgID, id uuid.UUID) (Request, error) {
	req, err := s.ExternalRequest(ctx, orgID, id)
	if err != nil {
		return Request{}, err
	}
	err = s.cancelOnce(ctx, req)
	if errors.Is(err, errCancelSessionMoved) {
		// A hosted start raced the cancel; a session is attached once, so the
		// second read holds the last one.
		if req, err = s.requests.Reread(ctx, req); err != nil {
			return Request{}, err
		}
		err = s.cancelOnce(ctx, req)
	}
	if err != nil {
		return Request{}, err
	}
	return s.requests.GetExternal(ctx, orgID, id)
}

// cancelOnce ends req's live engine session and marks req cancelled.
func (s *Service) cancelOnce(ctx context.Context, req Request) error {
	if st := req.EffectiveStatus(s.now()); st != StatusPending && st != StatusInProgress || req.PurgedAt != nil {
		return ErrSessionOver
	}
	var endSession func(context.Context) error
	if sess := req.liveSession(s.now()); sess != nil {
		tenant := requestTenant(req)
		endSession = func(ctx context.Context) error {
			if err := s.ips.CancelSession(ctx, tenant, sess.ID, sess.Token); err != nil {
				if _, ok := errors.AsType[*proofingprovider.RejectedError](err); ok {
					// The engine decided it first; the notified outcome records that.
					return ErrSessionOver
				}
				return fmt.Errorf("proofing: cancel request %s: %w", req.ID, err)
			}
			return nil
		}
	}
	// Its own context: once the engine has cancelled, the row must say so even
	// if the caller has gone.
	cancelled, err := s.requests.Cancel(context.WithoutCancel(ctx), req, endSession)
	if err != nil {
		return err
	}
	if !cancelled {
		return ErrSessionOver
	}
	return nil
}

// RequestResult reads a settled external request's result from the engine, the
// wallet storing no identity, and audits identity_proofing.result_read. One
// not settled yet is ErrResultNotReady; one erased or gone in the engine is not found.
func (s *Service) RequestResult(ctx context.Context, orgID, id uuid.UUID) (Request, proofingprovider.Identity, error) {
	req, err := s.ExternalRequest(ctx, orgID, id)
	if err != nil {
		return Request{}, proofingprovider.Identity{}, err
	}
	return s.requestResult(ctx, req)
}

// AdminRequestResult is RequestResult for an org admin reading one of the org's
// external requests in the wallet: audited identity_proofing.result_read with
// the admin as actor. A member's request is not found: its subject is a
// colleague, whose identity the wallet shows nowhere.
func (s *Service) AdminRequestResult(ctx context.Context, orgID, id uuid.UUID, scope ReviewScope) (Request, proofingprovider.Identity, error) {
	// One out of scope is never re-checked in the engine, and one a re-check
	// moved out of it (decided meanwhile) is not read either.
	req, err := s.RequestIf(ctx, orgID, id, func(req Request) bool { return req.External() && scope.reaches(req) })
	if err != nil {
		return Request{}, proofingprovider.Identity{}, err
	}
	if !scope.reaches(req) {
		return Request{}, proofingprovider.Identity{}, ErrRequestNotFound
	}
	return s.requestResult(ctx, req)
}

func (s *Service) requestResult(ctx context.Context, req Request) (Request, proofingprovider.Identity, error) {
	if req.PurgedAt != nil || req.session == nil {
		return Request{}, proofingprovider.Identity{}, ErrRequestNotFound
	}
	if !req.Status.Settled() {
		return Request{}, proofingprovider.Identity{}, ErrResultNotReady
	}
	tenant := requestTenant(req)
	identity, err := s.ips.SessionIdentity(ctx, tenant, req.session.ID, req.session.Token)
	if errors.Is(err, proofingprovider.ErrNotFound) {
		return Request{}, proofingprovider.Identity{}, ErrRequestNotFound
	}
	if err != nil {
		return Request{}, proofingprovider.Identity{}, fmt.Errorf("proofing: result request %s: %w", req.ID, err)
	}
	if err := s.requests.RecordResultRead(ctx, req); err != nil {
		return Request{}, proofingprovider.Identity{}, err
	}
	return req, heldToVerdict(req, identity), nil
}

// heldToVerdict holds the engine's identity to the wallet's verdict on req: an
// approval the wallet rejected (errorAssuranceNotMet, errorIdentityMismatch)
// is read as that rejection, without the person or their images. A mismatch
// is someone other than the expected person, whose identity is never shown.
func heldToVerdict(req Request, identity proofingprovider.Identity) proofingprovider.Identity {
	if identity.Status != proofingprovider.StatusApproved || req.Status == StatusApproved ||
		(req.FlowKind.dataRequest() && req.Status == StatusNeedsReview) {
		return identity
	}
	return proofingprovider.Identity{
		Method: identity.Method, Status: proofingprovider.StatusRejected, ErrorCode: req.ErrorCode,
		AssuranceLevel: identity.AssuranceLevel, EIDASLevel: identity.EIDASLevel, CompletedAt: identity.CompletedAt,
		Evidence: identity.Evidence,
	}
}

// PurgeRequest erases an external request in the engine and every personal detail
// the wallet holds of it, whatever its state; the row stays, marked purged. An
// approved identity check the org's legal retention still holds is
// ErrLegalRetention: the org may not erase it before the law lets it, as no
// "delete my data" request may.
func (s *Service) PurgeRequest(ctx context.Context, orgID, id uuid.UUID) error {
	req, err := s.requests.GetExternal(ctx, orgID, id)
	if err != nil {
		return err
	}
	if req.PurgedAt != nil {
		return nil
	}
	until, err := s.requests.HeldUntil(ctx, orgID, id)
	if err != nil {
		return err
	}
	if until != nil && s.now().Before(*until) {
		return ErrLegalRetention
	}
	return s.purge(ctx, req)
}

// purgeBatch is how many overdue requests PurgeDue takes at a time.
const purgeBatch = 100

// PurgeDue purges every request past its retention (setPurgeAt), for the
// pruner. One that fails to purge is deferred (DeferPurge) and retried by a
// later run. It first rejects the reviews left open in a paused org
// (rejectPausedReviews) and gives the engine the retention an org's settings
// say where a sync is outstanding (syncStaleEngineRetention), whose failures
// are reported once the purge ran.
func (s *Service) PurgeDue(ctx context.Context) (int64, error) {
	sweepErr := s.rejectPausedReviews(ctx)
	syncErr := s.syncStaleEngineRetention(ctx)
	purged, err := s.purgeDue(ctx)
	return purged, errors.Join(err, sweepErr, syncErr)
}

// purgeDue is PurgeDue's purge.
func (s *Service) purgeDue(ctx context.Context) (int64, error) {
	// A proofed name goes at its own retention, whether or not the request
	// is due yet (one still under review is not).
	if _, err := s.requests.ClearExpiredProofedNames(ctx); err != nil {
		return 0, err
	}
	var purged int64
	for {
		due, err := s.requests.ListPurgeDue(ctx, purgeBatch)
		if err != nil {
			return purged, err
		}
		for _, req := range due {
			err := s.lapseReview(ctx, req)
			if err != nil {
				slog.WarnContext(ctx, "identity proofing: lapse review failed",
					slog.String("request_id", req.ID.String()), slog.Any("error", err))
			} else if err = s.purge(ctx, req); err != nil {
				slog.WarnContext(ctx, "identity proofing: purge failed",
					slog.String("request_id", req.ID.String()), slog.Any("error", err))
			}
			if err != nil {
				// Deferred, it no longer holds up the requests due after it.
				if err := s.requests.DeferPurge(ctx, req.ID); err != nil {
					return purged, err
				}
				continue
			}
			purged++
		}
		if len(due) < purgeBatch {
			return purged, nil
		}
	}
}

// errorReviewLapsed is the error code of a request nobody reviewed in time: a
// data request dataRequestReviewMonths after it went to review, an identity
// request its retention after (purge_at, refreshPurgeAt).
const errorReviewLapsed = "REVIEW_LAPSED"

// lapseReview rejects a request whose review is due for purge: nobody decided
// it in time, and it is not left purged in review, so the person hears the
// end. Any other request is left as it is.
func (s *Service) lapseReview(ctx context.Context, req Request) error {
	if req.Status != StatusNeedsReview || req.session == nil {
		return nil
	}
	return s.requests.RecordOutcome(ctx, req, req.session.ID, StatusRejected,
		proofingprovider.Result{Status: proofingprovider.StatusRejected, ErrorCode: errorReviewLapsed})
}

// purge erases req's session in the engine and what the wallet holds of it,
// together (RequestStore.Purge). A session attached since req was read (a
// hosted start racing the purge) is read back and erased too.
func (s *Service) purge(ctx context.Context, req Request) error {
	if err := s.purgeOnce(ctx, req); !errors.Is(err, errPurgeSessionMoved) {
		return err
	}
	fresh, err := s.requests.Reread(ctx, req)
	if err != nil {
		return err
	}
	// A session is attached once, so the second read holds the last one.
	return s.purgeOnce(ctx, fresh)
}

func (s *Service) purgeOnce(ctx context.Context, req Request) error {
	var endSession func(context.Context) error
	if sess := req.session; sess != nil {
		endSession = func(ctx context.Context) error {
			if err := s.ips.DeleteSession(ctx, requestTenant(req), sess.ID, sess.Token); err != nil {
				return fmt.Errorf("proofing: purge request %s: %w", req.ID, err)
			}
			return nil
		}
	}
	return s.requests.Purge(ctx, req, endSession)
}

// Request is one of the org's requests, what an on-screen session's page
// polls; see readReconciled. A member sees only a request they sent
// (requestedBy set), as in the list.
func (s *Service) Request(ctx context.Context, orgID, id uuid.UUID, requestedBy *uuid.UUID) (Request, error) {
	req, err := s.sentRequest(ctx, orgID, id, requestedBy)
	if err != nil {
		return Request{}, err
	}
	if req, err = s.readReconciled(ctx, req); err != nil {
		return Request{}, err
	}
	return s.withAppDone(ctx, s.withSpentDocumentScan(ctx, req))
}

// withAppDone reads from the engine whether an Idem request's app did its
// part while its document scan is still to come, which the page then shows;
// only then, so a poll reads the engine only in that stretch.
func (s *Service) withAppDone(ctx context.Context, req Request) (Request, error) {
	sess := req.liveSession(s.now())
	if req.Method != proofingprovider.MethodIdem || !req.DocumentScan || req.DocumentScannedAt != nil || sess == nil || req.Status.Settled() {
		return req, nil
	}
	res, err := s.ips.SessionStatus(ctx, requestTenant(req), sess.ID, sess.Token)
	if err != nil {
		return Request{}, fmt.Errorf("proofing: app of request %s: %w", req.ID, err)
	}
	req.appDone = res.AppDone
	return req, nil
}

// AlwaysReviewed is which of reqs wait for review because the flow version
// each pinned sends every session to review, read once per flow.
func (s *Service) AlwaysReviewed(ctx context.Context, reqs []Request, now time.Time) (map[uuid.UUID]bool, error) {
	out := map[uuid.UUID]bool{}
	versions := map[string][]proofingprovider.Flow{}
	for _, req := range reqs {
		if req.FlowVersion == 0 || req.FlowKind.dataRequest() || req.EffectiveStatus(now) != StatusNeedsReview {
			continue
		}
		flows, read := versions[req.FlowID]
		if !read {
			var err error
			flows, err = s.ips.ListFlowVersions(ctx, requestTenant(req), req.FlowID)
			if err != nil && !errors.Is(err, proofingprovider.ErrNotFound) {
				return nil, fmt.Errorf("proofing: flow versions of request %s: %w", req.ID, err)
			}
			versions[req.FlowID] = flows
		}
		i := slices.IndexFunc(flows, func(f proofingprovider.Flow) bool { return f.Version == req.FlowVersion })
		out[req.ID] = i >= 0 && flows[i].AlwaysReview
	}
	return out, nil
}

// RequestIf is Request for a caller whose scope the caller decides: allow sees the
// request as stored, and one it refuses is ErrRequestNotFound, never re-checked in
// the engine.
func (s *Service) RequestIf(ctx context.Context, orgID, id uuid.UUID, allow func(Request) bool) (Request, error) {
	req, err := s.requests.Get(ctx, orgID, id)
	if err != nil {
		return Request{}, err
	}
	if !allow(req) {
		return Request{}, ErrRequestNotFound
	}
	if req, err = s.readReconciled(ctx, req); err != nil {
		return Request{}, err
	}
	// The on-screen page polls through here, so it reads as Request does.
	return s.withAppDone(ctx, s.withSpentDocumentScan(ctx, req))
}

// readReconciled re-checks a request that may have moved on in the engine, at most
// once per readReconcileEvery: a fallback for a missed notice, so a poller
// never turns into one the engine read per poll.
func (s *Service) readReconciled(ctx context.Context, req Request) (Request, error) {
	if !req.needsReconcile() || !s.readChecks.allow(req.ID, s.now()) {
		return req, nil
	}
	tenant := requestTenant(req)
	return s.reconcile(ctx, tenant, req), nil
}

// sentRequest is one of the org's requests, scoped like the list: an admin
// (requestedBy nil) any, a member only one they sent.
func (s *Service) sentRequest(ctx context.Context, orgID, id uuid.UUID, requestedBy *uuid.UUID) (Request, error) {
	req, err := s.requests.Get(ctx, orgID, id)
	if err != nil {
		return Request{}, err
	}
	if requestedBy != nil && (req.RequestedBy == nil || *req.RequestedBy != *requestedBy) {
		return Request{}, ErrRequestNotFound
	}
	return req, nil
}

// yiviSession is the running the engine session of a request created for the Yivi app.
func (s *Service) yiviSession(ctx context.Context, orgID, id uuid.UUID, requestedBy *uuid.UUID) (Request, *ipsSession, error) {
	req, err := s.sentRequest(ctx, orgID, id, requestedBy)
	if err != nil {
		return Request{}, nil, err
	}
	return s.yiviSessionOf(req)
}

// yiviSessionOf is req's running the engine session, if req is for the Yivi app.
func (s *Service) yiviSessionOf(req Request) (Request, *ipsSession, error) {
	if req.Method != proofingprovider.MethodYivi {
		return Request{}, nil, ErrWrongMethod
	}
	sess := req.liveSession(s.now())
	if sess == nil || req.Status.Settled() {
		return Request{}, nil, ErrSessionOver
	}
	return req, sess, nil
}

// App is where a running Idem request's phone is, read live from the engine: what the
// on-screen page polls to hide its QR once scanned and show one once the app left.
func (s *Service) App(ctx context.Context, orgID, id uuid.UUID, requestedBy *uuid.UUID) (proofingprovider.App, error) {
	req, err := s.sentRequest(ctx, orgID, id, requestedBy)
	if err != nil {
		return "", err
	}
	if req.Method != proofingprovider.MethodIdem {
		return "", ErrWrongMethod
	}
	sess := req.liveSession(s.now())
	if sess == nil || req.Status.Settled() {
		return "", ErrSessionOver
	}
	tenant := requestTenant(req)
	res, err := s.ips.SessionStatus(ctx, tenant, sess.ID, sess.Token)
	if err != nil {
		return "", fmt.Errorf("proofing: app of request %s: %w", req.ID, err)
	}
	return res.App, nil
}

// ClaimLink is a fresh vcmrtd link for a sent Idem request: a new claim once
// the first lapsed unscanned, or a handover to another phone once the app that
// held the session left. An app still active is ErrDeviceActive, one that did
// its part ErrAppFinished.
func (s *Service) ClaimLink(ctx context.Context, orgID, id uuid.UUID, requestedBy *uuid.UUID) (proofingprovider.Claim, error) {
	req, err := s.sentRequest(ctx, orgID, id, requestedBy)
	if err != nil {
		return proofingprovider.Claim{}, err
	}
	return s.claimLink(ctx, req)
}

func (s *Service) claimLink(ctx context.Context, req Request) (proofingprovider.Claim, error) {
	if req.Method != proofingprovider.MethodIdem {
		return proofingprovider.Claim{}, ErrWrongMethod
	}
	sess := req.liveSession(s.now())
	if sess == nil || req.Status.Settled() {
		return proofingprovider.Claim{}, ErrSessionOver
	}
	tenant := requestTenant(req)
	claim, err := s.ips.SessionHandover(ctx, tenant, sess.ID, sess.Token)
	var rejected *proofingprovider.RejectedError
	switch {
	case errors.As(err, &rejected) && rejected.Code == proofingprovider.CodeDeviceActive:
		return proofingprovider.Claim{}, ErrDeviceActive
	case errors.As(err, &rejected) && rejected.Code == proofingprovider.CodeAppFinished:
		return proofingprovider.Claim{}, ErrAppFinished
	case errors.As(err, &rejected):
		return proofingprovider.Claim{}, ErrSessionOver
	case err != nil:
		return proofingprovider.Claim{}, fmt.Errorf("proofing: claim link request %s: %w", req.ID, err)
	}
	// A fresh claim for a phone that never scanned is no handover.
	if claim.Handover {
		if err := s.requests.RecordHandover(ctx, req, claim.ExpiresAt); err != nil {
			return proofingprovider.Claim{}, err
		}
	}
	return claim, nil
}

// YiviStart is the OpenID4VP presentation an on-screen Yivi request asks for.
// WalletLink is the openid4vp:// request the subject's Yivi app opens (the
// page shows it as a QR and a universal link); ExpiresAt the session's cap.
type YiviStart struct {
	WalletLink string
	ExpiresAt  time.Time
}

// StartYivi starts (or, after a cancel in the app, restarts) the OpenID4VP
// disclosure of an on-screen Yivi request's passport or id-card and its photo,
// and, when the request asks the address, the registered address if the
// subject holds it.
// The verifier's transaction stays on the request, server-side, and belongs to
// the browser that sent browserKey: only it can restart or finish it.
func (s *Service) StartYivi(ctx context.Context, orgID, id uuid.UUID, requestedBy *uuid.UUID, browserKey string) (YiviStart, error) {
	req, sess, err := s.yiviSession(ctx, orgID, id, requestedBy)
	if err != nil {
		return YiviStart{}, err
	}
	browser, err := yiviBrowserHash(req, browserKey)
	if err != nil {
		return YiviStart{}, err
	}
	return s.startYivi(ctx, req, sess, browser)
}

// minBrowserKey is the shortest browser key taken: it has to be unguessable.
const minBrowserKey = 20

// yiviBrowserHash is what req keeps of a browser's key. The request is in it, so
// one browser's requests cannot be told by it.
func yiviBrowserHash(req Request, key string) ([]byte, error) {
	if len(key) < minBrowserKey {
		return nil, fmt.Errorf("%w: the browser key is missing or too short", ErrInvalidInput)
	}
	hash := sha256.Sum256([]byte(req.ID.String() + key))
	return hash[:], nil
}

// checkYiviBrowser refuses a poll from another browser than the one that
// started req's disclosure.
func checkYiviBrowser(req Request, key string) error {
	if len(req.yiviTransactions) == 0 {
		return nil
	}
	browser, err := yiviBrowserHash(req, key)
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(browser, req.yiviBrowser) != 1 {
		return ErrYiviElsewhere
	}
	return nil
}

func (s *Service) startYivi(ctx context.Context, req Request, sess *ipsSession, browser []byte) (YiviStart, error) {
	f, err := s.sessionFlow(ctx, req)
	if err != nil {
		return YiviStart{}, err
	}
	claims, err := yiviClaims(f)
	if err != nil {
		return YiviStart{}, err
	}
	started, err := s.verifier.StartProofing(ctx, openid4vpverifier.ProofingRequest{
		Sources: yiviSources(f), Claims: claims, Address: req.Address.asked(), BSN: keepsBSN(f),
	})
	if err != nil {
		return YiviStart{}, err
	}
	if err := s.requests.SetYiviTransaction(ctx, req, sess.ID, started.TransactionID, browser); err != nil {
		return YiviStart{}, err
	}
	return YiviStart{WalletLink: started.WalletLink, ExpiresAt: sess.ExpiresAt}, nil
}

// sessionFlow is the flow req runs: the version its session pinned, else the
// active one.
func (s *Service) sessionFlow(ctx context.Context, req Request) (proofingprovider.Flow, error) {
	versions, err := s.ips.ListFlowVersions(ctx, requestTenant(req), req.FlowID)
	if err != nil {
		return proofingprovider.Flow{}, fmt.Errorf("proofing: flow of request %s: %w", req.ID, err)
	}

	i := slices.IndexFunc(versions, func(f proofingprovider.Flow) bool { return f.Version == req.FlowVersion })
	if i < 0 {
		i = slices.IndexFunc(versions, func(f proofingprovider.Flow) bool { return f.Active })
	}
	if i < 0 {
		return proofingprovider.Flow{}, ErrFlowNotFound
	}
	return versions[i], nil
}

// yiviClaims are the claims flow f's Yivi disclosure asks for besides the
// identity: the document's photo when the flow keeps it (personal data has
// none, so its credential is not asked it), whether the issuer ran the
// chip-copy check when the flow has it, and an age check's age claim in
// place of the date of birth.
func yiviClaims(f proofingprovider.Flow) ([]string, error) {
	var claims []string
	if keepsFacePhoto(f) {
		claims = append(claims, openid4vpverifier.ClaimPhoto)
	}
	if slices.Contains(f.RequiredChecks, checkChipAuth) || slices.Contains(f.RequestedAttributes, attributeChipChecks) {
		claims = append(claims, openid4vpverifier.ClaimActiveAuthentication)
	}

	if !slices.Contains(f.RequestedAttributes, attributeAgeOver) {
		return claims, nil
	}
	claim, ok := openid4vpverifier.AgeClaim(f.AgeOver)
	if !ok {
		return nil, fmt.Errorf("%w: the Yivi app cannot answer age %d", ErrInvalidInput, f.AgeOver)
	}
	return append(claims, claim), nil
}

// YiviDisclosure hands the subject's finished disclosure to the engine, which
// decides the session with it, or answers ErrDisclosurePending while the
// subject has not finished in the Yivi app. The decision is recorded at once.
// The photo and claims pass through and are not kept; a registered address is
// kept sealed until the entered one is compared with it.
func (s *Service) YiviDisclosure(ctx context.Context, orgID, id uuid.UUID, requestedBy *uuid.UUID, browserKey string) (proofingprovider.YiviDisclosure, error) {
	req, sess, err := s.yiviSession(ctx, orgID, id, requestedBy)
	if err != nil {
		return proofingprovider.YiviDisclosure{}, err
	}
	if err := checkYiviBrowser(req, browserKey); err != nil {
		return proofingprovider.YiviDisclosure{}, err
	}
	return s.yiviDisclosure(ctx, req, sess)
}

func (s *Service) yiviDisclosure(ctx context.Context, req Request, sess *ipsSession) (proofingprovider.YiviDisclosure, error) {
	presentation, err := s.finishedPresentation(ctx, req)
	if err != nil {
		return proofingprovider.YiviDisclosure{}, err
	}
	doc, err := disclosedIdentity(presentation)
	if err != nil {
		return proofingprovider.YiviDisclosure{}, err
	}
	// Kept before the engine decides, so the page never enters an address
	// before it is there to compare with. The request asks it as required, so
	// a presentation without it is refused.
	var registered *Address
	if req.Address.asked() {
		claims, ok := presentation.RegisteredAddress()
		if !ok {
			return proofingprovider.YiviDisclosure{}, errors.New("proofing: the presentation carries no registered address, which the request requires")
		}
		disclosed := registeredAddress(claims)
		if err := s.requests.SetRegisteredAddress(ctx, req, &disclosed); err != nil {
			return proofingprovider.YiviDisclosure{}, err
		}
		registered = &disclosed
	}
	tenant := requestTenant(req)
	attributes := maps.Clone(doc.Claims)
	delete(attributes, openid4vpverifier.ClaimPhoto)
	disclosure, err := s.ips.SubmitReference(ctx, tenant, sess.ID, sess.Token, proofingprovider.Reference{
		Credential: doc.Credential, Photo: doc.Claims[openid4vpverifier.ClaimPhoto], Attributes: attributes,
		IssuedAt: presentation.IdentityIssuedAt,
	})
	// The page shows the Yivi request only once the document photo is in, so
	// this is a disclosure from a page that skipped it.
	var rejected *proofingprovider.RejectedError
	if errors.As(err, &rejected) && rejected.Code == proofingprovider.CodeDocumentPhotoMissing {
		return proofingprovider.YiviDisclosure{}, ErrDocumentScanPending
	}
	if err != nil {
		return proofingprovider.YiviDisclosure{}, yiviStepError(err)
	}
	// Handed on: a refused one must not be read again in place of the retry.
	if err := s.requests.ClearYiviTransactions(ctx, req); err != nil {
		return proofingprovider.YiviDisclosure{}, err
	}
	req = s.reconcile(ctx, tenant, req)
	if disclosure.OK && registered != nil {
		if err := s.keepRegisteredAddress(ctx, req, *registered); err != nil {
			return proofingprovider.YiviDisclosure{}, err
		}
	}
	return disclosure, nil
}

// finishedPresentation is the newest of req's disclosures its subject finished,
// ErrDisclosurePending while there is none. One that failed no longer counts once
// a newer one waits.
func (s *Service) finishedPresentation(ctx context.Context, req Request) (openid4vpverifier.Presentation, error) {
	for i, id := range req.yiviTransactions {
		presentation, err := s.verifier.Result(ctx, id)
		if err == nil || (i == 0 && !errors.Is(err, openid4vpverifier.ErrPending)) {
			return presentation, err
		}
	}
	return openid4vpverifier.Presentation{}, ErrDisclosurePending
}

// disclosedIdentity is who the presentation discloses, as the engine reads a
// document credential: the document the person picked, or the registered
// personal data under the same claim names.
func disclosedIdentity(p openid4vpverifier.Presentation) (openid4vpverifier.IdentityDocument, error) {
	if doc, ok := p.Document(); ok {
		return doc, nil
	}
	data, ok := p.PersonalData()
	if !ok {
		return data, errors.New("proofing: the presentation carries no identity document or registered personal data")
	}
	claims := map[string]string{}
	for k, v := range data.Claims {
		switch k {
		case openid4vpverifier.ClaimPersonalFirstNames, openid4vpverifier.ClaimPersonalPrefix, openid4vpverifier.ClaimPersonalFamilyName:
		case openid4vpverifier.ClaimPersonalDateOfBirth:
			claims[openid4vpverifier.ClaimDateOfBirth] = v
		case openid4vpverifier.ClaimPersonalNationality:
			// A yes/no, kept apart from a document's nationality code.
			claims[proofingprovider.AttributeDutchNationality] = v
		default:
			claims[k] = v
		}
	}
	claims[openid4vpverifier.ClaimGivenNames] = data.Claims[openid4vpverifier.ClaimPersonalFirstNames]
	claims[openid4vpverifier.ClaimFamilyName] = strings.TrimSpace(data.Claims[openid4vpverifier.ClaimPersonalPrefix] + " " + data.Claims[openid4vpverifier.ClaimPersonalFamilyName])
	return openid4vpverifier.IdentityDocument{Credential: data.Credential, Claims: claims}, nil
}

// yiviStepError reads the engine no longer knowing the session (purged, or the stub
// restarted) or answering it gone as the session being over; the request's
// row catches up on the next reconcile.
func yiviStepError(err error) error {
	var rejected *proofingprovider.RejectedError
	if errors.Is(err, proofingprovider.ErrNotFound) || (errors.As(err, &rejected) && rejected.Status == http.StatusGone) {
		return fmt.Errorf("%w: %w", ErrSessionOver, err)
	}
	return err
}

// RequestEvents is one request's audit trail, oldest first: its timeline. A
// member sees only a request they sent (requestedBy set), as in the list.
func (s *Service) RequestEvents(ctx context.Context, orgID, id uuid.UUID, requestedBy *uuid.UUID) ([]audit.Event, error) {
	if _, err := s.sentRequest(ctx, orgID, id, requestedBy); err != nil {
		return nil, err
	}
	page, err := s.events.ListForTarget(ctx, orgID, audit.TargetIdentityProofingRequest, id.String(), nil, audit.MaxListLimit)
	if err != nil {
		return nil, err
	}
	slices.Reverse(page.Events)
	if requestedBy != nil {
		if err := memberTimeline(page.Events, *requestedBy); err != nil {
			return nil, err
		}
	}
	return page.Events, nil
}

// adminActorLabel names whoever acted on a member's request when that is
// not the member: an admin reading the identity or deciding its review.
const adminActorLabel = "admin"

// memberTimeline trims a request's events to what the member who sent it may
// read: what happened and when, as the org audit log shows an ordinary member,
// plus their own name. The subject's personal fields and a reviewer's reason go
// (the identity result is admin-only), and another actor becomes "an admin".
func memberTimeline(events []audit.Event, member uuid.UUID) error {
	for i := range events {
		e := &events[i]
		if e.Actor != nil && e.Actor.UserID != member {
			e.Actor = nil
			label := adminActorLabel
			e.ActorLabel = &label
		}
		if len(e.Metadata) == 0 {
			continue
		}
		trimmed, err := withoutPersonalKeys(e.Metadata)
		if err != nil {
			return fmt.Errorf("proofing: trim event %s metadata: %w", e.ID, err)
		}
		e.Metadata = trimmed
	}
	return nil
}

// auditSnapshotKeys are the metadata keys an audit event nests its fields
// under (audit.Created, audit.Updated, audit.Deleted).
var auditSnapshotKeys = []string{"before", "after"}

// withoutPersonalKeys drops audit.IdentityProofingPersonalKeys from an event's
// metadata, at its top level and in its before and after snapshots, as
// audit.StripFields does on a purge.
func withoutPersonalKeys(metadata json.RawMessage) (json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(metadata, &fields); err != nil {
		return nil, err
	}
	for _, key := range audit.IdentityProofingPersonalKeys {
		delete(fields, key)
	}
	for _, snapshot := range auditSnapshotKeys {
		raw, ok := fields[snapshot]
		if !ok {
			continue
		}
		var inner map[string]json.RawMessage
		if json.Unmarshal(raw, &inner) != nil {
			// Not an object: nothing personal is nested in it.
			continue
		}
		for _, key := range audit.IdentityProofingPersonalKeys {
			delete(inner, key)
		}
		trimmed, err := json.Marshal(inner)
		if err != nil {
			return nil, err
		}
		fields[snapshot] = trimmed
	}
	return json.Marshal(fields)
}

// CreateAPIKey adds a key with every scope to the org; the returned secret is
// shown once.
func (s *Service) CreateAPIKey(ctx context.Context, orgID, createdBy uuid.UUID, name string) (APIKey, string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > maxAPIKeyNameLength {
		return APIKey{}, "", fmt.Errorf("%w: an API key needs a name of at most %d characters", ErrInvalidInput, maxAPIKeyNameLength)
	}
	return s.apiKeys.Create(ctx, orgID, createdBy, name, slices.Clone(APIKeyScopes))
}

// APIKeys lists the org's keys, revoked ones included.
func (s *Service) APIKeys(ctx context.Context, orgID uuid.UUID) ([]APIKey, error) {
	return s.apiKeys.List(ctx, orgID)
}

// APIKeySecret is one of the org's active keys itself (APIKeyStore.Secret).
func (s *Service) APIKeySecret(ctx context.Context, orgID, id uuid.UUID) (string, error) {
	return s.apiKeys.Secret(ctx, orgID, id)
}

// RevokeAPIKey stops one of the org's keys authenticating.
func (s *Service) RevokeAPIKey(ctx context.Context, orgID, id uuid.UUID) (APIKey, error) {
	return s.apiKeys.Revoke(ctx, orgID, id)
}

// AuthenticateAPIKey resolves a raw key to who it acts for.
func (s *Service) AuthenticateAPIKey(ctx context.Context, raw string) (APIKeyCaller, error) {
	return s.apiKeys.Authenticate(ctx, raw)
}

// TouchAPIKey records caller's key as used.
func (s *Service) TouchAPIKey(ctx context.Context, caller APIKeyCaller) error {
	return s.apiKeys.Touch(ctx, caller)
}

// Webhook returns the org's endpoint, or ErrWebhookNotFound.
func (s *Service) Webhook(ctx context.Context, orgID uuid.UUID) (Webhook, error) {
	return s.webhooks.Get(ctx, orgID)
}

// SaveWebhook sets the org's endpoint: an absolute https URL (checked again
// at every send, against the address it resolves to) and at least one known
// event. A new endpoint's signing secret is returned, the one time it is
// readable.
func (s *Service) SaveWebhook(ctx context.Context, orgID uuid.UUID, rawURL string, events []string) (Webhook, string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if len(rawURL) > maxWebhookURLLength {
		return Webhook{}, "", fmt.Errorf("%w: the URL is too long", ErrInvalidInput)
	}
	if _, err := (safehttp.Policy{}).CheckURL(rawURL); err != nil {
		return Webhook{}, "", fmt.Errorf("%w: enter an absolute https URL", ErrInvalidInput)
	}
	for _, e := range events {
		if !slices.Contains(WebhookEvents, e) {
			return Webhook{}, "", fmt.Errorf("%w: %q is not a webhook event", ErrInvalidInput, e)
		}
	}
	// Stored in display order, each once.
	picked := slices.DeleteFunc(slices.Clone(WebhookEvents), func(e string) bool { return !slices.Contains(events, e) })
	if len(picked) == 0 {
		return Webhook{}, "", fmt.Errorf("%w: pick at least one event", ErrInvalidInput)
	}
	return s.webhooks.Save(ctx, orgID, rawURL, picked)
}

// RotateWebhookSecret replaces the org's signing secret and returns it once.
func (s *Service) RotateWebhookSecret(ctx context.Context, orgID uuid.UUID) (Webhook, string, error) {
	return s.webhooks.RotateSecret(ctx, orgID)
}

// RemoveWebhook deletes the org's endpoint and its waiting deliveries.
func (s *Service) RemoveWebhook(ctx context.Context, orgID uuid.UUID) error {
	return s.webhooks.Remove(ctx, orgID)
}

// SendTestWebhook queues a test event for the org's endpoint.
func (s *Service) SendTestWebhook(ctx context.Context, orgID uuid.UUID) error {
	return s.webhooks.SendTest(ctx, orgID)
}

// WebhookDeliveries lists the org's most recent deliveries.
func (s *Service) WebhookDeliveries(ctx context.Context, orgID uuid.UUID) ([]Delivery, error) {
	return s.webhooks.Deliveries(ctx, orgID)
}

// WebhookHealth reports how the org's endpoint answers.
func (s *Service) WebhookHealth(ctx context.Context, orgID uuid.UUID) (WebhookHealth, error) {
	return s.webhooks.Health(ctx, orgID)
}

// Settings returns what the org set once for all its flows: the defaults when
// it set none.
func (s *Service) Settings(ctx context.Context, orgID uuid.UUID) (Settings, error) {
	return s.orgSettings.Get(ctx, orgID)
}

// SaveBranding replaces what the org's branding says besides its theme. The
// privacy statement is an https URL; empty fields fall back.
func (s *Service) SaveBranding(ctx context.Context, orgID uuid.UUID, b Branding) (Settings, error) {
	b, err := checkBranding(b)
	if err != nil {
		return Settings{}, err
	}
	return s.orgSettings.SaveBranding(ctx, orgID, b)
}

// checkBranding trims b's fields and refuses one that cannot be saved.
func checkBranding(b Branding) (Branding, error) {
	b.DisplayName = strings.TrimSpace(b.DisplayName)
	b.PrimaryColor = strings.TrimSpace(b.PrimaryColor)
	b.SupportContact = strings.TrimSpace(b.SupportContact)
	b.PrivacyURL = strings.TrimSpace(b.PrivacyURL)
	switch {
	case len(b.DisplayName) > maxDisplayNameLength:
		return Branding{}, fmt.Errorf("%w: the display name is too long", ErrInvalidInput)
	case b.PrimaryColor != "" && !hexColor.MatchString(b.PrimaryColor):
		return Branding{}, fmt.Errorf("%w: the primary colour must be a hex colour like #1f5b4a", ErrInvalidInput)
	case len(b.SupportContact) > maxSupportContactLen:
		return Branding{}, fmt.Errorf("%w: the support contact is too long", ErrInvalidInput)
	case len(b.PrivacyURL) > maxWebhookURLLength:
		return Branding{}, fmt.Errorf("%w: the privacy statement URL is too long", ErrInvalidInput)
	}
	if b.PrivacyURL != "" {
		if _, err := (safehttp.Policy{}).CheckURL(b.PrivacyURL); err != nil {
			return Branding{}, fmt.Errorf("%w: the privacy statement must be an absolute https URL", ErrInvalidInput)
		}
	}
	return b, nil
}

// sessionTTLAllowed is whether a flow may set seconds as its session lifetime:
// 0 for none, else one of SessionTTLOptions. Compared in seconds, so a huge
// value cannot wrap to an option.
func sessionTTLAllowed(seconds int) bool {
	return seconds == 0 || slices.ContainsFunc(SessionTTLOptions, func(option time.Duration) bool {
		return int(option/time.Second) == seconds
	})
}

// checkSettingsChange reports whether every session setting in change is one
// the org may change. Its session lifetime and data retention are fixed
// defaults (SessionTTL, defaultDataRetentionDays): a flow sets its own.
func checkSettingsChange(change SessionSettingsChange) error {
	if change.SessionTTL != nil || change.DataRetentionDays != nil {
		return fmt.Errorf("%w: the session lifetime and the data retention are set per flow", ErrInvalidInput)
	}
	if change.ErasureHandling != nil && !change.ErasureHandling.valid() {
		return fmt.Errorf("%w: erasure requests are decided by review or automatically", ErrInvalidInput)
	}
	return nil
}

// SettingsChange is a partial update of the org's session settings, legal
// retention and redirect origins; a nil field is left as it is. A pointer to
// the zero LegalRetention removes the legal retention.
type SettingsChange struct {
	SessionTTL        *time.Duration
	DataRetentionDays *int
	ErasureHandling   *ErasureHandling
	LegalRetention    *LegalRetention
	RedirectOrigins   *[]string
}

func (c SettingsChange) session() SessionSettingsChange {
	return SessionSettingsChange{
		SessionTTL: c.SessionTTL, DataRetentionDays: c.DataRetentionDays, ErasureHandling: c.ErasureHandling,
	}
}

// UpdateSettings applies change once every field in it is valid, in one
// transaction, so a rejected or failed update leaves the settings, and the
// audit log, as they were.
func (s *Service) UpdateSettings(ctx context.Context, orgID uuid.UUID, change SettingsChange) (Settings, error) {
	session := change.session()
	if err := checkSettingsChange(session); err != nil {
		return Settings{}, err
	}
	var legal *LegalRetention
	if change.LegalRetention != nil {
		tidy := change.LegalRetention.tidy()
		if err := tidy.check(); err != nil {
			return Settings{}, err
		}
		legal = &tidy
	}
	var origins *[]string
	if change.RedirectOrigins != nil {
		normalized, err := normalizeOrigins(*change.RedirectOrigins)
		if err != nil {
			return Settings{}, err
		}
		if err := s.refuseOriginsInUse(ctx, orgID, normalized); err != nil {
			return Settings{}, err
		}
		origins = &normalized
	}
	if session.empty() && origins == nil && legal == nil {
		return s.orgSettings.Get(ctx, orgID)
	}
	current, err := s.orgSettings.Save(ctx, orgID, session, legal, origins)
	if err != nil {
		return Settings{}, err
	}
	// Last, and not the update's failure: the change is saved, and the org
	// stays marked until a sync succeeds, which the pruner retries.
	if legal != nil {
		if err := s.syncEngineRetention(ctx, orgID); err != nil {
			slog.ErrorContext(ctx, "identity proofing: engine retention sync failed; the pruner retries it",
				slog.String("org_id", orgID.String()), slog.Any("error", err))
		}
	}
	return current, nil
}

// Stats counts the external requests sent within statsWindow, per flow,
// narrowed to one member's when requestedBy is set.
func (s *Service) Stats(ctx context.Context, orgID uuid.UUID, requestedBy *uuid.UUID) ([]StatsRow, time.Time, error) {
	since := s.now().Add(-statsWindow)
	rows, err := s.requests.Stats(ctx, orgID, requestedBy, since)
	return rows, since, err
}
