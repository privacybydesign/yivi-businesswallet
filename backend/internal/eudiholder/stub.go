package eudiholder

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/privacybydesign/irmago/eudi/openid4vp"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/openid4vciissuer"
)

const stubRefBytes = 16

// stubReceivedVCT is the placeholder credential type the stub records for a
// redeemed offer — the stub does not run a real OpenID4VCI flow, so there is no
// issuer-supplied vct to read.
const stubReceivedVCT = "eaa.received.stub"

// stubIssuer is the issuer the stub writes into every payload it synthesises.
const stubIssuer = "stub-issuer"

// stubReceivedPayload is a synthetic verified SD-JWT payload the stub attaches to
// a redeemed credential so the held-credential detail view has attributes to show
// in local dev / CI (the real receive flow supplies the issuer's payload). It
// carries a couple of demo attributes plus the registered claims Claims strips.
const stubReceivedPayload = `{"vct":"eaa.received.stub","iss":"stub-issuer","company_name":"Demo Supplier B.V.","kvk_number":"12345678","approval_status":"approved"}`

// stubReceivedLifetime is how long the stub's synthesised credential stays valid —
// one year, the same default the reference issuer mints with — so a credential
// received in local dev / CI carries an exp claim like a real one does and the held
// view has an expiry to show.
const stubReceivedLifetime = 365 * 24 * time.Hour

// StubHolder is an in-process, in-memory holder engine for local dev / CI
// (ATTESTATION_HOLDER=stub, the default). It keeps credentials in a map keyed by
// org so the store/index/delete loop runs offline without irmago or Postgres. It
// is the holder equivalent of openid4vciissuer.StubIssuer. Selected by config,
// never code.
type StubHolder struct {
	mu    sync.Mutex
	creds map[uuid.UUID]map[string]Credential
	// displays keeps, per org and ref, the display name and issuer a stub offer
	// carried: the stand-in for the type metadata a real issuer publishes.
	displays map[uuid.UUID]map[string]HeldDisplay
}

func NewStubHolder() *StubHolder {
	return &StubHolder{
		creds:    make(map[uuid.UUID]map[string]Credential),
		displays: make(map[uuid.UUID]map[string]HeldDisplay),
	}
}

func (*StubHolder) Ping(context.Context) error { return nil }

