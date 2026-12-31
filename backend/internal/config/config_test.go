package config

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/idscan"
)

// loadWith sets the given environment for one Load call, plus the DATABASE_URL
// every load requires.
func loadWith(t *testing.T, env map[string]string) (Config, error) {
	t.Helper()
	t.Setenv(envDatabaseURL, "postgres://user:pass@localhost:5432/db")
	for k, v := range env {
		t.Setenv(k, v)
	}
	return Load()
}

func TestLoadPostGuardURLsDefaultToProduction(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.PostGuardWebsiteURL != defaultPostGuardWebsiteURL {
		t.Errorf("website URL = %q, want %q", cfg.PostGuardWebsiteURL, defaultPostGuardWebsiteURL)
	}
	if cfg.PostGuardPkgURL != defaultPostGuardPkgURL {
		t.Errorf("pkg URL = %q, want %q", cfg.PostGuardPkgURL, defaultPostGuardPkgURL)
	}
	if cfg.PostGuardCryptifyURL != defaultPostGuardCryptifyURL {
		t.Errorf("cryptify URL = %q, want %q", cfg.PostGuardCryptifyURL, defaultPostGuardCryptifyURL)
	}
}

func TestLoadPostGuardURLsStaging(t *testing.T) {
	cfg, err := loadWith(t, map[string]string{
		envPostGuardPkgURL:      "https://pkg.staging.postguard.eu",
		envPostGuardCryptifyURL: "https://storage.staging.postguard.eu",
		envPostGuardWebsiteURL:  "https://staging.postguard.eu",
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.PostGuardWebsiteURL != "https://staging.postguard.eu" {
		t.Errorf("website URL = %q, want the staging website", cfg.PostGuardWebsiteURL)
	}
}

// A staging upload target with the production website left in place is the
// reported failure: the recipient gets a link the production site cannot resolve.
func TestLoadRejectsMixedPostGuardEnvironments(t *testing.T) {
	cases := map[string]map[string]string{
		"staging upload, default production website": {
			envPostGuardPkgURL:      "https://pkg.staging.postguard.eu",
			envPostGuardCryptifyURL: "https://storage.staging.postguard.eu",
		},
		"staging website, default production upload": {
			envPostGuardWebsiteURL: "https://staging.postguard.eu",
		},
		"only storage switched": {
			envPostGuardCryptifyURL: "https://storage.staging.postguard.eu",
		},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := loadWith(t, env)
			if err == nil {
				t.Fatal("Load succeeded, want an error on mixed PostGuard environments")
			}
			if !strings.Contains(err.Error(), "different environments") {
				t.Errorf("error = %v, want it to name the mismatch", err)
			}
		})
	}
}

func TestLoadRejectsNonAbsolutePostGuardWebsiteURL(t *testing.T) {
	for _, raw := range []string{"postguard.eu", "/download", "ftp://postguard.eu", "https://"} {
		t.Run(raw, func(t *testing.T) {
			_, err := loadWith(t, map[string]string{envPostGuardWebsiteURL: raw})
			if err == nil {
				t.Fatalf("Load succeeded for %q, want an error", raw)
			}
			if !strings.Contains(err.Error(), "absolute http(s) URL") {
				t.Errorf("error = %v, want it to name the URL requirement", err)
			}
		})
	}
}

// internal/email refuses to render a link that is not an absolute http(s) URL, and
// the claim/invite links are APP_BASE_URL plus a path. A scheme-less value used to
// boot clean and then fail every credential-offer and invitation send.
func TestLoadRejectsNonAbsoluteAppBaseURL(t *testing.T) {
	for _, raw := range []string{"wallet.example.org", "/claim", "ftp://wallet.example.org", "http://"} {
		t.Run(raw, func(t *testing.T) {
			_, err := loadWith(t, map[string]string{envAppBaseURL: raw})
			if err == nil {
				t.Fatalf("Load succeeded for %s=%q, want an error", envAppBaseURL, raw)
			}
			if !strings.Contains(err.Error(), envAppBaseURL) {
				t.Errorf("error = %v, want it to name %s", err, envAppBaseURL)
			}
			if !strings.Contains(err.Error(), "absolute http(s) URL") {
				t.Errorf("error = %v, want it to name the URL requirement", err)
			}
		})
	}
}

func TestLoadAcceptsAppBaseURLDefaultAndOverride(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.AppBaseURL != defaultAppBaseURL {
		t.Errorf("app base URL = %q, want the default %q", cfg.AppBaseURL, defaultAppBaseURL)
	}

	cfg, err = loadWith(t, map[string]string{envAppBaseURL: "https://wallet.example.org/"})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.AppBaseURL != "https://wallet.example.org/" {
		t.Errorf("app base URL = %q, want the value as configured", cfg.AppBaseURL)
	}
}

