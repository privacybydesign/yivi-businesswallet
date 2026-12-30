// Package wallet registers and manages business wallets. An organization IS a
// business wallet: registration creates the organization (with KVK identity, a
// QERDS digital address and the owner) from a KVK attestation, and this slice
// also manages the mandate list and the wallet's lifecycle status. It orchestrates
// the registry provider seam (internal/registryprovider), the organization and
// qerds slices, and auth. See .ai/features/wallet-bootstrap.md.
package wallet

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/registryprovider"
)

var (
	// ErrAlreadyRegistered means a wallet already exists for the KVK number.
	ErrAlreadyRegistered = errors.New("wallet: this company already has a business wallet")
	// ErrSlugTaken means the chosen slug is already in use.
	ErrSlugTaken = errors.New("wallet: slug already taken")
	// ErrNotRepresentative means KVK does not list the requester as a representative.
	ErrNotRepresentative = errors.New("wallet: requester is not a listed representative")
	// ErrUnknownKVK means the KVK number is not in the register at all.
	ErrUnknownKVK = errors.New("wallet: kvk number not found in the register")
	// ErrCompanyNameRequired means the register supplies no company name and the
	// requester stated none.
	ErrCompanyNameRequired = errors.New("wallet: a company name is required")
	// ErrEBWOIDMismatch means the EBWOID names another company than the register.
	ErrEBWOIDMismatch = errors.New("wallet: owner identification data does not match the register")

	ErrRepresentationNotFound = errors.New("wallet: representation not found")
	// ErrRepresentationClaimed means the row is taken, or the claimant already holds one here.
	ErrRepresentationClaimed = errors.New("wallet: representation already claimed")
	// ErrIdentityNotVerified means the claimant's membership has no verified identity.
	ErrIdentityNotVerified = errors.New("wallet: claimant identity not verified")
	// ErrRepresentationMismatch means the claimant's verified name or birth date is not the row's.
	ErrRepresentationMismatch = errors.New("wallet: claimant does not match the representation")
)

// Requester is the natural person opening a wallet, identified by their disclosed
// PID (verified name + date of birth). KVK matches it against the company's
// authorised representatives. DateOfBirth is "2006-01-02" and may be empty when
// the caller has no verified birth date (the logged-in "register another company"
// path carries only the stored name), in which case KVK matches on name alone.
type Requester struct {
	GivenNames  string
	FamilyName  string
	DateOfBirth string
	// Disclosed marks a fresh wallet disclosure, which identifies the first owner.
	Disclosed bool
	// CompanyName is the company name the requester states, for a register that
	// supplies none (registryprovider.DeclaredRegistry).
	CompanyName string
}

// Representation is one authorised representative from the KVK attestation — the
// legal mandate list (Art 5(1)(j), Art 6(2)). It is claimed when a person proves
// they are that representative (OpenID4VP), which grants them a membership.
type Representation struct {
	ID         uuid.UUID  `json:"id"`
	Kind       string     `json:"kind"`
	GivenNames string     `json:"givenNames"`
	FamilyName string     `json:"familyName"`
	Authority  string     `json:"authority"`
	Claimed    bool       `json:"claimed"`
	ClaimedAt  *time.Time `json:"claimedAt,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// Registration is what RegisterOrganization writes: the org (under OrgID, the id
// its holder engine already stores the EBWOID under), its first owner and the
// register's attestation, with the identity taken from the EBWOID.
type Registration struct {
	OrgID             uuid.UUID
	RequestorUserID   uuid.UUID
	Requester         Requester
	Slug              string
	DigitalAddress    string
	KVKContactAddress string
	Attestation       registryprovider.RegistrationAttestation
	EBWOID            registryprovider.HeldEBWOID
}

// RegistrationResult is the outcome of registering a wallet: the created
// organization plus the requester's own representation (so the UI can show, e.g.,
// "you are registered as a beperkt volmacht").
type RegistrationResult struct {
	Organization            organization.Organization
	RepresentationKind      string
	RepresentationAuthority string
}
