// Package eudiholder is the organization-facing EUDI holder-wallet engine seam
// (the "store, select" side of the wallet, Art 5(1)(a)). It is the holder
// counterpart to internal/openid4vciissuer (the issue side): where the issuer
// seam orchestrates a hosted issuer, this seam owns the credential store the
// organization holds credentials in.
//
// The concrete engine is chosen by config, never code — mirroring the
// issuer/verifier/QERDS seams:
//
//   - StubHolder: an in-process, in-memory engine for local dev / CI
//     (ATTESTATION_HOLDER=stub, the default). No persistence, no irmago.
//   - Engine: the irmago EUDI holder engine backed by PostgreSQL
//     (ATTESTATION_HOLDER=irmago). Each organization gets its own isolated
//     Postgres schema (irmago's holder models carry no tenant column, so
//     isolation is per-schema, not per-row). See .ai/features/attestations.md §6.5.
//
// The credential material (the raw SD-JWT VC) lives in the holder engine; the
// attestation slice keeps only a thin, org-scoped index row (held_attestations)
// pointing at it via the engine's credential-instance id.
package eudiholder

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrNotConfigured is returned by operations that require the real engine when
// the stub is selected and the operation has no meaningful in-memory behaviour.
var ErrNotConfigured = errors.New("eudiholder: engine not configured")

// ErrOfferUsed means the issuer refused the offer's pre-authorized code: it was
// already used or has expired, so no retry can redeem the offer.
var (
	ErrOfferUsed = errors.New("eudiholder: the issuer no longer accepts this offer")
	// ErrCredentialNotFound is returned when the engine holds no credential material
	// under a ref.
	ErrCredentialNotFound = errors.New("eudiholder: credential not found")
)

// Holder is the per-organization holder-wallet engine seam. Accept the
// interface; the concrete engine (stub or irmago-backed) is injected at boot.
type Holder interface {
	// Ping verifies the holder subsystem is usable at boot. For the irmago
	// engine it proves the whole path (schema creation + Postgres connect +
	// AutoMigrate) against a reserved probe schema; failure is fatal at startup,
	// mirroring the issuer/verifier probes.
	Ping(ctx context.Context) error

	// Store persists a received credential in the organization's holder engine
	// and returns the engine credential-instance id, which the caller records as
	// held_attestations.credential_ref. Used by the receive flows (§9.5) and the
	// dev seed.
	Store(ctx context.Context, orgID uuid.UUID, cred Credential) (string, error)

	// Redeem runs the OpenID4VCI holder flow for offerURI — an
	// openid-credential-offer:// deeplink using the pre-authorized-code grant —
	// against the sending org's issuer, verifies and stores the received
	// credential in this org's holder engine, and returns the fields the caller
	// indexes in held_attestations. This is the receive counterpart to the issue
	// side: it is how an OpenID4VCI offer delivered over QERDS (§9.5,
	// .ai/features/oid4vci-over-qerds.md) becomes a held credential.
	Redeem(ctx context.Context, orgID uuid.UUID, offerURI string) (Redeemed, error)

	// Delete removes a credential instance from the organization's holder engine.
	// Deleting an absent ref is a no-op: the held_attestations index is the source
	// of truth for the audit trail (it soft-deletes), while the engine holds the
	// live credential material.
	Delete(ctx context.Context, orgID uuid.UUID, ref string) error

	// Claims returns the disclosed attributes of a held credential as a
	// display-ordered, labelled list: each attribute's value comes from the verified
	// SD-JWT payload (stripped of the registered protocol claims iss, vct, cnf, the
	// SD digests) and its label from the credential's stored issuer metadata. It
	// resolves the credential by ref (the engine instance id) when that resolves,
	// else falls back to vct — but only when the org holds exactly one credential of
	// that type, since the vct cannot otherwise say which of them was asked for. An
	// unresolvable ref+vct yields an empty slice, not an error: the held_attestations
	// index owns existence (a caller resolves the row first), while the engine holds
	// the claims. lang is the request's active language (a BCP-47 tag); the credential
	// title, attribute labels and issuer name are resolved in it. Used by the
	// held-credential detail view (Art 5(1)(a) "store, select").
	Claims(ctx context.Context, orgID uuid.UUID, ref, vct, lang string) (HeldCredential, error)

	// Displays resolves, for every credential the organization holds, its localized
	// type-metadata title and logo keyed by verifiable-credential type, resolved for
	// lang (the request's active language). It backs the held-list view so each row
	// shows a friendly, localized name and logo without a per-row Claims fetch. An
	// org that holds nothing yields an empty (non-nil) map.
	Displays(ctx context.Context, orgID uuid.UUID, lang string) (map[string]HeldDisplay, error)

	// Raw returns the credential material stored under ref: the SD-JWT VC exactly
	// as its issuer signed it, without the key-binding JWT. The issuer's signature
	// covers those bytes, so a caller that has to keep the credential verifiable —
	// the data-portability export — copies them rather than re-encoding what Claims
	// decoded. Reports ErrCredentialNotFound for a ref the engine does not know;
	// unlike Claims there is no vct fallback, since a credential's bytes are not
	// interchangeable with a sibling's the way a display view is.
	Raw(ctx context.Context, orgID uuid.UUID, ref string) ([]byte, error)

	// Validities resolves, for every credential the organization holds, its expiry
	// and last known revocation state keyed by the engine credential-instance id —
	// the same ref held_attestations.credential_ref carries. It backs the held view's
	// per-credential status without a per-row fetch. Both facts come from what the
	// engine already stored, so no status list is fetched here (see HeldValidity). A
	// ref the engine does not know is absent from the map; an org that holds nothing
	// yields an empty (non-nil) map.
	Validities(ctx context.Context, orgID uuid.UUID) (map[string]HeldValidity, error)

	// Payload returns a held credential's payload exactly as its issuer signed it,
	// every disclosure resolved, so it can be checked against a credential schema.
	// It is nil for a credential the engine holds no signed form of (the stub).
	Payload(ctx context.Context, orgID uuid.UUID, ref string) (map[string]any, error)

	// RefreshStatuses re-reads the Token Status List of every credential the
	// organization holds that carries a status reference and stores what it
	// observed, with the time of the check; Validities reads it back. It reports
	// how many credentials changed status. An unreachable or unverifiable list is
	// skipped, keeping the last known status.
	RefreshStatuses(ctx context.Context, orgID uuid.UUID) (int, error)

	// RefreshStatus is RefreshStatuses for the one credential ref names (the
	// credential-instance id Validities keys on); an unknown ref is a no-op.
	RefreshStatus(ctx context.Context, orgID uuid.UUID, ref string) (int, error)

	// Present builds a vp_token satisfying dcqlQuery from orgID's held credentials,
	// key-bound for audience (the verifier's client_id) and nonce. This is the
	// "present" side of Art 5(1)(a), the seam the inbound OpenID4VP slice
	// (internal/openid4vppresenter) calls once an organization has been selected
	// for an incoming Authorization Request. The irmago engine evaluates the DCQL
	// query over the org's held credentials, selects the requested disclosures and
	// signs the key-binding JWT through the configured holder-key binder (software
	// or WSCA); it returns ErrNoMatchingCredential when a required part of the
	// query cannot be satisfied. The stub returns a canned token.
	Present(ctx context.Context, orgID uuid.UUID, dcqlQuery []byte, nonce, audience string) (Presentation, error)

	// DropOrganization removes everything the holder keeps for an organization,
	// for one whose wallet was never opened: its credentials and, for the irmago
	// engine, its schema, files and cached engine. An unknown org is a no-op.
	DropOrganization(ctx context.Context, orgID uuid.UUID) error

	// Close releases all per-organization engines.
	Close() error
}

