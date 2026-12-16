package openid4vciissuer

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// testSigner signs like walletunit.Signer: ES256 with its certificate in x5c.
type testSigner struct {
	key  *ecdsa.PrivateKey
	leaf *x509.Certificate
}

func (s testSigner) Sign(typ string, claims jwt.MapClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token.Header["typ"] = typ
	token.Header["x5c"] = []string{base64.StdEncoding.EncodeToString(s.leaf.Raw)}
	return token.SignedString(s.key)
}

func testOfferSigner(t *testing.T) testSigner {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return testSigner{key: key, leaf: leaf}
}

// eudiStub mimics the EU reference issuer's /credentialOfferReq2: it takes only a
// request JWT signed by trusted, with exp and iat, and keeps the offer payload.
func eudiStub(t *testing.T, trusted testSigner, got *eudiOfferPayload) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /credentialOfferReq2", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("request") == "" {
			http.Error(w, `{"error":"invalid_request","error_description":"Missing request JWT"}`, http.StatusBadRequest)
			return
		}
		var claims struct {
			jwt.RegisteredClaims
			eudiOfferPayload
		}
		_, err := jwt.ParseWithClaims(r.FormValue("request"), &claims, func(tok *jwt.Token) (any, error) {
			x5c, _ := tok.Header["x5c"].([]any)
			if len(x5c) == 0 {
				return nil, errors.New("no x5c")
			}
			der, err := base64.StdEncoding.DecodeString(x5c[0].(string))
			if err != nil {
				return nil, err
			}
			leaf, err := x509.ParseCertificate(der)
			if err != nil || !leaf.Equal(trusted.leaf) {
				return nil, errors.New("untrusted signer")
			}
			return leaf.PublicKey, nil
		}, jwt.WithValidMethods([]string{"ES256"}), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
		// The issuer also caps the request's lifetime at an hour.
		if err != nil || claims.IssuedAt == nil || claims.ExpiresAt.Sub(claims.IssuedAt.Time) > time.Hour {
			http.Error(w, "bad request JWT", http.StatusUnauthorized)
			return
		}
		*got = claims.eudiOfferPayload
		_ = json.NewEncoder(w).Encode(map[string]any{
			"credential_issuer":            "https://eudi-issuer.example",
			"credential_configuration_ids": []string{got.Credentials[0].CredentialConfigurationID},
			"grants": map[string]any{preAuthGrant: map[string]any{
				"pre-authorized_code": "code-1",
				"issuer_state":        "state-1",
				"tx_code":             map[string]any{"length": 5, "input_mode": "numeric", "value": 12345},
			}},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestEudiIssuerCreateOffer(t *testing.T) {
	var sent eudiOfferPayload
	signer := testOfferSigner(t)
	srv := eudiStub(t, signer, &sent)
	iss := NewEudiIssuer(srv.URL+"/", signer, srv.Client())

	offer, err := iss.CreateOffer(context.Background(), OfferRequest{
		CredentialConfigID: "we-build-lei",
		Claims:             map[string]any{"lei": "5299001GCLKH6FUDMR36"},
	})
	if err != nil {
		t.Fatal(err)
	}
	cred := sent.Credentials[0]
	if cred.CredentialConfigurationID != "we-build-lei" || cred.Data["lei"] != "5299001GCLKH6FUDMR36" {
		t.Errorf("sent %+v", cred)
	}
	if cred.Data["issuing_country"] != eudiEvidenceCountry {
		t.Errorf("issuing_country = %v, want %q", cred.Data["issuing_country"], eudiEvidenceCountry)
	}
	if offer.IssuanceID != "eudi:state-1" || offer.TxCode != "12345" {
		t.Errorf("offer = %+v", offer)
	}
	u, err := url.Parse(offer.OfferURI)
	if err != nil || u.Scheme != "openid-credential-offer" {
		t.Fatalf("offer uri %q: %v", offer.OfferURI, err)
	}
	var decoded eudiOffer
	if err := json.Unmarshal([]byte(u.Query().Get("credential_offer")), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Grants[preAuthGrant].PreAuthorizedCode != "code-1" {
		t.Errorf("offer uri carries %+v", decoded)
	}
}

func TestEudiIssuerRejectedWithAnotherSigner(t *testing.T) {
	var sent eudiOfferPayload
	srv := eudiStub(t, testOfferSigner(t), &sent)
	_, err := NewEudiIssuer(srv.URL, testOfferSigner(t), srv.Client()).CreateOffer(context.Background(), OfferRequest{CredentialConfigID: "we-build-lei"})
	if err == nil {
		t.Fatal("offer signed by an untrusted key was accepted")
	}
}

func TestEudiIssuerKeepsAGivenIssuingCountry(t *testing.T) {
	var sent eudiOfferPayload
	signer := testOfferSigner(t)
	srv := eudiStub(t, signer, &sent)
	_, err := NewEudiIssuer(srv.URL, signer, srv.Client()).CreateOffer(context.Background(), OfferRequest{
		CredentialConfigID: "we-build-eucc",
		Claims:             map[string]any{"issuing_country": "BE"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := sent.Credentials[0].Data["issuing_country"]; got != "BE" {
		t.Errorf("issuing_country = %v, want BE", got)
	}
}

func TestEudiIssuerHasNoStatusOrRevocation(t *testing.T) {
	iss := NewEudiIssuer("http://unused", nil, http.DefaultClient)
	st, err := iss.Status(context.Background(), "", "eudi:state-1")
	if err != nil || st.Status != StatusPending {
		t.Errorf("status = %+v, %v", st, err)
	}
	if err := iss.RevokeCredential(context.Background(), "", "x"); !errors.Is(err, ErrNoStatusListBit) {
		t.Errorf("revoke = %v, want ErrNoStatusListBit", err)
	}
}

func TestRulebookRouterRoutesRulebookOffers(t *testing.T) {
	var sent eudiOfferPayload
	signer := testOfferSigner(t)
	srv := eudiStub(t, signer, &sent)
	router := RulebookRouter{Default: NewStubIssuer(), Rulebooks: NewEudiIssuer(srv.URL, signer, srv.Client())}
	ctx := context.Background()

	rb, err := router.CreateOffer(ctx, OfferRequest{CredentialConfigID: "we-build-lei", Rulebook: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(rb.IssuanceID, eudiIDPrefix) || len(sent.Credentials) != 1 {
		t.Errorf("rulebook offer = %+v, sent %+v", rb, sent)
	}
	st, err := router.Status(ctx, "", rb.IssuanceID)
	if err != nil || st.Status != StatusPending {
		t.Errorf("rulebook status = %+v, %v", st, err)
	}

	own, err := router.CreateOffer(ctx, OfferRequest{CredentialConfigID: "nl.caesar.employee"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(own.IssuanceID, eudiIDPrefix) {
		t.Errorf("own schema offer went to the rulebook issuer: %+v", own)
	}
	if err := router.Ping(ctx); err != nil {
		t.Errorf("ping: %v", err)
	}
}

// fakeEntries holds the issuance ids the issuer reserved a status entry for.
type fakeEntries map[string]bool

func (f fakeEntries) Taken(_ context.Context, issuanceID string) (bool, error) {
	return f[issuanceID], nil
}

func TestEudiIssuerWithStatusList(t *testing.T) {
	ctx := context.Background()
	collected := EudiIssuanceID("state-1")
	iss := NewEudiIssuer("http://unused", nil, http.DefaultClient).WithStatusList(fakeEntries{collected: true})

	st, err := iss.Status(ctx, "", collected)
	if err != nil || st.Status != StatusIssued || st.CredentialUUID != collected {
		t.Errorf("collected offer status = %+v, %v; want issued with its issuance id", st, err)
	}
	if st, err := iss.Status(ctx, "", EudiIssuanceID("state-2")); err != nil || st.Status != StatusPending {
		t.Errorf("open offer status = %+v, %v; want pending", st, err)
	}
	if err := iss.RevokeCredential(ctx, "", collected); err != nil {
		t.Errorf("revoke = %v, want nil: the ledger revoke flips the entry", err)
	}
}

// revokeRecorder is a default issuer that records what it was asked to revoke.
type revokeRecorder struct {
	StubIssuer
	revoked []string
}

func (r *revokeRecorder) RevokeCredential(_ context.Context, _, credentialUUID string) error {
	r.revoked = append(r.revoked, credentialUUID)
	return nil
}

func TestRulebookRouterRoutesRevocations(t *testing.T) {
	ctx := context.Background()
	def := &revokeRecorder{StubIssuer: NewStubIssuer()}
	router := RulebookRouter{Default: def, Rulebooks: NewEudiIssuer("http://unused", nil, http.DefaultClient)}

	if err := router.RevokeCredential(ctx, "", EudiIssuanceID("state-1")); !errors.Is(err, ErrNoStatusListBit) {
		t.Errorf("rulebook revoke without a status list = %v, want ErrNoStatusListBit", err)
	}
	if err := router.RevokeCredential(ctx, "", "veramo-uuid"); err != nil || len(def.revoked) != 1 || def.revoked[0] != "veramo-uuid" {
		t.Errorf("own revoke = %v, default got %v", err, def.revoked)
	}
	if router.RulebookStatusList() {
		t.Error("RulebookStatusList = true without a status list")
	}
	router.Rulebooks = router.Rulebooks.WithStatusList(fakeEntries{})
	if !router.RulebookStatusList() {
		t.Error("RulebookStatusList = false with a status list")
	}
}

// Upstream 0.11 serves no health route and leaves its metadata to the frontend,
// so Ping asks for an offer without a request: 400 means the issuer is up and
// takes offer requests, 403 that they are switched off.
func TestEudiIssuerPing(t *testing.T) {
	var sent eudiOfferPayload
	srv := eudiStub(t, testOfferSigner(t), &sent)
	if err := NewEudiIssuer(srv.URL, nil, srv.Client()).Ping(context.Background()); err != nil {
		t.Errorf("ping a running issuer: %v", err)
	}

	off := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "Credential offer requests are disabled", http.StatusForbidden)
	}))
	t.Cleanup(off.Close)
	if err := NewEudiIssuer(off.URL, nil, off.Client()).Ping(context.Background()); err == nil {
		t.Error("ping an issuer with offer requests off succeeded")
	}
}
