package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/clientip"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/idscan"
)

const (
	envDatabaseURL = "DATABASE_URL"
	// How many connections the API's pool may open. Replicas times this, plus
	// the lock pool and listeners, must stay under the server's max_connections.
	envDatabaseMaxConns     = "DATABASE_MAX_CONNS"
	defaultDatabaseMaxConns = "10"
	// Connections kept apart for locks held across a whole operation, so their
	// holders cannot starve the requests that do the work.
	envDatabaseLockMaxConns     = "DATABASE_LOCK_MAX_CONNS"
	defaultDatabaseLockMaxConns = "5"
	// Longest a single statement may run before Postgres cancels it; 0 is no limit.
	envDatabaseStatementTimeout     = "DATABASE_STATEMENT_TIMEOUT"
	defaultDatabaseStatementTimeout = "30s"
	envLogLevel                     = "LOG_LEVEL"
	envLogFormat                    = "LOG_FORMAT"
	envLogSource                    = "LOG_SOURCE"

	envEudiVerifierURL             = "EUDI_VERIFIER_URL"
	envEudiIssuerChain             = "EUDI_ISSUER_CHAIN"
	envEudiIntendedUseID           = "EUDI_INTENDED_USE_ID"
	envEudiRegistrationCertificate = "EUDI_REGISTRATION_CERTIFICATE"
	envEudiCredentialScheme        = "EUDI_CREDENTIAL_SCHEME"
	envSessionCookieSecure         = "SESSION_COOKIE_SECURE"
	envSessionTTL                  = "SESSION_TTL"
	envSessionPruneEvery           = "SESSION_PRUNE_INTERVAL"
	envPresentationTTL             = "PRESENTATION_SESSION_TTL"
	// Verification sessions (#245): how long an organisation's own check on
	// another business wallet waits for the holder to answer. Separate from
	// envPresentationTTL so tuning the login flow's timeout does not retune this.
	envVerificationSessionTTL = "VERIFICATION_SESSION_TTL"

	// Inbound OpenID4VP (the business wallet as holder/presenter toward an
	// external verifier, #188). The transaction TTL bounds the interactive
	// login → org-picker → present flow; the three flags are dev-only escape
	// hatches that default closed. See .ai/features/openid4vp-inbound.md.
	envOpenID4VPTransactionTTL                   = "OPENID4VP_TRANSACTION_TTL"
	envOpenID4VPPresenterAllowInsecureHTTP       = "OPENID4VP_PRESENTER_ALLOW_INSECURE_HTTP"
	envOpenID4VPPresenterAllowUnverifiedRequests = "OPENID4VP_PRESENTER_ALLOW_UNVERIFIED_REQUEST_OBJECTS"
	envOpenID4VPPresenterAutoPresent             = "OPENID4VP_PRESENTER_AUTO_PRESENT"
	// Extra relying-party CA PEM a signed Authorization Request may chain to,
	// added to irmago's pinned Yivi verifier anchors (the verifier analogue of
	// ATTESTATION_HOLDER_TRUST_CHAIN; the value is the PEM, not a path).
	envOpenID4VPVerifierTrustChain = "OPENID4VP_VERIFIER_TRUST_CHAIN"
	// Org-to-org presentation requests over QERDS (#271): how long one stays
	// open on either side, the CA that certifies each requesting organization
	// (PEM content; unset mints an ephemeral one at boot), and the base URL
	// another wallet reaches this backend's request_uri/response_uri on. See
	// .ai/features/oid4vp-over-qerds.md.
	envOpenID4VPOrgRequestTTL   = "OPENID4VP_ORG_REQUEST_TTL"
	envOpenID4VPRequesterCACert = "OPENID4VP_REQUESTER_CA_CERT"
	envOpenID4VPRequesterCAKey  = "OPENID4VP_REQUESTER_CA_KEY"

	// Business Wallet Provider (WE BUILD CS-05): the certificate chain (leaf
	// first) and key the wallet unit attestations and their status lists are
	// signed with, what the provider states about the wallet solution, and the
	// HSM certification an SKA needs. See .ai/features/wallet-unit-attestation.md.
	envWalletUnitProviderCert        = "WALLET_UNIT_PROVIDER_CERT"
	envWalletUnitProviderKey         = "WALLET_UNIT_PROVIDER_KEY"
	envWalletUnitVersion             = "WALLET_UNIT_VERSION"
	envWalletUnitAttester            = "WALLET_UNIT_ATTESTER"
	envWalletUnitCertificationInfo   = "WALLET_UNIT_CERTIFICATION_INFO"
	envWalletUnitSKACertificationURL = "WALLET_UNIT_SKA_CERTIFICATION_URL"
	envWalletUnitSKAKeyStorage       = "WALLET_UNIT_SKA_KEY_STORAGE"
	envWalletUnitSKAUserAuth         = "WALLET_UNIT_SKA_USER_AUTHENTICATION"
	envOpenID4VPRequesterPublicURL   = "OPENID4VP_REQUESTER_PUBLIC_URL"
	envAttestationStatusListBaseURL  = "ATTESTATION_STATUS_LIST_BASE_URL"

	envPlatformAdminEmails = "PLATFORM_ADMIN_EMAILS"

	envQerdsProvider      = "QERDS_PROVIDER"
	envQerdsProviderURL   = "QERDS_PROVIDER_URL"
	envQerdsAuthToken     = "QERDS_AUTH_TOKEN"
	envQerdsWebhookSecret = "QERDS_WEBHOOK_SECRET"
	// QerdsInboundPollInterval drives the background inbound poller. Zero
	// disables it, which Load accepts only when the webhook secret keeps push
	// delivery available — otherwise inbound would arrive solely when an org
	// console polls, the silent no-delivery state of issue #105.
	envQerdsInboundPollInterval = "QERDS_INBOUND_POLL_INTERVAL"
	// QerdsTrustedOfferSenders allowlists which QERDS senders may have their
	// credential offers queued for an org admin to accept. Empty trusts every sender.
	envQerdsTrustedOfferSenders = "QERDS_TRUSTED_OFFER_SENDERS"
	// QerdsTrustedOfferParties allowlists which AS4 parties may deliver an
	// acceptable credential offer. Empty trusts every party the PMode admits.
	envQerdsTrustedOfferParties = "QERDS_TRUSTED_OFFER_PARTIES"

	envWalletRegistryProvider = "WALLET_REGISTRY_PROVIDER"

	// The trusted list of wallet providers we must be on (Art 12(5)); off the
	// list for the grace period, every org's wallet unit is revoked (Art 6(2)(f)).
	envTrustedListProvider = "TRUSTED_LIST_PROVIDER"
	envTrustedListGrace    = "TRUSTED_LIST_GRACE"

	// Yivi's own channels, independent of any org's settings: the trusted-list
	// alerts to us and the notice to every org that its wallet was revoked. The
	// SMTP URL is smtp://user:password@host:port.
	envPlatformSMTPURL         = "PLATFORM_SMTP_URL"
	envPlatformMailFrom        = "PLATFORM_MAIL_FROM"
	envPlatformSlackWebhookURL = "PLATFORM_SLACK_WEBHOOK_URL"
	// The published revocation policy (Annex 6(1)) Yivi's notices link to.
	envRevocationPolicyURL = "REVOCATION_POLICY_URL"

	// VOG screening (#242): validatie.nl real-time document check. The URL
	// defaults to the production GAAV endpoint - there is no staging instance to
	// point at instead.
	envVogValidatorProvider = "VOG_VALIDATOR_PROVIDER"
	envVogValidatorURL      = "VOG_VALIDATOR_URL"
	// VogReferenceHashKey keys the HMAC that turns a VOG's kenmerk into a
	// reuse-detection hash before it is stored (#242's data-minimisation design).
	// Optional: empty means a screening record is written with no reference hash
	// at all, never an unkeyed one.
	envVogReferenceHashKey = "VOG_REFERENCE_HASH_KEY"

	// Diploma extracts (identity proofing): DUO's PAdES signature on an
	// uploaded extract is checked against the EU Trusted Lists (or the
	// embedded PKIoverheid and certSIGN roots), with the lists cached in
	// DIPLOMA_TRUST_CACHE_DIR when set.
	envDiplomaValidatorProvider = "DIPLOMA_VALIDATOR_PROVIDER"
	envDiplomaTrustSource       = "DIPLOMA_TRUST_SOURCE"
	envDiplomaTrustCacheDir     = "DIPLOMA_TRUST_CACHE_DIR"
	// envDiplomaOCSP ("false" turns it off) checks the signer chain's
	// revocation online; off, only the revocation information embedded in the
	// extract counts. Either way an unchecked certificate fails.
	envDiplomaOCSP = "DIPLOMA_OCSP"
	// A UWV Verzekeringsbericht (identity proofing): UWV's seal on an uploaded
	// statement is checked against the diploma trust anchors, its revocation
	// always online (the statement embeds none).
	envEmploymentValidatorProvider = "EMPLOYMENT_VALIDATOR_PROVIDER"

	// Identity proofing: the wallet's own proofing engine
	// (internal/proofingengine) runs document + face verification for an org.
	// Sessions, their evidence and the webhook secrets are sealed under
	// IDENTITY_PROOFING_ENCRYPTION_KEY; without it nothing can be sent.
	envIdentityProofingProvider      = "IDENTITY_PROOFING_PROVIDER"
	envIdentityProofingEncryptionKey = "IDENTITY_PROOFING_ENCRYPTION_KEY"
	// envIdentityProofingPublicURL is the origin the Idem app reaches the
	// engine's /api/v1/app routes at (the api= of every vcmrtd deep link);
	// defaults to APP_BASE_URL. Set it when the phone reaches the backend by
	// another address (e.g. the LAN IP in development).
	envIdentityProofingPublicURL = "IDENTITY_PROOFING_PUBLIC_URL"
	// envIdentityProofingAppLinkURL is the https App Link / Universal Link a
	// claim opens the Idem app with (https://idem.yivi.app/verify), carrying the
	// same handover= and api= as the vcmrtd://verify link it replaces. Empty
	// keeps vcmrtd://verify, which mail clients and in-app browsers often do not
	// open; set it once the app version that handles the https link is out.
	envIdentityProofingAppLinkURL = "IDENTITY_PROOFING_APP_LINK_URL"
	// envAddressLookupURL is PDOK's Locatieserver, where the address step
	// checks a Dutch address against the BAG and suggests addresses from it.
	envAddressLookupURL = "ADDRESS_LOOKUP_URL"
	// The Regula Face API: the native face step's liveness and match (the Yivi
	// method runs no face check). REGULA_FACE_API_URL is what the backend calls,
	// REGULA_FACE_API_PUBLIC_URL what the app runs liveness against (defaults
	// to the former). Unset leaves face verification unavailable.
	envRegulaFaceAPIURL         = "REGULA_FACE_API_URL"
	envRegulaFaceAPIPublicURL   = "REGULA_FACE_API_PUBLIC_URL"
	envRegulaFaceMatchThreshold = "REGULA_FACE_MATCH_THRESHOLD"
	// CM.com's ID Scan: the document_photo step, taken in the browser on the
	// on-screen and hosted pages. The key id and secret go together; unset
	// leaves a flow with document_photo unsendable. ID_SCAN_API_URL defaults
	// to CM.com's API.
	envIDScanKeyID  = "ID_SCAN_KEY_ID"
	envIDScanSecret = "ID_SCAN_SECRET"
	envIDScanAPIURL = "ID_SCAN_API_URL"
	// envIDScanQualityChecks is a comma-separated list of the ID Scan image
	// quality checks to turn on for the CM account, every other one off, set
	// when the API starts; "none" turns all off. Empty leaves the account's
	// checks as they are (Compose passes an unset one as empty).
	envIDScanQualityChecks = "ID_SCAN_QUALITY_CHECKS"
	idScanNoQualityChecks  = "none"
	// A self-hosted Regula Document Reader web service: the document_photo
	// step of a flow that picks it, taken on the wallet's own scan page.
	// REGULA_DOCREADER_URL is what the backend calls; unset leaves such a flow
	// unsendable. REGULA_DOCREADER_SCENARIO is the processing scenario its
	// licence allows (FullAuth by default, FullProcess without authenticity).
	envRegulaDocReaderURL      = "REGULA_DOCREADER_URL"
	envRegulaDocReaderScenario = "REGULA_DOCREADER_SCENARIO"
	// envIdentityProofingEDLCSCAPaths is a comma-separated list of the RDW's
	// eDL CSCA certificate files (PEM or DER), mounted from the ops repo.
	// Unset trusts no driving licence chip.
	envIdentityProofingEDLCSCAPaths = "IDENTITY_PROOFING_EDL_CSCA_PATHS"
	// envIdentityProofingStubOutcome makes every stub session decide (approved,
	// rejected or needs_review), so dev can see outcomes and their webhooks.
	envIdentityProofingStubOutcome = "IDENTITY_PROOFING_STUB_OUTCOME"
	// envDevMode ("true") marks a local developer stack: only then may the
	// stub identity proofing provider, its scripted outcome and the stub
	// diploma validator run, the phone-facing proofing URLs use plain http to
	// another host (a phone on the LAN),
	// and the first Yivi login by an unknown address become its admin. It
	// refuses to start unless APP_BASE_URL is set, to a localhost URL: set,
	// because its default is localhost, so a deployment that left it out and
	// picked up DEV_MODE would otherwise pass.
	envDevMode = "DEV_MODE"

	// Attestation issuance (OpenID4VCI). The hosted Veramo issuer is addressed per
	// instance and authenticated with a Bearer admin token; the ping credential is
	// offered by the boot probe to validate URL + token + a configured credential.
	envAttestationIssuer         = "ATTESTATION_ISSUER"
	envAttestationIssuerURL      = "ATTESTATION_ISSUER_URL"
	envAttestationIssuerToken    = "ATTESTATION_ISSUER_ADMIN_TOKEN"
	envAttestationIssuerInstance = "ATTESTATION_ISSUER_INSTANCE"
	// envAttestationStubClaimDelay keeps a stub offer pending that long, so its
	// QR stays on screen for a recording; zero claims at once.
	envAttestationStubClaimDelay = "ATTESTATION_STUB_CLAIM_DELAY"
	envAttestationPingCredential = "ATTESTATION_ISSUER_PING_CREDENTIAL"
	// envAttestationRulebookIssuerURL is the EU reference issuer that issues the
	// WE BUILD rulebook credentials, v0.11 (see EudiIssuer). Empty sends them to
	// the issuer above.
	envAttestationRulebookIssuerURL = "ATTESTATION_RULEBOOK_ISSUER_URL"
	// The certificate (PEM chain, leaf first) and P-256 key that sign the offer
	// requests to that issuer, which trusts the certificate for them. Required
	// with it.
	envAttestationRulebookOfferCert = "ATTESTATION_RULEBOOK_OFFER_CERT"
	envAttestationRulebookOfferKey  = "ATTESTATION_RULEBOOK_OFFER_KEY"
	// The status list this backend keeps for that issuer: the API key the issuer
	// reserves entries with, and the issuer's own certificate (PEM chain, leaf
	// first) and key, which sign the lists. All three or none.
	envAttestationRulebookStatusListAPIKey = "ATTESTATION_RULEBOOK_STATUS_LIST_API_KEY"
	envAttestationRulebookIssuerCert       = "ATTESTATION_RULEBOOK_ISSUER_CERT"
	envAttestationRulebookIssuerKey        = "ATTESTATION_RULEBOOK_ISSUER_KEY"
	// envAttestationIssuerStatusList says the issuer puts every credential on a
	// Token Status List; without it only a local stack issues one valid over 24h.
	envAttestationIssuerStatusList = "ATTESTATION_ISSUER_STATUS_LIST"

	// Attestation holder (the "store, select" side). The irmago EUDI holder engine
	// is backed by Postgres, one isolated schema per org; the storage dir holds
	// irmago's per-org filesystem material and the master key (hex 32 bytes) seeds
	// per-org key derivation. Both are required only when the irmago engine is
	// selected (the stub needs neither).
	envAttestationHolder           = "ATTESTATION_HOLDER"
	envAttestationHolderStorageDir = "ATTESTATION_HOLDER_STORAGE_DIR"
	envAttestationHolderMasterKey  = "ATTESTATION_HOLDER_MASTER_KEY"
	// Trust posture for the holder's OpenID4VCI receive/redeem path (QERDS).
	envAttestationHolderTrustChain        = "ATTESTATION_HOLDER_TRUST_CHAIN"
	envAttestationHolderStagingAnchors    = "ATTESTATION_HOLDER_STAGING_ANCHORS"
	envAttestationHolderAllowInsecureHTTP = "ATTESTATION_HOLDER_ALLOW_INSECURE_HTTP"
	// Deployment key that seals each org's WSCA activation secret at rest
	// (hex-encoded 32 bytes). Source from a KMS/secret manager. See
	// .ai/features/wsca-holder-binding.md.
	envAttestationHolderWSCAKEK = "ATTESTATION_HOLDER_WSCA_KEK"
	// WSCA (wallet-provider) holder-binding backend. When URL is set, redemption
	// binds holder keys via the WSCA/HSM instead of software keys.
	envAttestationHolderWSCAURL         = "ATTESTATION_HOLDER_WSCA_URL"
	envAttestationHolderWSCAKeystoreDir = "ATTESTATION_HOLDER_WSCA_KEYSTORE_DIR"
	envAttestationHolderWSCAInsecure    = "ATTESTATION_HOLDER_WSCA_INSECURE"

	// APP_BASE_URL is the public base URL of the frontend, used to build links in
	// outbound e-mail / QERDS messages (e.g. the credential claim page). Validated
	// as an absolute http(s) URL at load, because those links are built by
	// concatenation and internal/email refuses to render a relative one.
	envAppBaseURL = "APP_BASE_URL"
	// EMAIL_ENCRYPTION_KEY (hex 32 bytes) encrypts per-org SMTP passwords at rest.
	envEmailEncryptionKey = "EMAIL_ENCRYPTION_KEY"
	// SLACK_ENCRYPTION_KEY (hex 32 bytes) encrypts per-org Slack incoming-webhook
	// URLs at rest. A key of its own, like every other secret at rest here, so it
	// can be rotated without touching stored SMTP passwords; without it an org
	// cannot store a webhook URL at all (internal/slackchannel).
	envSlackEncryptionKey = "SLACK_ENCRYPTION_KEY"
	// TEAMS_ENCRYPTION_KEY (hex 32 bytes) encrypts per-org Microsoft Teams webhook
	// URLs at rest. Its own key rather than the Slack one, for the same reason every
	// other secret at rest here has one: the two are rotated by different decisions,
	// and rotating one must not take out the other channel. Without it an org cannot
	// store a Teams webhook URL at all (internal/teamschannel).
	envTeamsEncryptionKey = "TEAMS_ENCRYPTION_KEY"
	// MAIL_DEFAULT_LOCALE is the language outbound transactional mail falls back to
	// when the recipient's own preference is unknown. Must be a locale the mail
	// catalogue ships (internal/email); cmd/api rejects anything else at boot.
	envMailDefaultLocale = "MAIL_DEFAULT_LOCALE"
	// PROVISIONING_ENCRYPTION_KEY (hex 32 bytes) encrypts the per-org directory
	// client secret at rest. Its own key rather than the e-mail one: the two are
	// rotated by different decisions, and one key per purpose keeps a rotation from
	// taking out a capability nobody meant to touch.
	envProvisioningEncryptionKey = "PROVISIONING_ENCRYPTION_KEY"
	// CSC_ENCRYPTION_KEY (hex 32 bytes) seals what signing keeps at rest: the
	// signing keys and certificate authority of the wallet's own signing service
	// (internal/yivicsc), and the per-org client secret of any other CSC provider
	// (internal/csc). Its own key rather than sharing another: the two are rotated
	// by different decisions, and one key per purpose keeps a rotation from taking
	// out a capability nobody meant to touch. Without it the wallet's own signing
	// service is off and an org cannot store a CSC client secret.
	envCSCEncryptionKey = "CSC_ENCRYPTION_KEY"
	// SIGNING_OAUTH_ISSUER_INTERNAL overrides the OAuth issuer base the backend uses
	// for its own server-side token exchange during the signing ceremony, when that
	// host differs from the browser-facing issuer. It exists for local Docker (the
	// authorization server is localhost:8084 to the browser but qtsp-authz:8084 to
	// the backend container). Empty in production, where the two are the same URL.
	envSigningOAuthIssuerInternal = "SIGNING_OAUTH_ISSUER_INTERNAL"
	// SIGNING_REDIRECT_URI overrides the OAuth callback the browser is sent back to
	// after the signing ceremony (and which the QTSP registers for the SCA client).
	// Empty means the built-in localhost default, which is correct for local Docker;
	// a hosted deployment sets it to its own public /api/v1/signing/callback so the
	// redirect_uri the backend sends matches what the QTSP has registered.
	envSigningRedirectURI = "SIGNING_REDIRECT_URI"
	// STATIC_DIR points at the built frontend; when set the API also serves it as
	// an SPA on "/". Unset in dev (Vite serves the frontend).
	envStaticDir = "STATIC_DIR"

	// envTrustedProxies lists the reverse proxies (CIDRs or addresses) whose
	// X-Forwarded-For is believed; empty trusts none.
	envTrustedProxies = "TRUSTED_PROXIES"

	defaultAppBaseURL = "http://localhost:5173"
	// WalletUnitAttesterLocal attests wallet units with this deployment's own
	// provider; ProviderStub selects the in-process stub (local dev / CI).
	WalletUnitAttesterLocal = "local"

	// defaultWalletUnitVersion is what a BWIA states when no release version is set.
	defaultWalletUnitVersion = "unreleased"
	defaultMailLocale        = "en"

	// PostGuard: the internal sidecar that performs encrypt-and-upload, the shared
	// secret the backend presents to it, and the deployment master key that wraps
	// each org's own (owner-configured) encryption key at rest (envelope
	// encryption); the per-org key in turn encrypts that org's API key.
	envPostGuardSidecarURL    = "POSTGUARD_SIDECAR_URL"
	envPostGuardSharedSecret  = "POSTGUARD_SHARED_SECRET"
	envPostGuardEncryptionKey = "POSTGUARD_KEY_ENCRYPTION_KEY"
	// The three endpoints that together aim a deployment at one PostGuard
	// environment: the key service and the storage the sidecar uploads through,
	// and the public website the recipient download link points at (used only for
	// the "own SMTP" notification path). The backend consumes only the website;
	// it reads the other two to refuse a combination that mixes environments.
	envPostGuardPkgURL          = "POSTGUARD_PKG_URL"
	envPostGuardCryptifyURL     = "POSTGUARD_CRYPTIFY_URL"
	envPostGuardWebsiteURL      = "POSTGUARD_WEBSITE_URL"
	defaultPostGuardPkgURL      = "https://pkg.postguard.eu"
	defaultPostGuardCryptifyURL = "https://storage.postguard.eu"
	defaultPostGuardWebsiteURL  = "https://postguard.eu"

	// Host labels naming a PostGuard service within its environment, stripped to
	// compare the three URLs: pkg.staging.postguard.eu -> staging.postguard.eu.
	postGuardPkgLabel      = "pkg."
	postGuardCryptifyLabel = "storage."

	// Domibus WS-plugin ebMS3 addressing. Defaults match the parties in the
	// Domibus sample PMode so a blue -> red self-send works out of the box.
	envQerdsDomibusFromParty   = "QERDS_DOMIBUS_FROM_PARTY"
	envQerdsDomibusToParty     = "QERDS_DOMIBUS_TO_PARTY"
	envQerdsDomibusPartyType   = "QERDS_DOMIBUS_PARTY_ID_TYPE"
	envQerdsDomibusService     = "QERDS_DOMIBUS_SERVICE"
	envQerdsDomibusServiceType = "QERDS_DOMIBUS_SERVICE_TYPE"
	envQerdsDomibusAction      = "QERDS_DOMIBUS_ACTION"

	defaultLogLevel  = "info"
	defaultLogFormat = "text"
	defaultLogSource = "true"

	// The hosted EUDI reference Verifier Endpoint (Yivi staging). Overridable so a
	// deployment can point at its own verifier.
	defaultEudiVerifierURL     = "https://verifierapi.openid4vc.staging.yivi.app"
	defaultEudiIntendedUseID   = "1"
	defaultSessionCookieSecure = "false"
	defaultSessionTTL          = "24h"
	defaultSessionPruneEvery   = "1h"
	// A login/disclosure flow (scan QR, present in the wallet, claim) completes in
	// minutes; the presentation-session mapping only needs to outlive that window.
	defaultPresentationTTL = "15m"
	// A verification session (#245) is the same kind of interactive scan-and-
	// present wait as a login presentation.
	defaultVerificationSessionTTL = "15m"
	// Shorter than the outbound default: an inbound transaction spans an
	// interactive multi-step flow (login, org picker) but must not outlive a
	// plausible browser session, and the verifier's own request is short-lived.
	defaultOpenID4VPTransactionTTL = "5m"
	// An org-to-org request waits for an admin on the receiving side, who may
	// not look for days; a week covers a weekend and a busy week.
	defaultOpenID4VPOrgRequestTTL = "168h"

	// ProviderStub selects the in-process StubProvider (local dev / CI).
	ProviderStub = "stub"
	// ProviderDomibus selects the Domibus AS4 access-point driver. Requires
	// QERDS_PROVIDER_URL (the WS-plugin endpoint).
	ProviderDomibus = "domibus"
	// IssuerStub selects the in-process StubIssuer (local dev / CI); IssuerVeramo
	// selects the hosted Veramo OpenID4VCI issuer.
	IssuerStub   = "stub"
	IssuerVeramo = "veramo"

	defaultAttestationIssuer         = IssuerStub
	defaultAttestationStubClaimDelay = "0s"

	// HolderStub selects the in-process StubHolder (local dev / CI); HolderIrmago
	// selects the irmago EUDI holder engine backed by Postgres.
	HolderStub   = "stub"
	HolderIrmago = "irmago"

	defaultAttestationHolder = HolderStub

	defaultQerdsProvider = ProviderStub
	// Frequent enough that a pre-authorized code has not expired by the time an
	// offer is redeemed, cheap enough to leave on: one listPendingMessages call
	// per provisioned address.
	defaultQerdsInboundPollInterval = "30s"

	// The wallet-bootstrap registry (KVK) provider. Reuses ProviderStub ("stub").
	defaultWalletRegistryProvider = ProviderStub
	// ProviderDeclared accepts the company a registrant states, consulting no
	// register: for a deployment real companies register on, until KVK is connected.
	ProviderDeclared = "declared"

	// Empty checks no trusted list: no wallet is ever stopped for it.
	defaultTrustedListProvider = ""
	defaultTrustedListGrace    = "24h"

	defaultPlatformSMTPPort = 587

	// ProviderValidatieNL checks a VOG for real with validatie.nl, and is the
	// default; ProviderStub accepts every VOG and runs only when set explicitly
	// (the dev stack sets it, as for diplomas).
	ProviderValidatieNL         = "validatie_nl"
	defaultVogValidatorProvider = ProviderValidatieNL
	defaultVogValidatorURL      = "https://validatie.nl/api/valideer/"

	// ProviderDUO checks a diploma extract's DUO signature for real, and is the
	// default, as in go-diploma-issuer; ProviderStub accepts every extract's
	// signature and runs only when set explicitly (the dev stack sets it:
	// nobody holds a DUO-signed extract of a test person). DiplomaTrustEUTL and
	// DiplomaTrustPinned are where its trust anchors come from.
	ProviderDUO                     = "duo"
	defaultDiplomaValidatorProvider = ProviderDUO
	DiplomaTrustEUTL                = "eutl"
	DiplomaTrustPinned              = "pinned"
	defaultDiplomaTrustSource       = DiplomaTrustEUTL

	// ProviderUWV checks a Verzekeringsbericht's UWV seal for real, and is the
	// default; ProviderStub accepts every statement's seal and runs only when
	// set explicitly (the dev stack sets it, as for diplomas). ProviderOff
	// checks none: no flow can then require the Verzekeringsbericht.
	ProviderUWV                        = "uwv"
	ProviderOff                        = "off"
	defaultEmploymentValidatorProvider = ProviderUWV

	// ProviderEngine runs identity proofing in the wallet's own engine (the
	// default); ProviderStub is an in-memory stand-in whose sessions no phone
	// can reach.
	ProviderEngine                  = "engine"
	defaultIdentityProofingProvider = ProviderEngine
	defaultAddressLookupURL         = "https://api.pdok.nl/bzk/locatieserver/search/v3_1"

	defaultQerdsDomibusFromParty   = "domibus-blue"
	defaultQerdsDomibusToParty     = "domibus-red"
	defaultQerdsDomibusPartyType   = "urn:oasis:names:tc:ebcore:partyid-type:unregistered"
	defaultQerdsDomibusService     = "bdx:noprocess"
	defaultQerdsDomibusServiceType = "tc1"
	defaultQerdsDomibusAction      = "TC1Leg1"
)

