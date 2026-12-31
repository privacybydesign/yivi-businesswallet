package openid4vpverifier

import (
	"maps"
	"slices"
)

// defaultCredentialScheme is the Yivi scheme whose credentials we request when
// none is configured (EUDI_CREDENTIAL_SCHEME); production uses "pbdf".
const defaultCredentialScheme = "pbdf-staging"

// vcts are the vct values of the credentials we request (SD-JWT VC /
// dc+sd-jwt), each "<scheme>.<issuer>.<credential>".
type vcts struct {
	passport string
	idCard   string
	// residencePermit carries the same claims as the passport and id-card.
	residencePermit string
	// drivingLicence is asked only when a flow accepts driving licences.
	drivingLicence string
	email          string
	phone          string
	// vog is the opt-in member-screening credential (#242 §4): a statement by
	// Stichting Privacy by Design about a VOG PDF it validated at issuance, not a
	// live Justis statement - the org accepts that trade-off knowingly when it
	// turns this method on (ScreeningSettings.AcceptYiviCredential).
	vog string
	// registeredAddress is the home address from the BRP, issued by Gemeente
	// Nijmegen for anyone in the Netherlands. It exists only in the production
	// scheme, so it does not follow the configured one.
	registeredAddress string
	// personalData is the registered (BRP) personal data, issued by Gemeente
	// Nijmegen after a DigiD login, like registeredAddress.
	personalData string
	// query is what a StartQuery presentation asked for; only QueryResult sets it.
	query string
}

// registeredAddressVCT is registeredAddress's vct in every scheme.
const registeredAddressVCT = "pbdf.gemeente.address"

// personalDataVCT is personalData's vct in every scheme.
const personalDataVCT = "pbdf.gemeente.personalData"

func vctsFor(scheme string) vcts {
	if scheme == "" {
		scheme = defaultCredentialScheme
	}
	return vcts{
		passport:          scheme + ".pbdf.passport",
		idCard:            scheme + ".pbdf.idcard",
		residencePermit:   scheme + ".pbdf.residencepermit",
		drivingLicence:    scheme + ".pbdf.drivinglicence",
		email:             scheme + ".sidn-pbdf.email",
		phone:             scheme + ".sidn-pbdf.mobilenumber",
		vog:               scheme + ".pbdf.vog",
		registeredAddress: registeredAddressVCT,
		personalData:      personalDataVCT,
	}
}

const (
	formatSDJWT = "dc+sd-jwt"

	// Credential ids used in the identity query (identityQuery below), reused by
	// verifier.go to pick out the identity credential's issuer `iat` for the
	// re-identification freshness check.
	credIDPassport        = "passport"
	credIDIDCard          = "idcard"
	credIDResidencePermit = "residencepermit"
	credIDDrivingLicence  = "drivinglicence"
	credIDEmail           = "email"
	credIDPhone           = "phone"
	credIDVog             = "vog"
	credIDAddress         = "address"
	credIDPersonalData    = "personaldata"

	// QueryCredentialID is the DCQL credential id StartQuery uses for the one
	// credential a template-built query asks for; Presentation.QueryClaims reads
	// the disclosure back under it.
	QueryCredentialID = "credential"
)

// Query is a single-credential presentation request built at runtime from an
// organisation's verification template (issue #245): the credential type to
// ask for and the claims to disclose, all required.
type Query struct {
	VCT    string
	Claims []string
}

// of returns the type asked for under a credential id, empty for an unknown id.
func (v vcts) of(id string) string {
	return map[string]string{
		credIDPassport:        v.passport,
		credIDIDCard:          v.idCard,
		credIDResidencePermit: v.residencePermit,
		credIDDrivingLicence:  v.drivingLicence,
		credIDEmail:           v.email,
		credIDPhone:           v.phone,
		credIDVog:             v.vog,
		credIDAddress:         v.registeredAddress,
		credIDPersonalData:    v.personalData,
		QueryCredentialID:     v.query,
	}[id]
}

