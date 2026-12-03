package eupoa

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
)

var (
	ErrNoAuthority         = errors.New("eupoa: only a legal representative or a full-mandate holder may issue an EU-PoA")
	ErrNotGrantor          = errors.New("eupoa: only the mandate's grantor may issue it as an EU-PoA")
	ErrMandateNotActive    = errors.New("eupoa: the mandate is not active")
	ErrAttorneyNotMember   = errors.New("eupoa: the grantee is no longer a member")
	ErrAttorneyNotVerified = errors.New("eupoa: the grantee has no verified identity")
	ErrAttorneyBlocked     = errors.New("eupoa: the grantee's identity re-confirmation is overdue")
	ErrTemplateMissing     = errors.New("eupoa: import the EU-PoA rulebook and create a template first")
)

// Issuer is attestation.Service's issue path.
type Issuer interface {
	Issue(ctx context.Context, orgID uuid.UUID, issuedBy *uuid.UUID, orgName string, in attestation.IssueInput) (attestation.IssueResult, error)
}

// authorities is the org store's view of a member: what they may grant, and
// whether an overdue identity re-confirmation refuses them credentials.
type authorities interface {
	ResolveAuthority(ctx context.Context, orgID, userID uuid.UUID) (organization.Authority, error)
	IsIdentityBlocked(ctx context.Context, orgID, userID uuid.UUID) (bool, error)
}

type Service struct {
	store       *Store
	authorities authorities
	issuer      Issuer
	revoker     revoker
	now         func() time.Time
}

func NewService(store *Store, authorities authorities, issuer Issuer, revoker revoker) *Service {
	return &Service{store: store, authorities: authorities, issuer: issuer, revoker: revoker, now: time.Now}
}

// PersonInput is what the form adds for a person; name comes from the account.
type PersonInput struct {
	DateOfBirth    string // used only when we hold none
	PlaceOfBirth   string
	DocumentKind   string
	DocumentNumber string
	FullAddress    string
}

type CompanyInput struct {
	LegalForm, RegisterName, RegisterLocation, RegisteredOffice, Jurisdiction string
}

type IssueRequest struct {
	Principal, Attorney PersonInput
	Company             CompanyInput
	Powers              []string
	Substitution        string
	ValidUntil          time.Time
	SigningPlace        string
	ApplicableLaw       string
	DeliveryMethod      string
}

// Failure names a power that was not issued while others were.
type Failure struct {
	Power string `json:"power"`
}

type IssueOutcome struct {
	Issued []attestation.IssueResult `json:"issued"`
	Failed []Failure                 `json:"failed,omitempty"`
}

// checked loads the mandate and applies every rule that does not depend on the form.
func (s *Service) checked(ctx context.Context, orgID, caller, mandateID uuid.UUID) (IssueContext, error) {
	ic, err := s.store.IssueContext(ctx, orgID, mandateID)
	if err != nil {
		return IssueContext{}, err
	}
	// Re-derived here, as GrantMandate does: the middleware is only the cheap gate (IR-03).
	auth, err := s.authorities.ResolveAuthority(ctx, orgID, caller)
	if err != nil {
		return IssueContext{}, fmt.Errorf("eupoa: resolve authority: %w", err)
	}
	switch {
	case !auth.MayGrantMandate():
		return ic, ErrNoAuthority
	case ic.GrantorUserID == nil || *ic.GrantorUserID != caller:
		return ic, ErrNotGrantor
	case !ic.MandateActive:
		return ic, ErrMandateNotActive
	case !ic.GranteeMember:
		return ic, ErrAttorneyNotMember
	case !ic.GranteeVerified:
		return ic, ErrAttorneyNotVerified
	case ic.TemplateID == nil:
		return ic, ErrTemplateMissing
	}
	// The gate the generic issue handler applies to a member recipient.
	blocked, err := s.authorities.IsIdentityBlocked(ctx, orgID, ic.GranteeUserID)
	if err != nil {
		return ic, fmt.Errorf("eupoa: identity gate: %w", err)
	}
	if blocked {
		return ic, ErrAttorneyBlocked
	}
	return ic, nil
}