// eudiCredentialSchemes are the Yivi schemes EUDI_CREDENTIAL_SCHEME may name;
// empty means the openid4vpverifier default (pbdf-staging).
var eudiCredentialSchemes = []string{credentialSchemeStaging, "pbdf"}

const credentialSchemeStaging = "pbdf-staging"

type Config struct {
	DatabaseDSN              string
	DatabaseMaxConns         int32
	DatabaseLockMaxConns     int32
	DatabaseStatementTimeout time.Duration
	LogLevel                 string
	LogFormat                string
	LogSource                bool

	EudiVerifierURL             string
	EudiIssuerChain             string
	EudiIntendedUseID           string
	EudiRegistrationCertificate string
	EudiCredentialScheme        string // pbdf-staging when empty, pbdf in production
	SessionCookieSecure         bool
	SessionTTL                  time.Duration
	SessionPruneEvery           time.Duration
	PresentationTTL             time.Duration
	// VerificationSessionTTL bounds an organisation's own check on another
	// business wallet (#245), the requester side of OpenID4VP. Separate from
	// PresentationTTL so tuning the login flow's timeout does not retune this.
	VerificationSessionTTL time.Duration
	// OpenID4VPTransactionTTL bounds an inbound presentation transaction from
	// the verifier's invocation to the org's response.
	OpenID4VPTransactionTTL time.Duration
	// OpenID4VPPresenterAllowInsecureHTTP permits http:// and private-network
	// request_uri / response_uri targets on the inbound presenter (local dev
	// only; the holder analogue is AttestationHolderAllowInsecureHTTP).
	OpenID4VPPresenterAllowInsecureHTTP bool
	// OpenID4VPPresenterAllowUnverifiedRequests accepts Request Objects whose
	// signature and client_id binding are only structurally checked, not
	// cryptographically verified (the x509_san_dns chain validation is #112's).
	// Off, an inbound request is refused before anything is persisted; a
	// deployment must opt in explicitly rather than inherit unverified trust.
	OpenID4VPPresenterAllowUnverifiedRequests bool
	// OpenID4VPVerifierTrustChain is extra relying-party CA PEM an inbound
	// Authorization Request's x5c chain may end in, merged onto irmago's pinned
	// Yivi verifier anchors (staging ones too when
	// AttestationHolderStagingAnchors is set — one Yivi PKI switch per
	// environment). Empty trusts the pinned anchors alone.
	OpenID4VPVerifierTrustChain string
	// OpenID4VPPresenterAutoPresent completes a presentation immediately after
	// organization selection. It stands in for the consent/approval layer (#113)
	// in dev / CI only; off, a selected transaction waits for that layer.
	OpenID4VPPresenterAutoPresent bool
	// OpenID4VPOrgRequestTTL bounds an org-to-org presentation request: on the
	// sending side the request, its certificate and the response window; on the
	// receiving side how long a QERDS-delivered request waits for approval.
	OpenID4VPOrgRequestTTL time.Duration
	// OpenID4VPRequesterCACert / Key are the PEM CA that certifies this
	// deployment's organizations as relying parties. Both empty mints an
	// ephemeral CA at boot, which only this deployment trusts.
	OpenID4VPRequesterCACert string
	OpenID4VPRequesterCAKey  string
	// WalletUnitProviderCert / Key are the PEM chain (leaf first) and key the
	// Business Wallet Provider signs with. Both empty mints an ephemeral
	// self-signed certificate at boot, which nobody else trusts.
	WalletUnitProviderCert string
	WalletUnitProviderKey  string
	// WalletUnitAttester selects the wallet unit attestation source:
	// WalletUnitAttesterLocal or ProviderStub.
	WalletUnitAttester string
	// WalletUnitVersion is the wallet_version a BWIA states.
	WalletUnitVersion string
	// WalletUnitCertificationInfo is the wallet solution's certification
	// information; empty leaves the claim out.
	WalletUnitCertificationInfo string
	// WalletUnitSKA* describe the HSM behind the WSCA. All three set, or none:
	// none issues no SKA.
	WalletUnitSKACertificationURL string
	WalletUnitSKAKeyStorage       []string
	WalletUnitSKAUserAuth         []string
	// OpenID4VPRequesterPublicURL is the base URL (no /api/v1) a receiving
	// wallet fetches request_uri from and posts the response to. Defaults to
	// AppBaseURL.
	OpenID4VPRequesterPublicURL string
	// AttestationStatusListBaseURL is the base URL (no /api/v1) written into
	// the status list references of the credentials this wallet issues.
	// Defaults to AppBaseURL.
	AttestationStatusListBaseURL string

	QerdsProvider      string
	QerdsProviderURL   string
	QerdsAuthToken     string
	QerdsWebhookSecret string
	// QerdsInboundPollInterval is how often the background poller drains inbound
	// messages for every provisioned address. Zero disables it.
	QerdsInboundPollInterval time.Duration
	// QerdsTrustedOfferSenders allowlists senders whose inbound credential offers
	// are queued for an org admin to accept ("addr@domain", "*@domain" or "*").
	// Empty trusts every sender, which is safe only while every sender is an org
	// on this deployment
	// — a deployment peering with an external AS4 party must set it.
	//
	// It is matched against the originalSender message property, which the
	// SENDING side populates. It refines the decision; it cannot bound it.
	QerdsTrustedOfferSenders []string
	// QerdsTrustedOfferParties allowlists the AS4 parties (ebMS3 From PartyId,
	// e.g. "verid-qerds") that may deliver an acceptable credential offer, or "*" for
	// any. Unlike QerdsTrustedOfferSenders this is the identity the receiving
	// gateway verified against its PMode and the party's signing certificate, so
	// it is the allowlist a remote sender cannot claim its way past. Empty trusts
	// every party the PMode admits.
	QerdsTrustedOfferParties []string

	QerdsDomibusFromParty   string
	QerdsDomibusToParty     string
	QerdsDomibusPartyType   string
	QerdsDomibusService     string
	QerdsDomibusServiceType string
	QerdsDomibusAction      string

	WalletRegistryProvider string

	TrustedListProvider string
	TrustedListGrace    time.Duration

	// PlatformSMTP is our own mail server; zero Host means none.
	PlatformSMTP            PlatformSMTP
	PlatformSlackWebhookURL string
	// RevocationPolicyURL is empty until the policy is published.
	RevocationPolicyURL string

	VogValidatorProvider string
	VogValidatorURL      string
	VogReferenceHashKey  string

	DiplomaValidatorProvider string
	DiplomaTrustSource       string
	DiplomaTrustCacheDir     string
	// DiplomaOCSP enables the online revocation check of DUO's signing
	// certificate (envDiplomaOCSP).
	DiplomaOCSP bool

	// EmploymentValidatorProvider is how a Verzekeringsbericht's seal is
	// checked (envEmploymentValidatorProvider).
	EmploymentValidatorProvider string

	IdentityProofingProvider string
	// IdentityProofingPublicURL is the origin in every vcmrtd deep link.
	IdentityProofingPublicURL string
	// IdentityProofingAppLinkURL is the https link a claim opens the Idem app
	// with (envIdentityProofingAppLinkURL); empty is vcmrtd://verify.
	IdentityProofingAppLinkURL string
	// AddressLookupURL is the Dutch address register's search API
	// (envAddressLookupURL).
	AddressLookupURL string
	// IdentityProofingStubOutcome is what every stub session decides; empty
	// leaves them undecided until they expire.
	IdentityProofingStubOutcome string
	// IdentityProofingEncryptionKey seals the engine's sessions and the
	// webhook secrets at rest. Empty means nothing can be sent.
	IdentityProofingEncryptionKey string
	// RegulaFaceAPIURL/-PublicURL are the Regula Face API as the backend and
	// as the app reach it; RegulaFaceMatchThreshold the similarity a match
	// needs (0 is the engine's default). An empty URL disables Regula.
	RegulaFaceAPIURL         string
	RegulaFaceAPIPublicURL   string
	RegulaFaceMatchThreshold float64
	// IDScanKeyID and IDScanSecret are the ID Scan API key, IDScanAPIURL its
	// API. An empty key id disables ID Scan.
	IDScanKeyID  string
	IDScanSecret string
	IDScanAPIURL string
	// IDScanQualityChecks are the image quality checks to turn on, set only
	// when SetIDScanQualityChecks.
	IDScanQualityChecks    []string
	SetIDScanQualityChecks bool
	// RegulaDocReaderURL is the Regula Document Reader web service as the
	// backend reaches it, RegulaDocReaderScenario the scenario it reads with;
	// empty is the scanner's default.
	RegulaDocReaderURL      string
	RegulaDocReaderScenario string
	// IdentityProofingEDLCSCAPaths are the driving-licence CSCA files the
	// engine trusts; empty trusts no licence.
	IdentityProofingEDLCSCAPaths []string

	AttestationIssuer         string
	AttestationIssuerURL      string
	AttestationIssuerToken    string
	AttestationIssuerInstance string
	AttestationPingCredential string
	// AttestationRulebookIssuerURL is the EU reference issuer for WE BUILD
	// rulebook credentials; empty sends them to AttestationIssuer.
	AttestationRulebookIssuerURL string
	// AttestationRulebookOfferCert and Key are envAttestationRulebookOffer*.
	AttestationRulebookOfferCert string
	AttestationRulebookOfferKey  string
	// AttestationRulebookStatusListAPIKey, Cert and Key are the envAttestationRulebook*
	// status list settings; set means rulebook credentials are revocable.
	AttestationRulebookStatusListAPIKey string
	AttestationRulebookIssuerCert       string
	AttestationRulebookIssuerKey        string
	// AttestationIssuerStatusList is envAttestationIssuerStatusList.
	AttestationIssuerStatusList bool
	// AttestationStubClaimDelay is how long the stub issuer reports an offer
	// pending; zero reports it issued at once.
	AttestationStubClaimDelay time.Duration

	AttestationHolder           string
	AttestationHolderStorageDir string
	AttestationHolderMasterKey  string
	// AttestationHolderTrustChain is extra trusted-issuer CA PEM the holder
	// verifies received credentials against (holder analogue of EudiIssuerChain).
	// It is *added* to irmago's built-in trust model, not a replacement for it, so
	// setting it keeps every issuer that already verified working; concatenate to
	// trust several partners. Empty uses the built-in trust model alone.
	AttestationHolderTrustChain string
	// AttestationHolderStagingAnchors adds irmago's staging trust anchors (for the
	// Yivi staging Veramo issuer in dev/staging).
	AttestationHolderStagingAnchors bool
	// AttestationHolderAllowInsecureHTTP permits http:// issuer endpoints on the
	// receive path (local dev only).
	AttestationHolderAllowInsecureHTTP bool
	// AttestationHolderWSCAKEK is the hex-encoded 32-byte deployment key that
	// seals each org's WSCA activation secret at rest. Empty = WSCA not configured.
	AttestationHolderWSCAKEK string
	// AttestationHolderWSCAURL is the wallet-provider (WSCA) base URL. When set
	// (with the irmago holder), redemption binds holder keys via the WSCA.
	AttestationHolderWSCAURL string
	// AttestationHolderWSCAKeystoreDir is the parent dir for per-org walletmobile
	// keystores (a persistent volume).
	AttestationHolderWSCAKeystoreDir string
	// AttestationHolderWSCAInsecure trusts the wallet-provider's dev TLS cert.
	AttestationHolderWSCAInsecure bool

	AppBaseURL         string
	EmailEncryptionKey string
	// SlackEncryptionKey encrypts per-org Slack webhook URLs at rest. Empty means
	// the deployment cannot store one.
	SlackEncryptionKey string
	// TeamsEncryptionKey encrypts per-org Microsoft Teams webhook URLs at rest.
	// Empty means the deployment cannot store one.
	TeamsEncryptionKey string
	// ProvisioningEncryptionKey encrypts the per-org directory client secret at
	// rest. Empty means no organisation can store one, so directory provisioning
	// stays unavailable.
	ProvisioningEncryptionKey string
	// CSCEncryptionKey encrypts the per-org CSC signing-provider client secret at
	// rest. Empty means no organisation can store one.
	CSCEncryptionKey string
	// SigningOAuthIssuerInternal overrides the OAuth issuer base for the backend's
	// server-side token exchange during signing (local Docker only; empty in prod).
	SigningOAuthIssuerInternal string
	// SigningRedirectURI overrides the OAuth callback sent to the QTSP during
	// signing. Empty means the built-in localhost default; a hosted deployment sets
	// its own public /api/v1/signing/callback.
	SigningRedirectURI string
	// MailDefaultLocale is the fallback language for outbound transactional mail.
	MailDefaultLocale string

	// StaticDir is the directory holding the built frontend (index.html + assets).
	// When set, the API server also serves it as an SPA on "/"; empty disables
	// static serving (dev serves the frontend via Vite).
	StaticDir string

	// TrustedProxies are the reverse proxies whose X-Forwarded-For names the
	// client address that per-source rate limits key on. Empty trusts none:
	// every request's source is its connection's peer.
	TrustedProxies clientip.Trusted

	PostGuardSidecarURL    string
	PostGuardSharedSecret  string
	PostGuardEncryptionKey string
	// PostGuardPkgURL and PostGuardCryptifyURL are the key service and storage the
	// sidecar uploads through. The backend does not call them; it holds them so a
	// deployment that mixes PostGuard environments fails at startup.
	PostGuardPkgURL      string
	PostGuardCryptifyURL string
	// PostGuardWebsiteURL is the public base URL of the PostGuard website the
	// recipient download link points at (e.g. https://postguard.eu/download?uuid=…).
	// Used only for the "own SMTP" notification path, where the backend composes
	// the notification itself instead of letting PostGuard's service send it.
	PostGuardWebsiteURL string

	PlatformAdminEmails []string
	// DevMode is a local developer stack (envDevMode).
	DevMode bool
}