// SIGNING_REDIRECT_URI is concatenated into the QTSP authorize URL and the token
// exchange's redirect_uri, so a scheme-less, relative, host-less or spaced value
// must fail at boot rather than deep in the ceremony. Empty is allowed (it keeps
// the localhost default), so it is not in this set.
func TestLoadRejectsNonAbsoluteSigningRedirectURI(t *testing.T) {
	for _, raw := range []string{
		"wallet.staging.example.org/api/v1/signing/callback",
		" https://wallet.staging.example.org/api/v1/signing/callback",
		"/api/v1/signing/callback",
		"ftp://wallet.staging.example.org/callback",
		"https://",
	} {
		t.Run(raw, func(t *testing.T) {
			_, err := loadWith(t, map[string]string{envSigningRedirectURI: raw})
			if err == nil {
				t.Fatalf("Load succeeded for %s=%q, want an error", envSigningRedirectURI, raw)
			}
			// The error names the variable on both rejection paths — the
			// scheme/host check ("must be an absolute http(s) URL") and a raw
			// url.Parse failure (e.g. the leading-space case) — so assert on that.
			if !strings.Contains(err.Error(), envSigningRedirectURI) {
				t.Errorf("error = %v, want it to name %s", err, envSigningRedirectURI)
			}
		})
	}
}

// Unset leaves it empty (the caller applies the localhost default); a valid
// absolute URL is taken as configured.
func TestLoadAcceptsSigningRedirectURIEmptyOrAbsolute(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.SigningRedirectURI != "" {
		t.Errorf("signing redirect URI = %q, want empty when unset", cfg.SigningRedirectURI)
	}

	const want = "https://business-wallet.staging.yivi.app/api/v1/signing/callback"
	cfg, err = loadWith(t, map[string]string{envSigningRedirectURI: want})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.SigningRedirectURI != want {
		t.Errorf("signing redirect URI = %q, want %q", cfg.SigningRedirectURI, want)
	}
}

