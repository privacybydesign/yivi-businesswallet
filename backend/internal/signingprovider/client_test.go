package signingprovider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/safehttp"
)

// devPolicy lets a test reach its own server on loopback.
var devPolicy = safehttp.Policy{AllowInsecureHTTP: true}

func TestDiscoverParsesOAuthIssuer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/csc/v2/info" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"name":"Demo QTSP","specs":"2.2.0.0","oauth2":"https://as.example/oauth2"}`))
	}))
	defer srv.Close()

	info, err := NewClient(devPolicy, "").Discover(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if info.OAuth2 != "https://as.example/oauth2" || info.Name != "Demo QTSP" {
		t.Fatalf("unexpected info: %+v", info)
	}
}

// TestErrorRedactsURLAndBody ensures a non-2xx failure repeats only the status
// code — never the base URL or any byte the far side wrote.
func TestErrorRedactsURLAndBody(t *testing.T) {
	const secret = "SECRET-TOKEN-LEAK"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"` + secret + `"}`))
	}))
	defer srv.Close()

	_, err := NewClient(devPolicy, "").ListCredentials(context.Background(), srv.URL, "bearer-"+secret)
	if err == nil {
		t.Fatal("expected an error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "500") {
		t.Fatalf("reason should name the status code, got %q", msg)
	}
	if strings.Contains(msg, secret) || strings.Contains(msg, srv.URL) {
		t.Fatalf("error leaked the URL or a far-side byte: %q", msg)
	}
}

func TestErrorRedactsUnreachableURL(t *testing.T) {
	// A server we immediately close, so the request fails at transport (where
	// net/http would otherwise embed the URL in the error).
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	url := srv.URL
	srv.Close()

	_, err := NewClient(devPolicy, "").Discover(context.Background(), url)
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), url) {
		t.Fatalf("error leaked the URL: %q", err.Error())
	}
}

func TestAuthorizeURLBindsHashesForCredentialScope(t *testing.T) {
	c := NewClient(devPolicy, "")
	got := c.AuthorizeURL("https://as.example", AuthorizeParams{
		ClientID: "cid", RedirectURI: "https://rp/cb", State: "st", CodeChallenge: "ch",
		Scope: ScopeCredential, CredentialID: "cred1", NumSignatures: 1,
		Hashes: []string{"aGFzaA=="}, HashAlgorithmOID: HashAlgoSHA256OID,
	})
	for _, want := range []string{"response_type=code", "scope=credential", "code_challenge_method=S256", "credentialID=cred1", "hashAlgorithmOID=", "hashes=aGFzaA"} {
		if !strings.Contains(got, want) {
			t.Errorf("authorize URL missing %q: %s", want, got)
		}
	}
}

// The provider's address is the organization's choice, so it is held to public
// https; the token exchange may use the one internal issuer the deployment names.
func TestClientReachesOnlyTheConfiguredInternalIssuer(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"access_token":"at"}`))
	}))
	defer srv.Close()
	ctx := context.Background()

	c := NewClient(safehttp.Policy{}, srv.URL)
	if _, err := c.Discover(ctx, srv.URL); err == nil || calls != 0 {
		t.Errorf("Discover at a private address = %v after %d calls, want it refused", err, calls)
	}
	if _, err := c.ExchangeToken(ctx, srv.URL, "id", "secret", "code", "verifier", "https://rp/cb"); err != nil {
		t.Errorf("ExchangeToken at the configured issuer: %v", err)
	}
	if _, err := NewClient(safehttp.Policy{}, "").ExchangeToken(ctx, srv.URL, "id", "secret", "code", "verifier", "https://rp/cb"); err == nil {
		t.Error("ExchangeToken at an unconfigured private issuer succeeded")
	}
}
