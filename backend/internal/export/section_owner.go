package export

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/wallet"
)

// memberPageSize is how many member entries are read at a time. The store's
// list is offset-paginated with no unbounded mode, so the section pages to the
// end rather than exporting a first page and calling it the directory.
const memberPageSize = 200

type organizationReader interface {
	GetByID(ctx context.Context, id uuid.UUID) (organization.Organization, error)
	ListDepartments(ctx context.Context, orgID uuid.UUID) ([]organization.Department, error)
	ListMemberEntries(ctx context.Context, orgID uuid.UUID, p organization.MemberListParams) ([]organization.MemberEntry, int, error)
	ListMandates(ctx context.Context, orgID uuid.UUID) ([]organization.Mandate, error)
	GetIdentitySettings(ctx context.Context, orgID uuid.UUID) (organization.IdentitySettings, error)
	GetScreeningSettings(ctx context.Context, orgID uuid.UUID) (organization.ScreeningSettings, error)
}

type representationReader interface {
	ListRepresentations(ctx context.Context, orgID uuid.UUID) ([]wallet.Representation, error)
}

// sectionPart writes part of a section's files.
type sectionPart interface {
	Write(ctx context.Context, orgID uuid.UUID, s *SectionBundle) error
}

// OwnerIdentificationWriter fills the owner-identification section: the
// organization's identity root, its departments, everyone in it, and who may
// act for it.
type OwnerIdentificationWriter struct {
	orgs   organizationReader
	reps   representationReader
	tables sectionPart
}

func NewOwnerIdentificationWriter(orgs organizationReader, reps representationReader, tables sectionPart) *OwnerIdentificationWriter {
	return &OwnerIdentificationWriter{orgs: orgs, reps: reps, tables: tables}
}

func (w *OwnerIdentificationWriter) Key() string { return SectionOwnerIdentification }

func (w *OwnerIdentificationWriter) Write(ctx context.Context, orgID uuid.UUID, s *SectionBundle) error {
	org, err := w.orgs.GetByID(ctx, orgID)
	if err != nil {
		return fmt.Errorf("export: reading organization: %w", err)
	}
	if err := s.AddJSON("organization.json", orgProfileOf(org)); err != nil {
		return err
	}

	departments, err := w.orgs.ListDepartments(ctx, orgID)
	if err != nil {
		return fmt.Errorf("export: reading departments: %w", err)
	}
	records := make([]departmentRecord, 0, len(departments))
	for _, d := range departments {
		records = append(records, departmentRecord{ID: d.ID, Name: d.Name})
	}
	s.Count("departments", len(records))
	if err := s.AddJSON("departments.json", records); err != nil {
		return err
	}

	members, err := w.readMembers(ctx, orgID)
	if err != nil {
		return err
	}
	s.Count("members", len(members))
	if err := s.AddJSON("members.json", members); err != nil {
		return err
	}

	reps, err := w.reps.ListRepresentations(ctx, orgID)
	if err != nil {
		return fmt.Errorf("export: reading representations: %w", err)
	}
	repRecords := make([]representationRecord, 0, len(reps))
	for _, r := range reps {
		repRecords = append(repRecords, representationRecordOf(r))
	}
	s.Count("representations", len(repRecords))
	if err := s.AddJSON("representations.json", repRecords); err != nil {
		return err
	}

	mandates, err := w.orgs.ListMandates(ctx, orgID)
	if err != nil {
		return fmt.Errorf("export: reading mandates: %w", err)
	}
	mandateRecords := make([]mandateRecord, 0, len(mandates))
	for _, m := range mandates {
		mandateRecords = append(mandateRecords, mandateRecordOf(m))
	}
	s.Count("mandates", len(mandateRecords))
	if err := s.AddJSON("mandates.json", mandateRecords); err != nil {
		return err
	}
	return w.tables.Write(ctx, orgID, s)
}

