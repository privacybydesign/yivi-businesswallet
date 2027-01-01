package proofing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/diploma"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/vog"
)

// VOGMode is whether a flow has the VOG step: once their identity check
// finished, its subject uploads their VOG (Verklaring Omtrent het Gedrag),
// which the wallet reads, has validatie.nl confirm as genuine and matches
// with the identity the engine approved. A VOG carries no seal, so it is
// recognised by what it says, not by who signed it. Flows live in the engine,
// which knows nothing of it, so the wallet keeps this per org and flow, as
// EmploymentMode.
type VOGMode string

const (
	VOGOff      VOGMode = "off"
	VOGRequired VOGMode = "required"
)

func (m VOGMode) valid() bool { return m == VOGOff || m == VOGRequired }

// asked is the mode as read from a row; "" (a store-less service) is off.
func (m VOGMode) asked() bool { return m == VOGRequired }

// VOGWindow is how long after the identity check finished the subject can
// still upload their VOG, on the page that ran the session.
const VOGWindow = time.Hour

var (
	// ErrVOGNotAsked is an upload on a request whose flow asks for no VOG.
	ErrVOGNotAsked = errors.New("proofing: the request asks for no VOG")
	// ErrVOGClosed is an upload before the identity check finished, once
	// VOGWindow passed, or after a VOG was kept already.
	ErrVOGClosed = errors.New("proofing: a VOG is kept once, within VOGWindow of the identity check")
	// ErrVOGNeedsPage is a VOG flow sent where its subject gets no page to
	// upload on: by mail, or as a bare deep link.
	ErrVOGNeedsPage = errors.New("proofing: a flow that asks for a VOG runs on a page: show it on screen or send a hosted link")
	// ErrNoVOGChecker is an upload, or a flow requiring the step, on a
	// deployment that checks no VOG.
	ErrNoVOGChecker = errors.New("proofing: no VOG checker configured")
)

// Why an uploaded VOG was refused, besides DocumentReasonNotSupported for a
// file that is no VOG at all and DiplomaReasonDuplicate for a second one.
const (
	// VOGReasonUnreadable is a VOG a field the check needs could not be read
	// from: the holder's name, date of birth or the issue date.
	VOGReasonUnreadable = "unreadable"
	// VOGReasonNotAuthentic is a VOG validatie.nl does not confirm as a
	// genuine, current one.
	VOGReasonNotAuthentic = "not_authentic"
	// VOGReasonHolderMismatch is a VOG issued to someone other than the
	// identity the engine approved.
	VOGReasonHolderMismatch = "holder_mismatch"
)

// VOG is what a request keeps of the subject's VOG: the day Justis issued it
// and the screening codes it covers, which a reviewer holds against what the
// client asks. Never the kenmerk, the holder's details or the purpose: the
// identity was matched at upload, and the purpose is whether this person was
// screened for this work.
type VOG struct {
	// IssueDate is the day Justis issued it (YYYY-MM-DD).
	IssueDate string `json:"issueDate"`
	// AspectCodes are the function aspects it covers, ProfileCodes the
	// specific screening profiles; either may be empty.
	AspectCodes  []string `json:"aspectCodes"`
	ProfileCodes []string `json:"profileCodes"`
}

func newVOG(doc vog.Document) VOG {
	out := VOG{IssueDate: doc.IssueDate.Format(time.DateOnly), AspectCodes: doc.AspectCodes, ProfileCodes: doc.ProfileCodes}
	if out.AspectCodes == nil {
		out.AspectCodes = []string{}
	}
	if out.ProfileCodes == nil {
		out.ProfileCodes = []string{}
	}
	return out
}

// ErrorVOGNotProvided is the code of a VOG step whose subject kept no VOG
// within VOGWindow.
const ErrorVOGNotProvided = "VOG_NOT_PROVIDED"

// vogReader reads a VOG's fields from its PDF inside the wallet (implemented
// by *vog.PDFiumParser): vog.ErrNotAVOG for a file that is none.
type vogReader interface {
	Parse(pdf []byte) (vog.Document, error)
}

