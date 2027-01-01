package server

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/logging"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

const (
	headerRequestID = "X-Request-Id"
	attrMethod      = "method"
	attrPath        = "path"
	attrStatus      = "status"
	attrDurationMS  = "duration_ms"
	attrPanic       = "panic"
	attrStack       = "stack"

	// Caps length to prevent unbounded strings in logs and response headers.
	requestIDMaxLen = 64
)

// Restricts accepted values to a safe charset to avoid header/log injection.
var requestIDPattern = regexp.MustCompile(`^[a-zA-Z0-9\-_]+$`)

// ShouldLog is the sampling seam: replace with a rate-limiting predicate when
// throughput warrants it.
type ShouldLog func(status int, duration time.Duration) bool

func AlwaysLog(_ int, _ time.Duration) bool { return true }

// tokenSegment is a path segment shaped like a bearer token: long, random
// and so with a digit, which a route's own words ("request-identification")
// do not have; a UUID (an id, not a credential) is left alone. Only a path no
// route matched is redacted by shape (redactTokenShapes).
var (
	tokenSegment = regexp.MustCompile(`^[A-Za-z0-9_-]{20,}$`)
	digit        = regexp.MustCompile(`[0-9]`)
)

// redactedSegment stands in for a token in a logged path.
const redactedSegment = "{token}"

// routedKey is the context key of the request's *routedRequest.
type routedKey struct{}

// routedRequest is the request the API mux routed (prefix stripped): the mux
// sets its Pattern in place, so the loggers read the matched route from it.
type routedRequest struct{ r *http.Request }

// trackRoute gives the request a routedRequest for recordRoute to fill.
func trackRoute(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), routedKey{}, &routedRequest{})))
	})
}

// recordRoute wraps the mux whose route patterns name the path's tokens.
func recordRoute(mux http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rr, ok := r.Context().Value(routedKey{}).(*routedRequest); ok {
			rr.r = r
		}
		mux.ServeHTTP(w, r)
	})
}

// loggedPath is r's path with its token segments replaced: a path token is the
// credential of a session or link, and the request log outlives it. The
// matched route says which segments are tokens; a path no route matched is
// redacted by shape.
func loggedPath(r *http.Request) string {
	if rr, ok := r.Context().Value(routedKey{}).(*routedRequest); ok && rr.r != nil && rr.r.Pattern != "" {
		if prefix, ok := strings.CutSuffix(r.URL.Path, rr.r.URL.Path); ok {
			return prefix + redactByPattern(rr.r.URL.Path, rr.r.Pattern)
		}
	}
	return redactTokenShapes(r.URL.Path)
}

// redactByPattern replaces the segments of path that pattern's token
// wildcards matched.
func redactByPattern(path, pattern string) string {
	slash := strings.Index(pattern, "/")
	if slash < 0 {
		return redactTokenShapes(path)
	}
	segments := strings.Split(path, "/")
	for i, seg := range strings.Split(pattern[slash:], "/") {
		name, rest, ok := wildcard(seg)
		if !ok || !tokenWildcard(name) || i >= len(segments) {
			continue
		}
		end := i + 1
		if rest {
			end = len(segments)
		}
		for j := i; j < end; j++ {
			segments[j] = redactedSegment
		}
	}
	return strings.Join(segments, "/")
}

// wildcard parses a pattern segment "{name}" or "{name...}".
func wildcard(seg string) (name string, rest, ok bool) {
	inner, ok := strings.CutPrefix(seg, "{")
	if !ok {
		return "", false, false
	}
	if inner, ok = strings.CutSuffix(inner, "}"); !ok {
		return "", false, false
	}
	name, rest = strings.CutSuffix(inner, "...")
	return name, rest, true
}

// tokenWildcard reports whether a route wildcard names a token: {token}, or
// one ending in Token ({handoverToken}).
func tokenWildcard(name string) bool {
	return name == "token" || strings.HasSuffix(name, "Token")
}

