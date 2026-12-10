// Package openid4vpverifier is the client seam to an OpenID4VP verifier (the EUDI
// reference Verifier Endpoint). Our backend is a requestor / orchestrator in
// front of the hosted verifier — it does NOT implement the verifier role or the
// SD-JWT / key-binding cryptography (the verifier does that and performs trust-
// chain verification). It replaces internal/irmarequestor as the disclosure seam.
// See .ai/features/auth-openid4vp.md.
package openid4vpverifier

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"maps"
	"strconv"
	"strings"
	"time"
)

// Presentation status values reported by Status: PENDING until the holder
// completes the presentation, then DONE.
const (
	StatusPending = "PENDING"
	StatusDone    = "DONE"
)

// Claim keys disclosed by the credentials we request (pbdf staging schemes).
const (
	ClaimEmail       = "email"
	ClaimGivenNames  = "firstName"
	ClaimFamilyName  = "lastName"
	ClaimDateOfBirth = "dateOfBirth"
	ClaimNationality = "nationality"
	ClaimPhone       = "mobilenumber"
	// ClaimPhoto is the passport, id-card and residence-permit portrait, base64 (ScopeProofing).
	ClaimPhoto = "photo"
	// ClaimDateOfExpiry is when the document itself expires (ScopeProofing).
	ClaimDateOfExpiry = "dateOfExpiry"
	// ClaimIssuingCountry is the state that issued a passport, id-card or
	// residence permit; a driving licence has ClaimIssuingMemberState.
	ClaimIssuingCountry     = "country"
	ClaimIssuingMemberState = "issuingMemberState"
	// ClaimActiveAuthentication is Yes when the issuer ran the chip-copy check
	// on the document (ScopeProofing).
	ClaimActiveAuthentication = "activeAuthentication"

	// pbdf.gemeente.address claim keys (ScopeProofingAddress).
	ClaimAddressStreet      = "street"
	ClaimAddressHouseNumber = "houseNumber"
	ClaimAddressPostalCode  = "zipcode"
	ClaimAddressCity        = "city"

	// pbdf.gemeente.personalData claim keys (SourcePersonalData).
	ClaimPersonalFirstNames  = "firstnames"
	ClaimPersonalPrefix      = "prefix"
	ClaimPersonalFamilyName  = "familyname"
	ClaimPersonalDateOfBirth = "dateofbirth"
	ClaimPersonalBSN         = "bsn"
	// ClaimPersonalDigidLevel is the DigiD level the personal data was loaded
	// with: Basis, Midden, Substantieel or Hoog.
	ClaimPersonalDigidLevel = "digidlevel"
	// ClaimPersonalNationality is whether the holder is Dutch (yes/no), not a
	// nationality; the credential may leave it out.
	ClaimPersonalNationality = "nationality"

	// pbdf.vog claim keys (#242 §4). Named distinctly from the identity claims
	// above even where the value happens to coincide (ClaimDateOfBirth), because
	// they come from a different credential's own attribute names.
	ClaimVogIssueDate   = "issueDate"
	ClaimVogSurname     = "surname"
	ClaimVogPrefix      = "prefix"
	ClaimVogGivenNames  = "givenNames"
	ClaimVogDateOfBirth = "dateOfBirth"
	// vogAspectClaimPrefix names the credential's per-aspect yes/no attributes
	// (aspect11 .. aspect91). VogAspectClaim builds one from a two-digit code.
	vogAspectClaimPrefix = "aspect"
)

// VogAspectClaim returns the pbdf.vog claim name for a function-aspect code
// (e.g. "11" -> "aspect11"), the credential's own attribute naming.
func VogAspectClaim(code string) string {
	return vogAspectClaimPrefix + code
}

// ErrPending means the holder has not completed the presentation yet. The hosted
// verifier returns a non-2xx for a pending (or unknown/expired) transaction and
// does not distinguish them, so an unknown session also surfaces as ErrPending;
// the frontend's own timeout bounds the wait.
var ErrPending = errors.New("openid4vpverifier: presentation pending")

// Session is a started presentation: the verifier-minted transaction id (kept
// strictly server-side — never handed to the client, which polls via our own
// opaque id) plus the wallet deeplink to render as a QR / universal link.
type Session struct {
	TransactionID string
	WalletLink    string
}