// SetVOGChecker sets what reads uploaded VOGs and what asks validatie.nl
// whether one is genuine; call before serving. Without both, an upload is
// ErrNoVOGChecker.
func (s *Service) SetVOGChecker(reader vogReader, validator vog.Validator) {
	s.vogReader, s.vogValidator = reader, validator
}

// checksVOG reports whether the deployment can check a VOG.
func (s *Service) checksVOG() bool { return s.vogReader != nil && s.vogValidator != nil }

type flowVOGStore interface {
	Get(ctx context.Context, orgID uuid.UUID, flowID string) (VOGMode, error)
	All(ctx context.Context, orgID uuid.UUID) (map[string]VOGMode, error)
	Save(ctx context.Context, orgID uuid.UUID, flowID string, mode VOGMode) (VOGMode, error)
}

// FlowVOGStore persists each flow's VOGMode per org.
type FlowVOGStore struct {
	db    database.DB
	audit audit.Recorder
}

func NewFlowVOGStore(db database.DB, recorder audit.Recorder) *FlowVOGStore {
	return &FlowVOGStore{db: db, audit: recorder}
}

// Get returns the flow's mode; a flow never set is VOGOff.
func (s *FlowVOGStore) Get(ctx context.Context, orgID uuid.UUID, flowID string) (VOGMode, error) {
	return getFlowVOG(ctx, s.db, orgID, flowID)
}

func getFlowVOG(ctx context.Context, q database.Querier, orgID uuid.UUID, flowID string) (VOGMode, error) {
	var mode VOGMode
	err := q.QueryRow(ctx, `SELECT vog FROM identity_proofing_flow_settings
		WHERE organization_id = $1 AND flow_id = $2`, orgID, flowID).Scan(&mode)
	if errors.Is(err, pgx.ErrNoRows) {
		return VOGOff, nil
	}
	if err != nil {
		return "", fmt.Errorf("proofing: read vog setting flow %s: %w", flowID, err)
	}
	return mode, nil
}

// All returns every flow of the org that asks for a VOG; a flow missing is
// off.
func (s *FlowVOGStore) All(ctx context.Context, orgID uuid.UUID) (map[string]VOGMode, error) {
	rows, err := s.db.Query(ctx, `SELECT flow_id, vog FROM identity_proofing_flow_settings
		WHERE organization_id = $1 AND vog <> 'off'`, orgID)
	if err != nil {
		return nil, fmt.Errorf("proofing: list vog settings org %s: %w", orgID, err)
	}

	out := map[string]VOGMode{}
	var flowID string
	var mode VOGMode
	if _, err := pgx.ForEachRow(rows, []any{&flowID, &mode}, func() error {
		out[flowID] = mode
		return nil
	}); err != nil {
		return nil, fmt.Errorf("proofing: list vog settings org %s: %w", orgID, err)
	}
	return out, nil
}

// Save sets the flow's mode and audits identity_proofing.flow_vog_configured
// with before and after. Saving what it already has changes nothing.
func (s *FlowVOGStore) Save(ctx context.Context, orgID uuid.UUID, flowID string, mode VOGMode) (VOGMode, error) {
	err := database.InTx(ctx, s.db, func(q database.Querier) error {
		before, err := getFlowVOG(ctx, q, orgID, flowID)
		if err != nil {
			return err
		}
		if before == mode {
			return nil
		}
		if _, err := q.Exec(ctx, `INSERT INTO identity_proofing_flow_settings (organization_id, flow_id, vog)
			VALUES ($1, $2, $3)
			ON CONFLICT (organization_id, flow_id) DO UPDATE SET vog = EXCLUDED.vog, updated_at = now()`,
			orgID, flowID, string(mode)); err != nil {
			return fmt.Errorf("proofing: save vog setting flow %s: %w", flowID, err)
		}
		return s.audit.Record(ctx, q, audit.IdentityProofingFlowVOGConfigured,
			audit.Target{Type: audit.TargetIdentityProofingFlow, ID: flowID, OrgID: &orgID},
			audit.Updated(map[string]any{"vog": string(before)}, map[string]any{"vog": string(mode)}))
	})
	if err != nil {
		return "", err
	}
	return mode, nil
}

