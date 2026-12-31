package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/addresslookup"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/auth"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/browserbind"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/clientip"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/config"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/crypto"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/csc"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/diploma"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/diploma/trust"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/email"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/emailchannel"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/employment"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/eudiholder"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/eupoa"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/events"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/export"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/idscan"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/issuersettings"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/issuerstatus"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/logging"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/mailer"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/mailoauth"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/notifications"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/openid4vciissuer"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/openid4vppresenter"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/openid4vprequester"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/openid4vpverifier"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/postguard"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/presentation"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofing"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine"
	proofingflow "github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/flow"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/mrtdverify"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/regula"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/regulasweep"
	proofingsession "github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/session"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/providerlisting"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/provisioner"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/provisioning"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/qerds"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/qerdsprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/registryprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/regulascan"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/relyingparty"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/safehttp"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/server"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/session"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/signing"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/signingprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/slackchannel"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/teamschannel"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/themesettings"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/user"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/verification"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/vog"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/wallet"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/walletunit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/wsca"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/wscawallet"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/yivicsc"
)

const (
	pingTimeout     = 5 * time.Second
	shutdownTimeout = 10 * time.Second

	verifierProbeTimeout = 10 * time.Second
	// hostedSigningProbeTimeout bounds the built-in signing service's boot probe:
	// one read of its certificate authority, and on a first boot its making.
	hostedSigningProbeTimeout = 10 * time.Second
	// apiPrefix is where the versioned API is served under the app's origin.
	apiPrefix           = "/api/v1"
	verifierHTTPTimeout = 15 * time.Second

	qerdsProbeTimeout = 10 * time.Second
	qerdsHTTPTimeout  = 30 * time.Second

	vogProbeTimeout = 10 * time.Second
	// validatie.nl retries internally up to three times with backoff (#242); the
	// client timeout has to outlast that whole sequence, not one attempt.
	vogHTTPTimeout = 2 * time.Minute

	addressLookupProbeTimeout = 10 * time.Second
	addressLookupHTTPTimeout  = 10 * time.Second

	// idScanHTTPTimeout bounds one ID Scan call: a transaction, a result, or
	// one document photo.
	idScanHTTPTimeout = 30 * time.Second

	// regulaDocReaderHTTPTimeout bounds DocReader reading a document's photos,
	// which takes it seconds, and regulaDocReaderProbeTimeout its ping.
	regulaDocReaderHTTPTimeout  = 60 * time.Second
	regulaDocReaderProbeTimeout = 5 * time.Second

	// heldStatusRecheckEvery is how often held credentials' status lists are
	// re-read: issuers publish revocations on the scale of hours, not seconds.
	heldStatusRecheckEvery = 6 * time.Hour
	heldStatusBootDelay    = 2 * time.Minute
	trustedListCheckEvery  = time.Hour
	// ceasedNoticeEvery keeps the notice to a ceased org's admins well within the
	// 24 hours Annex 6(2) gives, retries included.
	ceasedNoticeEvery = 10 * time.Minute

	issuerProbeTimeout = 10 * time.Second
	issuerHTTPTimeout  = 15 * time.Second

	holderProbeTimeout = 10 * time.Second

	// PostGuard uploads can be large; allow a generous client timeout.
	postguardHTTPTimeout = 60 * time.Second

	// A directory read is a handful of paged calls to somebody else's API; the
	// per-organisation deadline in provisioning.Scheduler bounds the whole sync.
	provisioningHTTPTimeout = 30 * time.Second

	// One token request to the identity platform, on the path of a send.
	mailOAuthHTTPTimeout = 15 * time.Second

	serverAddr = ":8080"

	// Server-level ingest bounds. ReadHeaderTimeout caps the slowloris header
	// phase and IdleTimeout reclaims idle keep-alives; neither bounds body
	// transfer time, so large attachment uploads/downloads are unaffected (a
	// blanket ReadTimeout/WriteTimeout would truncate those). Per-request body
	// size is bounded in the handlers via http.MaxBytesReader.
	serverReadHeaderTimeout = 10 * time.Second
	serverIdleTimeout       = 120 * time.Second
	serverMaxHeaderBytes    = 1 << 20 // 1 MiB
)

// qerdsProvider is the boot-time provider surface: the readiness probe plus the
// operations the qerds service uses. The concrete provider is chosen by config.
type qerdsProvider interface {
	Ping(context.Context) error
	Send(context.Context, qerdsprovider.OutboundMessage) (qerdsprovider.SendReceipt, error)
	Fetch(context.Context, qerdsprovider.Address) ([]qerdsprovider.InboundMessage, error)
	ResolveAddress(context.Context, string) (qerdsprovider.Address, error)
}

// registryProvider is the boot-time KVK/registry surface: the readiness probe
// plus the request operation the wallet service uses. Chosen by config.
type registryProvider interface {
	Ping(context.Context) error
	Consult(context.Context, registryprovider.ConsultRequest) (registryprovider.RegistrationAttestation, error)
}

// newTrustedList returns the trusted list of wallet providers to watch, or nil
// to watch none.
func newTrustedList(cfg config.Config, db database.DB) (providerlisting.List, error) {
	switch cfg.TrustedListProvider {
	case "":
		return nil, nil
	case config.ProviderStub:
		return providerlisting.NewStubList(db), nil
	default:
		return nil, fmt.Errorf("trusted list provider %q is not implemented", cfg.TrustedListProvider)
	}
}

func newRegistryProvider(cfg config.Config, db database.DB, recorder audit.Recorder) (registryProvider, error) {
	switch cfg.WalletRegistryProvider {
	case config.ProviderStub:
		return registryprovider.NewSeededRegistry(db, recorder), nil
	case config.ProviderDeclared:
		slog.Warn("WALLET_REGISTRY_PROVIDER=declared; no register is consulted, a registrant's company name and KVK number are accepted as stated")
		return registryprovider.NewDeclaredRegistry(db, recorder), nil
	default:
		return nil, fmt.Errorf("wallet registry provider %q is not implemented", cfg.WalletRegistryProvider)
	}
}

// vogValidatorProvider is the boot-time VOG-validator surface: the readiness
// probe plus the operation the screening service uses. Chosen by config.
type vogValidatorProvider interface {
	Ping(context.Context) error
	Validate(ctx context.Context, pdf []byte) (vog.ResponseCode, error)
}

// sealValidators check the seal on an uploaded document: a diploma extract's
// DUO signature and a Verzekeringsbericht's UWV seal (none with ProviderOff).
type sealValidators struct {
	diploma, employment diploma.Validator
}

// newSealValidators builds each for real (ProviderDUO, ProviderUWV), on one
// trust store loaded now, which with the EU lists takes a few seconds, or as
// the stub that accepts every seal.
func newSealValidators(ctx context.Context, cfg config.Config) (sealValidators, error) {
	var store *diploma.TrustStore
	trustStore := func() (*diploma.TrustStore, error) {
		if store != nil {
			return store, nil
		}
		loaded, err := diploma.NewTrustStore(ctx, diploma.TrustConfig{
			Source: cfg.DiplomaTrustSource, CacheDir: cfg.DiplomaTrustCacheDir, FallbackToPinned: true,
		})
		if err != nil {
			return nil, fmt.Errorf("diploma trust anchors: %w", err)
		}
		store = loaded
		return store, nil
	}

	revocation := diploma.RevocationOffline
	if cfg.DiplomaOCSP {
		revocation = diploma.RevocationOCSP
	}

	var out sealValidators
	switch cfg.DiplomaValidatorProvider {
	case config.ProviderStub:
		out.diploma = diploma.StubValidator{}
	case config.ProviderDUO:
		s, err := trustStore()
		if err != nil {
			return sealValidators{}, err
		}
		out.diploma = diploma.NewPadesValidator(s, trust.DUO, revocation)
	default:
		return sealValidators{}, fmt.Errorf("diploma validator provider %q is not implemented", cfg.DiplomaValidatorProvider)
	}

	switch cfg.EmploymentValidatorProvider {
	case config.ProviderStub:
		out.employment = diploma.StubValidator{}
	case config.ProviderOff:
		// No checker: no flow can require the Verzekeringsbericht.
	case config.ProviderUWV:
		s, err := trustStore()
		if err != nil {
			return sealValidators{}, err
		}
		// UWV embeds no revocation information, so its seal is checked
		// online whatever revocation says.
		out.employment = diploma.NewPadesValidator(s, trust.UWV, revocation)
	default:
		return sealValidators{}, fmt.Errorf("employment validator provider %q is not implemented", cfg.EmploymentValidatorProvider)
	}
	return out, nil
}

func newVogValidatorProvider(cfg config.Config) (vogValidatorProvider, error) {
	switch cfg.VogValidatorProvider {
	case config.ProviderStub:
		return vog.StubValidator{Code: vog.ResponseAuthentic}, nil
	case config.ProviderValidatieNL:
		return vog.NewHTTPClient(cfg.VogValidatorURL, safehttp.NewTrustedClient(vogHTTPTimeout)), nil
	default:
		return nil, fmt.Errorf("vog validator provider %q is not implemented", cfg.VogValidatorProvider)
	}
}

// newProofingProvider builds what the proofing service drives: the wallet's
// own engine (on the pool, sealing under cipher), or the in-memory stub. The
// engine is also returned on its own so its app routes and jobs get wired.
func newProofingProvider(ctx context.Context, cfg config.Config, pool *pgxpool.Pool, cipher *crypto.Cipher, orgStore *organization.Store, trail proofingengine.DeviceTrail, branding proofingengine.BrandingLookup) (proofing.Provider, *proofingengine.Engine, error) {
	switch cfg.IdentityProofingProvider {
	case config.ProviderStub:
		stub := proofingprovider.NewStub()
		stub.Outcome = proofingprovider.Status(cfg.IdentityProofingStubOutcome)
		return stub, nil, nil
	case config.ProviderEngine:
		engineCfg := proofingengine.DefaultConfig()
		engineCfg.PublicBaseURL = cfg.IdentityProofingPublicURL
		engineCfg.AppLinkURL = cfg.IdentityProofingAppLinkURL
		engineCfg.DeviceTrail = trail
		engineCfg.Branding = branding
		if cfg.RegulaFaceAPIURL != "" {
			regulaClient := regula.New(cfg.RegulaFaceAPIURL)
			// A Face API that does not answer fails the deploy, not every
			// subject's face step.
			if err := regulaClient.Ping(ctx); err != nil {
				return nil, nil, fmt.Errorf("regula face API ping: %w", err)
			}
			engineCfg.Regula = regulaClient
			engineCfg.RegulaFaceAPIPublicURL = cfg.RegulaFaceAPIPublicURL
			engineCfg.RegulaSweeps = regulasweep.NewDedup(regulasweep.NewStore(pool))
		}
		if cfg.RegulaFaceMatchThreshold > 0 {
			engineCfg.RegulaFaceMatchThreshold = cfg.RegulaFaceMatchThreshold
		}

		drivingLicenceCertPool, err := mrtdverify.LoadCertPool(cfg.IdentityProofingEDLCSCAPaths)
		if err != nil {
			return nil, nil, fmt.Errorf("loading driving licence CSCAs: %w", err)
		}
		engineCfg.DrivingLicenceCertPool = drivingLicenceCertPool

		// An environment without the ops repo's mount refuses every licence chip.
		if len(cfg.IdentityProofingEDLCSCAPaths) == 0 {
			slog.WarnContext(ctx, "IDENTITY_PROOFING_EDL_CSCA_PATHS not set; driving licence chips cannot verify")
		} else {
			slog.InfoContext(ctx, "driving licence CSCAs loaded", "paths", cfg.IdentityProofingEDLCSCAPaths)
		}

		// Without a cipher the session store refuses every session
		// (proofingprovider.ErrNoEncryptionKey); flows still work.
		sessions := proofingsession.NewPostgresStore(pool, cipher)
		engine := proofingengine.New(engineCfg, sessions, proofingflow.NewPostgresStore(pool), orgNames{store: orgStore}, nil)
		return engine, engine, nil
	default:
		return nil, nil, fmt.Errorf("identity proofing provider %q is not implemented", cfg.IdentityProofingProvider)
	}
}