func TestLoadAcceptsPostGuardURLsWithTrailingSlashAndPort(t *testing.T) {
	cfg, err := loadWith(t, map[string]string{
		envPostGuardPkgURL:      "http://localhost:8081",
		envPostGuardCryptifyURL: "http://localhost:8082",
		envPostGuardWebsiteURL:  "http://localhost:5173/",
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.PostGuardWebsiteURL != "http://localhost:5173/" {
		t.Errorf("website URL = %q, want the value as configured", cfg.PostGuardWebsiteURL)
	}
}

func TestLoadDefaultsIntendedUseIDOnTheDefaultVerifier(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.EudiIntendedUseID != defaultEudiIntendedUseID {
		t.Errorf("intended use id = %q, want %q", cfg.EudiIntendedUseID, defaultEudiIntendedUseID)
	}
	if cfg.EudiRegistrationCertificate != "" {
		t.Errorf("registration certificate = %q, want empty", cfg.EudiRegistrationCertificate)
	}
}

// An intent id means nothing on a verifier that never configured it.
func TestLoadLeavesIntendedUseIDEmptyOnAnotherVerifier(t *testing.T) {
	cfg, err := loadWith(t, map[string]string{envEudiVerifierURL: "https://verifier.example.org"})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.EudiIntendedUseID != "" {
		t.Errorf("intended use id = %q, want empty against a non-default verifier", cfg.EudiIntendedUseID)
	}
}

func TestLoadKeepsConfiguredIntendedUseID(t *testing.T) {
	cfg, err := loadWith(t, map[string]string{envEudiIntendedUseID: "yivi-business-wallet"})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.EudiIntendedUseID != "yivi-business-wallet" {
		t.Errorf("intended use id = %q, want the configured value", cfg.EudiIntendedUseID)
	}
}

func TestLoadKeepsConfiguredRegistrationCertificate(t *testing.T) {
	cfg, err := loadWith(t, map[string]string{envEudiRegistrationCertificate: "header.payload.signature"})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.EudiRegistrationCertificate != "header.payload.signature" {
		t.Errorf("registration certificate = %q, want the configured value", cfg.EudiRegistrationCertificate)
	}
	if cfg.EudiIntendedUseID != "" {
		t.Errorf("intended use id = %q, want empty when a certificate is configured", cfg.EudiIntendedUseID)
	}
}

func TestLoadAcceptsTheCredentialSchemes(t *testing.T) {
	for _, scheme := range eudiCredentialSchemes {
		cfg, err := loadWith(t, map[string]string{envEudiCredentialScheme: scheme})
		if err != nil {
			t.Fatalf("Load(%s): %v", scheme, err)
		}
		if cfg.EudiCredentialScheme != scheme {
			t.Errorf("credential scheme = %q, want %q", cfg.EudiCredentialScheme, scheme)
		}
	}
}

func TestLoadRejectsAnUnknownCredentialScheme(t *testing.T) {
	_, err := loadWith(t, map[string]string{envEudiCredentialScheme: "pbdf-stagign"})
	if err == nil {
		t.Fatal("Load accepted a misspelt credential scheme")
	}
	if !strings.Contains(err.Error(), envEudiCredentialScheme) {
		t.Errorf("error %q does not name %s", err, envEudiCredentialScheme)
	}
}

func TestLoadRejectsBothEudiCredentials(t *testing.T) {
	_, err := loadWith(t, map[string]string{
		envEudiIntendedUseID:           "1",
		envEudiRegistrationCertificate: "header.payload.signature",
	})
	if err == nil {
		t.Fatal("Load accepted both an intended use id and a registration certificate")
	}
	if !strings.Contains(err.Error(), envEudiIntendedUseID) || !strings.Contains(err.Error(), envEudiRegistrationCertificate) {
		t.Errorf("error %q does not name both variables", err)
	}
}

// Poll interval 0 with no webhook secret leaves no automatic inbound QERDS
// delivery at all — the silent state of issue #105, where a message sits
// unseen until an operator polls the console by hand. That must fail the
// boot, not degrade quietly.
func TestLoadRejectsNoAutomaticQerdsInboundDelivery(t *testing.T) {
	for _, interval := range []string{"0", "0s", "-1s"} {
		t.Run(interval, func(t *testing.T) {
			_, err := loadWith(t, map[string]string{envQerdsInboundPollInterval: interval})
			if err == nil {
				t.Fatal("Load accepted a disabled poller without a webhook secret")
			}
			if !strings.Contains(err.Error(), envQerdsWebhookSecret) || !strings.Contains(err.Error(), envQerdsInboundPollInterval) {
				t.Errorf("error %q does not name both variables", err)
			}
		})
	}
}

func TestLoadAcceptsDisabledPollerWithWebhookPush(t *testing.T) {
	cfg, err := loadWith(t, map[string]string{
		envQerdsInboundPollInterval: "0",
		envQerdsWebhookSecret:       "shhh",
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.QerdsInboundPollInterval != 0 {
		t.Errorf("poll interval = %v, want 0", cfg.QerdsInboundPollInterval)
	}
	if cfg.QerdsWebhookSecret != "shhh" {
		t.Errorf("webhook secret = %q, want the configured value", cfg.QerdsWebhookSecret)
	}
}

func TestLoadOrgRequestDefaults(t *testing.T) {
	cfg, err := loadWith(t, map[string]string{envAppBaseURL: "https://wallet.example.org"})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.OpenID4VPRequesterPublicURL != "https://wallet.example.org" {
		t.Errorf("requester public URL = %q, want it to default to APP_BASE_URL", cfg.OpenID4VPRequesterPublicURL)
	}
	if cfg.AttestationStatusListBaseURL != "https://wallet.example.org" {
		t.Errorf("status list base URL = %q, want it to default to APP_BASE_URL", cfg.AttestationStatusListBaseURL)
	}
	if cfg.OpenID4VPOrgRequestTTL.Hours() != 168 {
		t.Errorf("org request TTL = %v, want a week", cfg.OpenID4VPOrgRequestTTL)
	}
}

// TRUSTED_PROXIES takes CIDRs and single addresses; empty trusts none, and a
// value that is neither stops the boot instead of trusting nothing silently.
func TestLoadTrustedProxies(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.TrustedProxies) != 0 {
		t.Errorf("unset TrustedProxies = %v, want none", cfg.TrustedProxies)
	}

	cfg, err = loadWith(t, map[string]string{envTrustedProxies: "10.0.0.0/8, 192.168.1.7 ,fd00::/8"})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := []string{"10.0.0.0/8", "192.168.1.7/32", "fd00::/8"}
	if len(cfg.TrustedProxies) != len(want) {
		t.Fatalf("TrustedProxies = %v, want %v", cfg.TrustedProxies, want)
	}
	for i, p := range cfg.TrustedProxies {
		if p.String() != want[i] {
			t.Errorf("TrustedProxies[%d] = %s, want %s", i, p, want[i])
		}
	}

	if _, err := loadWith(t, map[string]string{envTrustedProxies: "10.0.0.0/8,ingress-nginx"}); err == nil {
		t.Error("TRUSTED_PROXIES with a name loaded, want an error")
	}
}

// A CA certificate without its key (or the reverse) is a half-done setup, not
// a request for the ephemeral CA.
func TestLoadRejectsHalfConfiguredRequesterCA(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"cert only": {envOpenID4VPRequesterCACert: "cert"},
		"key only":  {envOpenID4VPRequesterCAKey: "key"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := loadWith(t, env); err == nil {
				t.Errorf("Load(%v) succeeded, want an error", env)
			}
		})
	}
}

// The real DUO signature check is the default, as in go-diploma-issuer: a
// deployment that forgets the setting never accepts any PDF as a diploma.
func TestLoadDiplomaDefaultsToDUO(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DiplomaValidatorProvider != ProviderDUO {
		t.Errorf("diploma validator = %q, want %q", cfg.DiplomaValidatorProvider, ProviderDUO)
	}
	stub, err := loadWith(t, map[string]string{envDiplomaValidatorProvider: ProviderStub, envDevMode: "true", envAppBaseURL: localStack})
	if err != nil || stub.DiplomaValidatorProvider != ProviderStub {
		t.Errorf("explicit stub = %q, %v; want %q", stub.DiplomaValidatorProvider, err, ProviderStub)
	}
}

// The real UWV seal check is the default, as the DUO one is.
func TestLoadEmploymentDefaultUWV(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.EmploymentValidatorProvider != ProviderUWV {
		t.Errorf("employment validator = %q, want %q", cfg.EmploymentValidatorProvider, ProviderUWV)
	}
	if _, err := loadWith(t, map[string]string{envEmploymentValidatorProvider: "duo"}); err == nil {
		t.Error("an unknown employment validator loaded, want an error")
	}
}

// The real validatie.nl check is the default, as the DUO and UWV ones are.
func TestLoadVogDefaultValidatieNL(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.VogValidatorProvider != ProviderValidatieNL {
		t.Errorf("vog validator = %q, want %q", cfg.VogValidatorProvider, ProviderValidatieNL)
	}
	if _, err := loadWith(t, map[string]string{envVogValidatorProvider: "duo"}); err == nil {
		t.Error("an unknown vog validator loaded, want an error")
	}
}

// The pinned roots hold no root UWV's seal chains to, so pinning them under
// the real UWV check would reject every statement: it fails the boot instead.
func TestLoadRefusesPinnedForUWV(t *testing.T) {
	if _, err := loadWith(t, map[string]string{envDiplomaTrustSource: DiplomaTrustPinned}); err == nil {
		t.Error("pinned trust with the UWV check loaded, want an error")
	}
	stub, err := loadWith(t, map[string]string{
		envDiplomaTrustSource: DiplomaTrustPinned, envEmploymentValidatorProvider: ProviderStub,
		envDevMode: "true", envAppBaseURL: localStack,
	})
	if err != nil || stub.DiplomaTrustSource != DiplomaTrustPinned {
		t.Errorf("pinned trust with the stub = %q, %v; want %q", stub.DiplomaTrustSource, err, DiplomaTrustPinned)
	}
	// Off checks no statement, so a production deploy can pin its roots.
	off, err := loadWith(t, map[string]string{envDiplomaTrustSource: DiplomaTrustPinned, envEmploymentValidatorProvider: ProviderOff})
	if err != nil || off.EmploymentValidatorProvider != ProviderOff {
		t.Errorf("pinned trust with the check off = %q, %v; want %q", off.EmploymentValidatorProvider, err, ProviderOff)
	}
}

// The online revocation check is on unless switched off: off, only the
// revocation information embedded in an extract counts.
func TestLoadDiplomaOCSPIsDefault(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil || !cfg.DiplomaOCSP {
		t.Errorf("default DiplomaOCSP = %v, %v; want on", cfg.DiplomaOCSP, err)
	}
	cfg, err = loadWith(t, map[string]string{envDiplomaOCSP: "false"})
	if err != nil || cfg.DiplomaOCSP {
		t.Errorf("DIPLOMA_OCSP=false: DiplomaOCSP = %v, %v; want off", cfg.DiplomaOCSP, err)
	}
}

// The ID Scan key id and secret go together, and the API defaults to CM.com's.
func TestLoadIDScan(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"key id alone":  {envIDScanKeyID: "key"},
		"secret alone":  {envIDScanSecret: "secret"},
		"no api url":    {envIDScanAPIURL: "api.cm.com"},
		"unknown check": {envIDScanQualityChecks: "focus,blur"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := loadWith(t, env); err == nil {
				t.Errorf("%v loaded, want an error", env)
			}
		})
	}
	c, err := loadWith(t, map[string]string{envIDScanKeyID: "key", envIDScanSecret: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if c.IDScanKeyID != "key" || c.IDScanSecret != "secret" || c.IDScanAPIURL != idscan.DefaultBaseURL {
		t.Errorf("ID Scan = %q, %q, %q", c.IDScanKeyID, c.IDScanSecret, c.IDScanAPIURL)
	}
	if c.SetIDScanQualityChecks {
		t.Error("no quality checks given, want the account's left as they are")
	}
}

// ID_SCAN_QUALITY_CHECKS names the checks to turn on; "none" turns all off.
func TestLoadIDScanQualityChecks(t *testing.T) {
	for raw, want := range map[string][]string{
		"focus, color,moire": {"focus", "color", "moire"},
		"none":               nil,
	} {
		c, err := loadWith(t, map[string]string{envIDScanQualityChecks: raw})
		if err != nil {
			t.Fatal(err)
		}
		if !c.SetIDScanQualityChecks || !slices.Equal(c.IDScanQualityChecks, want) {
			t.Errorf("%q: set %v, checks %v; want %v", raw, c.SetIDScanQualityChecks, c.IDScanQualityChecks, want)
		}
	}
}

// DEV_MODE needs APP_BASE_URL set: its default is localhost, so a deployment
// that left it out would otherwise pass the localhost check.
func TestLoadDevModeNeedsAnExplicitAppBaseURL(t *testing.T) {
	if _, err := loadWith(t, map[string]string{envDevMode: "true"}); err == nil {
		t.Error("DEV_MODE without APP_BASE_URL loaded, want an error")
	}
}

// The URLs the Idem app sends chip data and selfies to, and the one a VOG PDF
// goes to, are https, or plain http to this machine, outside a local stack; a
// local stack may use a LAN address for the phone.
func TestLoadSensitiveURLsNeedHTTPS(t *testing.T) {
	for raw, ok := range map[string]bool{
		"https://proofing.example.org": true,
		"http://localhost:8080":        true,
		"http://proofing.example.org":  false,
		"http://192.168.1.20:8080":     false,
	} {
		for _, key := range []string{
			envIdentityProofingPublicURL, envRegulaFaceAPIPublicURL, envVogValidatorURL, envIDScanAPIURL,
			envAppBaseURL, envOpenID4VPRequesterPublicURL, envAttestationStatusListBaseURL, envAddressLookupURL,
			envSigningRedirectURI,
		} {
			t.Run(key+"="+raw, func(t *testing.T) {
				if _, err := loadWith(t, map[string]string{key: raw}); (err == nil) != ok {
					t.Errorf("%s=%s: %v, want ok %v", key, raw, err, ok)
				}
			})
		}
	}
	t.Run("a LAN address on a local stack", func(t *testing.T) {
		if _, err := loadWith(t, map[string]string{
			envDevMode: "true", envAppBaseURL: localStack, envIdentityProofingPublicURL: "http://192.168.1.20:8080",
		}); err != nil {
			t.Errorf("%v, want it loaded", err)
		}
	})
}

// The switches that allow plain http and private addresses run only on a
// local stack.
func TestLoadInsecureHTTPSwitchesNeedDevMode(t *testing.T) {
	for _, key := range []string{envOpenID4VPPresenterAllowInsecureHTTP, envAttestationHolderAllowInsecureHTTP} {
		t.Run(key, func(t *testing.T) {
			if _, err := loadWith(t, map[string]string{key: "true"}); err == nil {
				t.Errorf("%s=true outside a local stack loaded, want an error", key)
			}
			if _, err := loadWith(t, map[string]string{key: "true", envDevMode: "true", envAppBaseURL: localStack}); err != nil {
				t.Errorf("%s=true on a local stack: %v, want it loaded", key, err)
			}
		})
	}
}

// The Idem App Link is https with a host and nothing appended, even on a local
// stack: the engine adds the claim's own query, and an App Link is https only.
func TestLoadAppLinkURL(t *testing.T) {
	for raw, ok := range map[string]bool{
		"":                                 true,
		"https://idem.yivi.app/verify":     true,
		"http://idem.yivi.app/verify":      false,
		"https://idem.yivi.app/verify?x=1": false,
		"https://idem.yivi.app/verify#x":   false,
		"vcmrtd://verify":                  false,
		"https:///verify":                  false,
	} {
		t.Run(raw, func(t *testing.T) {
			cfg, err := loadWith(t, map[string]string{envIdentityProofingAppLinkURL: raw})
			if (err == nil) != ok {
				t.Fatalf("%s=%q: %v, want ok %v", envIdentityProofingAppLinkURL, raw, err, ok)
			}
			if ok && cfg.IdentityProofingAppLinkURL != raw {
				t.Errorf("IdentityProofingAppLinkURL = %q, want %q", cfg.IdentityProofingAppLinkURL, raw)
			}
		})
	}
}

// A stub outcome with the engine provider is a half-switched .env: refused,
// not silently ignored.
func TestLoadStubOutcomeNeedsStubProvider(t *testing.T) {
	if _, err := loadWith(t, map[string]string{
		envIdentityProofingProvider:    ProviderEngine,
		envIdentityProofingStubOutcome: "approved",
		envDevMode:                     "true",
		envAppBaseURL:                  localStack,
	}); err == nil {
		t.Errorf("%s with %s=%s loaded, want an error", envIdentityProofingStubOutcome, envIdentityProofingProvider, ProviderEngine)
	}
}

// The stub issuer keeps no status list, so it cannot claim one.
func TestLoadStatusListNeedsRealIssuer(t *testing.T) {
	if _, err := loadWith(t, map[string]string{envAttestationIssuerStatusList: "true"}); err == nil {
		t.Errorf("%s=true with the stub issuer loaded, want an error", envAttestationIssuerStatusList)
	}
	cfg, err := loadWith(t, map[string]string{
		envAttestationIssuerStatusList: "true",
		envAttestationIssuer:           IssuerVeramo,
		envAttestationIssuerURL:        "https://issuer.example",
		envAttestationIssuerInstance:   "test-issuer",
	})
	if err != nil {
		t.Fatalf("loading with a real issuer: %v", err)
	}
	if !cfg.AttestationIssuerStatusList {
		t.Errorf("AttestationIssuerStatusList = false, want true")
	}
}

// The rulebook status list is three settings that only make sense together, and
// only next to the rulebook issuer.
func TestLoadRulebookStatusList(t *testing.T) {
	all := map[string]string{
		envAttestationRulebookIssuerURL:        "https://eudi-issuer.example",
		envAttestationRulebookStatusListAPIKey: "key",
		envAttestationRulebookIssuerCert:       "cert",
		envAttestationRulebookIssuerKey:        "pem",
		envAttestationRulebookOfferCert:        "offer-cert",
		envAttestationRulebookOfferKey:         "offer-pem",
	}
	t.Run("all set", func(t *testing.T) {
		cfg, err := loadWith(t, all)
		if err != nil {
			t.Fatalf("loading the full rulebook status list: %v", err)
		}
		if cfg.AttestationRulebookStatusListAPIKey != "key" || cfg.AttestationRulebookIssuerCert != "cert" || cfg.AttestationRulebookIssuerKey != "pem" {
			t.Errorf("rulebook status list = %q, %q, %q", cfg.AttestationRulebookStatusListAPIKey, cfg.AttestationRulebookIssuerCert, cfg.AttestationRulebookIssuerKey)
		}
	})
	for _, drop := range []string{envAttestationRulebookIssuerURL, envAttestationRulebookStatusListAPIKey, envAttestationRulebookIssuerCert, envAttestationRulebookIssuerKey} {
		t.Run("without "+drop, func(t *testing.T) {
			env := maps.Clone(all)
			delete(env, drop)
			if _, err := loadWith(t, env); err == nil {
				t.Errorf("loaded without %s, want an error", drop)
			}
		})
	}
}

// The rulebook issuer only takes signed offer requests, so it needs the offer
// signer, and the signer is of no use without it.
func TestLoadRulebookOfferSigner(t *testing.T) {
	all := map[string]string{
		envAttestationRulebookIssuerURL: "https://eudi-issuer.example",
		envAttestationRulebookOfferCert: "cert",
		envAttestationRulebookOfferKey:  "pem",
	}
	t.Run("all set", func(t *testing.T) {
		cfg, err := loadWith(t, all)
		if err != nil {
			t.Fatalf("loading the rulebook issuer with its offer signer: %v", err)
		}
		if cfg.AttestationRulebookOfferCert != "cert" || cfg.AttestationRulebookOfferKey != "pem" {
			t.Errorf("offer signer = %q, %q", cfg.AttestationRulebookOfferCert, cfg.AttestationRulebookOfferKey)
		}
	})
	for _, drop := range []string{envAttestationRulebookIssuerURL, envAttestationRulebookOfferCert, envAttestationRulebookOfferKey} {
		t.Run("without "+drop, func(t *testing.T) {
			env := maps.Clone(all)
			delete(env, drop)
			if _, err := loadWith(t, env); err == nil {
				t.Errorf("loaded without %s, want an error", drop)
			}
		})
	}
}

// localStack is the APP_BASE_URL of a local developer stack.
const localStack = "http://localhost:5173"

// A stub that passes a real check runs only on a local stack (DEV_MODE), and
// DEV_MODE only with APP_BASE_URL set to a localhost URL.
func TestLoadStubsNeedDevMode(t *testing.T) {
	for name, env := range map[string]map[string]string{
		envIdentityProofingProvider: {envIdentityProofingProvider: ProviderStub},
		envIdentityProofingStubOutcome: {
			envIdentityProofingProvider:    ProviderStub,
			envIdentityProofingStubOutcome: "approved",
		},
		envDiplomaValidatorProvider:    {envDiplomaValidatorProvider: ProviderStub},
		envEmploymentValidatorProvider: {envEmploymentValidatorProvider: ProviderStub},
		envVogValidatorProvider:        {envVogValidatorProvider: ProviderStub},
		envWalletUnitAttester:          {envWalletUnitAttester: ProviderStub},
	} {
		t.Run(name+" without", func(t *testing.T) {
			if _, err := loadWith(t, env); err == nil {
				t.Errorf("%v without %s loaded, want an error", env, envDevMode)
			}
		})
		t.Run(name+" with", func(t *testing.T) {
			withDevMode := map[string]string{envDevMode: "true", envAppBaseURL: localStack}
			maps.Copy(withDevMode, env)
			if _, err := loadWith(t, withDevMode); err != nil {
				t.Errorf("%v with %s: %v", env, envDevMode, err)
			}
		})
	}
	for base, ok := range map[string]bool{
		"http://localhost:5173":                    true,
		"http://127.0.0.1:8080":                    true,
		"https://business-wallet.staging.yivi.app": false,
		"http://192.168.1.20:5173":                 false,
	} {
		t.Run(base, func(t *testing.T) {
			_, err := loadWith(t, map[string]string{envDevMode: "true", envAppBaseURL: base})
			if (err == nil) != ok {
				t.Errorf("DEV_MODE with APP_BASE_URL %s: %v, want ok %v", base, err, ok)
			}
		})
	}
}

func TestLoadWalletUnitAttester(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.WalletUnitAttester != WalletUnitAttesterLocal {
		t.Errorf("default attester = %q, want %q", cfg.WalletUnitAttester, WalletUnitAttesterLocal)
	}
	cfg, err = loadWith(t, map[string]string{envWalletUnitAttester: ProviderStub, envDevMode: "true", envAppBaseURL: localStack})
	if err != nil {
		t.Fatalf("Load stub: %v", err)
	}
	if cfg.WalletUnitAttester != ProviderStub {
		t.Errorf("attester = %q, want %q", cfg.WalletUnitAttester, ProviderStub)
	}
	if _, err := loadWith(t, map[string]string{envWalletUnitAttester: "remote"}); err == nil || !strings.Contains(err.Error(), envWalletUnitAttester) {
		t.Errorf("unknown attester: err = %v, want one naming %s", err, envWalletUnitAttester)
	}
}

// PLATFORM_SMTP_URL is optional; set, it needs PLATFORM_MAIL_FROM and a host, and
// the port defaults to submission.
func TestLoadPlatformSMTP(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil || cfg.PlatformSMTP.Host != "" {
		t.Fatalf("Load without it = %+v, %v; want no platform SMTP", cfg.PlatformSMTP, err)
	}

	cfg, err = loadWith(t, map[string]string{envPlatformSMTPURL: "smtp://alerts:s3cret@smtp.example.org", envPlatformMailFrom: "noreply@example.org"})
	want := PlatformSMTP{Host: "smtp.example.org", Port: defaultPlatformSMTPPort, Username: "alerts", Password: "s3cret", From: "noreply@example.org"}
	if err != nil || cfg.PlatformSMTP != want {
		t.Fatalf("Load = %+v, %v; want %+v", cfg.PlatformSMTP, err, want)
	}

	for _, env := range []map[string]string{
		{envPlatformSMTPURL: "smtp://smtp.example.org:465", envPlatformMailFrom: ""},
		{envPlatformSMTPURL: "https://smtp.example.org", envPlatformMailFrom: "noreply@example.org"},
		{envPlatformSMTPURL: "smtp://smtp.example.org:port", envPlatformMailFrom: "noreply@example.org"},
	} {
		if _, err := loadWith(t, env); err == nil {
			t.Errorf("Load(%v) = nil, want an error", env)
		}
	}
}

func TestLoadRevocationPolicyURL(t *testing.T) {
	cfg, err := loadWith(t, map[string]string{envRevocationPolicyURL: "https://www.yivi.app/revocation-policy"})
	if err != nil || cfg.RevocationPolicyURL != "https://www.yivi.app/revocation-policy" {
		t.Fatalf("Load = %q, %v", cfg.RevocationPolicyURL, err)
	}
	if _, err := loadWith(t, map[string]string{envRevocationPolicyURL: "/revocation-policy"}); err == nil {
		t.Fatal("Load with a relative URL succeeded, want an error")
	}
}

// stagingEnv and productionEnv are what the ops repo sets on each deployment for
// the settings the startup checks look at.
func stagingEnv() map[string]string {
	return map[string]string{
		envEudiCredentialScheme:            "pbdf-staging",
		envEudiIssuerChain:                 "a PEM chain",
		envOpenID4VPPresenterAutoPresent:   "true",
		envAttestationHolder:               HolderIrmago,
		envAttestationHolderStorageDir:     "/var/lib/holder",
		envAttestationHolderMasterKey:      strings.Repeat("ab", 32),
		envAttestationHolderStagingAnchors: "true",
		envAttestationHolderWSCAURL:        "https://wallet-provider.example.org",
		envAttestationHolderWSCAInsecure:   "false",
	}
}

func productionEnv() map[string]string {
	return map[string]string{
		envEudiCredentialScheme: "pbdf",
		envEudiIssuerChain:      "a PEM chain",
		envAttestationHolder:    ProviderStub,
		envAttestationIssuer:    ProviderStub,
		envQerdsProvider:        ProviderStub,
	}
}

func TestDeployedSettingsStart(t *testing.T) {
	for name, env := range map[string]map[string]string{"staging": stagingEnv(), "production": productionEnv()} {
		t.Run(name, func(t *testing.T) {
			cfg, err := loadWith(t, env)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if err := cfg.CheckServing(); err != nil {
				t.Errorf("CheckServing: %v", err)
			}
		})
	}
}

func TestLoadRefusesWeakenedSecurity(t *testing.T) {
	for name, tc := range map[string]struct {
		base     map[string]string
		key, val string
	}{
		"unverified requests on staging":    {stagingEnv(), envOpenID4VPPresenterAllowUnverifiedRequests, "true"},
		"unverified requests in production": {productionEnv(), envOpenID4VPPresenterAllowUnverifiedRequests, "true"},
		"insecure WSCA on staging":          {stagingEnv(), envAttestationHolderWSCAInsecure, "true"},
		"irmago without WSCA":               {stagingEnv(), envAttestationHolderWSCAURL, ""},
		"auto-present in production":        {productionEnv(), envOpenID4VPPresenterAutoPresent, "true"},
		"staging anchors in production":     {productionEnv(), envAttestationHolderStagingAnchors, "true"},
		"auto-present without a scheme":     {map[string]string{}, envOpenID4VPPresenterAutoPresent, "true"},
	} {
		t.Run(name, func(t *testing.T) {
			env := maps.Clone(tc.base)
			env[tc.key] = tc.val
			if _, err := loadWith(t, env); err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Errorf("Load = %v, want an error naming %s", err, tc.key)
			}
			env[envDevMode], env[envAppBaseURL] = "true", localStack
			if _, err := loadWith(t, env); err != nil {
				t.Errorf("Load on a local stack: %v", err)
			}
		})
	}
}

// cmd/migrate and cmd/seed load the config without the verifier's settings, so
// only the API's own check may ask for them.
func TestCheckServingNeedsTheVerifierSettings(t *testing.T) {
	for _, missing := range []string{envEudiCredentialScheme, envEudiIssuerChain} {
		t.Run(missing, func(t *testing.T) {
			env := productionEnv()
			env[missing] = ""
			cfg, err := loadWith(t, env)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if err := cfg.CheckServing(); err == nil || !strings.Contains(err.Error(), missing) {
				t.Errorf("CheckServing = %v, want an error naming %s", err, missing)
			}
			env[envDevMode], env[envAppBaseURL] = "true", localStack
			cfg, err = loadWith(t, env)
			if err != nil {
				t.Fatalf("Load on a local stack: %v", err)
			}
			if err := cfg.CheckServing(); err != nil {
				t.Errorf("CheckServing on a local stack: %v", err)
			}
		})
	}
}