func Load() (Config, error) {
	dsn := os.Getenv(envDatabaseURL)
	if dsn == "" {
		return Config{}, fmt.Errorf("%s is required", envDatabaseURL)
	}

	cfg := Config{
		DatabaseDSN: dsn,
		LogLevel:    envOrDefault(envLogLevel, defaultLogLevel),
		LogFormat:   envOrDefault(envLogFormat, defaultLogFormat),
		LogSource:   strings.EqualFold(envOrDefault(envLogSource, defaultLogSource), "true"),

		EudiIssuerChain: os.Getenv(envEudiIssuerChain),
		OpenID4VPPresenterAllowInsecureHTTP: strings.EqualFold(
			os.Getenv(envOpenID4VPPresenterAllowInsecureHTTP), "true"),
		OpenID4VPPresenterAllowUnverifiedRequests: strings.EqualFold(
			os.Getenv(envOpenID4VPPresenterAllowUnverifiedRequests), "true"),
		OpenID4VPPresenterAutoPresent: strings.EqualFold(
			os.Getenv(envOpenID4VPPresenterAutoPresent), "true"),
		OpenID4VPVerifierTrustChain: os.Getenv(envOpenID4VPVerifierTrustChain),

		QerdsAuthToken:           os.Getenv(envQerdsAuthToken),
		QerdsTrustedOfferSenders: parseList(os.Getenv(envQerdsTrustedOfferSenders)),
		QerdsTrustedOfferParties: parseList(os.Getenv(envQerdsTrustedOfferParties)),

		QerdsDomibusFromParty:   envOrDefault(envQerdsDomibusFromParty, defaultQerdsDomibusFromParty),
		QerdsDomibusToParty:     envOrDefault(envQerdsDomibusToParty, defaultQerdsDomibusToParty),
		QerdsDomibusPartyType:   envOrDefault(envQerdsDomibusPartyType, defaultQerdsDomibusPartyType),
		QerdsDomibusService:     envOrDefault(envQerdsDomibusService, defaultQerdsDomibusService),
		QerdsDomibusServiceType: envOrDefault(envQerdsDomibusServiceType, defaultQerdsDomibusServiceType),
		QerdsDomibusAction:      envOrDefault(envQerdsDomibusAction, defaultQerdsDomibusAction),

		WalletRegistryProvider: envOrDefault(envWalletRegistryProvider, defaultWalletRegistryProvider),
		TrustedListProvider:    envOrDefault(envTrustedListProvider, defaultTrustedListProvider),

		VogReferenceHashKey: os.Getenv(envVogReferenceHashKey),

		DiplomaOCSP:          !strings.EqualFold(os.Getenv(envDiplomaOCSP), "false"),
		DiplomaTrustCacheDir: os.Getenv(envDiplomaTrustCacheDir),

		IdentityProofingEncryptionKey: os.Getenv(envIdentityProofingEncryptionKey),
		IdentityProofingEDLCSCAPaths:  parseList(os.Getenv(envIdentityProofingEDLCSCAPaths)),

		AttestationIssuerToken:       os.Getenv(envAttestationIssuerToken),
		AttestationPingCredential:    os.Getenv(envAttestationPingCredential),
		AttestationRulebookIssuerURL: os.Getenv(envAttestationRulebookIssuerURL),

		AttestationHolderTrustChain: os.Getenv(envAttestationHolderTrustChain),
		AttestationHolderStagingAnchors: strings.EqualFold(
			os.Getenv(envAttestationHolderStagingAnchors), "true"),
		AttestationHolderAllowInsecureHTTP: strings.EqualFold(
			os.Getenv(envAttestationHolderAllowInsecureHTTP), "true"),
		AttestationHolderWSCAKEK:         os.Getenv(envAttestationHolderWSCAKEK),
		AttestationHolderWSCAURL:         os.Getenv(envAttestationHolderWSCAURL),
		AttestationHolderWSCAKeystoreDir: os.Getenv(envAttestationHolderWSCAKeystoreDir),
		AttestationHolderWSCAInsecure: strings.EqualFold(
			os.Getenv(envAttestationHolderWSCAInsecure), "true"),

		EmailEncryptionKey:         os.Getenv(envEmailEncryptionKey),
		SlackEncryptionKey:         os.Getenv(envSlackEncryptionKey),
		TeamsEncryptionKey:         os.Getenv(envTeamsEncryptionKey),
		ProvisioningEncryptionKey:  os.Getenv(envProvisioningEncryptionKey),
		CSCEncryptionKey:           os.Getenv(envCSCEncryptionKey),
		SigningOAuthIssuerInternal: os.Getenv(envSigningOAuthIssuerInternal),
		MailDefaultLocale:          envOrDefault(envMailDefaultLocale, defaultMailLocale),
		StaticDir:                  os.Getenv(envStaticDir),

		PostGuardSidecarURL:    os.Getenv(envPostGuardSidecarURL),
		PostGuardSharedSecret:  os.Getenv(envPostGuardSharedSecret),
		PostGuardEncryptionKey: os.Getenv(envPostGuardEncryptionKey),

		PlatformAdminEmails: parseList(os.Getenv(envPlatformAdminEmails)),
	}

	// Each step reads and checks one group of settings, in this order, so the
	// first misconfiguration found is the one reported.
	for _, load := range []func(*Config) error{
		loadDatabase,
		loadEudiVerifier,
		loadDurations,
		loadRequesterCA,
		loadWalletUnit,
		loadQerds,
		loadDocumentValidators,
		loadIdentityProofing,
		loadAttestationIssuer,
		loadPostGuard,
		loadAttestationHolder,
		loadURLs,
		loadSigningRedirectURI,
		loadDevMode,
		loadTrustedProxies,
		loadPlatformChannels,
	} {
		if err := load(&cfg); err != nil {
			return Config{}, err
		}
	}
	return cfg, nil
}

