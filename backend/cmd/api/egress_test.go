package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/privacybydesign/irmago/eudi/didweb"
	"github.com/privacybydesign/irmago/eudi/oauth2"
)

// irmago fetches an issuer's authorization server metadata and did:web document
// with clients of its own, at addresses the sender of a credential offer picks.
func TestGuardDefaultClientsCoversIrmagosOwnRequests(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"issuer":"x"}`))
	}))
	defer srv.Close()
	transport, timeout := http.DefaultTransport, http.DefaultClient.Timeout
	t.Cleanup(func() { http.DefaultTransport, http.DefaultClient.Timeout = transport, timeout })
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	// allowInsecure so that the plain http test server would be reached.
	didDocument := func() { _, _ = didweb.NewDocumentResolver(true).Resolve("did:web:" + url.QueryEscape(u.Host)) }

	guardDefaultClients(false)
	if _, err := oauth2.TryFetchAuthorizationServerMetadata(srv.URL); err == nil {
		t.Error("metadata at a private address was fetched")
	}
	didDocument()
	if calls != 0 {
		t.Errorf("%d requests reached a private address", calls)
	}

	guardDefaultClients(true)
	if _, err := oauth2.TryFetchAuthorizationServerMetadata(srv.URL); err != nil {
		t.Errorf("metadata on a local stack: %v", err)
	}
	before := calls
	didDocument()
	if calls == before {
		t.Error("the did:web document was not fetched on a local stack")
	}
}