// deviceTrail writes the engine's device events into the org's audit log, on
// the session's request.
type deviceTrail struct{ requests *proofing.RequestStore }

func (d deviceTrail) RecordDeviceEvent(ctx context.Context, tenantID, sessionID string, event proofingengine.DeviceEvent, details map[string]any) error {
	return d.requests.RecordDeviceEvent(ctx, tenantID, sessionID, string(event), details)
}

// appBranding gives the engine a session's branding. The engine's tenant is
// the org, and a session's client reference the wallet request it was sent for.
type appBranding struct{ resolver *proofing.AppBrandingResolver }

func (a appBranding) Branding(ctx context.Context, tenantID, clientReference string) (*proofingengine.Branding, error) {
	orgID, requestID, err := brandingRequest(tenantID, clientReference)
	if err != nil {
		return nil, err
	}
	b, err := a.resolver.Branding(ctx, orgID, requestID)
	if err != nil || b == nil {
		return nil, err
	}
	// The same fields in the same order, so a field added to one fails to compile until the other has it.
	branding := proofingengine.Branding(*b)
	return &branding, nil
}

func (a appBranding) Logo(ctx context.Context, tenantID, clientReference string) (proofingengine.BrandingLogo, error) {
	orgID, requestID, err := brandingRequest(tenantID, clientReference)
	if err != nil {
		return proofingengine.BrandingLogo{}, err
	}
	logo, err := a.resolver.Logo(ctx, orgID, requestID)
	if errors.Is(err, proofing.ErrNoAppLogo) {
		return proofingengine.BrandingLogo{}, proofingengine.ErrNoBrandingLogo
	}
	if err != nil {
		return proofingengine.BrandingLogo{}, err
	}
	return proofingengine.BrandingLogo{Bytes: logo.Bytes, ContentType: logo.ContentType}, nil
}

func brandingRequest(tenantID, clientReference string) (orgID, requestID uuid.UUID, err error) {
	if orgID, err = uuid.Parse(tenantID); err != nil {
		return uuid.Nil, uuid.Nil, fmt.Errorf("proofing tenant %q is not an organization id: %w", tenantID, err)
	}
	if requestID, err = uuid.Parse(clientReference); err != nil {
		return uuid.Nil, uuid.Nil, fmt.Errorf("proofing session reference %q is not a request id: %w", clientReference, err)
	}
	return orgID, requestID, nil
}

// attestationIssuer is the boot-time issuer surface: the readiness probe plus the
// operations the attestation service uses. The concrete issuer is chosen by config.
type attestationIssuer interface {
	Ping(context.Context) error
	CreateOffer(context.Context, openid4vciissuer.OfferRequest) (openid4vciissuer.Offer, error)
	Status(context.Context, string, string) (openid4vciissuer.IssuanceStatus, error)
	RevokeCredential(context.Context, string, string) error
}

// newAttestationIssuer builds the configured issuer; entries, when set, is the
// status list the rulebook issuer reserves its entries in.
func newAttestationIssuer(cfg config.Config, entries openid4vciissuer.StatusEntries) (attestationIssuer, error) {
	iss, err := newDefaultAttestationIssuer(cfg)
	if err != nil || cfg.AttestationRulebookIssuerURL == "" {
		return iss, err
	}
	offerSigner, err := walletunit.LoadSigner([]byte(cfg.AttestationRulebookOfferCert), []byte(cfg.AttestationRulebookOfferKey))
	if err != nil {
		return nil, fmt.Errorf("rulebook issuer offer signer: %w", err)
	}
	rulebooks := openid4vciissuer.NewEudiIssuer(cfg.AttestationRulebookIssuerURL, offerSigner, safehttp.NewTrustedClient(issuerHTTPTimeout))
	if entries != nil {
		rulebooks = rulebooks.WithStatusList(entries)
	}
	return openid4vciissuer.RulebookRouter{Default: iss, Rulebooks: rulebooks}, nil
}

// newRulebookStatusList is the status list this backend keeps for the rulebook
// issuer, or nil when none is configured.
func newRulebookStatusList(cfg config.Config, pool database.DB) (*issuerstatus.Service, error) {
	if cfg.AttestationRulebookStatusListAPIKey == "" {
		return nil, nil
	}
	signer, err := walletunit.LoadSigner([]byte(cfg.AttestationRulebookIssuerCert), []byte(cfg.AttestationRulebookIssuerKey))
	if err != nil {
		return nil, fmt.Errorf("rulebook issuer status list signer: %w", err)
	}
	return issuerstatus.NewService(issuerstatus.NewStore(pool), signer, cfg.AttestationStatusListBaseURL), nil
}

func newDefaultAttestationIssuer(cfg config.Config) (attestationIssuer, error) {
	switch cfg.AttestationIssuer {
	case config.IssuerStub:
		return openid4vciissuer.NewStubIssuerWithClaimDelay(cfg.AttestationStubClaimDelay), nil
	case config.IssuerVeramo:
		return openid4vciissuer.NewVeramoIssuer(
			cfg.AttestationIssuerURL,
			cfg.AttestationIssuerInstance,
			openid4vciissuer.NewBearerAuthenticator(cfg.AttestationIssuerToken),
			cfg.AttestationPingCredential,
			safehttp.NewTrustedClient(issuerHTTPTimeout),
		), nil
	default:
		return nil, fmt.Errorf("attestation issuer %q is not implemented", cfg.AttestationIssuer)
	}
}

// newAttestationHolder builds the holder-wallet engine chosen by config: the
// in-process stub (dev / CI) or the irmago EUDI engine backed by Postgres.
// extraTrustPEM is added to the holder's configured trust chain.
func newAttestationHolder(cfg config.Config, wscaStore *wsca.Store, extraTrustPEM []byte) (eudiholder.Holder, error) {
	switch cfg.AttestationHolder {
	case config.HolderStub:
		return eudiholder.NewStubHolder(), nil
	case config.HolderIrmago:
		key, err := eudiholder.ParseMasterKey(cfg.AttestationHolderMasterKey)
		if err != nil {
			return nil, err
		}
		engine := eudiholder.NewEngine(cfg.DatabaseDSN, cfg.AttestationHolderStorageDir, key, eudiholder.RedeemConfig{
			TrustChainPEM:       bytes.Join([][]byte{[]byte(cfg.AttestationHolderTrustChain), extraTrustPEM}, []byte("\n")),
			StagingTrustAnchors: cfg.AttestationHolderStagingAnchors,
			AllowInsecureHTTP:   cfg.AttestationHolderAllowInsecureHTTP,
		})
		// WSCA-backed holder binding is opt-in: only when a wallet-provider URL is
		// configured. It requires the sealed-secret store (a WSCA KEK) and a binary
		// built with the `wsca` tag (the walletmobile client is a private module).
		if cfg.AttestationHolderWSCAURL != "" {
			if !wscaCompiledIn {
				return nil, fmt.Errorf("%s is set but this binary was built without -tags wsca", "ATTESTATION_HOLDER_WSCA_URL")
			}
			if !wscaStore.Configured() {
				return nil, fmt.Errorf("%s is set but %s is not", "ATTESTATION_HOLDER_WSCA_URL", "ATTESTATION_HOLDER_WSCA_KEK")
			}
			engine.SetWSCA(&eudiholder.WSCAConfig{
				BaseURL:     cfg.AttestationHolderWSCAURL,
				KeystoreDir: cfg.AttestationHolderWSCAKeystoreDir,
				Insecure:    cfg.AttestationHolderWSCAInsecure,
				Secret:      wscaStore.Secret,
			})
		}
		return engine, nil
	default:
		return nil, fmt.Errorf("attestation holder %q is not implemented", cfg.AttestationHolder)
	}
}

// attestationIssuerURL is the hosted issuer instance base URL ({url}/{instance}),
// emitted into generated VCT documents (attestation schema issuer-config). Empty
// when the issuer is stubbed / unconfigured, in which case the generated config's
// issuer field is left for the operator to fill in.
func attestationIssuerURL(cfg config.Config) string {
	if cfg.AttestationIssuerURL == "" || cfg.AttestationIssuerInstance == "" {
		return ""
	}
	return strings.TrimRight(cfg.AttestationIssuerURL, "/") + "/" + cfg.AttestationIssuerInstance
}

// qerdsOfferSender adapts the QERDS service to the attestation slice's
// organization-delivery seam: an attestation offered to an organization is sent
// as a QERDS message to its digital address, carrying a structured OpenID4VCI
// credential offer in the body (the recipient's wallet redeems it), not a claim
// link.
type qerdsOfferSender struct {
	svc  *qerds.Service
	orgs *organization.Store
}

func (a qerdsOfferSender) SendCredentialOffer(ctx context.Context, orgID uuid.UUID, toAddress, orgName, credentialName, offerURI string) error {
	body, err := attestation.MarshalCredentialOfferEnvelope(orgName, credentialName, offerURI)
	if err != nil {
		return err
	}
	subject := fmt.Sprintf("Credential offer: %s", credentialName)
	_, err = a.svc.Send(ctx, orgID, "", toAddress, subject, body, nil)
	return err
}

func (a qerdsOfferSender) SendCredentialRevoked(ctx context.Context, orgID uuid.UUID, toAddress, credentialName, reason string) error {
	org, err := a.orgs.GetByID(ctx, orgID)
	if err != nil {
		return err
	}
	body, err := attestation.MarshalCredentialRevokedEnvelope(org.Name, credentialName, reason)
	if err != nil {
		return err
	}
	subject := fmt.Sprintf("Credential revoked: %s", credentialName)
	_, err = a.svc.Send(ctx, orgID, "", toAddress, subject, body, nil)
	return err
}

// qerdsDefaultAddress adapts qerds.Store to the organization slice's
// defaultAddressResolver seam: the dashboard's Wallet card shows the org's
// live default QERDS address rather than the registration-time snapshot on
// the organization row (#260).
type qerdsDefaultAddress struct{ store *qerds.Store }