func loadEudiVerifier(c *Config) error {
	c.SessionCookieSecure = strings.EqualFold(envOrDefault(envSessionCookieSecure, defaultSessionCookieSecure), "true")

	c.EudiVerifierURL = envOrDefault(envEudiVerifierURL, defaultEudiVerifierURL)
	if c.SessionCookieSecure && os.Getenv(envEudiVerifierURL) == "" {
		return fmt.Errorf("config: %s must be set when %s is true", envEudiVerifierURL, envSessionCookieSecure)
	}

	c.EudiIntendedUseID = os.Getenv(envEudiIntendedUseID)
	c.EudiRegistrationCertificate = os.Getenv(envEudiRegistrationCertificate)
	if c.EudiIntendedUseID != "" && c.EudiRegistrationCertificate != "" {
		return fmt.Errorf("config: %s and %s are mutually exclusive", envEudiIntendedUseID, envEudiRegistrationCertificate)
	}
	if c.EudiIntendedUseID == "" && c.EudiRegistrationCertificate == "" && c.EudiVerifierURL == defaultEudiVerifierURL {
		c.EudiIntendedUseID = defaultEudiIntendedUseID
	}

	// A typo would otherwise only surface when a user logs in: the boot probe's
	// presentation request does not check the vcts it names.
	c.EudiCredentialScheme = os.Getenv(envEudiCredentialScheme)
	if c.EudiCredentialScheme != "" && !slices.Contains(eudiCredentialSchemes, c.EudiCredentialScheme) {
		return fmt.Errorf("config: %s must be one of %s, got %q", envEudiCredentialScheme, strings.Join(eudiCredentialSchemes, ", "), c.EudiCredentialScheme)
	}
	return nil
}

