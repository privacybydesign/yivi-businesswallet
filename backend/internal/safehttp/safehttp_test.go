package safehttp

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIsPublic(t *testing.T) {
	private := []string{
		"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.169.254", "100.64.0.1", "0.0.0.0", "::1", "fe80::1", "fc00::1",
		"0.1.2.3", "198.18.0.1", "198.19.255.254", "240.0.0.1", "255.255.255.255",
		"64:ff9b::a00:1", "64:ff9b:1::1", "2002:a00:1::1", "::ffff:10.0.0.1", "::ffff:198.18.0.1",
		"2001:0:4136:e378:8000:63bf:3fff:fdd2", "2001::1", "::10.0.0.1", "::93.184.216.34",
	}
	for _, ip := range private {
		if IsPublic(net.ParseIP(ip)) {
			t.Errorf("%s classified public", ip)
		}
	}
	for _, ip := range []string{
		"93.184.216.34", "198.20.0.1", "100.128.0.1", "2606:2800:220:1:248:1893:25c8:1946",
		"::ffff:93.184.216.34", "2001:db9::1", "2001:4860:4860::8888",
	} {
		if !IsPublic(net.ParseIP(ip)) {
			t.Errorf("%s classified non-public", ip)
		}
	}
}

func TestPolicyCheckURL(t *testing.T) {
	strict, insecure := Policy{}, Policy{AllowInsecureHTTP: true}
	cases := []struct {
		name    string
		p       Policy
		url     string
		wantErr error
	}{
		{"https ok", strict, "https://verifier.example.com/r", nil},
		{"http refused", strict, "http://verifier.example.com/r", ErrNotHTTPS},
		{"http allowed in dev", insecure, "http://localhost:8080/r", nil},
		{"relative", strict, "/r", ErrNotAbsolute},
		{"userinfo", strict, "https://user@verifier.example.com/r", ErrUserInfo},
		{"other scheme", insecure, "ftp://verifier.example.com/r", ErrNotHTTPS},
		{"javascript", insecure, "javascript:alert(1)", ErrNotAbsolute},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.p.CheckURL(tc.url)
			if tc.wantErr == nil && err != nil {
				t.Fatalf("CheckURL(%q) = %v, want nil", tc.url, err)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("CheckURL(%q) = %v, want %v", tc.url, err, tc.wantErr)
			}
		})
	}
}

func get(t *testing.T, client *http.Client, url string) error {
	t.Helper()
	resp, err := client.Get(url)
	if err == nil {
		_ = resp.Body.Close()
	}
	return err
}

func TestClientsRefuseWhatTheyMust(t *testing.T) {
	ok := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	plain, secure := httptest.NewServer(ok), httptest.NewTLSServer(ok)
	defer plain.Close()
	defer secure.Close()
	dev := Policy{AllowInsecureHTTP: true}

	if err := get(t, NewCheckedClient(Policy{}, time.Second), plain.URL); !errors.Is(err, ErrNotHTTPS) {
		t.Errorf("checked client over http = %v, want ErrNotHTTPS", err)
	}
	if err := get(t, NewCheckedClient(Policy{}, time.Second), secure.URL); !errors.Is(err, ErrPrivateNetwork) {
		t.Errorf("checked client to loopback = %v, want ErrPrivateNetwork", err)
	}
	if err := get(t, NewCheckedClient(dev, time.Second), plain.URL); err != nil {
		t.Errorf("checked client in dev = %v", err)
	}
	// The process-wide transport keeps http: certificates name http revocation URLs.
	if err := get(t, &http.Client{Transport: NewTransport(Policy{})}, plain.URL); !errors.Is(err, ErrPrivateNetwork) {
		t.Errorf("guarded transport to loopback = %v, want ErrPrivateNetwork", err)
	}
	if err := get(t, NewTrustedClient(time.Second), plain.URL); err != nil {
		t.Errorf("trusted client to loopback = %v, want nil", err)
	}
}

// A configured service may be internal, whatever the process-wide default is.
func TestTrustedClientIgnoresAGuardedDefault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	before := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = before })
	http.DefaultTransport = NewTransport(Policy{})

	if err := get(t, NewTrustedClient(time.Second), srv.URL); err != nil {
		t.Errorf("trusted client = %v, want nil", err)
	}
	if err := get(t, &http.Client{}, srv.URL); !errors.Is(err, ErrPrivateNetwork) {
		t.Errorf("default client = %v, want ErrPrivateNetwork", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// A redirect is checked like the first request: https that redirects to plain
// http is refused before that hop is sent.
func TestCheckedTransportChecksEachRedirect(t *testing.T) {
	var sent []string
	server := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		sent = append(sent, req.URL.String())
		return &http.Response{
			StatusCode: http.StatusFound,
			Header:     http.Header{"Location": {"http://issuer.example/list"}},
			Body:       http.NoBody,
			Request:    req,
		}, nil
	})
	client := &http.Client{Transport: checkedTransport{policy: Policy{}, next: server}}
	if err := get(t, client, "https://issuer.example/list"); !errors.Is(err, ErrNotHTTPS) {
		t.Errorf("downgrading redirect = %v, want ErrNotHTTPS", err)
	}
	if len(sent) != 1 {
		t.Errorf("sent %v, want only the https request", sent)
	}
}