func (a qerdsDefaultAddress) DefaultDigitalAddress(ctx context.Context, orgID uuid.UUID) (string, bool, error) {
	addr, err := a.store.DefaultAddress(ctx, orgID)
	if errors.Is(err, qerds.ErrNoSenderAddress) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return addr.Address, true, nil
}

func newQerdsProvider(cfg config.Config) (qerdsProvider, error) {
	switch cfg.QerdsProvider {
	case config.ProviderStub:
		return qerdsprovider.NewStubProvider(), nil
	case config.ProviderDomibus:
		return qerdsprovider.NewDomibusProvider(
			cfg.QerdsProviderURL,
			qerdsprovider.NewTokenAuthenticator(cfg.QerdsAuthToken),
			qerdsprovider.DomibusConfig{
				FromParty:   cfg.QerdsDomibusFromParty,
				ToParty:     cfg.QerdsDomibusToParty,
				PartyType:   cfg.QerdsDomibusPartyType,
				Service:     cfg.QerdsDomibusService,
				ServiceType: cfg.QerdsDomibusServiceType,
				Action:      cfg.QerdsDomibusAction,
			},
			safehttp.NewTrustedClient(qerdsHTTPTimeout),
		), nil
	default:
		return nil, fmt.Errorf("qerds provider %q is not implemented", cfg.QerdsProvider)
	}
}

func main() {
	if err := run(); err != nil {
		slog.Error("fatal error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

// presenterDeps are what the inbound-presentation slice is built on.
type presenterDeps struct {
	pool          *pgxpool.Pool
	recorder      audit.Recorder
	orgStore      *organization.Store
	holder        eudiholder.Holder
	requesterRoot []byte
}

// newOpenID4VPPresenter wires the inbound-presentation slice. The Request Object
// validator verifies the JAR's signature and x509_san_dns chain against irmago's
// pinned Yivi relying-party anchors plus OPENID4VP_VERIFIER_TRUST_CHAIN;
// UnverifiedDecoder (structural checks only) is the explicit dev / CI opt-out. The
// service is returned alongside the handler because it is also the QERDS receive
// path's collaborator (openid4vppresenter.Receiver, wired into qerdsService below).
// requesterRoot is this deployment's own requester CA (newRequesterCA): its
// organizations' requests to each other verify without configuration.
func newOpenID4VPPresenter(cfg config.Config, deps presenterDeps, requireUser, authorize func(http.Handler) http.Handler) (*openid4vppresenter.Handler, *openid4vppresenter.Service, error) {
	policy := openid4vppresenter.Policy{AllowInsecureHTTP: cfg.OpenID4VPPresenterAllowInsecureHTTP}
	var validator openid4vppresenter.Validator
	if cfg.OpenID4VPPresenterAllowUnverifiedRequests {
		slog.Warn("OpenID4VP request objects are accepted WITHOUT signature verification (dev only); " +
			"requests arriving over QERDS are refused, since only a verified certificate can certify their sender")
		validator = openid4vppresenter.NewUnverifiedDecoder(policy)
	} else {
		trustPEM := append([]byte(cfg.OpenID4VPVerifierTrustChain+"\n"), deps.requesterRoot...)
		trust, err := eudiholder.NewVerifierTrust(trustPEM, cfg.AttestationHolderStagingAnchors)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", "OPENID4VP_VERIFIER_TRUST_CHAIN", err)
		}
		validator = openid4vppresenter.NewVerifyingValidator(trust, policy)
	}
	if cfg.OpenID4VPPresenterAutoPresent {
		slog.Warn("OpenID4VP presentations complete immediately after organization selection (dev only; no consent layer)")
	}
	store := openid4vppresenter.NewStore(deps.pool, deps.recorder, cfg.OpenID4VPTransactionTTL, cfg.OpenID4VPOrgRequestTTL)
	svc := openid4vppresenter.NewService(
		store, deps.orgStore, deps.holder,
		openid4vppresenter.NewFetcher(policy), validator, openid4vppresenter.NewResponder(policy),
		cfg.OpenID4VPPresenterAutoPresent,
	)
	metadata, err := openid4vppresenter.NewMetadataHandler(
		openid4vppresenter.NewMetadata(cfg.AppBaseURL, eudiholder.Formats(), validator))
	if err != nil {
		return nil, nil, err
	}
	return openid4vppresenter.NewHandler(svc, metadata, requireUser, authorize), svc, nil
}

// newRequesterCA loads the CA that certifies this deployment's organizations as
// OpenID4VP relying parties, or mints an ephemeral one. An ephemeral root
// changes on every start: only this deployment trusts it, and a request signed
// before a restart no longer verifies after it.
func newRequesterCA(cfg config.Config) (*relyingparty.CA, error) {
	if cfg.OpenID4VPRequesterCACert != "" {
		ca, err := relyingparty.LoadCA([]byte(cfg.OpenID4VPRequesterCACert), []byte(cfg.OpenID4VPRequesterCAKey))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", "OPENID4VP_REQUESTER_CA_CERT", err)
		}
		return ca, nil
	}
	slog.Warn("OPENID4VP_REQUESTER_CA_CERT not set; organizations request credentials under an ephemeral CA " +
		"that no other deployment trusts and that changes on restart")
	return relyingparty.NewCA("Yivi Business Wallet ephemeral requester CA")
}

// walletUnitName is the wallet_name every BWIA states.
const walletUnitName = "Yivi Business Wallet"

// newWalletUnitSigner is the Business Wallet Provider signer from
// WALLET_UNIT_PROVIDER_CERT/KEY, or an ephemeral one when unset: then no relying
// party trusts the attestations, and they stop verifying after a restart.
func newWalletUnitSigner(cfg config.Config) (*walletunit.Signer, error) {
	if cfg.WalletUnitProviderCert != "" {
		signer, err := walletunit.LoadSigner([]byte(cfg.WalletUnitProviderCert), []byte(cfg.WalletUnitProviderKey))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", "WALLET_UNIT_PROVIDER_CERT", err)
		}
		return signer, nil
	}
	slog.Warn("WALLET_UNIT_PROVIDER_CERT not set; wallet unit attestations are signed under an ephemeral " +
		"certificate that nobody trusts and that changes on restart")
	return walletunit.NewEphemeralSigner(walletUnitName + " ephemeral provider")
}

// wscaAccountGetter reads an org's WSCA account (wsca.ErrNotActivated when it has none).
type wscaAccountGetter interface {
	Get(ctx context.Context, orgID uuid.UUID) (wsca.Account, error)
}

// walletUnitKeys reports the SKA an org's holder keys get: only when the
// irmago holder binds holder keys in the WSCA, the deployment describes its HSM, and the org
// activated its WSCA account. Anything else gets no SKA, so no badge.
type walletUnitKeys struct {
	accounts wscaAccountGetter
	levels   []string
}

func newWalletUnitKeys(cfg config.Config, accounts wscaAccountGetter) walletUnitKeys {
	if cfg.AttestationHolder != config.HolderIrmago || cfg.AttestationHolderWSCAURL == "" {
		return walletUnitKeys{}
	}
	return walletUnitKeys{accounts: accounts, levels: cfg.WalletUnitSKAKeyStorage}
}

func (k walletUnitKeys) KeyAttestation(ctx context.Context, orgID uuid.UUID) (*walletunit.KeyAttestation, error) {
	if len(k.levels) == 0 {
		return nil, nil
	}
	_, err := k.accounts.Get(ctx, orgID)
	if errors.Is(err, wsca.ErrNotActivated) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &walletunit.KeyAttestation{Levels: k.levels}, nil
}

// newWalletUnitAttester is the wallet unit attestation source WALLET_UNIT_ATTESTER selects.
func newWalletUnitAttester(cfg config.Config, store *walletunit.Store, orgs *organization.Store, signer *walletunit.Signer) walletunit.Attester {
	if cfg.WalletUnitAttester == config.ProviderStub {
		return walletunit.NewStubAttester(orgs, signer, walletUnitConfig(cfg))
	}
	return walletunit.NewProvider(store, orgs, signer, walletUnitConfig(cfg))
}

func walletUnitConfig(cfg config.Config) walletunit.Config {
	out := walletunit.Config{
		BaseURL:           cfg.AppBaseURL,
		WalletName:        walletUnitName,
		WalletVersion:     cfg.WalletUnitVersion,
		CertificationInfo: cfg.WalletUnitCertificationInfo,
	}
	if cfg.WalletUnitSKACertificationURL != "" {
		out.SKA = &walletunit.SKAConfig{
			CertificationURL:   cfg.WalletUnitSKACertificationURL,
			KeyStorage:         cfg.WalletUnitSKAKeyStorage,
			UserAuthentication: cfg.WalletUnitSKAUserAuth,
		}
	}
	return out
}

// chainedInboundConsumer notifies each QERDS inbound consumer in turn. Every
// consumer already ignores an envelope type it does not recognise (see
// attestation.OfferReceiver, openid4vppresenter.Receiver), so trying them in
// sequence is enough — qerds.Service holds only one InboundConsumer, and a
// deployment now queues two unrelated kinds of inbound envelope from it.
type chainedInboundConsumer []qerds.InboundConsumer

func (c chainedInboundConsumer) OnInboundMessage(ctx context.Context, in qerds.Inbound) error {
	for _, consumer := range c {
		if err := consumer.OnInboundMessage(ctx, in); err != nil {
			return err
		}
	}
	return nil
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.CheckServing(); err != nil {
		return err
	}
	guardDefaultClients(cfg.DevMode)

	logging.Setup(cfg.LogLevel, cfg.LogFormat, cfg.LogSource)

	startupCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	pool, err := database.NewWithOptions(startupCtx, cfg.DatabaseDSN, database.Options{
		MaxConns: cfg.DatabaseMaxConns, StatementTimeout: cfg.DatabaseStatementTimeout,
	})
	if err != nil {
		return err
	}
	defer pool.Close()
	// No statement timeout here: a lock is waited for, then held idle.
	lockPool, err := database.NewWithOptions(startupCtx, cfg.DatabaseDSN, database.Options{MaxConns: cfg.DatabaseLockMaxConns, HoldsLocks: true})
	if err != nil {
		return err
	}
	defer lockPool.Close()

	// One LISTEN tells every open page what changed, so none polls for it.
	hub := events.NewHub()
	go hub.Run(ctx, pool)

	w := &wiring{cfg: cfg, pool: pool, lockPool: lockPool, events: hub}
	defer w.close()
	for _, build := range []func(context.Context) error{
		w.buildAuth,
		w.buildOrganizations,
		w.buildMessaging,
		w.buildAttestations,
		w.buildNotifications,
		w.buildIntegrations,
		w.buildProofing,
		w.buildExport,
	} {
		if err := build(ctx); err != nil {
			return err
		}
	}
	return serve(ctx, w.httpServer())
}