func loadDurations(c *Config) error {
	for _, d := range []struct {
		dst           *time.Duration
		key, fallback string
	}{
		{&c.SessionTTL, envSessionTTL, defaultSessionTTL},
		{&c.SessionPruneEvery, envSessionPruneEvery, defaultSessionPruneEvery},
		{&c.PresentationTTL, envPresentationTTL, defaultPresentationTTL},
		{&c.VerificationSessionTTL, envVerificationSessionTTL, defaultVerificationSessionTTL},
		{&c.OpenID4VPTransactionTTL, envOpenID4VPTransactionTTL, defaultOpenID4VPTransactionTTL},
		{&c.OpenID4VPOrgRequestTTL, envOpenID4VPOrgRequestTTL, defaultOpenID4VPOrgRequestTTL},
		{&c.AttestationStubClaimDelay, envAttestationStubClaimDelay, defaultAttestationStubClaimDelay},
		{&c.TrustedListGrace, envTrustedListGrace, defaultTrustedListGrace},
	} {
		v, err := parseDuration(d.key, d.fallback)
		if err != nil {
			return err
		}
		*d.dst = v
	}
	return nil
}

// PlatformSMTP is the SMTP server Yivi itself sends from.
type PlatformSMTP struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func loadPlatformChannels(c *Config) error {
	c.PlatformSlackWebhookURL = os.Getenv(envPlatformSlackWebhookURL)
	if c.RevocationPolicyURL = os.Getenv(envRevocationPolicyURL); c.RevocationPolicyURL != "" {
		if err := requireAbsoluteHTTPURL(envRevocationPolicyURL, c.RevocationPolicyURL); err != nil {
			return err
		}
	}
	raw := os.Getenv(envPlatformSMTPURL)
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "smtp" || u.Hostname() == "" {
		return fmt.Errorf("config: %s must be smtp://user:password@host:port", envPlatformSMTPURL)
	}
	port := defaultPlatformSMTPPort
	if p := u.Port(); p != "" {
		if port, err = strconv.Atoi(p); err != nil {
			return fmt.Errorf("config: %s has an invalid port", envPlatformSMTPURL)
		}
	}
	from := os.Getenv(envPlatformMailFrom)
	if from == "" {
		return fmt.Errorf("config: %s needs %s", envPlatformSMTPURL, envPlatformMailFrom)
	}
	password, _ := u.User.Password()
	c.PlatformSMTP = PlatformSMTP{Host: u.Hostname(), Port: port, Username: u.User.Username(), Password: password, From: from}
	return nil
}