// Credential is a credential to persist in the holder engine. The fields mirror
// the parts of irmago's CredentialBatch/IssuedCredentialInstance the engine
// needs; the receive flows (§9.5) populate them from the actual received
// SD-JWT VC, the dev seed synthesises a demo credential.
type Credential struct {
	// VCT is the verifiable-credential type (the vct claim), e.g. "nl.kvk.registration".
	VCT string
	// IssuerURL is the iss claim of the issuer-signed JWT (== credential_issuer).
	IssuerURL string
	// CredentialIssuer is the canonical issuer URL (credential_issuer claim).
	CredentialIssuer string
	// Hash is a deterministic dedup hash over the credential (irmago requires it
	// unique per batch); the caller supplies a stable value.
	Hash string
	// RawToken is the raw SD-JWT VC token (without the key-binding JWT).
	RawToken []byte
	// ProcessedPayload is the JSON-encoded, verified SD-JWT payload.
	ProcessedPayload []byte
	// IssuedAt is the iat claim.
	IssuedAt time.Time
	// ExpiresAt is the exp claim; nil if the credential does not expire.
	ExpiresAt *time.Time
	// Status is the credential's status.status_list claim; nil when it has none.
	Status *StatusReference
}

// StatusReference is a credential's entry in its issuer's Token Status List.
type StatusReference struct {
	URI   string
	Index uint64
}

// Redeemed is the outcome of redeeming a credential offer: the fields the caller
// records in held_attestations. The credential material itself is already stored
// in the org's holder engine by the time Redeem returns.
type Redeemed struct {
	// Ref is the engine credential-instance id → held_attestations.credential_ref.
	Ref string
	// VCT is the verifiable-credential type of the received credential.
	VCT string
	// Issuer is the credential issuer identifier (for the held index / display).
	Issuer string
}