func (w *OwnerIdentificationWriter) readMembers(ctx context.Context, orgID uuid.UUID) ([]memberRecord, error) {
	identity, err := w.orgs.GetIdentitySettings(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("export: reading identity settings: %w", err)
	}
	screening, err := w.orgs.GetScreeningSettings(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("export: reading screening settings: %w", err)
	}
	now := time.Now()
	records := []memberRecord{}
	for offset := 0; ; offset += memberPageSize {
		entries, total, err := w.orgs.ListMemberEntries(ctx, orgID, organization.MemberListParams{
			Limit:  memberPageSize,
			Offset: offset,
		})
		if err != nil {
			return nil, fmt.Errorf("export: reading members: %w", err)
		}
		for _, e := range entries {
			records = append(records, memberRecordOf(e.WithStatuses(identity, screening, now)))
		}
		if len(entries) == 0 || len(records) >= total {
			return records, nil
		}
	}
}

// orgProfile is the organization's identity root (Art 8). LogoURI is left out:
// it is an API path into this deployment, meaningless to a receiver.
type orgProfile struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Slug           string    `json:"slug"`
	KVKNumber      string    `json:"kvkNumber"`
	EUID           string    `json:"euid"`
	DigitalAddress string    `json:"digitalAddress"`
	Status         string    `json:"status"`
	BootstrappedAt string    `json:"bootstrappedAt"`
	TestMode       bool      `json:"testMode"`
}

func orgProfileOf(org organization.Organization) orgProfile {
	return orgProfile{
		ID:             org.ID,
		Name:           org.Name,
		Slug:           org.Slug,
		KVKNumber:      org.KVKNumber,
		EUID:           org.EUID,
		DigitalAddress: org.DigitalAddress,
		Status:         org.Status,
		BootstrappedAt: timestamp(org.BootstrappedAt),
		TestMode:       org.TestMode,
	}
}

type departmentRecord struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// memberRecord is one person in the organization, active or invited. The
// invitation's own id and token stay out: the token is a bearer credential and
// the id addresses an in-flight handshake in this deployment, not portable data.
type memberRecord struct {
	Status         string     `json:"status"`
	UserID         *uuid.UUID `json:"userId"`
	Email          string     `json:"email"`
	PreferredName  *string    `json:"preferredName"`
	GivenNames     string     `json:"givenNames"`
	LastName       string     `json:"lastName"`
	Role           string     `json:"role"`
	JobTitle       *string    `json:"jobTitle"`
	DepartmentID   *uuid.UUID `json:"departmentId"`
	DepartmentName *string    `json:"departmentName"`
	Phone          *string    `json:"phone"`
	Verified       bool       `json:"verified"`
	ExpiresAt      *string    `json:"expiresAt"`
	InvitedBy      *uuid.UUID `json:"invitedBy"`

	CanReview            bool       `json:"canReview"`
	MemberType           string     `json:"memberType"`
	ExternalOrganisation *string    `json:"externalOrganisation"`
	IdentityStatus       string     `json:"identityStatus"`
	IdentityVerifiedAt   *string    `json:"identityVerifiedAt"`
	IdentityDueAt        *string    `json:"identityDueAt"`
	IdentityRequestedAt  *string    `json:"identityRequestedAt"`
	VogStatus            string     `json:"vogStatus"`
	VogValidUntil        *string    `json:"vogValidUntil"`
	VogRequestedAt       *string    `json:"vogRequestedAt"`
	VogRequestedBy       *uuid.UUID `json:"vogRequestedBy"`
}