// Presentation is the verified, disclosed claim set, flattened across the
// requested credentials (Claims) and per credential (ByCredential).
type Presentation struct {
	Claims map[string]string
	// ByCredential holds each requested credential's own disclosed claims,
	// keyed by the DCQL credential id (passport, idcard, residencepermit, email,
	// phone, vog, address).
	// Needed because two credentials in one presentation may disclose the same
	// claim name - both the identity credential and pbdf.vog carry a
	// dateOfBirth - and Claims keeps only one of them, in map-iteration order.
	ByCredential map[string]map[string]string
	// IdentityIssuedAt is the `iat` claim of the identity credential's (passport,
	// id-card or residence permit) issuer-signed JWT, the moment the wallet obtained that credential
	// from its issuer, not the physical document's issue date. Used by a
	// freshness check on re-identification (see .ai/features/auth-openid4vp.md and
	// the member-reidentification feature); zero when the presentation carried no
	// identity credential or its `iat` could not be read.
	IdentityIssuedAt time.Time
	// ExpiresAt is, per DCQL credential id, the `exp` claim of that credential's
	// issuer-signed JWT; a credential that carries none is absent from the map.
	ExpiresAt map[string]time.Time
	// vcts names Document's credential; zero (a hand-built value) means
	// defaultCredentialScheme's.
	vcts vcts
}

// identityCredentialIDs are the credentials an identity disclosure draws on.
var identityCredentialIDs = []string{credIDPassport, credIDIDCard, credIDResidencePermit, credIDEmail, credIDPhone}

// IdentityClaims returns the claims the identity credentials disclosed
// (passport, id-card or residence permit, email, phone) and VogClaims those of the pbdf.vog
// credential, kept apart so a combined presentation (ScopeIdentityVog) cannot
// let one credential's dateOfBirth overwrite the other's. A Presentation
// carrying no per-credential detail (ByCredential empty - a fake, or a
// hand-built value) falls back to the flattened Claims.
func (p Presentation) IdentityClaims() map[string]string {
	return p.claimsOf(identityCredentialIDs...)
}

// IdentityDocument is the passport, id-card or residence permit a presentation
// disclosed.
type IdentityDocument struct {
	// Credential is the credential's vct (e.g. pbdf-staging.pbdf.passport).
	Credential string
	Claims     map[string]string
}

// Document returns the passport, id-card or residence permit the presentation
// disclosed, in that order of preference; false when it carried none.
func (p Presentation) Document() (IdentityDocument, bool) {
	v := p.vcts
	if v == (vcts{}) {
		v = vctsFor(defaultCredentialScheme)
	}
	for _, c := range [...]struct{ id, vct string }{
		{credIDPassport, v.passport}, {credIDIDCard, v.idCard}, {credIDResidencePermit, v.residencePermit}, {credIDDrivingLicence, v.drivingLicence},
	} {
		if claims, ok := p.ByCredential[c.id]; ok {
			return IdentityDocument{Credential: c.vct, Claims: claims}, true
		}
	}
	return IdentityDocument{}, false
}

// RegisteredAddress returns the claims of the registered address
// (ScopeProofingAddress); false when the wallet left it out.
func (p Presentation) RegisteredAddress() (map[string]string, bool) {
	claims, ok := p.ByCredential[credIDAddress]
	return claims, ok
}

// PersonalData returns the registered personal data (SourcePersonalData) as an
// IdentityDocument, though it is none; false when the wallet left it out.
func (p Presentation) PersonalData() (IdentityDocument, bool) {
	claims, ok := p.ByCredential[credIDPersonalData]
	if !ok {
		return IdentityDocument{}, false
	}
	return IdentityDocument{Credential: personalDataVCT, Claims: claims}, true
}

// VogClaims returns the pbdf.vog credential's disclosed claims; see IdentityClaims.
func (p Presentation) VogClaims() map[string]string {
	return p.claimsOf(credIDVog)
}

// QueryClaims returns the claims disclosed for a StartQuery presentation (the
// single credential under QueryCredentialID); see IdentityClaims.
func (p Presentation) QueryClaims() map[string]string {
	return p.claimsOf(QueryCredentialID)
}

// QueryExpiresAt returns the issuer-set expiry of the StartQuery credential, zero
// when the credential carries no `exp`.
func (p Presentation) QueryExpiresAt() time.Time {
	return p.ExpiresAt[QueryCredentialID]
}

func (p Presentation) claimsOf(ids ...string) map[string]string {
	if len(p.ByCredential) == 0 {
		return p.Claims
	}
	out := map[string]string{}
	for _, id := range ids {
		maps.Copy(out, p.ByCredential[id])
	}
	return out
}

// vpTokenResponse is the verifier's disclosed payload: credential id -> SD-JWT VCs.
type vpTokenResponse struct {
	VPToken map[string][]string `json:"vp_token"`
}