func (h *StubHolder) Store(_ context.Context, orgID uuid.UUID, cred Credential) (string, error) {
	ref, err := randomRef()
	if err != nil {
		return "", err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.creds[orgID] == nil {
		h.creds[orgID] = make(map[string]Credential)
	}
	h.creds[orgID][ref] = cred
	return ref, nil
}

// Redeem synthesises a stored credential instead of running a real OpenID4VCI
// flow, so the QERDS receive → held-index loop runs offline under the stub
// (dev/CI default). An offer from openid4vciissuer.StubIssuer carries the type
// and claims that were issued, and those are what is held; any other offer
// gets the synthetic placeholder. offerURI is also the stable dedup hash. It
// mirrors the engine contract: on return the credential is "held" and the ref
// can be indexed.
func (h *StubHolder) Redeem(ctx context.Context, orgID uuid.UUID, offerURI string) (Redeemed, error) {
	issuedAt := time.Now()
	expiresAt := issuedAt.Add(stubReceivedLifetime)
	vct, issuer, payload := stubReceivedVCT, offerURI, []byte(stubReceivedPayload)
	offered, ok := openid4vciissuer.StubOfferContent(offerURI)
	if ok {
		offered.Claims["vct"] = offered.VCT
		offered.Claims["iss"] = stubIssuer
		encoded, err := json.Marshal(offered.Claims)
		if err != nil {
			return Redeemed{}, fmt.Errorf("eudiholder: stub payload: %w", err)
		}
		vct, payload = offered.VCT, encoded
		if offered.IssuerName != "" {
			issuer = offered.IssuerName
		}
	}
	cred := Credential{
		VCT:              vct,
		IssuerURL:        issuer,
		CredentialIssuer: issuer,
		Hash:             offerURI,
		ProcessedPayload: payload,
		IssuedAt:         issuedAt,
		ExpiresAt:        &expiresAt,
	}
	ref, err := h.Store(ctx, orgID, cred)
	if err != nil {
		return Redeemed{}, err
	}
	openid4vciissuer.MarkStubRedeemed(offerURI)
	if ok {
		h.mu.Lock()
		if h.displays[orgID] == nil {
			h.displays[orgID] = make(map[string]HeldDisplay)
		}
		h.displays[orgID][ref] = HeldDisplay{DisplayName: offered.DisplayName, IssuerName: offered.IssuerName}
		h.mu.Unlock()
	}
	return Redeemed{Ref: ref, VCT: cred.VCT, Issuer: cred.CredentialIssuer}, nil
}

// Raw returns the stored credential's raw token. The stub's Redeem synthesises a
// credential with no token, so a redeemed ref reports ErrCredentialNotFound here
// while Claims still answers from the processed payload.
func (h *StubHolder) Raw(_ context.Context, orgID uuid.UUID, ref string) ([]byte, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	cred, ok := h.creds[orgID][ref]
	if !ok || len(cred.RawToken) == 0 {
		return nil, ErrCredentialNotFound
	}
	return cred.RawToken, nil
}

// Claims decodes the stored credential's processed payload into its disclosed
// attributes, resolving by ref then falling back to vct — but only when the vct
// names exactly one held credential, mirroring the engine (see
// Engine.batchByUniqueVCT). An unknown org/ref/vct, or a vct the org holds several
// credentials of, yields an empty map (matches the engine contract, so the
// held-detail flow behaves the same under stub and irmago).
// The stub records no credential-level display metadata, so lang is accepted for
// interface parity but ignored (DisplayName / LogoURI stay empty and the caller
// falls back to the VCT-derived name and shows no logo).
func (h *StubHolder) Claims(_ context.Context, orgID uuid.UUID, ref, vct, _ string) (HeldCredential, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	found, ok := h.creds[orgID][ref]
	if !ok && vct != "" {
		matches := 0
		for r, cred := range h.creds[orgID] {
			if cred.VCT == vct {
				matches++
				found, ref = cred, r
			}
		}
		ok = matches == 1
	}
	if !ok {
		return HeldCredential{Attributes: []HeldAttribute{}}, nil
	}
	attributes, err := assembleAttributes(found.ProcessedPayload, nil, nil)
	if err != nil {
		return HeldCredential{}, err
	}
	// Only a stub offer's display is recorded; for anything else the names stay
	// empty and the caller falls back to the VCT and the issuer identifier.
	display := h.displays[orgID][ref]
	return HeldCredential{Attributes: attributes, DisplayName: display.DisplayName, IssuerName: display.IssuerName}, nil
}

// Displays returns an entry per held vct. The stub has no type metadata: a
// credential redeemed from a stub offer gets the display name and issuer that
// offer carried, anything else empty display metadata, so its row falls back to
// its VCT-derived name; no row has a logo (matches the engine contract shape).
func (h *StubHolder) Displays(_ context.Context, orgID uuid.UUID, _ string) (map[string]HeldDisplay, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	displays := make(map[string]HeldDisplay)
	for ref, cred := range h.creds[orgID] {
		if cred.VCT != "" {
			displays[cred.VCT] = h.displays[orgID][ref]
		}
	}
	return displays, nil
}

// Validities returns each stored credential's expiry keyed by its ref. The stub
// runs no Token Status List check, so no credential is ever reported revoked (the
// engine reports the last bit it stored; the stub stores none).
func (h *StubHolder) Validities(_ context.Context, orgID uuid.UUID) (map[string]HeldValidity, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	validities := make(map[string]HeldValidity, len(h.creds[orgID]))
	for ref, cred := range h.creds[orgID] {
		issuedAt := cred.IssuedAt
		validities[ref] = HeldValidity{ExpiresAt: cred.ExpiresAt, IssuedAt: &issuedAt, Format: stubFormat}
	}
	return validities, nil
}

// stubFormat is the format the stub reports: every credential it holds is an
// SD-JWT VC, like the engine's.
const stubFormat = "dc+sd-jwt"

// RefreshStatuses is a no-op: the stub holds no status references, so there is
// nothing to re-check and nothing changes.
func (h *StubHolder) RefreshStatuses(context.Context, uuid.UUID) (int, error) {
	return 0, nil
}

// RefreshStatus is a no-op, as RefreshStatuses is.
func (h *StubHolder) RefreshStatus(context.Context, uuid.UUID, string) (int, error) {
	return 0, nil
}

// Payload is nil: the stub synthesises held credentials and keeps no signed form.
func (h *StubHolder) Payload(context.Context, uuid.UUID, string) (map[string]any, error) {
	return nil, nil
}

// Delete removes the credential; an absent ref is a no-op (matches the engine
// contract, so the held-delete flow behaves the same under stub and irmago).
func (h *StubHolder) Delete(_ context.Context, orgID uuid.UUID, ref string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.creds[orgID], ref)
	delete(h.displays[orgID], ref)
	return nil
}

// DropOrganization forgets everything the org holds.
func (h *StubHolder) DropOrganization(_ context.Context, orgID uuid.UUID) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.creds, orgID)
	delete(h.displays, orgID)
	return nil
}

// stubPresentationToken is the placeholder the stub returns per requested
// credential: it runs no DCQL match and signs nothing, so the token only proves
// the inbound flow reached the holder seam in dev / CI.
const stubPresentationToken = "stub-presentation"

// Present returns a canned vp_token with one placeholder entry per DCQL
// credential query, so the inbound OpenID4VP flow completes offline. The real
// DCQL match, disclosure selection and KB-JWT signing are the engine's (#112);
// nonce and audience are accepted for interface parity only.
func (h *StubHolder) Present(_ context.Context, _ uuid.UUID, dcqlQuery []byte, _, _ string) (Presentation, error) {
	ids, err := dcqlCredentialIDs(dcqlQuery)
	if err != nil {
		return Presentation{}, err
	}
	token := make(openid4vp.VpToken, len(ids))
	for _, id := range ids {
		token[id] = []string{stubPresentationToken}
	}
	return Presentation{VPToken: token}, nil
}

func (h *StubHolder) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.creds = make(map[uuid.UUID]map[string]Credential)
	return nil
}

func randomRef() (string, error) {
	b := make([]byte, stubRefBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("eudiholder: stub ref: %w", err)
	}
	return hex.EncodeToString(b), nil
}