// AddVOG seals v on req, audited identity_proofing.vog_added with its issue
// date only. It is false, and changes nothing, when the request holds a VOG
// already, is neither approved nor in review, or was erased or cancelled.
func (s *RequestStore) AddVOG(ctx context.Context, req Request, v VOG) (bool, error) {
	if s.cipher == nil {
		return false, ErrNoEncryptionKey
	}
	plain, err := json.Marshal(v)
	if err != nil {
		return false, fmt.Errorf("proofing: marshal vog request %s: %w", req.ID, err)
	}
	sealed, err := s.cipher.Encrypt(plain)
	if err != nil {
		return false, fmt.Errorf("proofing: encrypt vog request %s: %w", req.ID, err)
	}

	added := false
	err = database.InTx(ctx, s.db, func(q database.Querier) error {
		tag, err := q.Exec(ctx, `UPDATE identity_proofing_requests
			SET vog_ciphertext = $2, vog_added_at = now(), updated_at = now()
			WHERE id = $1 AND status IN ('approved', 'needs_review') AND purged_at IS NULL AND cancelled_at IS NULL
				AND vog_ciphertext IS NULL`, req.ID, sealed)
		if err != nil {
			return fmt.Errorf("proofing: add vog request %s: %w", req.ID, err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		added = true
		return s.audit.Record(ctx, q, audit.IdentityProofingVOGAdded,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Created(req.auditFields(map[string]any{"issueDate": v.IssueDate})))
	})
	if err != nil {
		return false, err
	}
	return added, nil
}

// RecordVOGRejected audits identity_proofing.vog_rejected: why a VOG was
// refused, with validatie.nl's code when it answered, never what it said.
func (s *RequestStore) RecordVOGRejected(ctx context.Context, req Request, reason string, responseCode *vog.ResponseCode) error {
	fields := map[string]any{"reason": reason}
	if responseCode != nil {
		fields["responseCode"] = int(*responseCode)
	}
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		if ok, err := lockUnpurged(ctx, q, req.ID); err != nil || !ok {
			return err
		}
		return s.audit.Record(ctx, q, audit.IdentityProofingVOGRejected,
			audit.Target{Type: audit.TargetIdentityProofingRequest, ID: req.ID.String(), OrgID: &req.OrganizationID},
			audit.Created(req.auditFields(fields)))
	})
}

// decryptVOG opens a VOG sealed by AddVOG.
func (s *RequestStore) decryptVOG(id uuid.UUID, sealed []byte) (*VOG, error) {
	if s.cipher == nil {
		return nil, ErrNoEncryptionKey
	}
	plain, err := s.cipher.Decrypt(sealed)
	if err != nil {
		return nil, fmt.Errorf("proofing: decrypt vog request %s: %w", id, err)
	}
	var v VOG
	if err := json.Unmarshal(plain, &v); err != nil {
		return nil, fmt.Errorf("proofing: unmarshal vog request %s: %w", id, err)
	}
	return &v, nil
}

// flowVOG is the flow's mode; a service without a store asks for none.
func (s *Service) flowVOG(ctx context.Context, orgID uuid.UUID, flowID string) (VOGMode, error) {
	if s.flowVOGSettings == nil {
		return VOGOff, nil
	}
	return s.flowVOGSettings.Get(ctx, orgID, flowID)
}

// allFlowVOG is every flow's mode that was set; a missing flow is off.
func (s *Service) allFlowVOG(ctx context.Context, orgID uuid.UUID) (map[string]VOGMode, error) {
	if s.flowVOGSettings == nil {
		return map[string]VOGMode{}, nil
	}
	return s.flowVOGSettings.All(ctx, orgID)
}

// FlowVOG returns one of the org's flows' VOGMode.
func (s *Service) FlowVOG(ctx context.Context, org Org, flowID string) (VOGMode, error) {
	if err := s.orgHasFlow(ctx, org, flowID); err != nil {
		return "", err
	}
	return s.flowVOG(ctx, org.ID, flowID)
}