// parseDisclosures flattens the SD-JWT VC disclosures across all credentials into
// a claim map. It decodes disclosures only — signature / KB-JWT / trust-chain
// verification is the verifier's responsibility (see the package doc).
func parseDisclosures(vp map[string][]string) map[string]string {
	claims := map[string]string{}
	for _, tokens := range vp {
		for _, tok := range tokens {
			maps.Copy(claims, disclosuresOf(tok))
		}
	}
	return claims
}

// parseDisclosuresByCredential is parseDisclosures kept per credential id
// (Presentation.ByCredential).
func parseDisclosuresByCredential(vp map[string][]string) map[string]map[string]string {
	out := make(map[string]map[string]string, len(vp))
	for id, tokens := range vp {
		claims := map[string]string{}
		for _, tok := range tokens {
			maps.Copy(claims, disclosuresOf(tok))
		}
		out[id] = claims
	}
	return out
}

// disclosuresOf decodes the SD-JWT VC compact form: segments joined by '~', the
// first being the issuer-signed JWT and the last the key-binding JWT (or an empty
// trailer). Each middle segment is base64url(JSON [salt, claimName, claimValue]).
func disclosuresOf(sdjwt string) map[string]string {
	out := map[string]string{}
	parts := strings.Split(sdjwt, "~")
	if len(parts) <= 2 {
		return out
	}
	for _, d := range parts[1 : len(parts)-1] {
		if d == "" {
			continue
		}
		raw, err := base64.RawURLEncoding.DecodeString(d)
		if err != nil {
			continue
		}
		var arr []any
		if err := json.Unmarshal(raw, &arr); err != nil || len(arr) < 3 {
			continue
		}
		name, ok := arr[1].(string)
		if !ok {
			continue
		}
		out[name] = stringify(arr[2])
	}
	return out
}

// identityIssuedAt returns the `iat` of the identity credential (passport,
// id-card, residence permit or driving licence, whichever is present) in vp,
// zero when none is present or its `iat` could not be read.
func identityIssuedAt(vp map[string][]string) time.Time {
	for _, id := range [...]string{credIDPassport, credIDIDCard, credIDResidencePermit, credIDDrivingLicence} {
		tokens := vp[id]
		if len(tokens) == 0 {
			continue
		}
		if t, ok := issuerIssuedAt(tokens[0]); ok {
			return t
		}
	}
	return time.Time{}
}

// expiresAtByCredential reads each credential's issuer-set `exp` (first token per
// credential id), leaving out credentials that carry none.
func expiresAtByCredential(vp map[string][]string) map[string]time.Time {
	out := map[string]time.Time{}
	for id, tokens := range vp {
		if len(tokens) == 0 {
			continue
		}
		if t, ok := issuerExpiresAt(tokens[0]); ok {
			out[id] = t
		}
	}
	return out
}

// issuerIssuedAt reads the `iat` claim from an SD-JWT VC's issuer-signed JWT (the
// first `~`-separated segment: header.payload.signature). This is the moment the
// wallet obtained the credential from its issuer — a registered top-level claim
// carried on every presentation — not the physical document's own issue date.
// Decoding the payload here is not signature verification (the hosted verifier
// already did that; see the package doc); it only reads an already-trusted claim.
func issuerIssuedAt(sdjwt string) (time.Time, bool) {
	payload, ok := issuerPayload(sdjwt)
	if !ok || payload.IssuedAt <= 0 {
		return time.Time{}, false
	}
	return time.Unix(payload.IssuedAt, 0).UTC(), true
}

// issuerExpiresAt reads the `exp` claim the same way issuerIssuedAt reads `iat`.
func issuerExpiresAt(sdjwt string) (time.Time, bool) {
	payload, ok := issuerPayload(sdjwt)
	if !ok || payload.ExpiresAt <= 0 {
		return time.Time{}, false
	}
	return time.Unix(payload.ExpiresAt, 0).UTC(), true
}

// issuerTimes are the registered time claims of an issuer-signed JWT.
type issuerTimes struct {
	IssuedAt  int64 `json:"iat"`
	ExpiresAt int64 `json:"exp"`
}

func issuerPayload(sdjwt string) (issuerTimes, bool) {
	jwt := sdjwt
	if before, _, ok := strings.Cut(sdjwt, "~"); ok {
		jwt = before
	}
	segments := strings.Split(jwt, ".")
	if len(segments) < 2 {
		return issuerTimes{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(segments[1])
	if err != nil {
		return issuerTimes{}, false
	}
	var payload issuerTimes
	if err := json.Unmarshal(raw, &payload); err != nil {
		return issuerTimes{}, false
	}
	return payload, true
}

func stringify(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}