// wiring holds what run builds, stage by stage: each stage reads what the
// earlier ones left here. closers are released, last first, when run returns.
type wiring struct {
	cfg  config.Config
	pool *pgxpool.Pool
	// lockPool carries the locks held across a whole operation.
	lockPool *pgxpool.Pool
	events   *events.Hub
	closers  []func()

	verifier           *openid4vpverifier.Client
	notificationStore  *notifications.Store
	recorder           notifications.Recorder
	userStore          *user.Store
	sessionStore       *session.Store
	platformAdmins     auth.PlatformAdmins
	orgStore           *organization.Store
	authService        *auth.Service
	requireUser        func(http.Handler) http.Handler
	orgService         *organization.Service
	sessionIssuer      *auth.SessionIssuer
	emailStore         *email.Store
	emailService       *email.Service
	mailLocale         email.Locale
	themeSettingsStore *themesettings.Store
	qerdsStore         *qerds.Store
	qerdsService       *qerds.Service
	attestationStore   *attestation.Store
	attHolder          eudiholder.Holder
	proofingService    *proofing.Service
	walletStore        *wallet.Store
	proofingEngine     *proofingengine.Engine
	selfReview         auth.SelfReview

	authHandler           *auth.Handler
	orgHandler            *organization.Handler
	qerdsHandler          *qerds.Handler
	walletHandler         *wallet.Handler
	walletRegistry        registryProvider
	postguardHandler      *postguard.Handler
	emailHandler          *email.Handler
	issuerSettingsHandler *issuersettings.Handler
	themeSettingsHandler  *themesettings.Handler
	presenterHandler      *openid4vppresenter.Handler
	requesterHandler      *openid4vprequester.Handler
	requestTemplates      *openid4vprequester.TemplateHandler
	attestationHandler    *attestation.Handler
	verificationHandler   *verification.Handler
	eupoaService          *eupoa.Service
	eupoaHandler          *eupoa.Handler
	// issuerStatusHandler is nil without a rulebook status list.
	issuerStatusHandler  *issuerstatus.Handler
	ebwoidStatusHandler  *registryprovider.EBWOIDStatusHandler
	wscaWalletHandler    *wscawallet.Handler
	walletUnitHandler    *walletunit.Handler
	notificationsHandler *notifications.Handler
	slackHandler         *slackchannel.Handler
	teamsHandler         *teamschannel.Handler
	provisioningHandler  *provisioning.Handler
	cscHandler           *csc.Handler
	signingHandler       *signing.Handler
	signingService       *signing.Service
	signingAPIHandler    *signing.APIHandler
	// yiviCSCHandler serves the wallet's own signing service; nil when it is off.
	yiviCSCHandler  *yivicsc.Handler
	proofingHandler *proofing.Handler
	proofingApp     server.Registerer
	// documentScanApp is the wallet's own document scan page's endpoints, with
	// Regula DocReader.
	documentScanApp server.Registerer
	exportHandler   *export.Handler
}

func (w *wiring) close() {
	for _, v := range slices.Backward(w.closers) {
		v()
	}
}

// pinger is a provider with a readiness probe.
type pinger interface {
	Ping(ctx context.Context) error
}

// probe runs p's readiness probe within timeout.
func probe(ctx context.Context, timeout time.Duration, p pinger) error {
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return p.Ping(probeCtx)
}

func (w *wiring) buildAuth(ctx context.Context) error {
	cfg := w.cfg
	w.verifier = openid4vpverifier.New(
		cfg.EudiVerifierURL,
		cfg.EudiIssuerChain,
		cfg.EudiIntendedUseID,
		cfg.EudiRegistrationCertificate,
		cfg.EudiCredentialScheme,
		safehttp.NewTrustedClient(verifierHTTPTimeout),
	)

	// Fatal startup readiness gate: fail the process at boot rather than let a
	// misconfigured verifier silently fail a user's first login (see Ping). The
	// probe confirms the verifier accepts a presentation request of our shape.
	if err := probe(ctx, verifierProbeTimeout, w.verifier); err != nil {
		return err
	}

	// Every store records audit events through this recorder: it writes the event
	// like a plain audit.DBRecorder and, for an event an org can subscribe to,
	// queues it for notification in the same transaction. A store handed a bare
	// audit.NewDBRecorder() instead is invisible to notifications, so only three get
	// one: the seeder (seeding pages nobody), the notification store itself, which
	// cannot be handed a recorder that needs it, and the organization store the
	// provisioning sync writes through (a bulk directory import would otherwise page
	// every admin once per person — see buildIntegrations).
	// The consequence of that second exception is that a notification.* action
	// would never notify — which is fine as long as none is in the catalog, and a
	// reason to think twice before putting one there.
	w.notificationStore = notifications.NewStore(w.pool, audit.NewDBRecorder())
	w.recorder = notifications.NewRecorder(audit.NewDBRecorder(), w.notificationStore)

	w.userStore = user.NewStore(w.pool)
	w.sessionStore = session.NewStore(w.pool, cfg.SessionTTL)
	cookieCfg := auth.CookieConfig{
		Secure: cfg.SessionCookieSecure,
		MaxAge: int(cfg.SessionTTL.Seconds()),
	}
	w.platformAdmins = auth.NewPlatformAdmins(cfg.PlatformAdminEmails)
	w.orgStore = organization.NewStore(w.pool, w.recorder)
	presentationStore := presentation.NewStore(w.pool, cfg.PresentationTTL)
	w.authService = auth.NewService(w.verifier, presentationStore, w.userStore, w.sessionStore, w.orgStore)
	if cfg.DevMode {
		bootstrap := auth.NewDevBootstrap(w.pool, w.userStore, w.platformAdmins)
		if err := bootstrap.Load(ctx); err != nil {
			return err
		}
		w.authService.SetDevBootstrap(bootstrap)
		slog.WarnContext(ctx, "DEV_MODE is on: stub providers may run, and the first unknown Yivi login becomes the platform admin")
	}
	w.authHandler = auth.NewHandler(w.authService, w.sessionStore, w.userStore, cookieCfg, w.platformAdmins)
	// On a dev stack a platform admin may decide their own checks, to test a
	// review alone; a deployment never allows it.
	w.selfReview = auth.NewSelfReview(cfg.DevMode, w.platformAdmins)
	w.authHandler.SetSelfReview(w.selfReview)

	startPruner(ctx, "sessions", cfg.SessionPruneEvery, w.sessionStore.DeleteExpired)
	startPruner(ctx, "presentation_sessions", cfg.SessionPruneEvery, presentationStore.DeleteExpired)
	startPruner(ctx, "openid4vp_transactions", cfg.SessionPruneEvery, openid4vppresenter.NewStore(w.pool, w.recorder, cfg.OpenID4VPTransactionTTL, cfg.OpenID4VPOrgRequestTTL).Prune)

	w.requireUser = auth.RequireUser(w.sessionStore)
	w.orgService = organization.NewService(w.userStore, w.orgStore, w.authService)
	w.sessionIssuer = auth.NewSessionIssuer(w.sessionStore, cookieCfg)
	return nil
}

func (w *wiring) buildOrganizations(ctx context.Context) error {
	cfg := w.cfg
	// Per-org e-mail (SMTP) for person-facing notifications (credential offers and
	// member invitations). Built before the org handler so invitations deliver
	// best-effort at invite / resend time.
	emailCipher, err := crypto.NewCipher(cfg.EmailEncryptionKey)
	if err != nil {
		return err
	}
	w.emailStore = email.NewStore(w.pool, w.recorder, emailCipher)
	mailLocale, ok := email.ParseLocale(cfg.MailDefaultLocale)
	if !ok {
		return fmt.Errorf("MAIL_DEFAULT_LOCALE: unsupported locale %q (supported: %v)", cfg.MailDefaultLocale, email.Locales())
	}
	w.mailLocale = mailLocale
	// Mail reuses the org's app palette (themesettings), so a tenant configures its
	// branding once and outbound mail follows.
	w.themeSettingsStore = themesettings.NewStore(w.pool, w.recorder)
	// An org on Microsoft 365 authenticates with an OAuth2 bearer token rather
	// than a password (Microsoft has turned off Basic Authentication for SMTP
	// AUTH), so the mail service needs a token source. It holds no deployment
	// configuration of its own: the app registration is per-org, on the same
	// settings row as the host and port.
	w.emailService = email.NewService(w.emailStore, mailer.New(cfg.DevMode),
		mailoauth.NewMicrosoft(&http.Client{Timeout: mailOAuthHTTPTimeout}),
		mailBranding{theme: w.themeSettingsStore}, mailLocale)
	if p := cfg.PlatformSMTP; p.Host != "" {
		w.emailService.UsePlatformSMTP(mailer.Config{
			Host: p.Host, Port: p.Port, Username: p.Username, Password: p.Password,
			FromName: email.YiviFromName, FromAddress: p.From, Trusted: true,
		})
	}

	screeningService, err := w.newScreeningService(ctx)
	if err != nil {
		return err
	}

	// Built ahead of qerdsService/qerdsHandler below so the org handler can read
	// an org's live default address for its Wallet card (#260) without this
	// slice importing qerds, which already imports organization for org-scoped
	// auth and would cycle.
	w.qerdsStore = qerds.NewStore(w.pool, w.recorder)
	w.orgHandler = organization.NewHandler(w.orgStore, w.orgService, screeningService, audit.NewReader(w.pool), w.sessionIssuer, w.emailService, cfg.AppBaseURL, w.requireUser, w.platformAdmins, qerdsDefaultAddress{w.qerdsStore})

	// Daily re-identification reminder sweep (#240 §6): mails members whose
	// identity is due soon or overdue, per each org's own policy.
	organization.NewIdentityScheduler(w.orgStore, w.emailService, cfg.AppBaseURL).Start(ctx, w.pool, organization.DefaultIdentityScheduleInterval)

	// Daily VOG reminder sweep (#242 §6): mails members whose VOG is expiring
	// soon or has expired, per each org's own screening policy.
	organization.NewScreeningScheduler(w.orgStore, w.emailService, cfg.AppBaseURL).Start(ctx, w.pool, organization.DefaultScreeningScheduleInterval)
	return nil
}

// buildExport wires data portability (Art 5(1)(l)): one admin-gated download of
// the org's data. A section is registered only once it can be written: an
// unregistered one is refused by name rather than exported empty.
func (w *wiring) buildExport(context.Context) error {
	w.exportHandler = export.NewHandler(
		export.NewService(export.NewStore(w.pool, w.recorder), []export.SectionWriter{
			export.NewOwnerIdentificationWriter(w.orgStore, w.walletStore, export.NewOwnerTables(w.pool)),
			export.WithTables(export.NewAttestationsWriter(w.attestationStore, w.attHolder), export.NewAttestationTables(w.pool)),
			export.WithTables(export.NewQerdsWriter(w.qerdsStore), export.NewQerdsTables(w.pool)),
			export.WithTables(export.NewAuditRecordsWriter(audit.NewReader(w.pool)), export.NewAuditTables(w.pool)),
			export.NewPresentationsWriter(w.pool),
			export.NewSigningWriter(w.pool),
			export.NewPostGuardWriter(w.pool),
			export.NewSettingsWriter(w.pool),
			export.NewIdentityProofingWriter(w.proofingService, export.NewIdentityProofingTables(w.pool)),
		}),
		w.requireUser, w.orgHandler.Authorize)
	return nil
}