// DCQL types (OpenID4VP Digital Credentials Query Language).
type dcqlQuery struct {
	Credentials    []dcqlCredential    `json:"credentials"`
	CredentialSets []dcqlCredentialSet `json:"credential_sets"`
}

type dcqlCredential struct {
	ID     string      `json:"id"`
	Format string      `json:"format"`
	Meta   dcqlMeta    `json:"meta"`
	Claims []dcqlClaim `json:"claims"`
	// ClaimSets are the claim ids the wallet may disclose, the first set it
	// can satisfy winning; absent is every claim.
	ClaimSets [][]string `json:"claim_sets,omitempty"`
}

type dcqlMeta struct {
	VctValues []string `json:"vct_values"`
}

type dcqlClaim struct {
	ID   string   `json:"id,omitempty"`
	Path []string `json:"path"`
}

type dcqlCredentialSet struct {
	Options [][]string `json:"options"`
	// Required false lets the wallet leave the set out; absent is true.
	Required *bool `json:"required,omitempty"`
}

func claimPaths(names ...string) []dcqlClaim {
	cs := make([]dcqlClaim, len(names))
	for i, n := range names {
		cs[i] = dcqlClaim{Path: []string{n}}
	}
	return cs
}

// Scope selects which credentials a presentation requests.
type Scope int

const (
	// ScopeLogin discloses only the email — enough to identify the account.
	ScopeLogin Scope = iota
	// ScopeIdentity additionally discloses a verified identity (passport,
	// id-card OR residence permit) and phone, for flows that must match a real
	// person (invitation accept, and later the KVK-facing wallet bootstrap).
	ScopeIdentity
	// ScopeVog discloses the pbdf.vog credential (#242 §4), for the opt-in
	// credential-disclosure screening path. Its claim list is dynamic (only the
	// org's required aspect flags), so callers pass it via claims.
	ScopeVog
	// ScopeIdentityVog discloses everything ScopeIdentity does plus the pbdf.vog
	// credential, in one presentation: for a member who has never identified
	// and is asked for a VOG, one scan establishes the identity the VOG is then
	// matched against. Its vog claim list is dynamic like ScopeVog's.
	ScopeIdentityVog
	// ScopeProofing discloses a passport, id-card, residence permit OR driving licence, for the
	// identity proofing Yivi method (internal/proofing): its photo only when the
	// flow keeps it.
	ScopeProofing
	// ScopeProofingAddress is ScopeProofing plus the registered address
	// (pbdf.gemeente.address), for a flow that asks the subject's postal
	// address: what they enter is compared with it.
	ScopeProofingAddress
)

func (v vcts) queryFor(scope Scope, claims []string) dcqlQuery {
	switch scope {
	case ScopeIdentity:
		return v.identityQuery()
	case ScopeVog:
		return v.vogQuery(claims)
	case ScopeIdentityVog:
		return v.identityVogQuery(claims)
	case ScopeProofing:
		return v.proofingRequestQuery(ProofingRequest{Claims: claims})
	case ScopeProofingAddress:
		return v.proofingRequestQuery(ProofingRequest{Claims: claims, Address: true})
	default:
		return v.loginQuery()
	}
}

// customQuery builds the DCQL for a Query: one dc+sd-jwt credential of the given
// vct, all listed claims, in one required credential set.
func customQuery(q Query) dcqlQuery {
	return dcqlQuery{
		Credentials: []dcqlCredential{
			{ID: QueryCredentialID, Format: formatSDJWT, Meta: dcqlMeta{[]string{q.VCT}}, Claims: claimPaths(q.Claims...)},
		},
		CredentialSets: []dcqlCredentialSet{
			{Options: [][]string{{QueryCredentialID}}},
		},
	}
}

