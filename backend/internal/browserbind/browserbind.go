// Package browserbind ties a session started without a login (a Yivi
// disclosure) to the browser that started it: its id alone is not enough to
// finish it.
package browserbind

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"time"
)

// cookiePrefix precedes a hash of the session id: a cookie per session, so two
// tabs, or two starts at once, do not overwrite each other's.
const (
	cookiePrefix  = "ybw_bind_"
	cookieIDBytes = 8
)

// KeyHeader carries a page's own random key, which binds instead of a cookie: a
// page another site frames gets no cookie back.
const KeyHeader = "X-Yivi-Browser"

// minKey is the shortest key taken: it has to be unguessable.
const minKey = 20

// ErrNoBrowser means the context did not come through Middleware.
var ErrNoBrowser = errors.New("browserbind: no browser in the context")

type browserKey struct{}

type browser struct {
	w http.ResponseWriter
	r *http.Request
}

// Middleware lets Bind and Matches reach the request's cookies.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), browserKey{}, browser{w: w, r: r})))
	})
}

// Bind returns the hash to store with session id: of the key the page sent, or
// else of a cookie it gives the browser. Call it before the response is written.
func Bind(ctx context.Context, id string, ttl time.Duration) ([]byte, error) {
	b, ok := ctx.Value(browserKey{}).(browser)
	if !ok {
		return nil, ErrNoBrowser
	}
	if key := b.r.Header.Get(KeyHeader); len(key) >= minKey {
		return keyHash(id, key), nil
	}
	secret := rand.Text()
	http.SetCookie(b.w, &http.Cookie{
		Name:     cookieName(id),
		Value:    secret,
		Path:     "/",
		MaxAge:   int(ttl.Seconds()),
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	hash := sha256.Sum256([]byte(secret))
	return hash[:], nil
}

// Matches reports whether the request comes from the browser bound to session id.
func Matches(ctx context.Context, id string, bound []byte) bool {
	b, ok := ctx.Value(browserKey{}).(browser)
	if !ok {
		return false
	}
	if subtle.ConstantTimeCompare(keyHash(id, b.r.Header.Get(KeyHeader)), bound) == 1 {
		return true
	}
	c, err := b.r.Cookie(cookieName(id))
	if err != nil {
		return false
	}
	hash := sha256.Sum256([]byte(c.Value))
	return subtle.ConstantTimeCompare(hash[:], bound) == 1
}

// keyHash has the session in it, so one browser's sessions cannot be told by it.
func keyHash(id, key string) []byte {
	hash := sha256.Sum256([]byte(id + key))
	return hash[:]
}

func cookieName(id string) string {
	sum := sha256.Sum256([]byte(id))
	return cookiePrefix + hex.EncodeToString(sum[:cookieIDBytes])
}