func loadRequesterCA(c *Config) error {
	c.OpenID4VPRequesterCACert, c.OpenID4VPRequesterCAKey = os.Getenv(envOpenID4VPRequesterCACert), os.Getenv(envOpenID4VPRequesterCAKey)
	if (c.OpenID4VPRequesterCACert == "") != (c.OpenID4VPRequesterCAKey == "") {
		return fmt.Errorf("config: %s and %s must be set together", envOpenID4VPRequesterCACert, envOpenID4VPRequesterCAKey)
	}
	return nil
}

func loadWalletUnit(c *Config) error {
	c.WalletUnitProviderCert, c.WalletUnitProviderKey = os.Getenv(envWalletUnitProviderCert), os.Getenv(envWalletUnitProviderKey)
	if (c.WalletUnitProviderCert == "") != (c.WalletUnitProviderKey == "") {
		return fmt.Errorf("config: %s and %s must be set together", envWalletUnitProviderCert, envWalletUnitProviderKey)
	}
	c.WalletUnitAttester = envOrDefault(envWalletUnitAttester, WalletUnitAttesterLocal)
	if c.WalletUnitAttester != WalletUnitAttesterLocal && c.WalletUnitAttester != ProviderStub {
		return fmt.Errorf("config: %s must be %q or %q", envWalletUnitAttester, WalletUnitAttesterLocal, ProviderStub)
	}
	c.WalletUnitVersion = envOrDefault(envWalletUnitVersion, defaultWalletUnitVersion)
	c.WalletUnitCertificationInfo = os.Getenv(envWalletUnitCertificationInfo)
	c.WalletUnitSKACertificationURL = os.Getenv(envWalletUnitSKACertificationURL)
	c.WalletUnitSKAKeyStorage = parseList(os.Getenv(envWalletUnitSKAKeyStorage))
	c.WalletUnitSKAUserAuth = parseList(os.Getenv(envWalletUnitSKAUserAuth))
	set := 0
	for _, v := range []bool{c.WalletUnitSKACertificationURL != "", len(c.WalletUnitSKAKeyStorage) > 0, len(c.WalletUnitSKAUserAuth) > 0} {
		if v {
			set++
		}
	}
	if set != 0 && set != 3 {
		return fmt.Errorf("config: %s, %s and %s must be set together", envWalletUnitSKACertificationURL, envWalletUnitSKAKeyStorage, envWalletUnitSKAUserAuth)
	}
	return nil
}

func loadQerds(c *Config) error {
	// "0" (or "0s") disables the background inbound poller. With the webhook
	// also unconfigured no mechanism delivers inbound messages automatically,
	// so that combination fails the boot rather than degrading to manual-only
	// console polls.
	pollInterval, err := parseDuration(envQerdsInboundPollInterval, defaultQerdsInboundPollInterval)
	if err != nil {
		return err
	}
	c.QerdsInboundPollInterval = pollInterval
	c.QerdsWebhookSecret = os.Getenv(envQerdsWebhookSecret)
	if c.QerdsInboundPollInterval <= 0 && c.QerdsWebhookSecret == "" {
		return fmt.Errorf("config: %s must be set when %s disables the background poller, or no inbound QERDS message is delivered automatically", envQerdsWebhookSecret, envQerdsInboundPollInterval)
	}

	c.QerdsProvider = envOrDefault(envQerdsProvider, defaultQerdsProvider)
	c.QerdsProviderURL = os.Getenv(envQerdsProviderURL)
	if c.QerdsProvider != ProviderStub && c.QerdsProviderURL == "" {
		return fmt.Errorf("config: %s must be set when %s is not %q", envQerdsProviderURL, envQerdsProvider, ProviderStub)
	}
	return nil
}

func loadDocumentValidators(c *Config) error {
	c.VogValidatorProvider = envOrDefault(envVogValidatorProvider, defaultVogValidatorProvider)
	if c.VogValidatorProvider != ProviderStub && c.VogValidatorProvider != ProviderValidatieNL {
		return fmt.Errorf("config: %s must be %q or %q", envVogValidatorProvider, ProviderStub, ProviderValidatieNL)
	}
	c.VogValidatorURL = envOrDefault(envVogValidatorURL, defaultVogValidatorURL)

	c.DiplomaValidatorProvider = envOrDefault(envDiplomaValidatorProvider, defaultDiplomaValidatorProvider)
	if c.DiplomaValidatorProvider != ProviderStub && c.DiplomaValidatorProvider != ProviderDUO {
		return fmt.Errorf("config: %s must be %q or %q", envDiplomaValidatorProvider, ProviderStub, ProviderDUO)
	}
	c.DiplomaTrustSource = envOrDefault(envDiplomaTrustSource, defaultDiplomaTrustSource)
	if c.DiplomaTrustSource != DiplomaTrustEUTL && c.DiplomaTrustSource != DiplomaTrustPinned {
		return fmt.Errorf("config: %s must be %q or %q", envDiplomaTrustSource, DiplomaTrustEUTL, DiplomaTrustPinned)
	}

	c.EmploymentValidatorProvider = envOrDefault(envEmploymentValidatorProvider, defaultEmploymentValidatorProvider)
	if !slices.Contains([]string{ProviderStub, ProviderUWV, ProviderOff}, c.EmploymentValidatorProvider) {
		return fmt.Errorf("config: %s must be %q, %q or %q", envEmploymentValidatorProvider, ProviderStub, ProviderUWV, ProviderOff)
	}

	// The pinned roots hold only PKIoverheid and certSIGN, and UWV's seal
	// chains to QuoVadis: that pairing would reject every statement.
	if c.DiplomaTrustSource == DiplomaTrustPinned && c.EmploymentValidatorProvider == ProviderUWV {
		return fmt.Errorf("config: %s=%q holds no root UWV's seal chains to, so %s=%q needs %s=%q (or %s=%q)",
			envDiplomaTrustSource, DiplomaTrustPinned, envEmploymentValidatorProvider, ProviderUWV, envDiplomaTrustSource, DiplomaTrustEUTL,
			envEmploymentValidatorProvider, ProviderOff)
	}
	return nil
}