// SaveFlowVOG sets one of the org's flows' VOGMode, not a data request
// flow's: required only for a flow that reads the name and date of birth,
// which the VOG's holder is matched against. Requests already sent keep the
// mode they were sent with.
func (s *Service) SaveFlowVOG(ctx context.Context, org Org, flowID string, mode VOGMode) (VOGMode, error) {
	if s.flowVOGSettings == nil {
		return "", errors.New("proofing: no vog settings store configured")
	}
	if !mode.valid() {
		return "", fmt.Errorf("%w: vog is off or required", ErrInvalidInput)
	}
	// Without a checker no VOG could ever be kept.
	if mode.asked() && !s.checksVOG() {
		return "", ErrNoVOGChecker
	}
	flow, err := s.editableFlow(ctx, org, flowID)
	if err != nil {
		return "", err
	}
	if mode.asked() && !readsIdentity(flow) {
		return "", ErrFlowNoIdentity
	}
	return s.flowVOGSettings.Save(ctx, org.ID, flowID, mode)
}

// vogOpen reports whether req takes a VOG now: it asks for one, holds none
// yet, is not erased or cancelled, and its steps are open for VOGWindow
// (stepsOpen).
func (s *Service) vogOpen(req Request) error {
	if !s.checksVOG() {
		return ErrNoVOGChecker
	}
	if !req.VOG.asked() {
		return ErrVOGNotAsked
	}
	if req.PurgedAt != nil || req.CancelledAt != nil {
		return ErrSessionOver
	}
	if req.SubjectVOG != nil || !req.stepsOpen(s.now(), VOGWindow) {
		return ErrVOGClosed
	}
	return nil
}

// vogUntil is when the subject can last upload their VOG: VOGWindow after
// the identity check of a request that asks for one and holds none yet
// finished (stepsUntil), nil otherwise.
func vogUntil(req Request) *time.Time {
	if !req.VOG.asked() || req.SubjectVOG != nil {
		return nil
	}
	return req.stepsUntil(VOGWindow)
}

// vogModeOf is the request's mode, off for a row from before the step.
func vogModeOf(req Request) VOGMode {
	if req.VOG == "" {
		return VOGOff
	}
	return req.VOG
}

// checkVOG decides on a VOG the wallet read as doc (readErr the reading's
// error, never vog.ErrNotAVOG) against holder, the identity the engine
// approved for req, and keeps it when accepted: ErrVOGClosed when a
// concurrent upload or a purge got there first. Only a file that reads as a
// VOG reaches validatie.nl. A refused one is audited with its reason, so the
// subject can try another within the window.
func (s *Service) checkVOG(ctx context.Context, req Request, holder diploma.Person, pdf []byte, doc vog.Document, readErr error) (*VOG, string, error) {
	if errors.Is(readErr, vog.ErrUnparseable) {
		return nil, VOGReasonUnreadable, s.requests.RecordVOGRejected(ctx, req, VOGReasonUnreadable, nil)
	}
	if readErr != nil {
		return nil, "", fmt.Errorf("proofing: read vog request %s: %w", req.ID, readErr)
	}
	code, err := s.vogValidator.Validate(ctx, pdf)
	if err != nil {
		return nil, "", fmt.Errorf("proofing: validate vog request %s: %w", req.ID, err)
	}
	if !code.Authentic() {
		return nil, VOGReasonNotAuthentic, s.requests.RecordVOGRejected(ctx, req, VOGReasonNotAuthentic, &code)
	}
	if !diploma.MatchFullName(doc.GivenNames+" "+doc.Surname, doc.DateOfBirth, holder).Matched {
		return nil, VOGReasonHolderMismatch, s.requests.RecordVOGRejected(ctx, req, VOGReasonHolderMismatch, nil)
	}

	kept := newVOG(doc)
	added, err := s.requests.AddVOG(ctx, req, kept)
	if err != nil {
		return nil, "", err
	}
	// Lost to a concurrent upload, or to a purge.
	if !added {
		return nil, "", ErrVOGClosed
	}
	return &kept, "", nil
}