func memberRecordOf(e organization.MemberEntry) memberRecord {
	record := memberRecord{
		Status:         e.Status,
		UserID:         e.UserID,
		Email:          e.Email,
		PreferredName:  e.PreferredName,
		GivenNames:     e.GivenNames,
		LastName:       e.LastName,
		Role:           e.Role,
		JobTitle:       e.JobTitle,
		DepartmentID:   e.DepartmentID,
		DepartmentName: e.DepartmentName,
		Phone:          e.Phone,
		Verified:       e.Verified,
		InvitedBy:      e.InvitedBy,

		CanReview:            e.CanReview,
		MemberType:           e.MemberType,
		ExternalOrganisation: e.ExternalOrganisation,
		IdentityStatus:       e.IdentityStatus,
		IdentityVerifiedAt:   optionalTimestamp(e.IdentityVerifiedAt),
		IdentityDueAt:        optionalTimestamp(e.IdentityDueAt),
		IdentityRequestedAt:  optionalTimestamp(e.IdentityRequestedAt),
		VogStatus:            e.VogStatus,
		VogValidUntil:        optionalTimestamp(e.VogValidUntil),
		VogRequestedAt:       optionalTimestamp(e.VogRequestedAt),
		VogRequestedBy:       e.VogRequestedBy,
	}
	if e.ExpiresAt != nil {
		expires := timestamp(*e.ExpiresAt)
		record.ExpiresAt = &expires
	}
	return record
}

// representationRecord is one person the register lists as able to act for the
// organization. Only current representations are kept by the wallet.
type representationRecord struct {
	ID         uuid.UUID `json:"id"`
	Kind       string    `json:"kind"`
	GivenNames string    `json:"givenNames"`
	FamilyName string    `json:"familyName"`
	Authority  string    `json:"authority"`
	Claimed    bool      `json:"claimed"`
	ClaimedAt  *string   `json:"claimedAt"`
	CreatedAt  string    `json:"createdAt"`
}

func representationRecordOf(r wallet.Representation) representationRecord {
	return representationRecord{
		ID: r.ID, Kind: r.Kind, GivenNames: r.GivenNames, FamilyName: r.FamilyName,
		Authority: r.Authority, Claimed: r.Claimed,
		ClaimedAt: optionalTimestamp(r.ClaimedAt), CreatedAt: timestamp(r.CreatedAt),
	}
}

// mandateRecord is one mandate in the register, revoked and expired ones
// included: a revocation is part of who could act for the organization.
type mandateRecord struct {
	ID                  uuid.UUID  `json:"id"`
	Type                string     `json:"type"`
	Status              string     `json:"status"`
	GrantorUserID       *uuid.UUID `json:"grantorUserId"`
	GrantorName         *string    `json:"grantorName"`
	GranteeUserID       uuid.UUID  `json:"granteeUserId"`
	GranteeName         string     `json:"granteeName"`
	Scope               string     `json:"scope"`
	ScopeDepartmentID   *uuid.UUID `json:"scopeDepartmentId"`
	ScopeDepartmentName *string    `json:"scopeDepartmentName"`
	ParentMandateID     *uuid.UUID `json:"parentMandateId"`
	ValidFrom           string     `json:"validFrom"`
	ValidUntil          *string    `json:"validUntil"`
	RevokedAt           *string    `json:"revokedAt"`
	RevokedByUserID     *uuid.UUID `json:"revokedByUserId"`
	RevocationReason    *string    `json:"revocationReason"`
	CreatedAt           string     `json:"createdAt"`
}

func mandateRecordOf(m organization.Mandate) mandateRecord {
	return mandateRecord{
		ID: m.ID, Type: m.Type, Status: m.Status,
		GrantorUserID: m.GrantorUserID, GrantorName: m.GrantorName,
		GranteeUserID: m.GranteeUserID, GranteeName: m.GranteeName,
		Scope: m.Scope, ScopeDepartmentID: m.ScopeDepartmentID, ScopeDepartmentName: m.ScopeDepartmentName,
		ParentMandateID: m.ParentMandateID,
		ValidFrom:       timestamp(m.ValidFrom), ValidUntil: optionalTimestamp(m.ValidUntil),
		RevokedAt: optionalTimestamp(m.RevokedAt), RevokedByUserID: m.RevokedByUserID,
		RevocationReason: m.RevocationReason, CreatedAt: timestamp(m.CreatedAt),
	}
}