// newScreeningService builds member screening / VOG (#242): validatie.nl
// real-time PDF check.
func (w *wiring) newScreeningService(ctx context.Context) (*organization.ScreeningService, error) {
	cfg := w.cfg
	vogValidator, err := newVogValidatorProvider(cfg)
	if err != nil {
		return nil, err
	}
	// Fatal readiness gate, mirroring every other provider: fail at boot if the
	// configured VOG validator will not accept our requests.
	if err := probe(ctx, vogProbeTimeout, vogValidator); err != nil {
		return nil, fmt.Errorf("vog validator ping: %w", err)
	}
	var vogReferenceHashKey []byte
	if cfg.VogReferenceHashKey != "" {
		vogReferenceHashKey, err = hex.DecodeString(cfg.VogReferenceHashKey)
		if err != nil {
			return nil, fmt.Errorf("VOG_REFERENCE_HASH_KEY must be hex-encoded: %w", err)
		}
	}
	// The VOG PDF parser is a PDFium WebAssembly pool; compiling the module
	// takes seconds, so it is built once here rather than per upload.
	vogParser, err := vog.NewPDFiumParser()
	if err != nil {
		return nil, fmt.Errorf("vog parser: %w", err)
	}
	w.closers = append(w.closers, func() {
		if err := vogParser.Close(); err != nil {
			slog.Error("close vog parser", slog.String("error", err.Error()))
		}
	})
	return organization.NewScreeningService(w.orgStore, vogValidator, vogParser, w.authService, w.orgService, vogReferenceHashKey), nil
}

func (w *wiring) buildMessaging(ctx context.Context) error {
	cfg := w.cfg
	qerdsProv, err := newQerdsProvider(cfg)
	if err != nil {
		return err
	}
	// Fatal readiness gate, mirroring the IRMA probe: fail at boot if the QERDS
	// provider will not accept our requests.
	if err := probe(ctx, qerdsProbeTimeout, qerdsProv); err != nil {
		return fmt.Errorf("qerds provider ping: %w", err)
	}
	w.qerdsService = qerds.NewService(w.qerdsStore, w.qerdsStore, qerdsProv)
	w.qerdsHandler = qerds.NewHandler(w.qerdsService, w.qerdsStore, w.qerdsStore, w.qerdsStore, w.requireUser, w.orgHandler.Authorize, cfg.QerdsWebhookSecret)

	registry, err := newRegistryProvider(cfg, w.pool, w.recorder)
	if err != nil {
		return err
	}
	// Fatal readiness gate, mirroring the QERDS probe: fail at boot if the
	// registry (KVK) provider will not accept our requests.
	if err := probe(ctx, qerdsProbeTimeout, registry); err != nil {
		return fmt.Errorf("wallet registry ping: %w", err)
	}
	// The wallet service also needs the holder engine, so buildAttestations builds it.
	w.walletRegistry = registry

	// PostGuard is an optional org capability; unlike the verifier/QERDS/registry
	// it has no fatal boot gate (a send surfaces a clear error if unconfigured).
	// A present-but-malformed key-encryption key is still a real misconfiguration.
	postguardCipher, err := postguard.NewCipher(cfg.PostGuardEncryptionKey)
	if err != nil {
		return err
	}
	postguardStore := postguard.NewStore(w.pool, w.recorder, postguardCipher)
	postguardClient := postguard.NewClient(cfg.PostGuardSidecarURL, cfg.PostGuardSharedSecret, safehttp.NewTrustedClient(postguardHTTPTimeout))
	postguardService := postguard.NewService(postguardStore, postguardClient, postguardNotifier{email: w.emailService}, cfg.PostGuardWebsiteURL)
	w.postguardHandler = postguard.NewHandler(postguardService, w.requireUser, w.orgHandler.Authorize)
	slog.Info("postguard environment",
		slog.String("websiteUrl", cfg.PostGuardWebsiteURL),
		slog.String("pkgUrl", cfg.PostGuardPkgURL),
		slog.String("cryptifyUrl", cfg.PostGuardCryptifyURL))
	return nil
}

// buildWallet wires wallet registration: the KVK registry from buildMessaging and
// the EBWOID issuer, which stores the org's owner identification data in holder.
// Only the seeded register's stub issuer exists until KVK's issuer (YIV-622).
func (w *wiring) buildWallet(holder eudiholder.Holder, ebwoidStatus *registryprovider.EBWOIDStatusList) *wallet.Service {
	walletStore := wallet.NewStore(w.pool, w.recorder, walletunit.NewStore(w.pool, w.recorder))
	w.walletStore = walletStore
	ownerID := wallet.OwnerID{Issuer: registryprovider.StubEBWOIDIssuer{Status: ebwoidStatus}, Holder: holder}
	walletService := wallet.NewService(walletStore, w.walletRegistry, ownerID, w.authService, w.userStore, w.qerdsStore)
	w.walletHandler = wallet.NewHandler(walletService, w.sessionIssuer, w.requireUser, w.orgHandler.Authorize)
	return walletService
}

// stubKVKSignerName names the stub KVK's status list certificate.
const stubKVKSignerName = "Stub KVK EBWOID issuer"

// newEBWOIDStatusList is the stub KVK's EBWOID status list. Its key is new on every
// start, which works because the irmago holder runs as one replica (ops enforces it).
func newEBWOIDStatusList(cfg config.Config, pool database.DB) (*registryprovider.EBWOIDStatusList, *walletunit.Signer, error) {
	signer, err := walletunit.NewEphemeralSigner(stubKVKSignerName)
	if err != nil {
		return nil, nil, fmt.Errorf("stub KVK status list signer: %w", err)
	}
	return registryprovider.NewEBWOIDStatusList(pool, signer, cfg.AttestationStatusListBaseURL), signer, nil
}

func (w *wiring) buildAttestations(ctx context.Context) error {
	cfg := w.cfg
	rulebookStatus, err := newRulebookStatusList(cfg, w.pool)
	if err != nil {
		return err
	}
	var entries openid4vciissuer.StatusEntries
	if rulebookStatus != nil {
		entries = rulebookStatus
		w.issuerStatusHandler = issuerstatus.NewHandler(rulebookStatus, cfg.AttestationRulebookStatusListAPIKey)
	}
	attIssuer, err := newAttestationIssuer(cfg, entries)
	if err != nil {
		return err
	}
	// Fatal readiness gate, mirroring the verifier/QERDS probes: fail at boot if the
	// issuer will not accept a credential offer of our shape.
	if err := probe(ctx, issuerProbeTimeout, attIssuer); err != nil {
		return fmt.Errorf("attestation issuer ping: %w", err)
	}
	w.emailHandler = email.NewHandler(w.emailStore, w.emailService, w.requireUser, w.orgHandler.Authorize)

	issuerSettingsStore := issuersettings.NewStore(w.pool, w.recorder)
	w.issuerSettingsHandler = issuersettings.NewHandler(issuerSettingsStore, w.requireUser, w.orgHandler.Authorize)

	wscaCipher, err := crypto.NewCipher(cfg.AttestationHolderWSCAKEK)
	if err != nil {
		return err
	}
	wscaStore := wsca.NewStore(w.pool, wscaCipher, w.recorder)

	w.themeSettingsHandler = themesettings.NewHandler(w.themeSettingsStore, w.requireUser, w.orgHandler.Authorize)

	ebwoidStatus, kvkSigner, err := newEBWOIDStatusList(cfg, w.pool)
	if err != nil {
		return err
	}
	w.ebwoidStatusHandler = registryprovider.NewEBWOIDStatusHandler(ebwoidStatus)
	attHolder, err := w.openAttestationHolder(ctx, wscaStore, kvkSigner.RootPEM())
	if err != nil {
		return err
	}
	walletService := w.buildWallet(attHolder, ebwoidStatus)

	// Inbound OpenID4VP: an external verifier invoking the business wallet as
	// the holder (#188), and — via the QERDS receiver wired into qerdsService
	// below — another org's wallet doing the same over QERDS (#271). Request
	// Objects are refused until a deployment opts into the structural
	// (unverified) decoder; the signed-request cryptography is #112's, and
	// completing a presentation right after organization selection is a dev-only
	// stand-in for the consent layer (#113). Built ahead of the QERDS wiring
	// below because presenterService is its Receiver's collaborator. See
	// .ai/features/openid4vp-inbound.md and .ai/features/oid4vp-over-qerds.md.
	requesterCA, err := newRequesterCA(cfg)
	if err != nil {
		return err
	}
	presenterHandler, presenterService, err := newOpenID4VPPresenter(cfg, presenterDeps{
		pool: w.pool, recorder: w.recorder, orgStore: w.orgStore, holder: attHolder, requesterRoot: requesterCA.RootPEM(),
	}, w.requireUser, w.orgHandler.Authorize)
	if err != nil {
		return err
	}
	w.presenterHandler = presenterHandler
	// The other direction (#271): an organization asks another for credentials
	// under a certificate from requesterCA, sends the invocation over QERDS and
	// verifies the answer against the same issuers its own holder trusts.
	requesterIssuerTrust, err := eudiholder.NewIssuerTrust([]byte(cfg.AttestationHolderTrustChain), cfg.AttestationHolderStagingAnchors)
	if err != nil {
		return fmt.Errorf("%s: %w", "ATTESTATION_HOLDER_TRUST_CHAIN", err)
	}
	requesterStore := openid4vprequester.NewStore(w.pool, w.recorder)
	w.requesterHandler = openid4vprequester.NewHandler(
		openid4vprequester.NewService(
			requesterStore, w.qerdsService, requesterCA,
			relyingparty.NewTokenVerifier(requesterIssuerTrust,
				eudiholder.NewStatusListChecker(requesterIssuerTrust, cfg.AttestationHolderAllowInsecureHTTP)),
			cfg.OpenID4VPRequesterPublicURL, cfg.OpenID4VPOrgRequestTTL),
		w.requireUser, w.orgHandler.Authorize)
	w.requestTemplates = openid4vprequester.NewTemplateHandler(requesterStore, w.requireUser, w.orgHandler.Authorize)

	attestationStore := attestation.NewStore(w.pool, w.recorder)
	w.attestationStore, w.attHolder = attestationStore, attHolder
	// The QERDS message screen renders a credential-offer body as a parsed
	// attestation summary instead of raw envelope JSON; wired via a setter (like
	// the inbound consumer below) because qerds.Handler is constructed before
	// the attestation store exists.
	w.qerdsHandler.SetOfferLookup(attestation.NewOfferAnnotator(attestationStore))
	// An inbound QERDS message carrying an OpenID4VCI credential offer is queued
	// for the receiving org to accept or decline; accepting redeems it into the
	// org's holder engine and indexes it (source=qerds).
	trustedSenders := attestation.NewTrustedOfferSenders(cfg.QerdsTrustedOfferSenders, cfg.QerdsTrustedOfferParties)
	logQerdsInboundPolicy(ctx, cfg, trustedSenders)
	attestationService := attestation.NewService(
		attestationStore, attIssuer, issuerSettingsStore, w.emailService, qerdsOfferSender{svc: w.qerdsService, orgs: w.orgStore}, attestationStore, attestationStore, attHolder, cfg.AppBaseURL,
	)
	w.qerdsService.SetInboundConsumer(chainedInboundConsumer{
		attestation.NewOfferReceiver(attestationStore, trustedSenders),
		attestation.NewDeclineReceiver(attestationStore),
		attestation.NewRevokedReceiver(attestationService),
		openid4vppresenter.NewReceiver(presenterService),
	})

	// Drain inbound for every provisioned address on a ticker, so a remote party's
	// credential offer is received without an operator being logged in.
	startQerdsInboundPoller(ctx, w.qerdsService, cfg.QerdsInboundPollInterval)
	// A revoked EBWOID means the company ended: its wallet is revoked (Art 6(2)).
	attestationService.SetOwnerIDRevoker(walletService)
	webhook, err := slackchannel.NormalizeWebhookURL(cfg.PlatformSlackWebhookURL)
	if err != nil {
		return fmt.Errorf("platform slack webhook: %w", err)
	}
	if cfg.PlatformSMTP.Host == "" {
		slog.WarnContext(ctx, "no platform SMTP server, so an org without SMTP settings of its own is not mailed when its wallet is revoked")
	}
	alert := providerlisting.NewPlatformAlerter(webhook, w.emailService, cfg.PlatformAdminEmails, cfg.AppBaseURL)
	walletNotices := providerlisting.NewMailNotifier(w.emailService, w.orgStore, alert, cfg.AppBaseURL, cfg.RevocationPolicyURL)
	walletService.SetCeasedNotices(walletNotices, alert)
	startPruner(ctx, "wallet_ceased_notices", ceasedNoticeEvery, walletService.SendCeasedNotices)
	if err := startProviderListing(ctx, cfg, w.pool, walletService, walletNotices, alert); err != nil {
		return err
	}
	attestationService.SetLocalIssuers(w.qerdsStore, attestationStore)
	attestationService.SetStatusListPolicy(attestation.StatusListPolicy{
		Enforce:        !cfg.DevMode,
		Default:        cfg.AttestationIssuerStatusList,
		RulebookRouted: cfg.AttestationRulebookIssuerURL != "",
		Rulebook:       rulebookStatus != nil,
	})
	// Re-read the issuer status list of every held credential, so a credential
	// revoked after it was received stops reading as valid. Deploys come more
	// often than the interval, so it also runs at boot.
	// The stub KVK's EBWOID list is served by this backend, so the first run waits
	// until it serves, and until an old replica of a rollout, signing with another
	// key, has stopped.
	startPrunerAfter(ctx, "attestation_held_status", heldStatusBootDelay, heldStatusRecheckEvery, attestationService.RecheckAllHeld)
	// Auto-issue an org's configured onboarding attestations when a member accepts
	// an invitation. Wired via a setter (like the inbound QERDS consumer) because
	// the org service is constructed before the attestation service.
	w.orgService.SetOnboardingIssuer(attestation.NewOnboardingIssuer(attestationStore, attestationService))
	w.attestationHandler = attestation.NewHandler(attestationStore, attestationService, issuerSettingsStore, w.orgStore, attestationIssuerURL(cfg), w.requireUser, w.orgHandler.Authorize)
	w.eupoaService = eupoa.NewService(eupoa.NewStore(w.pool), w.orgStore, attestationService, attestationService)
	w.eupoaHandler = eupoa.NewHandler(w.eupoaService, w.requireUser, w.orgHandler.Authorize)
	w.orgHandler.SetBasisEndedHook(w.eupoaService.BasisEnded)
	// Catches what no request triggers: a mandate or EU-PoA validity ending, a revoked org.
	database.Periodic{Name: "eu-poa-reconcile", Interval: eupoa.DefaultReconcileInterval, Runs: w.pool}.Start(ctx, w.eupoaService.ReconcileAll)

	// Verifications (#245): an organisation asking another business wallet to
	// present a credential. The request is minted at the same hosted verifier the
	// login flow uses and the disclosure is graded against the org's own issuance
	// ledger, so it reuses the attestation store rather than a status list.
	verificationStore := verification.NewStore(w.pool, w.recorder)
	verificationService := verification.NewService(verificationStore, verificationStore, w.verifier, attestationStore, cfg.AppBaseURL, cfg.VerificationSessionTTL)
	w.verificationHandler = verification.NewHandler(verificationStore, verificationService, w.requireUser, w.orgHandler.Authorize)

	// Org-admin WSCA holder-wallet lifecycle (activate / rotate). It shares the
	// sealed-secret store + keystore layout with the holder redeem path so a wallet
	// activated here is the one the redeem path signs with. Enabled (Configured())
	// only when a wallet-provider URL is set.
	wscaActivator := wscawallet.NewActivator(
		cfg.AttestationHolderWSCAURL != "",
		func(orgID uuid.UUID) (wscawallet.WalletClient, error) {
			return newWSCAWalletClient(cfg, orgID)
		},
		wscaStore,
	)
	w.wscaWalletHandler = wscawallet.NewHandler(wscaActivator, w.requireUser, w.orgHandler.Authorize)

	walletUnitSigner, err := newWalletUnitSigner(cfg)
	if err != nil {
		return err
	}
	walletUnitStore := walletunit.NewStore(w.pool, w.recorder)
	walletUnitAttester := newWalletUnitAttester(cfg, walletUnitStore, w.orgStore, walletUnitSigner)
	w.walletUnitHandler = walletunit.NewHandler(walletUnitStore, walletUnitAttester, newWalletUnitKeys(cfg, wscaStore), w.requireUser, w.orgHandler.Authorize)
	return nil
}