func loadIdentityProofing(c *Config) error {
	c.IdentityProofingProvider = envOrDefault(envIdentityProofingProvider, defaultIdentityProofingProvider)
	if c.IdentityProofingProvider != ProviderEngine && c.IdentityProofingProvider != ProviderStub {
		return fmt.Errorf("config: %s must be %q or %q", envIdentityProofingProvider, ProviderEngine, ProviderStub)
	}
	c.RegulaFaceAPIURL = os.Getenv(envRegulaFaceAPIURL)
	c.RegulaFaceAPIPublicURL = envOrDefault(envRegulaFaceAPIPublicURL, c.RegulaFaceAPIURL)
	for key, raw := range map[string]string{envRegulaFaceAPIURL: c.RegulaFaceAPIURL, envRegulaFaceAPIPublicURL: c.RegulaFaceAPIPublicURL} {
		if raw == "" {
			continue
		}
		if err := requireAbsoluteHTTPURL(key, raw); err != nil {
			return err
		}
	}
	threshold, err := parseFaceMatchThreshold()
	if err != nil {
		return err
	}
	c.RegulaFaceMatchThreshold = threshold
	if err := loadIDScan(c); err != nil {
		return err
	}
	c.RegulaDocReaderURL = os.Getenv(envRegulaDocReaderURL)
	if c.RegulaDocReaderURL != "" {
		if err := requireAbsoluteHTTPURL(envRegulaDocReaderURL, c.RegulaDocReaderURL); err != nil {
			return err
		}
	}
	c.RegulaDocReaderScenario = strings.TrimSpace(os.Getenv(envRegulaDocReaderScenario))
	c.IdentityProofingStubOutcome = os.Getenv(envIdentityProofingStubOutcome)
	switch c.IdentityProofingStubOutcome {
	case "", "approved", "rejected", "needs_review":
	default:
		return fmt.Errorf("config: %s must be approved, rejected or needs_review", envIdentityProofingStubOutcome)
	}
	if c.IdentityProofingStubOutcome != "" && c.IdentityProofingProvider != ProviderStub {
		return fmt.Errorf("config: %s needs %s=%q", envIdentityProofingStubOutcome, envIdentityProofingProvider, ProviderStub)
	}
	return nil
}

// loadIDScan reads the ID Scan API key, API URL and the quality checks to
// set: the key id and secret together or neither.
func loadIDScan(c *Config) error {
	c.IDScanKeyID = os.Getenv(envIDScanKeyID)
	c.IDScanSecret = os.Getenv(envIDScanSecret)
	if (c.IDScanKeyID == "") != (c.IDScanSecret == "") {
		return fmt.Errorf("config: %s and %s must be set together", envIDScanKeyID, envIDScanSecret)
	}
	c.IDScanAPIURL = envOrDefault(envIDScanAPIURL, idscan.DefaultBaseURL)
	if err := requireAbsoluteHTTPURL(envIDScanAPIURL, c.IDScanAPIURL); err != nil {
		return err
	}
	raw := strings.TrimSpace(os.Getenv(envIDScanQualityChecks))
	if raw == "" {
		return nil
	}
	c.SetIDScanQualityChecks = true
	if raw == idScanNoQualityChecks {
		return nil
	}
	c.IDScanQualityChecks = parseList(raw)
	for _, check := range c.IDScanQualityChecks {
		if !slices.Contains(idscan.QualityChecks, check) {
			return fmt.Errorf("config: %s: unknown check %q, want one of %s", envIDScanQualityChecks, check,
				strings.Join(idscan.QualityChecks, ", "))
		}
	}
	return nil
}

