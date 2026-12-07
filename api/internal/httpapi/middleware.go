package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

type ctxKey int

const (
	keyPrincipal ctxKey = iota
	keyRequestID
	keyIP
)

const (
	accessCookie  = "kp_at"
	refreshCookie = "kp_rt"
	refreshPath   = "/api/v1/auth"
)

func jsonEncode(w io.Writer, v any) error { return json.NewEncoder(w).Encode(v) }

func requestID(ctx context.Context) string {
	s, _ := ctx.Value(keyRequestID).(string)
	return s
}

func clientIP(ctx context.Context) string {
	s, _ := ctx.Value(keyIP).(string)
	return s
}

func principalFrom(ctx context.Context) (access.Principal, bool) {
	p, ok := ctx.Value(keyPrincipal).(access.Principal)
	return p, ok
}

// auth returns the signed-in principal or a 401 problem.
func auth(ctx context.Context) (access.Principal, error) {
	p, ok := principalFrom(ctx)
	if !ok {
		return p, newProblem(401, "unauthenticated", "Bitte melden Sie sich an.")
	}
	return p, nil
}

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if len(id) == 0 || len(id) > 64 || strings.ContainsAny(id, "\r\n") {
			b := make([]byte, 8)
			_, _ = rand.Read(b)
			id = hex.EncodeToString(b)
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), keyRequestID, id)))
	})
}

// withClientIP trusts X-Forwarded-For only when the direct peer is a proxy we
// run ourselves: loopback (Next.js dev server) and, when trustPrivate is set,
// a private address (the reverse proxy container on the Docker network).
// The last entry is the one that proxy appended.
func withClientIP(trustPrivate bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return clientIPHandler(next, trustPrivate)
	}
}

func clientIPHandler(next http.Handler, trustPrivate bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		if ip := net.ParseIP(host); ip != nil && (ip.IsLoopback() || (trustPrivate && ip.IsPrivate())) {
			if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
				parts := strings.Split(xff, ",")
				if cand := strings.TrimSpace(parts[len(parts)-1]); net.ParseIP(cand) != nil {
					host = cand
				}
			}
		}
		ctx := context.WithValue(r.Context(), keyIP, host)
		ctx = service.WithIP(ctx, host)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *statusWriter) WriteHeader(s int) { w.status = s; w.ResponseWriter.WriteHeader(s) }
func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = 200
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}
func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func withLogging(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w}
			defer func() {
				if rec := recover(); rec != nil {
					log.ErrorContext(r.Context(), "panic", "panic", rec, "request_id", requestID(r.Context()))
					if sw.status == 0 {
						writeProblem(sw, newProblem(500, "internal", "Ein unerwarteter Fehler ist aufgetreten."))
					}
				}
				// Empty polls of the AI worker every few seconds would drown the log.
				if sw.status == http.StatusNoContent && r.URL.Path == "/internal/v1/jobs/claim" {
					return
				}
				// Only the path is logged: query strings may carry search terms with personal data.
				log.InfoContext(r.Context(), "http", "method", r.Method, "path", r.URL.Path, "status", sw.status,
					"bytes", sw.bytes, "ms", time.Since(start).Milliseconds(), "request_id", requestID(r.Context()))
			}()
			next.ServeHTTP(sw, r)
		})
	}
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
			if r.URL.Path != "/api/docs" {
				h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
			}
		}
		next.ServeHTTP(w, r)
	})
}

func safeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}

// withOriginCheck blocks cross-site state changes (CSRF) on cookie-authenticated
// requests; together with SameSite cookies this needs no extra token.
func withOriginCheck(publicOrigin string) func(http.Handler) http.Handler {
	allowed := strings.TrimRight(publicOrigin, "/")
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !safeMethod(r.Method) {
				origin := r.Header.Get("Origin")
				if origin == "" {
					if ref := r.Header.Get("Referer"); ref != "" {
						if u, err := url.Parse(ref); err == nil {
							origin = u.Scheme + "://" + u.Host
						}
					}
				}
				if (origin != "" && origin != allowed) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
					writeProblem(w, newProblem(403, "origin_rejected", "Anfrage von fremder Herkunft abgelehnt."))
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func withAuth(svc *service.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := ""
			if c, err := r.Cookie(accessCookie); err == nil {
				token = c.Value
			} else if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
				token = strings.TrimPrefix(h, "Bearer ")
			}
			if token != "" {
				if p, err := svc.PrincipalFromToken(r.Context(), token); err == nil && p != nil {
					r = r.WithContext(context.WithValue(r.Context(), keyPrincipal, *p))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// demoAllowed lists the only state-changing calls the read-only demo may make:
// signing in and out, and asking the assistant (answers are extractive, no LLM).
var demoAllowed = []string{
	"/api/v1/auth/login", "/api/v1/auth/demo", "/api/v1/auth/refresh", "/api/v1/auth/logout",
	"/api/v1/assistant/sessions",
}

func withDemoGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p, ok := principalFrom(r.Context()); ok && p.Demo && !safeMethod(r.Method) {
			for _, prefix := range demoAllowed {
				if r.URL.Path == prefix || strings.HasPrefix(r.URL.Path, prefix+"/") {
					next.ServeHTTP(w, r)
					return
				}
			}
			writeProblem(w, newProblem(403, "demo_read_only", "Die Demo ist schreibgeschützt. Änderungen sind hier nicht möglich."))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// limiter is a fixed-window counter per key. It is per process, which is
// enough for the single-instance deployment.
type limiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]*bucket
}

type bucket struct {
	start time.Time
	n     int
}

func newLimiter(limit int, window time.Duration) *limiter {
	l := &limiter{limit: limit, window: window, hits: map[string]*bucket{}}
	go func() {
		for range time.Tick(window) {
			l.mu.Lock()
			for k, b := range l.hits {
				if time.Since(b.start) > window {
					delete(l.hits, k)
				}
			}
			l.mu.Unlock()
		}
	}()
	return l
}

func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.hits[key]
	now := time.Now()
	if b == nil || now.Sub(b.start) > l.window {
		l.hits[key] = &bucket{start: now, n: 1}
		return true
	}
	b.n++
	return b.n <= l.limit
}

func (l *limiter) check(key string) error {
	if !l.allow(key) {
		return newProblem(429, "rate_limited", "Zu viele Anfragen. Bitte warten Sie einen Moment.")
	}
	return nil
}
