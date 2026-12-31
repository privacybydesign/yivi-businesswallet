package server

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stubPinger satisfies the Pinger interface for router construction in tests.
type stubPinger struct{}

func (stubPinger) Ping(context.Context) error { return nil }

func writeStaticSite(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<!doctype html>index"), 0o600); err != nil {
		t.Fatal(err)
	}
	assets := filepath.Join(dir, "assets")
	if err := os.Mkdir(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assets, "app.js"), []byte("console.log(1)"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestSPA_ServesIndexAtRoot(t *testing.T) {
	h := New(stubPinger{}, writeStaticSite(t))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if body := rec.Body.String(); body != "<!doctype html>index" {
		t.Fatalf("expected index.html body, got %q", body)
	}
}

func TestSPA_ServesExistingAsset(t *testing.T) {
	h := New(stubPinger{}, writeStaticSite(t))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if body := rec.Body.String(); body != "console.log(1)" {
		t.Fatalf("expected asset body, got %q", body)
	}
}

func TestSPA_FallsBackToIndexForClientRoute(t *testing.T) {
	h := New(stubPinger{}, writeStaticSite(t))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/orgs/acme/settings", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 (SPA fallback), got %d", rec.Code)
	}
	if body := rec.Body.String(); body != "<!doctype html>index" {
		t.Fatalf("expected index.html fallback, got %q", body)
	}
}

// The SPA handler must never shadow the health endpoints or the API subtree:
// ServeMux always prefers the more specific pattern.
func TestSPA_DoesNotShadowHealthEndpoints(t *testing.T) {
	h := New(stubPinger{}, writeStaticSite(t))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, livePath, nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from %s, got %d", livePath, rec.Code)
	}
	if body := rec.Body.String(); body != "" {
		t.Fatalf("expected empty liveness body, got SPA content %q", body)
	}
}

// The docs routes are mounted on the root mux under /api/docs; the SPA fallback
// must not shadow them even when a static site is served on "/".
func TestDocsRoutesNotShadowedBySPA(t *testing.T) {
	h := New(stubPinger{}, writeStaticSite(t))

	for _, path := range []string{"/api/docs", "/api/docs/openapi.yaml"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want 200", path, rec.Code)
		}
		if rec.Body.String() == "<!doctype html>index" {
			t.Fatalf("GET %s: served the SPA index instead of the docs handler", path)
		}
	}
}

// Traversal outside the static root must not leak a parent-directory file.
// ServeMux cleans/redirects "../" paths before the handler runs, and the
// FileServer/ServeFile reads reject ".." regardless, so the request never
// resolves to a file outside staticDir.
func TestSPA_RejectsTraversal(t *testing.T) {
	dir := writeStaticSite(t)
	secret := filepath.Join(filepath.Dir(dir), "secret.txt")
	if err := os.WriteFile(secret, []byte("top secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	h := New(stubPinger{}, dir)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/../secret.txt", nil))

	if body := rec.Body.String(); body == "top secret" {
		t.Fatal("traversal escaped static root and leaked a parent-directory file")
	}
}

// ServeMux does not clean CONNECT paths, so "/../x" reaches the handler as is. An
// existing file outside the static root must then answer like a missing one, or
// the status tells a caller which server paths exist (CodeQL #47).
func TestSPA_ConnectTraversalDoesNotRevealOutsideFiles(t *testing.T) {
	dir := writeStaticSite(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(dir), "secret.txt"), []byte("top secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := New(stubPinger{}, dir)

	status := func(path string) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodConnect, path, nil))
		return rec.Code
	}
	if existing, missing := status("/../secret.txt"), status("/../missing.txt"); existing != missing {
		t.Fatalf("CONNECT status for an existing outside file = %d, for a missing one = %d; want them equal", existing, missing)
	}
}

// A symlink out of the static root is refused, whether its target exists or not.
func TestSPA_SymlinkOutsideTheStaticRootIsRefused(t *testing.T) {
	dir := writeStaticSite(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("top secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	h := New(stubPinger{}, dir)

	for _, path := range []string{"/link/secret.txt", "/link/missing.txt"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s: status %d, want 500", path, rec.Code)
		}
	}
}

// With no static dir configured (dev), unmatched paths must 404 rather than be
// served as an SPA.
func TestSPA_DisabledWhenNoStaticDir(t *testing.T) {
	h := New(stubPinger{}, "")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/some/spa/route", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 with static serving disabled, got %d", rec.Code)
	}
}

// framePolicy sets a CSP on /framed only, as a feature owning that route would.
type framePolicy struct{ registered bool }

func (f *framePolicy) Register(*http.ServeMux) { f.registered = true }

func (*framePolicy) PageHeaders(r *http.Request, h http.Header) {
	if r.URL.Path == "/framed" {
		h.Set("Content-Security-Policy", "frame-ancestors https://portal.example")
	}
}