// openAttestationHolder opens the holder engine, closed when run returns.
func (w *wiring) openAttestationHolder(ctx context.Context, wscaStore *wsca.Store, extraTrustPEM []byte) (eudiholder.Holder, error) {
	attHolder, err := newAttestationHolder(w.cfg, wscaStore, extraTrustPEM)
	if err != nil {
		return nil, err
	}
	// Fatal readiness gate, mirroring the issuer probe: fail at boot if the holder
	// engine cannot open + migrate its per-org schema (irmago) against Postgres.
	if err := probe(ctx, holderProbeTimeout, attHolder); err != nil {
		return nil, fmt.Errorf("attestation holder ping: %w", err)
	}
	w.closers = append(w.closers, func() {
		if err := attHolder.Close(); err != nil {
			slog.Error("closing attestation holder", slog.String("error", err.Error()))
		}
	})
	return attHolder, nil
}

// logQerdsInboundPolicy says at boot whose credential offers are queued and
// whether the provider may push inbound messages.
func logQerdsInboundPolicy(ctx context.Context, cfg config.Config, trustedSenders attestation.TrustedOfferSenders) {
	// Two allowlists decide whose offers are queued at all: the AS4 party that
	// delivered the message (verified by the gateway) and the originalSender
	// address it claims (written by the sender). Unset trusts everyone, which is
	// only safe while every sender is an org on this deployment — warn loudly,
	// because peering with an external AS4 party (see partners/verid/) makes that
	// assumption false.
	if trustedSenders.PartiesConfigured() {
		slog.InfoContext(ctx, "qerds credential-offer party allowlist active",
			slog.Any("trustedParties", trustedSenders.Parties()))
	} else {
		slog.WarnContext(ctx, "qerds credential-offer AS4 party allowlist NOT configured; "+
			"any party the PMode admits can put an offer in front of an org admin, whatever "+
			"originalSender it claims. Set QERDS_TRUSTED_OFFER_PARTIES before peering "+
			"with an external AS4 party.")
	}
	if trustedSenders.Configured() {
		slog.InfoContext(ctx, "qerds credential-offer sender allowlist active",
			slog.Any("trustedSenders", trustedSenders.Patterns()))
	} else {
		slog.WarnContext(ctx, "qerds credential-offer sender allowlist NOT configured; "+
			"offers from ANY sender address will be queued for acceptance. Set "+
			"QERDS_TRUSTED_OFFER_SENDERS before peering with an external AS4 party.")
	}

	// The other inbound path is the push webhook, which serves only when a
	// secret is configured (a secretless deployment 404s it). Say so at boot:
	// a disabled push path must be a visible choice, not a silent 404 (#105).
	if cfg.QerdsWebhookSecret == "" {
		slog.WarnContext(ctx, "qerds inbound webhook push disabled; POST /api/v1/qerds/webhook returns 404 "+
			"and inbound delivery relies on the background poller alone. Set "+
			"QERDS_WEBHOOK_SECRET when the provider should push.")
	} else {
		slog.InfoContext(ctx, "qerds inbound webhook push enabled")
	}
}

func (w *wiring) buildNotifications(ctx context.Context) error {
	cfg := w.cfg
	w.notificationsHandler = notifications.NewHandler(w.notificationStore, w.requireUser, w.orgHandler.Authorize)

	// Per-org Slack incoming webhook, the notification layer's second channel. The
	// webhook URL is encrypted at rest under its own deployment key; without that key
	// an org cannot save one (slackchannel.ErrNoEncryptionKey).
	slackCipher, err := crypto.NewCipher(cfg.SlackEncryptionKey)
	if err != nil {
		return err
	}
	slackStore := slackchannel.NewStore(w.pool, w.recorder, slackCipher)
	slackChannel := slackchannel.New(slackStore, w.orgStore, cfg.AppBaseURL, w.mailLocale)
	w.slackHandler = slackchannel.NewHandler(slackStore, slackChannel, w.requireUser, w.orgHandler.Authorize)

	// Per-org Microsoft Teams webhook, the notification layer's third channel. Same
	// shape as Slack, on its own deployment key: without it an org cannot save one
	// (teamschannel.ErrNoEncryptionKey).
	teamsCipher, err := crypto.NewCipher(cfg.TeamsEncryptionKey)
	if err != nil {
		return err
	}
	teamsStore := teamschannel.NewStore(w.pool, w.recorder, teamsCipher)
	teamsChannel := teamschannel.New(teamsStore, w.orgStore, cfg.AppBaseURL, w.mailLocale)
	w.teamsHandler = teamschannel.NewHandler(teamsStore, teamsChannel, w.requireUser, w.orgHandler.Authorize)

	// Drain the notification outbox out of band, into the channels registered here.
	// A channel a deployment leaves out keeps the orgs' saved preference and delivers
	// nothing until it is registered (see notifications.Dispatcher).
	dispatcher := notifications.NewDispatcher(w.notificationStore, w.notificationStore)
	dispatcher.Register(emailchannel.New(w.emailService, w.orgStore, cfg.AppBaseURL))
	dispatcher.Register(slackChannel)
	dispatcher.Register(teamsChannel)
	database.RunOnNotify(ctx, w.pool, notifications.OutboxChannel, "notifications", dispatcher.Run)
	return nil
}