// loginQuery discloses only the email address (data minimisation): login just
// needs to identify the account. See §3 of .ai/features/auth-openid4vp.md.
func (v vcts) loginQuery() dcqlQuery {
	return dcqlQuery{
		Credentials: []dcqlCredential{
			{ID: credIDEmail, Format: formatSDJWT, Meta: dcqlMeta{[]string{v.email}}, Claims: claimPaths(ClaimEmail)},
		},
		CredentialSets: []dcqlCredentialSet{
			{Options: [][]string{{credIDEmail}}},
		},
	}
}

// identityQuery discloses a verified identity (passport, id-card OR residence
// permit) plus email and phone, for flows that must match a real person.
func (v vcts) identityQuery() dcqlQuery {
	return dcqlQuery{
		Credentials: []dcqlCredential{
			{ID: credIDPassport, Format: formatSDJWT, Meta: dcqlMeta{[]string{v.passport}}, Claims: claimPaths(ClaimGivenNames, ClaimFamilyName, ClaimDateOfBirth, ClaimNationality)},
			{ID: credIDIDCard, Format: formatSDJWT, Meta: dcqlMeta{[]string{v.idCard}}, Claims: claimPaths(ClaimGivenNames, ClaimFamilyName, ClaimDateOfBirth, ClaimNationality)},
			{ID: credIDResidencePermit, Format: formatSDJWT, Meta: dcqlMeta{[]string{v.residencePermit}}, Claims: claimPaths(ClaimGivenNames, ClaimFamilyName, ClaimDateOfBirth, ClaimNationality)},
			{ID: credIDEmail, Format: formatSDJWT, Meta: dcqlMeta{[]string{v.email}}, Claims: claimPaths(ClaimEmail)},
			{ID: credIDPhone, Format: formatSDJWT, Meta: dcqlMeta{[]string{v.phone}}, Claims: claimPaths(ClaimPhone)},
		},
		CredentialSets: []dcqlCredentialSet{
			{Options: [][]string{{credIDPassport}, {credIDIDCard}, {credIDResidencePermit}}},
			{Options: [][]string{{credIDEmail}}},
			{Options: [][]string{{credIDPhone}}},
		},
	}
}

// vogQuery discloses the pbdf.vog credential's core identity fields plus only
// the aspect claims named - the org's required function-aspect codes, never
// every aspectNN flag the credential carries and never profileCodes as a blob
// (#242 §4's data-minimisation design). aspectClaims are claim names, already
// resolved by the caller (organization.AspectClaimName).
func (v vcts) vogQuery(aspectClaims []string) dcqlQuery {
	return dcqlQuery{
		Credentials:    []dcqlCredential{v.vogCredential(aspectClaims)},
		CredentialSets: []dcqlCredentialSet{{Options: [][]string{{credIDVog}}}},
	}
}

// vogCredential is the pbdf.vog credential entry shared by vogQuery and
// identityVogQuery.
func (v vcts) vogCredential(aspectClaims []string) dcqlCredential {
	claims := append([]string{ClaimVogIssueDate, ClaimVogSurname, ClaimVogPrefix, ClaimVogGivenNames, ClaimVogDateOfBirth}, aspectClaims...)
	return dcqlCredential{ID: credIDVog, Format: formatSDJWT, Meta: dcqlMeta{[]string{v.vog}}, Claims: claimPaths(claims...)}
}

// identityVogQuery is identityQuery plus the pbdf.vog credential as a fourth,
// independently required credential set - so the presentation is only
// complete when the wallet disclosed both the identity and the VOG.
func (v vcts) identityVogQuery(aspectClaims []string) dcqlQuery {
	q := v.identityQuery()
	q.Credentials = append(q.Credentials, v.vogCredential(aspectClaims))
	q.CredentialSets = append(q.CredentialSets, dcqlCredentialSet{Options: [][]string{{credIDVog}}})
	return q
}

