package openid4vppresenter

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStartIsRateLimitedPerSource(t *testing.T) {
	pass := func(h http.Handler) http.Handler { return h }
	mux := http.NewServeMux()
	NewHandler(nil, nil, pass, pass).Register(mux)
	start := func(source string) *httptest.ResponseRecorder {
		// An invalid body is refused before the service, but still counts.
		req := httptest.NewRequest(http.MethodPost, "/openid4vp/start", strings.NewReader("{"))
		req.RemoteAddr = source + ":4000"
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	for i := range startLimit.Burst {
		if rec := start("203.0.113.7"); rec.Code != http.StatusBadRequest {
			t.Fatalf("start %d = %d, want 400", i+1, rec.Code)
		}
	}
	rec := start("203.0.113.7")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Errorf("start over the limit = %d, Retry-After %q; want 429 with one", rec.Code, rec.Header().Get("Retry-After"))
	}
	if rec := start("203.0.113.8"); rec.Code != http.StatusBadRequest {
		t.Errorf("another source = %d, want 400", rec.Code)
	}
}