// parseFaceMatchThreshold reads the Regula face match threshold, 0 when unset.
func parseFaceMatchThreshold() (float64, error) {
	raw := os.Getenv(envRegulaFaceMatchThreshold)
	if raw == "" {
		return 0, nil
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v <= 0 || v > 1 {
		return 0, fmt.Errorf("config: %s must be a number in (0, 1]", envRegulaFaceMatchThreshold)
	}
	return v, nil
}

func loadAttestationIssuer(c *Config) error {
	c.AttestationIssuer = envOrDefault(envAttestationIssuer, defaultAttestationIssuer)
	c.AttestationIssuerURL = os.Getenv(envAttestationIssuerURL)
	c.AttestationIssuerInstance = os.Getenv(envAttestationIssuerInstance)
	c.AttestationIssuerStatusList = strings.EqualFold(os.Getenv(envAttestationIssuerStatusList), "true")
	if err := loadRulebookStatusList(c); err != nil {
		return err
	}
	if err := loadRulebookOfferSigner(c); err != nil {
		return err
	}
	if c.AttestationIssuer == IssuerStub {
		if c.AttestationIssuerStatusList {
			return fmt.Errorf("config: %s=true needs a real issuer: %s=%q keeps no status list", envAttestationIssuerStatusList, envAttestationIssuer, IssuerStub)
		}
		return nil
	}
	if c.AttestationIssuerURL == "" {
		return fmt.Errorf("config: %s must be set when %s is not %q", envAttestationIssuerURL, envAttestationIssuer, IssuerStub)
	}
	if c.AttestationIssuerInstance == "" {
		return fmt.Errorf("config: %s must be set when %s is not %q", envAttestationIssuerInstance, envAttestationIssuer, IssuerStub)
	}
	return nil
}

func loadRulebookStatusList(c *Config) error {
	c.AttestationRulebookStatusListAPIKey = os.Getenv(envAttestationRulebookStatusListAPIKey)
	c.AttestationRulebookIssuerCert = os.Getenv(envAttestationRulebookIssuerCert)
	c.AttestationRulebookIssuerKey = os.Getenv(envAttestationRulebookIssuerKey)
	set := 0
	for _, v := range []string{c.AttestationRulebookStatusListAPIKey, c.AttestationRulebookIssuerCert, c.AttestationRulebookIssuerKey} {
		if v != "" {
			set++
		}
	}
	switch {
	case set == 0:
		return nil
	case set < 3:
		return fmt.Errorf("config: %s, %s and %s must be set together", envAttestationRulebookStatusListAPIKey, envAttestationRulebookIssuerCert, envAttestationRulebookIssuerKey)
	case c.AttestationRulebookIssuerURL == "":
		return fmt.Errorf("config: the rulebook status list needs %s", envAttestationRulebookIssuerURL)
	}
	return nil
}

func loadRulebookOfferSigner(c *Config) error {
	c.AttestationRulebookOfferCert = os.Getenv(envAttestationRulebookOfferCert)
	c.AttestationRulebookOfferKey = os.Getenv(envAttestationRulebookOfferKey)
	signer := c.AttestationRulebookOfferCert != "" || c.AttestationRulebookOfferKey != ""
	switch {
	case c.AttestationRulebookIssuerURL == "" && signer:
		return fmt.Errorf("config: %s and %s need %s", envAttestationRulebookOfferCert, envAttestationRulebookOfferKey, envAttestationRulebookIssuerURL)
	case c.AttestationRulebookIssuerURL != "" && (c.AttestationRulebookOfferCert == "" || c.AttestationRulebookOfferKey == ""):
		return fmt.Errorf("config: %s needs %s and %s", envAttestationRulebookIssuerURL, envAttestationRulebookOfferCert, envAttestationRulebookOfferKey)
	}
	return nil
}

func loadPostGuard(c *Config) error {
	urls, err := loadPostGuardURLs()
	if err != nil {
		return err
	}
	c.PostGuardPkgURL, c.PostGuardCryptifyURL, c.PostGuardWebsiteURL = urls.pkg, urls.cryptify, urls.website
	return nil
}

func loadAttestationHolder(c *Config) error {
	c.AttestationHolder = envOrDefault(envAttestationHolder, defaultAttestationHolder)
	c.AttestationHolderStorageDir = os.Getenv(envAttestationHolderStorageDir)
	c.AttestationHolderMasterKey = os.Getenv(envAttestationHolderMasterKey)
	if c.AttestationHolder == HolderStub {
		return nil
	}
	if c.AttestationHolderStorageDir == "" {
		return fmt.Errorf("config: %s must be set when %s is not %q", envAttestationHolderStorageDir, envAttestationHolder, HolderStub)
	}
	if c.AttestationHolderMasterKey == "" {
		return fmt.Errorf("config: %s must be set when %s is not %q", envAttestationHolderMasterKey, envAttestationHolder, HolderStub)
	}
	return nil
}

func loadURLs(c *Config) error {
	// Outbound mail and QERDS messages build their links by concatenating onto
	// APP_BASE_URL, and internal/email refuses to render a link that is not an
	// absolute http(s) URL. Without this check a scheme-less value boots clean and
	// then fails every credential offer and invitation at send time.
	c.AppBaseURL = envOrDefault(envAppBaseURL, defaultAppBaseURL)
	if err := requireAbsoluteHTTPURL(envAppBaseURL, c.AppBaseURL); err != nil {
		return err
	}
	c.OpenID4VPRequesterPublicURL = envOrDefault(envOpenID4VPRequesterPublicURL, c.AppBaseURL)
	if err := requireAbsoluteHTTPURL(envOpenID4VPRequesterPublicURL, c.OpenID4VPRequesterPublicURL); err != nil {
		return err
	}
	c.AttestationStatusListBaseURL = envOrDefault(envAttestationStatusListBaseURL, c.AppBaseURL)
	if err := requireAbsoluteHTTPURL(envAttestationStatusListBaseURL, c.AttestationStatusListBaseURL); err != nil {
		return err
	}
	c.IdentityProofingPublicURL = envOrDefault(envIdentityProofingPublicURL, c.AppBaseURL)
	if err := requireAbsoluteHTTPURL(envIdentityProofingPublicURL, c.IdentityProofingPublicURL); err != nil {
		return err
	}
	c.IdentityProofingAppLinkURL = os.Getenv(envIdentityProofingAppLinkURL)
	if err := requireAppLinkURL(envIdentityProofingAppLinkURL, c.IdentityProofingAppLinkURL); err != nil {
		return err
	}
	c.AddressLookupURL = envOrDefault(envAddressLookupURL, defaultAddressLookupURL)
	return requireAbsoluteHTTPURL(envAddressLookupURL, c.AddressLookupURL)
}

func loadDevMode(c *Config) error {
	c.DevMode = strings.EqualFold(os.Getenv(envDevMode), "true")
	if c.DevMode && (os.Getenv(envAppBaseURL) == "" || !localhostURL(c.AppBaseURL)) {
		return fmt.Errorf("config: %s is only for a local stack: %s must be set to a localhost URL, not %q",
			envDevMode, envAppBaseURL, os.Getenv(envAppBaseURL))
	}
	if c.DevMode {
		return nil
	}
	return requireProductionSettings(c)
}

// requireProductionSettings refuses, outside a local stack, plain http to
// another machine for what the phone, a browser or a VOG check sends, a switch
// that allows it, and a stub in place of a real check.
func requireProductionSettings(c *Config) error {
	// The Idem app sends chip data, selfies and liveness frames to the first
	// two, the backend a member's VOG PDF to the third and the ID Scan key to
	// the fourth; the rest are the wallet's own pages and callbacks and the
	// address register: over the network only with https. Plain http to this
	// machine never leaves it.
	for key, raw := range map[string]string{
		envIdentityProofingPublicURL:    c.IdentityProofingPublicURL,
		envRegulaFaceAPIPublicURL:       c.RegulaFaceAPIPublicURL,
		envVogValidatorURL:              c.VogValidatorURL,
		envIDScanAPIURL:                 c.IDScanAPIURL,
		envAppBaseURL:                   c.AppBaseURL,
		envOpenID4VPRequesterPublicURL:  c.OpenID4VPRequesterPublicURL,
		envAttestationStatusListBaseURL: c.AttestationStatusListBaseURL,
		envAddressLookupURL:             c.AddressLookupURL,
		envSigningRedirectURI:           c.SigningRedirectURI,
	} {
		if raw != "" && !strings.HasPrefix(strings.ToLower(raw), "https://") && !localhostURL(raw) {
			return fmt.Errorf("config: %s %q must be https outside %s=true (a local stack)", key, raw, envDevMode)
		}
	}
	for key, insecure := range map[string]bool{
		envOpenID4VPPresenterAllowInsecureHTTP: c.OpenID4VPPresenterAllowInsecureHTTP,
		envAttestationHolderAllowInsecureHTTP:  c.AttestationHolderAllowInsecureHTTP,
	} {
		if insecure {
			return fmt.Errorf("config: %s allows plain http and private addresses and needs %s=true (a local stack)", key, envDevMode)
		}
	}
	for key, stubbed := range map[string]bool{
		envIdentityProofingProvider:    c.IdentityProofingProvider == ProviderStub,
		envIdentityProofingStubOutcome: c.IdentityProofingStubOutcome != "",
		envDiplomaValidatorProvider:    c.DiplomaValidatorProvider == ProviderStub,
		envEmploymentValidatorProvider: c.EmploymentValidatorProvider == ProviderStub,
		envVogValidatorProvider:        c.VogValidatorProvider == ProviderStub,
		envWalletUnitAttester:          c.WalletUnitAttester == ProviderStub,
	} {
		if stubbed {
			return fmt.Errorf("config: %s stubs out a real check and needs %s=true (a local stack)", key, envDevMode)
		}
	}
	return requireStrictWallet(c)
}

// requireStrictWallet refuses the switches that weaken the wallet's own
// checks. Two are for staging and are tied to its credential scheme.
func requireStrictWallet(c *Config) error {
	for key, weakened := range map[string]bool{
		envOpenID4VPPresenterAllowUnverifiedRequests: c.OpenID4VPPresenterAllowUnverifiedRequests,
		envAttestationHolderWSCAInsecure:             c.AttestationHolderWSCAInsecure,
	} {
		if weakened {
			return fmt.Errorf("config: %s turns off a security check and needs %s=true (a local stack)", key, envDevMode)
		}
	}
	for key, weakened := range map[string]bool{
		envOpenID4VPPresenterAutoPresent:   c.OpenID4VPPresenterAutoPresent,
		envAttestationHolderStagingAnchors: c.AttestationHolderStagingAnchors,
	} {
		if weakened && c.EudiCredentialScheme != credentialSchemeStaging {
			return fmt.Errorf("config: %s is for staging only: it needs %s=%s", key, envEudiCredentialScheme, credentialSchemeStaging)
		}
	}
	if c.AttestationHolder == HolderIrmago && c.AttestationHolderWSCAURL == "" {
		return fmt.Errorf("config: %s=%s needs %s outside %s=true: without it the organizations' keys lie unprotected in the database",
			envAttestationHolder, HolderIrmago, envAttestationHolderWSCAURL, envDevMode)
	}
	return nil
}

// CheckServing refuses, outside a local stack, to serve on the verifier's
// fallbacks: staging credentials, and any issuer trusted. It is apart from Load
// because cmd/migrate and cmd/seed load the config without these settings.
func (c Config) CheckServing() error {
	if c.DevMode {
		return nil
	}
	for key, value := range map[string]string{
		envEudiCredentialScheme: c.EudiCredentialScheme,
		envEudiIssuerChain:      strings.TrimSpace(c.EudiIssuerChain),
	} {
		if value == "" {
			return fmt.Errorf("config: %s must be set outside %s=true (a local stack)", key, envDevMode)
		}
	}
	return nil
}

func loadSigningRedirectURI(c *Config) error {
	// SIGNING_REDIRECT_URI is optional (empty keeps the built-in localhost default),
	// but a set value is concatenated into the QTSP authorize URL and the token
	// exchange's redirect_uri, so a scheme-less, spaced or relative value must fail
	// at boot rather than deep inside the signing ceremony at the QTSP.
	c.SigningRedirectURI = os.Getenv(envSigningRedirectURI)
	if c.SigningRedirectURI == "" {
		return nil
	}
	return requireAbsoluteHTTPURL(envSigningRedirectURI, c.SigningRedirectURI)
}

func loadTrustedProxies(c *Config) error {
	trusted, err := clientip.ParseTrusted(parseList(os.Getenv(envTrustedProxies)))
	if err != nil {
		return fmt.Errorf("config: %s: %w", envTrustedProxies, err)
	}
	c.TrustedProxies = trusted
	return nil
}

// postGuardURLs holds the three endpoints that aim a deployment at one PostGuard
// environment.
type postGuardURLs struct {
	pkg      string
	cryptify string
	website  string
}

// loadPostGuardURLs reads the three PostGuard endpoints and refuses a combination
// that mixes environments. "Upload to staging, link to production" is otherwise
// silent: the notification is delivered and only the recipient finds out the
// download link is dead.
func loadPostGuardURLs() (postGuardURLs, error) {
	urls := postGuardURLs{
		pkg:      envOrDefault(envPostGuardPkgURL, defaultPostGuardPkgURL),
		cryptify: envOrDefault(envPostGuardCryptifyURL, defaultPostGuardCryptifyURL),
		website:  envOrDefault(envPostGuardWebsiteURL, defaultPostGuardWebsiteURL),
	}

	pkgEnv, err := postGuardEnvironment(envPostGuardPkgURL, urls.pkg, postGuardPkgLabel)
	if err != nil {
		return postGuardURLs{}, err
	}
	cryptifyEnv, err := postGuardEnvironment(envPostGuardCryptifyURL, urls.cryptify, postGuardCryptifyLabel)
	if err != nil {
		return postGuardURLs{}, err
	}
	websiteEnv, err := postGuardEnvironment(envPostGuardWebsiteURL, urls.website, "")
	if err != nil {
		return postGuardURLs{}, err
	}

	if pkgEnv != websiteEnv || cryptifyEnv != websiteEnv {
		return postGuardURLs{}, fmt.Errorf(
			"config: PostGuard URLs name different environments (%s=%q, %s=%q, %s=%q); switch all three together",
			envPostGuardPkgURL, urls.pkg,
			envPostGuardCryptifyURL, urls.cryptify,
			envPostGuardWebsiteURL, urls.website)
	}
	return urls, nil
}

// postGuardEnvironment validates one PostGuard URL as an absolute http(s) URL and
// reduces it to the environment host the three are compared on. serviceLabel is
// the host label naming the service within its environment and is stripped when
// present; the website carries no such label, so it passes an empty one.
func postGuardEnvironment(key, raw, serviceLabel string) (string, error) {
	if err := requireAbsoluteHTTPURL(key, raw); err != nil {
		return "", err
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("config: %s %q: %w", key, raw, err)
	}
	host := strings.ToLower(u.Hostname())
	if serviceLabel != "" {
		host = strings.TrimPrefix(host, serviceLabel)
	}
	return host, nil
}

// requireAbsoluteHTTPURL rejects a configured URL that cannot be used as a link
// base: a relative path, a missing or non-http(s) scheme, or a missing host. Shared
// so every URL variable reports the same requirement in the same words.
func requireAbsoluteHTTPURL(key, raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("config: %s %q: %w", key, raw, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("config: %s %q must be an absolute http(s) URL", key, raw)
	}
	return nil
}

// requireAppLinkURL accepts an empty value, or an https URL with a host and no
// query or fragment: an App Link / Universal Link is https only, even on a
// local stack, and the engine appends the claim's own query to it.
func requireAppLinkURL(key, raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("config: %s %q: %w", key, raw, err)
	}
	if u.Scheme != "https" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return fmt.Errorf("config: %s %q must be an https URL with no query or fragment", key, raw)
	}
	return nil
}

func parseList(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func loadDatabase(c *Config) error {
	var err error
	if c.DatabaseMaxConns, err = parsePoolSize(envDatabaseMaxConns, defaultDatabaseMaxConns); err != nil {
		return err
	}
	if c.DatabaseLockMaxConns, err = parsePoolSize(envDatabaseLockMaxConns, defaultDatabaseLockMaxConns); err != nil {
		return err
	}
	if c.DatabaseStatementTimeout, err = parseDuration(envDatabaseStatementTimeout, defaultDatabaseStatementTimeout); err != nil {
		return err
	}
	if c.DatabaseStatementTimeout < 0 {
		return fmt.Errorf("config: %s must not be negative", envDatabaseStatementTimeout)
	}
	return nil
}

func parsePoolSize(key, fallback string) (int32, error) {
	raw := envOrDefault(key, fallback)
	n, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("config: %s %q must be a whole number of at least 1", key, raw)
	}
	return int32(n), nil
}

func envOrDefault(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func parseDuration(key, fallback string) (time.Duration, error) {
	raw := envOrDefault(key, fallback)
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("config: %s %q: %w", key, raw, err)
	}
	return d, nil
}

// localhostURL reports whether raw is an absolute URL on this machine:
// localhost or a loopback address.
func localhostURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := u.Hostname()
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
