package browserbind

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// serve runs fn inside the middleware, as a request carrying cookies.
func serve(t *testing.T, cookies []*http.Cookie, fn func(ctx context.Context)) []*http.Cookie {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { fn(r.Context()) })).ServeHTTP(rec, req)
	return rec.Result().Cookies()
}

func TestOnlyTheStartingBrowserMatches(t *testing.T) {
	var bound []byte
	cookies := serve(t, nil, func(ctx context.Context) {
		var err error
		if bound, err = Bind(ctx, "session-1", time.Minute); err != nil {
			t.Fatalf("Bind: %v", err)
		}
	})
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].MaxAge != 60 {
		t.Fatalf("cookies = %+v, want one HttpOnly, Secure cookie of a minute", cookies)
	}

	other := serve(t, nil, func(ctx context.Context) { _, _ = Bind(ctx, "session-2", time.Minute) })
	forged := &http.Cookie{Name: cookies[0].Name, Value: other[0].Value}
	cases := map[string]struct {
		cookies []*http.Cookie
		want    bool
	}{
		"the same browser":         {cookies, true},
		"no cookie":                {nil, false},
		"another session's cookie": {other, false},
		"another cookie's value":   {[]*http.Cookie{forged}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			serve(t, tc.cookies, func(ctx context.Context) {
				if got := Matches(ctx, "session-1", bound); got != tc.want {
					t.Errorf("Matches = %v, want %v", got, tc.want)
				}
			})
		})
	}
}

func TestUnboundSessionMatchesNobody(t *testing.T) {
	serve(t, nil, func(ctx context.Context) {
		if Matches(ctx, "session-1", nil) {
			t.Error("a session without a binding matched a browser without a cookie")
		}
	})
}

func TestBindNeedsTheMiddleware(t *testing.T) {
	if _, err := Bind(context.Background(), "session-1", time.Minute); !errors.Is(err, ErrNoBrowser) {
		t.Errorf("err = %v, want ErrNoBrowser", err)
	}
}
