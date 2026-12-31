package main

import (
	"net/http"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/safehttp"
)

// defaultClientTimeout bounds a request made with http.DefaultClient.
const defaultClientTimeout = 30 * time.Second

// guardDefaultClients keeps every client without a transport of its own, in
// this repo and in its dependencies, off private addresses. irmago fetches an
// issuer's metadata and did:web document with such clients. A service the
// deployment configures is called with safehttp.NewTrustedClient instead.
func guardDefaultClients(devMode bool) {
	http.DefaultTransport = safehttp.NewTransport(safehttp.Policy{AllowInsecureHTTP: devMode})
	http.DefaultClient.Timeout = defaultClientTimeout
}