func TestSPAFeatureHeadersScoped(t *testing.T) {
	h := New(stubPinger{}, writeStaticSite(t), &framePolicy{})

	for path, want := range map[string]string{
		"/framed":        "frame-ancestors https://portal.example",
		"/elsewhere":     "frame-ancestors 'self'",
		"/assets/app.js": "",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if got := rec.Header().Get("Content-Security-Policy"); got != want {
			t.Errorf("%s: CSP = %q, want %q", path, got, want)
		}
	}
}

// A build adds its own inline script to the one in index.html, so the policy has
// to allow whatever the served document holds.
func TestSPA_PolicyAllowsOnlyTheIndexScripts(t *testing.T) {
	dir := writeStaticSite(t)
	index := `<!doctype html><script>one()</script><script type="module" src="/assets/app.js"></script><script>
two()
</script>`
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(index), 0o600); err != nil {
		t.Fatal(err)
	}
	h := New(stubPinger{}, dir)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/orgs/acme", nil))

	hash := func(script string) string {
		sum := sha256.Sum256([]byte(script))
		return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	}
	want := "script-src 'self' " + hash("one()") + " " + hash("\ntwo()\n") + ";"
	if got := strings.Join(rec.Header().Values("Content-Security-Policy"), ", "); !strings.Contains(got, want) {
		t.Errorf("CSP = %q, want it to hold %q", got, want)
	}
}

func TestSPA_SendsNoReferrer(t *testing.T) {
	h := New(stubPinger{}, writeStaticSite(t))

	for _, path := range []string{"/", "/p/token", "/assets/app.js"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if got := rec.Header().Get("Referrer-Policy"); got != "no-referrer" {
			t.Errorf("%s: Referrer-Policy = %q, want no-referrer", path, got)
		}
	}
}

func TestSPA_CachesHashedAssetsForGood(t *testing.T) {
	h := New(stubPinger{}, writeStaticSite(t))

	asset := httptest.NewRecorder()
	h.ServeHTTP(asset, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if got := asset.Header().Get(headerCacheControl); got != immutableCache {
		t.Fatalf("asset Cache-Control = %q, want %q", got, immutableCache)
	}

	index := httptest.NewRecorder()
	h.ServeHTTP(index, httptest.NewRequest(http.MethodGet, "/orgs/acme", nil))
	if got := index.Header().Get(headerCacheControl); got != revalidateCache {
		t.Fatalf("index Cache-Control = %q, want %q", got, revalidateCache)
	}
}

func TestSPA_GzipsAssetWhenAccepted(t *testing.T) {
	h := New(stubPinger{}, writeStaticSite(t))

	// Twice: the second answer comes from the cache and must be the same.
	for range 2 {
		req := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
		req.Header.Set("Accept-Encoding", "gzip, br")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
			t.Fatalf("Content-Encoding = %q, want gzip", got)
		}
		zr, err := gzip.NewReader(rec.Body)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(zr)
		if err != nil {
			t.Fatal(err)
		}
		if string(body) != "console.log(1)" {
			t.Fatalf("unzipped body = %q", body)
		}
	}
}

func TestSPA_RangeRequestIsNotGzipped(t *testing.T) {
	h := New(stubPinger{}, writeStaticSite(t))

	req := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	req.Header.Set("Range", "bytes=0-6")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != "console" {
		t.Fatalf("range answer: encoding %q body %q", rec.Header().Get("Content-Encoding"), rec.Body.String())
	}
}

func TestSPA_MissingHashedAssetIsNotFound(t *testing.T) {
	h := New(stubPinger{}, writeStaticSite(t))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/old-chunk.js", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing asset: status %d, want 404 and not the index document", rec.Code)
	}
}

// The compressed read goes through the static root: a name that climbs out of
// it is refused, also if a request path ever reached it uncleaned.
func TestSPA_GzippedAssetStaysInsideTheStaticRoot(t *testing.T) {
	dir := writeStaticSite(t)
	secret := filepath.Join(filepath.Dir(dir), "secret.js")
	if err := os.WriteFile(secret, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(secret) })

	h := newSPAHandler(dir, nil)
	for _, name := range []string{"/assets/../../secret.js", "/../secret.js"} {
		if body, err := h.gzippedAsset(name); err == nil {
			t.Fatalf("gzippedAsset(%q) read %d bytes from outside the static root", name, len(body))
		}
	}
	if _, err := h.gzippedAsset("/assets/app.js"); err != nil {
		t.Fatalf("gzippedAsset of a real asset: %v", err)
	}
}

// /assets/<page> is a client route of an org whose slug is "assets": only a
// file-like path under /assets/ is a missing chunk.
func TestSPA_AssetsSlugPageIsStillAClientRoute(t *testing.T) {
	h := New(stubPinger{}, writeStaticSite(t))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/members", nil))

	if rec.Code != http.StatusOK || rec.Body.String() != "<!doctype html>index" {
		t.Fatalf("/assets/members: status %d body %q, want the index document", rec.Code, rec.Body.String())
	}
}
