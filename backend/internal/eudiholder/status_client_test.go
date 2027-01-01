package eudiholder

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/safehttp"
)

func statusGet(t *testing.T, client *http.Client, url string) error {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
	return err
}

// A status list URI is issuer-supplied: outside dev it must be https on a
// public address. A redirect is followed, up to maxStatusListRedirects.
func TestStatusClientPolicy(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/list", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/list", http.StatusFound)
	})
	// /hops/n redirects n more times before it reaches the list.
	mux.HandleFunc("/hops/{n}", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if n == 0 {
			http.Redirect(w, r, "/list", http.StatusFound)
			return
		}
		http.Redirect(w, r, "/hops/"+strconv.Itoa(n-1), http.StatusFound)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	if err := statusGet(t, newStatusClient(safehttp.Policy{}), srv.URL+"/list"); !errors.Is(err, safehttp.ErrNotHTTPS) {
		t.Errorf("strict http fetch = %v, want ErrNotHTTPS", err)
	}

	dev := newStatusClient(safehttp.Policy{AllowInsecureHTTP: true})
	if err := statusGet(t, dev, srv.URL+"/list"); err != nil {
		t.Errorf("dev fetch = %v, want nil", err)
	}
	if err := statusGet(t, dev, srv.URL+"/redirect"); err != nil {
		t.Errorf("redirect fetch = %v, want it followed", err)
	}
	// /hops/n is n+1 redirects in all.
	if err := statusGet(t, dev, srv.URL+"/hops/"+strconv.Itoa(maxStatusListRedirects-1)); err != nil {
		t.Errorf("fetch over %d redirects = %v, want it followed", maxStatusListRedirects, err)
	}
	if err := statusGet(t, dev, srv.URL+"/hops/"+strconv.Itoa(maxStatusListRedirects)); !errors.Is(err, errStatusListRedirects) {
		t.Errorf("fetch over %d redirects = %v, want errStatusListRedirects", maxStatusListRedirects+1, err)
	}
}

// An offer's URLs are the sender's choice, so they are held to the same rule,
// and an issuer that does not answer cannot hold the request for ever.
func TestOfferClientPolicy(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/offer", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/offer", http.StatusFound)
	})
	plain, secure := httptest.NewServer(mux), httptest.NewTLSServer(mux)
	defer plain.Close()
	defer secure.Close()

	strict := NewEngine("", "", [32]byte{}, RedeemConfig{}).httpClient
	if err := statusGet(t, strict, plain.URL+"/offer"); !errors.Is(err, safehttp.ErrNotHTTPS) {
		t.Errorf("offer over http = %v, want ErrNotHTTPS", err)
	}
	if err := statusGet(t, strict, secure.URL+"/offer"); !errors.Is(err, safehttp.ErrPrivateNetwork) {
		t.Errorf("offer at a private address = %v, want ErrPrivateNetwork", err)
	}
	if strict.Timeout == 0 {
		t.Error("the offer client has no timeout")
	}
	dev := NewEngine("", "", [32]byte{}, RedeemConfig{AllowInsecureHTTP: true}).httpClient
	if err := statusGet(t, dev, plain.URL+"/redirect"); err != nil {
		t.Errorf("redirected offer in dev = %v, want it followed", err)
	}
}
