package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })

func withPrincipal(r *http.Request, p access.Principal) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), keyPrincipal, p))
}

func TestDemoGuardBlocksWrites(t *testing.T) {
	demo := access.Principal{Role: access.Berater, Demo: true}
	cases := []struct {
		method, path string
		p            *access.Principal
		want         int
	}{
		{"GET", "/api/v1/clients", &demo, 204},
		{"POST", "/api/v1/clients", &demo, 403},
		{"PUT", "/api/v1/firm", &demo, 403},
		{"DELETE", "/api/v1/time-entries/x", &demo, 403},
		{"POST", "/api/v1/auth/logout", &demo, 204},
		{"POST", "/api/v1/assistant/sessions/x/ask", &demo, 204},
		{"POST", "/api/v1/assistant-evil", &demo, 403},
		{"POST", "/api/v1/clients", &access.Principal{Role: access.Berater}, 204},
		{"POST", "/api/v1/clients", nil, 204}, // anonymous: handler answers 401 itself
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, c.path, nil)
		if c.p != nil {
			r = withPrincipal(r, *c.p)
		}
		w := httptest.NewRecorder()
		withDemoGuard(okHandler).ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s %s demo=%v: got %d want %d", c.method, c.path, c.p != nil && c.p.Demo, w.Code, c.want)
		}
		if w.Code == 403 {
			var p Problem
			_ = json.Unmarshal(w.Body.Bytes(), &p)
			if p.Code != "demo_read_only" {
				t.Errorf("code %q", p.Code)
			}
		}
	}
}

func TestOriginCheck(t *testing.T) {
	h := withOriginCheck("http://localhost:3000")(okHandler)
	cases := []struct {
		method, origin, site string
		want                 int
	}{
		{"POST", "http://localhost:3000", "same-origin", 204},
		{"POST", "https://evil.example", "", 403},
		{"POST", "", "cross-site", 403},
		{"POST", "", "", 204}, // non-browser client
		{"GET", "https://evil.example", "cross-site", 204},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, "/api/v1/clients", nil)
		if c.origin != "" {
			r.Header.Set("Origin", c.origin)
		}
		if c.site != "" {
			r.Header.Set("Sec-Fetch-Site", c.site)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s origin=%q site=%q: got %d want %d", c.method, c.origin, c.site, w.Code, c.want)
		}
	}
}

func TestClientIPTrustsProxyOnlyFromLoopback(t *testing.T) {
	var got string
	h := withClientIP(false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got = clientIP(r.Context()) }))
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "203.0.113.9:5555"
	r.Header.Set("X-Forwarded-For", "1.2.3.4")
	h.ServeHTTP(httptest.NewRecorder(), r)
	if got != "203.0.113.9" {
		t.Fatalf("spoofed ip accepted: %s", got)
	}
	r.RemoteAddr = "127.0.0.1:5555"
	h.ServeHTTP(httptest.NewRecorder(), r)
	if got != "1.2.3.4" {
		t.Fatalf("proxy ip ignored: %s", got)
	}
}

func TestFailMapsServiceErrors(t *testing.T) {
	ctx := context.Background()
	cases := map[error]struct {
		status int
		code   string
	}{
		service.ErrNotFound:                                {404, "not_found"},
		service.ErrForbidden:                               {403, "forbidden"},
		service.ErrAuth:                                    {401, "invalid_credentials"},
		service.ErrLocked:                                  {429, "account_locked"},
		&service.ConflictError{Message: "x"}:               {409, "conflict"},
		&service.ValidationError{Field: "a", Message: "b"}: {422, "validation_failed"},
		errors.New("db exploded"):                          {500, "internal"},
	}
	for in, want := range cases {
		var p *Problem
		if !errors.As(fail(ctx, in), &p) || p.Status != want.status || p.Code != want.code {
			t.Errorf("%v: got %+v", in, p)
		}
		if want.status == 500 && p.Detail == "db exploded" {
			t.Error("internal error leaked")
		}
	}
}

func TestLimiter(t *testing.T) {
	l := newLimiter(3, time.Minute)
	for i := 0; i < 3; i++ {
		if !l.allow("k") {
			t.Fatal("blocked too early")
		}
	}
	if l.allow("k") || !l.allow("other") {
		t.Fatal("limit not per key")
	}
}

func TestFileOutSanitizesName(t *testing.T) {
	f := fileOut([]byte("x"), "a\"b\r\n/../c.pdf", "application/pdf", true)
	if f.Disposition == "" || containsAny(f.Disposition, "\r\n") || f.CSP == "" {
		t.Fatalf("bad disposition %q", f.Disposition)
	}
}

func containsAny(s, chars string) bool {
	for _, c := range chars {
		for _, d := range s {
			if c == d {
				return true
			}
		}
	}
	return false
}

func TestClientIPTrustsPrivateProxyWhenEnabled(t *testing.T) {
	var got string
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got = clientIP(r.Context()) })
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "172.18.0.5:443"
	r.Header.Set("X-Forwarded-For", "198.51.100.7")
	withClientIP(false)(inner).ServeHTTP(httptest.NewRecorder(), r)
	if got != "172.18.0.5" {
		t.Fatalf("private proxy trusted without opt-in: %s", got)
	}
	withClientIP(true)(inner).ServeHTTP(httptest.NewRecorder(), r)
	if got != "198.51.100.7" {
		t.Fatalf("private proxy ignored: %s", got)
	}
	r.RemoteAddr = "203.0.113.9:5555"
	withClientIP(true)(inner).ServeHTTP(httptest.NewRecorder(), r)
	if got != "203.0.113.9" {
		t.Fatalf("public peer trusted: %s", got)
	}
}