// Issue issues one EU-PoA per chosen power to the mandate's grantee. A power that
// fails does not stop the others; the outcome names every one that failed, and
// only when all fail is it an error.
func (s *Service) Issue(ctx context.Context, org organization.Organization, caller, mandateID uuid.UUID, req IssueRequest) (IssueOutcome, error) {
	ic, err := s.checked(ctx, org.ID, caller, mandateID)
	if err != nil {
		return IssueOutcome{}, err
	}
	in := Input{
		Principal: person(ic.GrantorName, ic.GrantorDOB, req.Principal),
		Attorney:  person(ic.GranteeName, ic.GranteeDOB, req.Attorney),
		Company: Company{
			EUID: org.EUID, StatutoryName: org.Name,
			RegisterName: req.Company.RegisterName, RegisterLocation: req.Company.RegisterLocation,
			LegalForm: req.Company.LegalForm, Jurisdiction: req.Company.Jurisdiction, RegisteredOffice: req.Company.RegisteredOffice,
		},
		Powers:        req.Powers,
		Substitution:  req.Substitution,
		ValidUntil:    req.ValidUntil,
		SigningPlace:  req.SigningPlace,
		ApplicableLaw: req.ApplicableLaw,
	}
	sets, err := BuildClaims(in, ic.Mandate, org.Name, s.now())
	if err != nil {
		return IssueOutcome{}, err
	}

	out := IssueOutcome{Issued: []attestation.IssueResult{}}
	grantee := ic.GranteeUserID
	var firstErr error
	for i, claims := range sets {
		res, err := s.issuer.Issue(ctx, org.ID, &caller, org.Name, attestation.IssueInput{
			TemplateID:     *ic.TemplateID,
			Recipient:      attestation.Recipient{Kind: attestation.RecipientMember, UserID: &grantee, Ref: ic.GranteeEmail},
			Attributes:     claims,
			DeliveryMethod: req.DeliveryMethod,
			MandateID:      &mandateID,
		})
		if err != nil {
			slog.ErrorContext(ctx, "eupoa: issuing one power failed",
				slog.String("mandate", mandateID.String()), slog.String("error", err.Error()))
			firstErr = cmp.Or(firstErr, err)
			out.Failed = append(out.Failed, Failure{Power: req.Powers[i]})
			continue
		}
		out.Issued = append(out.Issued, res)
	}
	if len(out.Issued) == 0 {
		return IssueOutcome{}, firstErr
	}
	return out, nil
}

func person(name, heldDOB string, in PersonInput) Person {
	dob := heldDOB
	if dob == "" {
		dob = in.DateOfBirth
	}
	return Person{
		FullName: name, DateOfBirth: dob, PlaceOfBirth: in.PlaceOfBirth,
		DocumentKind: in.DocumentKind, DocumentNumber: in.DocumentNumber, FullAddress: in.FullAddress,
	}
}

// PrefillPerson is a value the form shows read-only, with where it came from.
type PrefillPerson struct {
	FullName    string `json:"fullName"`
	DateOfBirth string `json:"dateOfBirth"`
}

type Prefill struct {
	Principal PrefillPerson `json:"principal"`
	Attorney  PrefillPerson `json:"attorney"`
	Company   struct {
		EUID          string `json:"euid"`
		StatutoryName string `json:"statutoryName"`
	} `json:"company"`
	ValidFrom  time.Time  `json:"validFrom"`
	ValidUntil *time.Time `json:"validUntil"`
	// Blocker is the error code that would refuse the issue, or "" when it can go ahead.
	Blocker string `json:"blocker,omitempty"`
}

// Prefill returns what the form shows read-only. Authority failures are errors;
// the other refusals come back as Blocker so the form can explain them.
func (s *Service) Prefill(ctx context.Context, org organization.Organization, caller, mandateID uuid.UUID) (Prefill, error) {
	ic, err := s.checked(ctx, org.ID, caller, mandateID)
	if errors.Is(err, ErrMandateNotFound) || errors.Is(err, ErrNoAuthority) || errors.Is(err, ErrNotGrantor) {
		return Prefill{}, err
	}
	var p Prefill
	if err != nil {
		code, ok := blockerCodes[err]
		if !ok {
			return Prefill{}, err
		}
		p.Blocker = code
	}
	p.Principal = PrefillPerson{FullName: ic.GrantorName, DateOfBirth: ic.GrantorDOB}
	p.Attorney = PrefillPerson{FullName: ic.GranteeName, DateOfBirth: ic.GranteeDOB}
	p.Company.EUID, p.Company.StatutoryName = org.EUID, org.Name
	p.ValidFrom, p.ValidUntil = ic.Mandate.ValidFrom, ic.Mandate.ValidUntil
	return p, nil
}

var blockerCodes = map[error]string{
	ErrMandateNotActive:    "mandate_not_active",
	ErrAttorneyNotMember:   "attorney_not_member",
	ErrAttorneyNotVerified: "attorney_not_verified",
	ErrAttorneyBlocked:     "attorney_identity_blocked",
	ErrTemplateMissing:     "eu_poa_template_missing",
}