func (w *wiring) buildIntegrations(ctx context.Context) error {
	cfg := w.cfg
	// Directory provisioning. Unlike the verifier/QERDS/registry there is no boot
	// gate: the source is configured per organisation, not per deployment, so
	// there is nothing to probe at startup and a tenant with an expired secret
	// must not fail everyone else's deploy. A run's outcome lands on the org's
	// settings row and in its audit log instead.
	provisioningCipher, err := crypto.NewCipher(cfg.ProvisioningEncryptionKey)
	if err != nil {
		return err
	}
	provisioningStore := provisioning.NewStore(w.pool, w.recorder, provisioningCipher)
	// The sync writes memberships through its own organization store, built on the
	// plain audit recorder rather than the notifications one. Its changes are
	// audited exactly like a hand-made invite or off-boarding; they just do not page
	// anybody. membership.invited, membership.revoked and membership.role_changed
	// are all in the notifications catalogue, so a first run against a directory of
	// five hundred people would mail every admin five hundred times for one act of
	// configuration — and every leaver sweep after that in bursts. Same exception,
	// and the same reason, as internal/seed. Pass `recorder` here to reverse it.
	provisioningOrgStore := organization.NewStore(w.pool, audit.NewDBRecorder())
	provisioningService := provisioning.NewService(provisioningStore, provisioningOrgStore, provisioningOrgStore, w.emailService, cfg.AppBaseURL)
	provisioningService.Register(provisioner.NewEntra(&http.Client{Timeout: provisioningHTTPTimeout}))
	w.provisioningHandler = provisioning.NewHandler(provisioningStore, provisioningService, w.requireUser, w.orgHandler.Authorize)
	provisioning.NewScheduler(provisioningStore, provisioningService).Start(ctx, w.pool, provisioning.DefaultSyncInterval)

	// Per-org CSC signing-provider settings (a remote QTSP driven over the CSC API
	// v2). Settings + a connection test only for now; the signing ceremony is a
	// separate seam. Its own deployment key encrypts the client secret at rest;
	// without it an org cannot save one (csc.ErrNoEncryptionKey).
	cscCipher, err := crypto.NewCipher(cfg.CSCEncryptionKey)
	if err != nil {
		return err
	}
	// The wallet's own signing service, which every org signs with until it
	// connects another provider. Nil without the key above: it has signing keys
	// to keep.
	hosted, err := w.buildHostedSigning(ctx, cscCipher)
	if err != nil {
		return err
	}
	cscStore := csc.NewStore(w.pool, w.recorder, cscCipher, hosted.builtIn)
	w.cscHandler = csc.NewHandler(cscStore, csc.NewClient(safehttp.Policy{AllowInsecureHTTP: cfg.DevMode}), hosted.builtIn, w.requireUser, w.orgHandler.Authorize)

	// Qualified document signing: the business wallet as the RP-centric SCA driving
	// the per-org CSC provider (base URL + OAuth client from cscStore). A request is
	// co-signed by its selected signers — org members and external signees alike, each
	// with their own linked credential — and, once fully signed, delivered to a
	// recipient over email or QERDS.
	signingStore := signing.NewStore(w.pool, w.recorder)
	signingDelivery := signingDeliverer{email: w.emailService, qerds: w.qerdsService, orgs: w.orgStore}
	signingNotify := signingNotifier{email: w.emailService, orgs: w.orgStore, appBaseURL: cfg.AppBaseURL}
	// SigningRedirectURI is the QTSP-registered OAuth callback; empty falls back to
	// the localhost default inside NewService (see signing.DefaultRedirectURI). A
	// hosted deploy sets SIGNING_REDIRECT_URI to its own public callback.
	w.signingService = signing.NewService(signingStore, hosted.provider, cscStore, signingMembers{store: w.orgStore}, signingOrgs{store: w.orgStore}, signingDelivery, signingNotify, cfg.SigningRedirectURI, cfg.AppBaseURL, cfg.SigningOAuthIssuerInternal)
	if hosted.builtIn != nil {
		w.signingService.UseHostedProvider(hosted.builtIn.BaseURL, hosted.redirectURI)
	}
	// Signers are asked to sign by mail, so a request is refused while the
	// organisation cannot send any.
	w.signingService.RequireMail(signingMail{email: w.emailService})
	database.Periodic{Name: "signing-redelivery", Interval: signing.RedeliveryInterval, Runs: w.pool}.
		Start(ctx, w.signingService.RedeliverStalled)
	w.signingHandler = signing.NewHandler(w.signingService, w.requireUser, w.orgHandler.Authorize)
	w.signingHandler.SetEvents(w.events)
	return nil
}

// signingProvider is the provider seam the signing ceremony drives.
type signingProvider interface {
	Discover(ctx context.Context, baseURL string) (signingprovider.Info, error)
	AuthorizeURL(issuer string, p signingprovider.AuthorizeParams) string
	ExchangeToken(ctx context.Context, issuer, clientID, clientSecret, code, codeVerifier, redirectURI string) (signingprovider.Token, error)
	ListCredentials(ctx context.Context, baseURL, accessToken string) ([]string, error)
	CredentialInfo(ctx context.Context, baseURL, accessToken, credentialID string) (signingprovider.Credential, error)
	SignHash(ctx context.Context, baseURL, accessToken, credentialID string, hashesB64 []string, signAlgoOID, hashAlgoOID string) ([]string, error)
}

// hostedSigning is what the wallet's own signing service contributes to the
// signing slices: how the settings name it (builtIn, nil when it is off), the
// callback its built-in client returns to, and the provider the ceremony drives,
// which answers for the service in process and passes every other provider on.
type hostedSigning struct {
	builtIn     *csc.BuiltIn
	redirectURI string
	provider    signingProvider
}

// buildHostedSigning starts the wallet's own signing service (internal/yivicsc)
// and mounts its routes. Without a CSC encryption key the service is off and the
// ceremony drives remote providers only. A key that does not open the service's
// certificate authority fails the boot, as every provider's probe does.
func (w *wiring) buildHostedSigning(ctx context.Context, cscCipher *crypto.Cipher) (hostedSigning, error) {
	remote := signingprovider.NewClient(safehttp.Policy{AllowInsecureHTTP: w.cfg.DevMode}, w.cfg.SigningOAuthIssuerInternal)
	if cscCipher == nil {
		slog.WarnContext(ctx, "the built-in signing service is off: CSC_ENCRYPTION_KEY is not set, so organisations can only sign with a provider they connect themselves")
		return hostedSigning{provider: remote}, nil
	}
	subjectSecret, clientSecret, err := yivicsc.DeriveSecrets(cscCipher)
	if err != nil {
		return hostedSigning{}, err
	}
	// The API is served under the app's own origin: by the same container in
	// production, through the dev server's proxy locally.
	apiURL := strings.TrimRight(w.cfg.AppBaseURL, "/") + apiPrefix
	redirectURI := apiURL + signing.CallbackPath
	service := yivicsc.NewService(yivicsc.NewStore(w.pool, cscCipher), w.verifier, subjectSecret, yivicsc.Config{
		PublicURL:  apiURL,
		AppBaseURL: w.cfg.AppBaseURL,
		Clients:    []yivicsc.Client{{ID: yivicsc.ClientID, Secret: clientSecret, RedirectURI: redirectURI}},
	})
	if err := probe(ctx, hostedSigningProbeTimeout, service); err != nil {
		return hostedSigning{}, fmt.Errorf("built-in signing service: %w", err)
	}
	w.yiviCSCHandler = yivicsc.NewHandler(service)
	info := service.Info()
	return hostedSigning{
		builtIn: &csc.BuiltIn{
			BaseURL: service.BaseURL(), ClientID: yivicsc.ClientID, ClientSecret: clientSecret,
			Info: csc.Info{Name: info.Name, Specs: info.Specs},
		},
		redirectURI: redirectURI,
		provider:    yivicsc.NewProvider(service, remote),
	}, nil
}