// redactTokenShapes replaces the segments of path shaped like a token.
func redactTokenShapes(path string) string {
	segments := strings.Split(path, "/")
	for i, seg := range segments {
		if tokenSegment.MatchString(seg) && digit.MatchString(seg) && !canonicalUUID(seg) {
			segments[i] = redactedSegment
		}
	}
	return strings.Join(segments, "/")
}

// canonicalUUIDLen is a UUID's length in its dashed form: uuid.Validate also
// takes 32 bare hex digits, which a token may be.
const canonicalUUIDLen = 36

func canonicalUUID(seg string) bool {
	return len(seg) == canonicalUUIDLen && uuid.Validate(seg) == nil
}

var skipPaths = map[string]struct{}{
	livePath:  {},
	readyPath: {},
}

// Outermost middleware — NOT wrapped by recoverer because it has no panic
// surface. Placing it outermost ensures every downstream middleware has the
// request ID in context.
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := sanitizeRequestID(r.Header.Get(headerRequestID))
		if id == "" {
			id = uuid.New().String()
		}

		ctx := logging.ContextWithRequestID(r.Context(), id)
		w.Header().Set(headerRequestID, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func sanitizeRequestID(raw string) string {
	if raw == "" || len(raw) > requestIDMaxLen || !requestIDPattern.MatchString(raw) {
		return ""
	}
	return raw
}

// Logs panic with request_id (available because requestID runs outermost)
// and returns 500 instead of dropping the connection.
func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				stack := string(debug.Stack())
				slog.ErrorContext(r.Context(), "panic recovered",
					slog.Any(attrPanic, v),
					slog.String(attrStack, stack),
					slog.String(attrMethod, r.Method),
					slog.String(attrPath, loggedPath(r)),
				)
				respond.Error(w, r, http.StatusInternalServerError, "internal_error", "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// shouldLog is the sampling seam: pass AlwaysLog for unconditional logging, or
// a custom predicate for rate-limited logging when throughput warrants it.
func requestLogger(shouldLog ShouldLog) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip health probes to avoid flooding logs.
			if _, skip := skipPaths[r.URL.Path]; skip {
				next.ServeHTTP(w, r)
				return
			}

			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			start := time.Now()

			next.ServeHTTP(rec, r)

			duration := time.Since(start)
			if shouldLog(rec.status, duration) {
				slog.InfoContext(r.Context(), "request",
					slog.String(attrMethod, r.Method),
					slog.String(attrPath, loggedPath(r)),
					slog.Int(attrStatus, rec.status),
					slog.Float64(attrDurationMS, float64(duration.Microseconds())/1000.0),
				)
			}
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if !r.wroteHeader {
		r.status = code
		r.wroteHeader = true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if !r.wroteHeader {
		r.wroteHeader = true
	}
	return r.ResponseWriter.Write(b)
}

// Unwrap is required so http.ResponseController and interface assertions
// (e.g. http.Flusher) work through the wrapper.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// chain(a, b, c)(handler) == a(b(c(handler)))
func chain(mws ...func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		for _, mw := range slices.Backward(mws) {
			h = mw(h)
		}
		return h
	}
}

// Order matters: requestID outermost so the ID is in context before recoverer
// and requestLogger run. recoverer wraps requestLogger so its panic log
// carries request_id. requestLogger comes next so it measures only handler time
// and logs what refuseCrossOrigin refuses.
func defaultMiddleware() func(http.Handler) http.Handler {
	return chain(
		requestID,
		trackRoute,
		recoverer,
		requestLogger(AlwaysLog),
		refuseCrossOrigin,
	)
}

// refuseCrossOrigin refuses a state-changing browser request from another
// origin. The session cookie's SameSite=Lax still lets a sibling subdomain send
// it; a caller that is no browser sends neither header and passes.
func refuseCrossOrigin(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		respond.Error(w, r, http.StatusForbidden, "cross_origin_request", "requests from another origin are not allowed")
	}))
	return protection.Handler(next)
}