// ageClaims are the passport, id-card and residence-permit claims ("Yes"/"No") that answer
// whether the holder is that age or older, by age.
var ageClaims = map[int]string{12: "over12", 16: "over16", 18: "over18", 21: "over21", 65: "over65"}

// AgeClaim is the passport, id-card and residence-permit claim that answers whether the holder
// is age or older; false when the credentials carry none for age.
func AgeClaim(age int) (string, bool) {
	claim, ok := ageClaims[age]
	return claim, ok
}

// AgeClaimAges are the ages AgeClaim answers for, lowest first.
func AgeClaimAges() []int {
	return slices.Sorted(maps.Keys(ageClaims))
}

func isAgeClaim(claim string) bool {
	for _, c := range ageClaims {
		if c == claim {
			return true
		}
	}
	return false
}

// Identity sources a proofing request may ask (ProofingRequest.Sources): the
// document kinds, plus the registered personal data.
const (
	SourcePassport        = "passport"
	SourceIdentityCard    = "identity_card"
	SourceResidencePermit = "residence_permit"
	SourceDrivingLicence  = "drivers_license"
	SourcePersonalData    = "personal_data"
)

// ProofingRequest is an identity proofing disclosure: any one of Sources, the
// flow's accepted documents (empty is a passport, id-card, residence permit
// or driving licence), with the Claims a flow adds to a document (the photo, an age claim)
// and, with Address, the registered address as well. BSN asks the personal
// data's BSN too.
type ProofingRequest struct {
	Sources []string
	Claims  []string
	Address bool
	BSN     bool
}

// defaultProofingSources are what a request naming no source asks.
var defaultProofingSources = []string{SourcePassport, SourceIdentityCard, SourceResidencePermit, SourceDrivingLicence}

// proofingRequestQuery offers the holder each of req's sources as an option of
// one credential set: they share one. A document credential discloses the
// name, nationality, its expiry date (the engine refuses an expired one), its
// issuing country (a flow may restrict it) and date of birth (an age claim replaces it) plus req's
// claims; the personal data its name and date of birth, which ties a
// photographed document to the person, the DigiD level it was loaded with, an
// age claim and whether the holder is Dutch, never a photo or the chip check,
// which it does not have.
func (v vcts) proofingRequestQuery(req ProofingRequest) dcqlQuery {
	sources := req.Sources
	if len(sources) == 0 {
		sources = defaultProofingSources
	}
	names := []string{ClaimGivenNames, ClaimFamilyName, ClaimNationality, ClaimDateOfExpiry}
	if !slices.ContainsFunc(req.Claims, isAgeClaim) {
		names = append(names, ClaimDateOfBirth)
	}
	documentClaims := claimPaths(append(append(slices.Clone(names), ClaimIssuingCountry), req.Claims...)...)
	// A driving licence has no nationality, so asking it would leave the
	// holder unable to share one.
	licenceNames := slices.DeleteFunc(slices.Clone(names), func(c string) bool { return c == ClaimNationality })
	licenceClaims := claimPaths(append(append(licenceNames, ClaimIssuingMemberState), req.Claims...)...)
	personalNames := []string{ClaimPersonalFirstNames, ClaimPersonalPrefix, ClaimPersonalFamilyName, ClaimPersonalDateOfBirth, ClaimPersonalDigidLevel}
	if req.BSN {
		personalNames = append(personalNames, ClaimPersonalBSN)
	}
	personalNames = append(personalNames,
		slices.DeleteFunc(slices.Clone(req.Claims), func(c string) bool { return c == ClaimPhoto || c == ClaimActiveAuthentication })...)

	var q dcqlQuery
	var options [][]string
	add := func(id, vct string, claims []dcqlClaim) {
		q.Credentials = append(q.Credentials, dcqlCredential{ID: id, Format: formatSDJWT, Meta: dcqlMeta{[]string{vct}}, Claims: claims})
		options = append(options, []string{id})
	}
	for _, c := range [...]struct {
		source, id, vct string
		claims          []dcqlClaim
	}{
		{SourcePassport, credIDPassport, v.passport, documentClaims},
		{SourceIdentityCard, credIDIDCard, v.idCard, documentClaims},
		{SourceResidencePermit, credIDResidencePermit, v.residencePermit, documentClaims},
		{SourceDrivingLicence, credIDDrivingLicence, v.drivingLicence, licenceClaims},
	} {
		if slices.Contains(sources, c.source) {
			add(c.id, c.vct, c.claims)
		}
	}
	if slices.Contains(sources, SourcePersonalData) {
		q.Credentials = append(q.Credentials, personalDataCredential(v.personalData, personalNames))
		options = append(options, []string{credIDPersonalData})
	}
	q.CredentialSets = []dcqlCredentialSet{{Options: options}}
	if req.Address {
		q.Credentials = append(q.Credentials, dcqlCredential{
			ID: credIDAddress, Format: formatSDJWT, Meta: dcqlMeta{[]string{v.registeredAddress}},
			Claims: claimPaths(ClaimAddressStreet, ClaimAddressHouseNumber, ClaimAddressPostalCode, ClaimAddressCity),
		})
		q.CredentialSets = append(q.CredentialSets, dcqlCredentialSet{Options: [][]string{{credIDAddress}}})
	}
	return q
}

