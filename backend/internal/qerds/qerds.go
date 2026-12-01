// Package qerds is the domain slice for Qualified Electronic Registered Delivery
// Service communications (COM(2025) 838 Art 5(1)(i),(m),(n); eIDAS Art 43-44).
// It orchestrates persistence (messages, evidence, addresses), an external
// provider seam (internal/qerdsprovider) and auditing behind an org-scoped API.
// See .ai/features/qerds.md.
package qerds

import (
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
)

var (
	ErrMessageNotFound    = errors.New("qerds: message not found")
	ErrAttachmentNotFound = errors.New("qerds: attachment not found")
	ErrNoSenderAddress    = errors.New("qerds: organization has no default digital address")
	ErrAddressNotFound    = errors.New("qerds: digital address not found")
	ErrAddressTaken       = errors.New("qerds: digital address already taken")
	ErrSenderNotOwned     = errors.New("qerds: sender address not owned by organization")

	// ErrAddressIsDefault and ErrAddressLastRemaining guard DeleteAddress: every
	// organization needs at least one address, and that address must be the
	// default sendMessage falls back to (see DefaultAddress), so neither the
	// current default nor an organization's only remaining address can be
	// deleted. A lone address is always the default too, but the checks are
	// kept distinct so each fails with a message matching what the caller sees.
	ErrAddressIsDefault     = errors.New("qerds: cannot delete the organization's default digital address")
	ErrAddressLastRemaining = errors.New("qerds: cannot delete an organization's only digital address")
	// ErrAddressRegistered guards the ebcore address: it is the company's own
	// registered number, so the org keeps it.
	ErrAddressRegistered = errors.New("qerds: cannot delete the organization's registered (ebcore) address")
	// ErrSenderNotRegistered and ErrDefaultRegistered hold an org with an
	// ebcore address to it, as WE BUILD's CS-15 does (§6.3): it sends from
	// that id alone, so it stays the default.
	ErrSenderNotRegistered = errors.New("qerds: an organization with a registered (ebcore) address sends from it alone")
	ErrDefaultRegistered   = errors.New("qerds: the registered (ebcore) address stays the default")

	ErrAddressOutsideNamespace = errors.New("qerds: address is outside the organization namespace")

	ErrContactNotFound     = errors.New("qerds: contact not found")
	ErrContactAddressTaken = errors.New("qerds: contact address already saved")
)

// Contact is a saved recipient in an organization's address book — the interim
// stand-in for the European Digital Directory (name -> digital address).
type Contact struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organizationId"`
	Name           string    `json:"name"`
	Address        string    `json:"address"`
	// Optional structured organisation data, so an attestation issued to this
	// recipient can copy the org's real details into the credential.
	LegalName *string   `json:"legalName,omitempty"`
	KVKNumber *string   `json:"kvkNumber,omitempty"`
	EUID      *string   `json:"euid,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Message is a QERDS communication owned by an organization.
type Message struct {
	ID                     uuid.UUID  `json:"id"`
	OrganizationID         uuid.UUID  `json:"organizationId"`
	Direction              string     `json:"direction"`
	SenderAddress          string     `json:"senderAddress"`
	RecipientAddress       string     `json:"recipientAddress"`
	Subject                string     `json:"subject"`
	Body                   string     `json:"body"`
	ProviderRef            string     `json:"providerRef,omitempty"`
	Status                 string     `json:"status"`
	SubmittedAt            *time.Time `json:"submittedAt,omitempty"`
	DeliveredAt            *time.Time `json:"deliveredAt,omitempty"`
	QualifiedTimestampSend *time.Time `json:"qualifiedTimestampSend,omitempty"`
	CreatedAt              time.Time  `json:"createdAt"`
	UpdatedAt              time.Time  `json:"updatedAt"`
	// Offer is set when Body carries a credential-offer envelope recognised
	// elsewhere in the system (internal/attestation) — the parsed summary the
	// console renders in place of raw envelope JSON. Populated by
	// Handler.annotateOffer, never by the store: qerds itself does not know what
	// a credential offer is. Body is redacted in that case (see
	// CredentialOfferAnnotation) — nil on every message this deployment has not
	// wired an offer lookup for, or whose body is not one.
	Offer *CredentialOfferAnnotation `json:"offer,omitempty"`
}

// CredentialOfferAnnotation is qerds's view of a message whose body carries a
// credential offer recognised by internal/attestation: enough for the API to
// name it and link through to a decision, without qerds knowing the envelope's
// shape (see Handler.SetOfferLookup).
type CredentialOfferAnnotation struct {
	SenderOrgName  string `json:"senderOrgName"`
	CredentialName string `json:"credentialName"`
	Message        string `json:"message"`
	// OfferID and Status are set only once a credential_offers row backs this
	// message — absent while the inbound consumer has not run yet, or when the
	// sender was not trusted to have an offer queued at all (see
	// attestation.TrustedOfferSenders). A card with no OfferID has nothing to
	// link to.
	OfferID *uuid.UUID `json:"offerId,omitempty"`
	Status  string     `json:"status,omitempty"`
}

// Evidence is an append-only ERDS evidence record backing the Art 5(1)(n)
// "access, store and verify" dashboard.
type Evidence struct {
	ID                 uuid.UUID `json:"id"`
	MessageID          uuid.UUID `json:"messageId"`
	Type               string    `json:"type"`
	ProviderRef        string    `json:"providerRef"`
	QualifiedTimestamp time.Time `json:"qualifiedTimestamp"`
	Raw                []byte    `json:"raw"`
	CreatedAt          time.Time `json:"createdAt"`
}

// Attachment is a message payload's metadata. The bytes are content-opaque and
// fetched separately (download endpoint), never inlined in list/detail JSON:
// payloads are large and possibly E2E-encrypted. content_hash + size_bytes are
// the integrity metadata the ERDS store keeps.
type Attachment struct {
	ID          uuid.UUID `json:"id"`
	MessageID   uuid.UUID `json:"messageId"`
	Filename    string    `json:"filename"`
	ContentType string    `json:"contentType"`
	ContentHash string    `json:"contentHash"`
	SizeBytes   int64     `json:"sizeBytes"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Address is an organization's QERDS unique digital address (Art 6(1)(j)).
type Address struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organizationId"`
	Address        string    `json:"address"`
	IsDefault      bool      `json:"isDefault"`
	ProviderRef    string    `json:"providerRef,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
	// Registered is the org's ebcore address (IsEbcoreAddress), which it keeps.
	Registered bool `json:"registered"`
	// CanSend is whether the org may send from it: any address, or only the
	// registered one when it holds one (withSenders). The wallet shows this,
	// never its own reading.
	CanSend bool `json:"canSend"`
}

// withSenders marks which of an org's addresses it may send from: every one,
// or the registered ebcore address alone when it holds one, as WE BUILD's
// CS-15 (§6.3) allows no other id.
func withSenders(addresses []Address) []Address {
	for i := range addresses {
		addresses[i].Registered = IsEbcoreAddress(addresses[i].Address)
	}
	registered := slices.ContainsFunc(addresses, func(a Address) bool { return a.Registered })
	for i := range addresses {
		addresses[i].CanSend = !registered || addresses[i].Registered
	}
	return addresses
}

// MessageWithEvidence is a message plus its attachment metadata and full
// evidence chain, for the detail view.
type MessageWithEvidence struct {
	Message
	Attachments []Attachment `json:"attachments"`
	Evidence    []Evidence   `json:"evidence"`
}