func (w *wiring) buildProofing(ctx context.Context) error {
	cfg := w.cfg
	// Identity proofing: the wallet's own engine runs every org's sessions, the
	// org being its tenant. The deployment key seals the sessions' evidence and
	// the webhook secrets; without it nothing can be sent
	// (proofing.ErrNoEncryptionKey).
	proofingCipher, err := crypto.NewCipher(cfg.IdentityProofingEncryptionKey)
	if err != nil {
		return fmt.Errorf("identity proofing encryption key: %w", err)
	}
	if proofingCipher == nil {
		slog.WarnContext(ctx, "identity proofing is off: IDENTITY_PROOFING_ENCRYPTION_KEY is not set, so no proofing request can be sent and no webhook is delivered")
	}
	proofingRequests := proofing.NewRequestStore(w.pool, w.recorder, proofingCipher)
	brandingResolver := proofing.NewAppBrandingResolver(proofingRequests, proofing.NewOrgSettingsStore(w.pool, w.recorder),
		proofing.NewBrandStore(w.pool, w.recorder), w.themeSettingsStore)
	branding := appBranding{brandingResolver}
	// The proofing jobs outlive the HTTP drain, so the notices and webhook
	// deliveries the last requests cause still go out; they stop when run
	// returns, after it.
	proofingJobs, stopProofingJobs := context.WithCancel(context.WithoutCancel(ctx))
	w.closers = append(w.closers, stopProofingJobs)
	ips, proofingEngine, err := newProofingProvider(ctx, cfg, w.pool, proofingCipher, w.orgStore, deviceTrail{proofingRequests}, branding)
	if err != nil {
		return err
	}
	proofingWebhooks := proofing.NewWebhookStore(w.pool, w.recorder, proofingCipher)
	proofingRequests.UseLockPool(w.lockPool)
	proofingService := proofing.NewService(
		proofing.NewStores(w.pool, w.recorder, proofingCipher, proofingRequests, proofingWebhooks),
		ips, w.verifier, w.emailService)
	if err := w.setDocumentCheckers(ctx, proofingService); err != nil {
		return err
	}
	// The address step checks a Dutch address against the BAG.
	addressLookup := addresslookup.NewPDOK(cfg.AddressLookupURL, safehttp.NewTrustedClient(addressLookupHTTPTimeout))
	if err := probe(ctx, addressLookupProbeTimeout, addressLookup); err != nil {
		return fmt.Errorf("address lookup ping: %w", err)
	}
	proofingService.SetAddressLookup(addressLookup)
	// A flow's document photo is taken in the browser through ID Scan; without
	// its key no such flow is sent.
	if cfg.IDScanKeyID != "" {
		scanner := idscan.New(cfg.IDScanKeyID, cfg.IDScanSecret, cfg.IDScanAPIURL, safehttp.NewTrustedClient(idScanHTTPTimeout))
		proofingService.SetDocumentScanner(proofing.DocumentProviderIDScan, scanner)
		// Scans still run on the account's current checks if CM can't be reached.
		if cfg.SetIDScanQualityChecks {
			if err := scanner.SetQualityChecks(ctx, cfg.IDScanQualityChecks); err != nil {
				slog.ErrorContext(ctx, "ID Scan quality checks not set", slog.String("error", err.Error()))
			}
		}
	}
	// A flow may take it through a self-hosted Regula DocReader instead, on the
	// wallet's own scan page. A scan's result waits sealed for its request.
	w.documentScanApp = noRoutes{}
	if cfg.RegulaDocReaderURL != "" {
		if proofingCipher == nil {
			return errors.New("REGULA_DOCREADER_URL needs IDENTITY_PROOFING_ENCRYPTION_KEY: it seals a document scan's result")
		}
		reader := regulascan.NewClient(cfg.RegulaDocReaderURL, cfg.RegulaDocReaderScenario, safehttp.NewTrustedClient(regulaDocReaderHTTPTimeout))
		// DocReader loads its databases for a while after it starts: a scan
		// taken before it answers fails, the API does not wait for it.
		if err := probe(ctx, regulaDocReaderProbeTimeout, reader); err != nil {
			slog.WarnContext(ctx, "Regula DocReader does not answer yet", slog.String("error", err.Error()))
		}
		scanner := regulascan.NewScanner(reader, regulascan.NewStore(w.pool), proofingCipher, cfg.AppBaseURL)
		proofingService.SetDocumentScanner(proofing.DocumentProviderRegula, scanner)
		w.documentScanApp = regulascan.NewHandler(scanner)
		startPruner(proofingJobs, "identity_proofing_regula_scans", cfg.SessionPruneEvery, scanner.Prune)
	}
	// An external person's session keeps its personal data for the org's data retention.
	startPruner(proofingJobs, "identity_proofing_purge", cfg.SessionPruneEvery, proofingService.PurgeDue)
	// The engine tells the service about every session change; a session
	// nobody finishes is reconciled at its cap. Neither polls.
	w.proofingService = proofingService
	proofingService.SetHostedBaseURL(strings.TrimSuffix(cfg.AppBaseURL, "/") + "/p/")
	proofingService.SetReviewBaseURL(strings.TrimSuffix(cfg.AppBaseURL, "/") + "/r/")
	if stub, ok := ips.(interface{ OnSessionChange(func(string)) }); ok {
		stub.OnSessionChange(func(sessionID string) { proofingService.SessionChanged(proofingJobs, sessionID) })
	}
	w.proofingApp = noRoutes{}
	if proofingEngine != nil {
		proofingEngine.SetNotifier(proofingService.SessionChanged)
		go proofingEngine.Run(proofingJobs)
		w.proofingEngine = proofingEngine
		w.proofingApp = proofingEngine
		startPruner(proofingJobs, "identity_proofing_engine_sessions", cfg.SessionPruneEvery, proofingEngine.Purge)
		startPruner(proofingJobs, "identity_proofing_regula_sweep", cfg.SessionPruneEvery, proofingEngine.SweepRegula)
	}
	database.RunOnNotify(proofingJobs, w.pool, proofing.SessionChannel, "identity_proofing_deadlines", proofingService.ReconcileDue)
	// Webhooks go out as their change commits, retries at their due time, to
	// the org's endpoint (https, public addresses only). Without the key no
	// secret opens, so the deliverer does not run at all.
	if proofingCipher != nil {
		deliverer := proofing.NewDeliverer(proofingWebhooks, safehttp.Policy{})
		deliverer.SetResults(proofingService)
		database.RunOnNotify(proofingJobs, w.pool, proofing.WebhookChannel, "identity_proofing_webhooks", deliverer.Run)
	}
	w.proofingHandler = proofing.NewHandler(proofingService, w.requireUser, w.orgHandler.Authorize)
	// The signing API takes the org's API keys, which the proofing handler
	// authenticates.
	w.signingAPIHandler = signing.NewAPIHandler(w.signingService, signingAPIAuth{keys: w.proofingHandler, orgs: w.orgStore})
	proofingIdempotency := proofing.NewIdempotencyStore(w.pool, proofingCipher)
	w.proofingHandler.SetIdempotencyStore(proofingIdempotency)
	w.proofingHandler.SetPlatformAdmins(w.platformAdmins)
	w.proofingHandler.SetSelfReview(w.selfReview)
	w.proofingHandler.SetAppBranding(brandingResolver)
	w.proofingHandler.SetEvents(w.events)
	startPruner(proofingJobs, "identity_proofing_idempotency_keys", cfg.SessionPruneEvery, proofingIdempotency.Prune)
	startPruner(proofingJobs, "identity_proofing_webhook_deliveries", cfg.SessionPruneEvery, proofingWebhooks.PruneDeliveries)
	return nil
}

// setDocumentCheckers gives the proofing service its diploma and
// Verzekeringsbericht checks.
func (w *wiring) setDocumentCheckers(ctx context.Context, proofingService *proofing.Service) error {
	sealValidators, err := newSealValidators(ctx, w.cfg)
	if err != nil {
		return err
	}
	// A diploma extract or a Verzekeringsbericht is parsed on its own PDFium
	// pool, apart from VOG's.
	diplomaPool, err := newDiplomaPDFiumPool()
	if err != nil {
		return err
	}
	w.closers = append(w.closers, func() {
		if err := diplomaPool.Close(); err != nil {
			slog.Error("close diploma pdfium pool", slog.String("error", err.Error()))
		}
	})
	diplomaParser := diploma.NewPDFiumParser(diplomaPool)
	diplomaChecker := diploma.NewChecker(sealValidators.diploma, diplomaParser)
	if err := diplomaChecker.Ping(ctx); err != nil {
		return fmt.Errorf("diploma validator ping: %w", err)
	}
	proofingService.SetDiplomaChecker(diplomaChecker)

	if sealValidators.employment == nil {
		return nil
	}
	employmentChecker := employment.NewChecker(sealValidators.employment, employment.NewTextParser(diplomaParser))
	// EU lists down at boot: run on the pinned roots and answer 503 on upload until a reload, as diplomas do.
	if err := employmentChecker.Ping(ctx); err != nil && !errors.Is(err, diploma.ErrTrustUnavailable) {
		return fmt.Errorf("employment validator ping: %w", err)
	}
	proofingService.SetEmploymentChecker(employmentChecker)
	return nil
}

// httpServer serves every slice wired so far.
func (w *wiring) httpServer() *http.Server {
	features := []server.Registerer{
		w.presenterHandler,
		w.requesterHandler,
		w.requestTemplates,
		w.authHandler,
		w.orgHandler,
		w.qerdsHandler,
		w.walletHandler,
		w.postguardHandler,
		w.emailHandler,
		w.issuerSettingsHandler,
		w.themeSettingsHandler,
		w.attestationHandler,
		w.verificationHandler,
		w.eupoaHandler,
		w.wscaWalletHandler,
		w.walletUnitHandler,
		w.notificationsHandler,
		w.slackHandler,
		w.teamsHandler,
		w.provisioningHandler,
		w.cscHandler,
		w.signingHandler,
		w.signingAPIHandler,
		w.proofingHandler,
		w.proofingApp,
		w.documentScanApp,
		w.exportHandler,
		events.NewHandler(w.events, w.requireUser, w.orgHandler.Authorize),
	}
	if w.yiviCSCHandler != nil {
		features = append(features, w.yiviCSCHandler)
	}
	if w.issuerStatusHandler != nil {
		features = append(features, w.issuerStatusHandler)
	}
	features = append(features, w.ebwoidStatusHandler)
	handler := browserbind.Middleware(server.New(w.pool, w.cfg.StaticDir, features...))
	// Outermost, so every route and the SPA's page headers see the client
	// address the trusted proxies report.
	handler = clientip.Middleware(clientip.NewResolver(w.cfg.TrustedProxies))(handler)

	httpServer := &http.Server{
		Addr:              serverAddr,
		Handler:           handler,
		ReadHeaderTimeout: serverReadHeaderTimeout,
		IdleTimeout:       serverIdleTimeout,
		MaxHeaderBytes:    serverMaxHeaderBytes,
	}
	// A waiting /events poll answers at once on shutdown instead of holding
	// the drain past shutdownTimeout.
	if w.proofingEngine != nil {
		httpServer.RegisterOnShutdown(w.proofingEngine.StopWaiting)
	}
	// An open event stream ends at once too; the page reconnects elsewhere.
	httpServer.RegisterOnShutdown(w.events.Stop)
	return httpServer
}

// serve runs httpServer until ctx ends, then drains it.
func serve(ctx context.Context, httpServer *http.Server) error {
	shutdownErr := make(chan error, 1)
	go func() {
		<-ctx.Done()
		slog.Info("shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		shutdownErr <- httpServer.Shutdown(shutdownCtx)
	}()

	slog.Info("starting server", slog.String("addr", httpServer.Addr))
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	if err := <-shutdownErr; err != nil {
		slog.Error("shutdown error", slog.String("error", err.Error()))
		return err
	}

	slog.Info("server stopped")
	return nil
}

// mailBranding adapts the theme-settings store to the mail service's branding
// seam. Outbound mail is branded from the same org_theme_settings row as the app
// shell, so there is exactly one place a tenant configures its look; the mail
// service keeps its own Seeds type so internal/email does not depend on the
// theming slice.
type mailBranding struct {
	theme *themesettings.Store
}

func (b mailBranding) MailBrandSeeds(ctx context.Context, orgID uuid.UUID) (email.Seeds, error) {
	settings, err := b.theme.GetSettings(ctx, orgID)
	if err != nil {
		return email.Seeds{}, err
	}
	return email.Seeds{
		PrimaryColor: settings.PrimaryColor,
		TextColor:    settings.TextColor,
		SurfaceColor: settings.SurfaceColor,
		BorderColor:  settings.BorderColor,
		LinkColor:    settings.LinkColor,
		FontFamily:   settings.FontFamily,
	}, nil
}

// MailLogo resolves the org's uploaded theme logo for embedding in mail. No logo
// set is not an error: it returns an empty Logo and the logo block renders the org
// name as a wordmark instead.
func (b mailBranding) MailLogo(ctx context.Context, orgID uuid.UUID) (email.Logo, error) {
	logo, err := b.theme.GetLogo(ctx, orgID)
	if errors.Is(err, themesettings.ErrNoLogo) {
		return email.Logo{}, nil
	}
	if err != nil {
		return email.Logo{}, err
	}
	return email.Logo{Bytes: logo.Bytes, ContentType: logo.ContentType}, nil
}

// postguardNotifier adapts the e-mail service to the PostGuard "own SMTP"
// notification seam, mapping the e-mail package's not-configured sentinel onto
// PostGuard's so the handler reports a clear "configure your SMTP" error.
type postguardNotifier struct {
	email *email.Service
}

func (n postguardNotifier) SendPostguardNotification(ctx context.Context, orgID uuid.UUID, recipients []string, orgName, message, downloadURL string) error {
	err := n.email.SendPostguardNotification(ctx, orgID, recipients, orgName, message, downloadURL)
	if errors.Is(err, email.ErrNotConfigured) {
		return postguard.ErrSMTPNotConfigured
	}
	return err
}

// startProviderListing revokes every org's wallet unit once we are off the trusted
// list of wallet providers for the grace period (Art 6(2)(f)).
func startProviderListing(ctx context.Context, cfg config.Config, db database.DB, wallets providerlisting.Wallets,
	notify providerlisting.Notifier, alert providerlisting.Alerter,
) error {
	list, err := newTrustedList(cfg, db)
	if err != nil || list == nil {
		return err
	}
	if err := probe(ctx, qerdsProbeTimeout, list); err != nil {
		return fmt.Errorf("trusted list ping: %w", err)
	}
	watcher := providerlisting.NewWatcher(db, list, wallets, notify, alert, cfg.TrustedListGrace)
	startPruner(ctx, "provider_listing", trustedListCheckEvery, watcher.Check)
	return nil
}