// personalDataCredential asks the personal data for names and, when the
// holder's credential has it, the optional Dutch nationality: a missing
// claim would otherwise keep the wallet from sharing the credential at all.
func personalDataCredential(vct string, names []string) dcqlCredential {
	claims := make([]dcqlClaim, 0, len(names)+1)
	for _, n := range append(slices.Clone(names), ClaimPersonalNationality) {
		claims = append(claims, dcqlClaim{ID: n, Path: []string{n}})
	}
	return dcqlCredential{
		ID: credIDPersonalData, Format: formatSDJWT, Meta: dcqlMeta{[]string{vct}}, Claims: claims,
		ClaimSets: [][]string{append(slices.Clone(names), ClaimPersonalNationality), names},
	}
}

// SigningRequest is the disclosure that authorises a signature at the wallet's
// own signing service (internal/yivicsc): the holder's name and date of birth
// from any one of Sources, and nothing else.
type SigningRequest struct {
	Sources []string
}

// signingQuery offers the holder each of req's sources as an option of one
// credential set, as proofingRequestQuery does, asking only what names the
// signer: a document's given names, family name and date of birth, or the
// same from the registered personal data.
func (v vcts) signingQuery(req SigningRequest) dcqlQuery {
	documentClaims := claimPaths(ClaimGivenNames, ClaimFamilyName, ClaimDateOfBirth)
	personalClaims := claimPaths(ClaimPersonalFirstNames, ClaimPersonalPrefix, ClaimPersonalFamilyName, ClaimPersonalDateOfBirth)

	var q dcqlQuery
	var options [][]string
	add := func(id, vct string, claims []dcqlClaim) {
		q.Credentials = append(q.Credentials, dcqlCredential{ID: id, Format: formatSDJWT, Meta: dcqlMeta{[]string{vct}}, Claims: claims})
		options = append(options, []string{id})
	}
	for _, c := range [...]struct{ source, id, vct string }{
		{SourcePassport, credIDPassport, v.passport},
		{SourceIdentityCard, credIDIDCard, v.idCard},
		{SourceResidencePermit, credIDResidencePermit, v.residencePermit},
	} {
		if slices.Contains(req.Sources, c.source) {
			add(c.id, c.vct, documentClaims)
		}
	}
	if slices.Contains(req.Sources, SourcePersonalData) {
		add(credIDPersonalData, v.personalData, personalClaims)
	}
	q.CredentialSets = []dcqlCredentialSet{{Options: options}}
	return q
}
