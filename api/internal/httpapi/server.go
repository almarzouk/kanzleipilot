// Package httpapi exposes the service layer as a REST API (huma + chi) with
// OpenAPI 3.1 at /api/openapi.json and docs at /api/docs.
package httpapi

import (
	"context"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/config"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

const Version = "1.0.0"

type Server struct {
	svc         *service.Service
	cfg         *config.Config
	log         *slog.Logger
	loginLimit  *limiter
	userLimit   *limiter
	uploadLimit *limiter
}

// New builds the full HTTP handler.
func New(svc *service.Service, cfg *config.Config, log *slog.Logger) http.Handler {
	loginRate := cfg.LoginPerMinute
	if loginRate <= 0 {
		loginRate = 10
	}
	s := &Server{svc: svc, cfg: cfg, log: log,
		loginLimit:  newLimiter(loginRate, time.Minute),
		userLimit:   newLimiter(30, time.Minute),
		uploadLimit: newLimiter(60, time.Minute),
	}
	r := chi.NewRouter()
	r.Use(withRequestID, withClientIP(cfg.TrustPrivateProxies), withLogging(log), withSecurityHeaders)
	r.Get("/health", s.health)
	r.Route("/internal/v1", s.internalRoutes)
	r.Group(func(r chi.Router) {
		r.Use(withOriginCheck(cfg.PublicOrigin), withAuth(svc), withDemoGuard)
		s.registerAPI(NewAPI(r))
	})
	return r
}

// NewAPI creates the huma API on a router; also used to dump the OpenAPI spec.
func NewAPI(r chi.Router) huma.API {
	hc := huma.DefaultConfig("KanzleiPilot API", Version)
	hc.Info.Description = "REST-API für KanzleiPilot: Belegverarbeitung, Prüfung, DATEV-Export, Fristen, Bescheidprüfung und Mandantenportal. " +
		"Authentifizierung per httpOnly-Cookie. Fehler als RFC 9457 Problem mit stabilem Feld `code`."
	hc.OpenAPIPath = "/api/openapi"
	hc.DocsPath = "/api/docs"
	hc.SchemasPath = "/api/schemas"
	hc.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"cookie": {Type: "apiKey", In: "cookie", Name: accessCookie},
	}
	return humachi.New(r, hc)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	status, code := "ok", http.StatusOK
	if err := s.svc.Store.Pool.Ping(ctx); err != nil {
		status, code = "db_unavailable", http.StatusServiceUnavailable
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = jsonEncode(w, map[string]string{"status": status, "version": Version})
}

func (s *Server) registerAPI(api huma.API) {
	s.registerAuth(api)
	s.registerFirm(api)
	s.registerClients(api)
	s.registerDocuments(api)
	s.registerBookings(api)
	s.registerWork(api)
	s.registerCorrespondence(api)
	s.registerAssistant(api)
	s.registerFees(api)
	s.registerInsights(api)
	s.registerPortal(api)
}

// ───── small helpers shared by all handlers ─────

var secured = []map[string][]string{{"cookie": {}}}

func op(method, path, id, summary, tag string) huma.Operation {
	o := huma.Operation{OperationID: id, Method: method, Path: "/api/v1" + path, Summary: summary, Tags: []string{tag}, Security: secured}
	switch method {
	case http.MethodPost:
		o.DefaultStatus = http.StatusOK
	case http.MethodDelete:
		o.DefaultStatus = http.StatusNoContent
	}
	return o
}

func created(o huma.Operation) huma.Operation   { o.DefaultStatus = http.StatusCreated; return o }
func noContent(o huma.Operation) huma.Operation { o.DefaultStatus = http.StatusNoContent; return o }
func public(o huma.Operation) huma.Operation    { o.Security = nil; return o }

type Out[T any] struct{ Body T }

func ok[T any](v T) (*Out[T], error) { return &Out[T]{Body: v}, nil }

func wrap[T any](ctx context.Context, v T, err error) (*Out[T], error) {
	if err != nil {
		return nil, fail(ctx, err)
	}
	return ok(v)
}

func done(ctx context.Context, err error) (*struct{}, error) {
	if err != nil {
		return nil, fail(ctx, err)
	}
	return nil, nil
}

type IDPath struct {
	ID uuid.UUID `path:"id" doc:"ID (UUID)"`
}

type ClientPath struct {
	ClientID uuid.UUID `path:"client_id" doc:"Mandanten-ID"`
}

type PageQuery struct {
	Page    int `query:"page" minimum:"1" maximum:"10000" default:"1"`
	PerPage int `query:"per_page" minimum:"1" maximum:"100" default:"25"`
}

func (q PageQuery) req() service.PageReq { return service.NewPageReq(q.Page, q.PerPage) }

func optUUID(field, v string) (*uuid.UUID, error) {
	if v == "" {
		return nil, nil
	}
	id, err := uuid.Parse(v)
	if err != nil {
		return nil, newProblem(422, "validation_failed", "Ungültige ID.", &huma.ErrorDetail{Location: "query." + field, Message: "Ungültige ID", Value: v})
	}
	return &id, nil
}

func optDate(field, v string) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", v)
	if err != nil {
		return nil, newProblem(422, "validation_failed", "Ungültiges Datum (JJJJ-MM-TT).", &huma.ErrorDetail{Location: "query." + field, Message: "Ungültiges Datum", Value: v})
	}
	return &t, nil
}

func optBool(v string) *bool {
	switch v {
	case "true", "1":
		b := true
		return &b
	case "false", "0":
		b := false
		return &b
	}
	return nil
}

// FileOut is a binary download. Files are sandboxed: even an inline PDF or
// image cannot run script in the API origin.
type FileOut struct {
	ContentType string `header:"Content-Type"`
	Disposition string `header:"Content-Disposition"`
	CSP         string `header:"Content-Security-Policy"`
	Body        []byte
}

func fileOut(data []byte, name, contentType string, inline bool) *FileOut {
	kind := "attachment"
	if inline {
		kind = "inline"
	}
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == '"' || r == '\\' || r == '/' {
			return '_'
		}
		return r
	}, name)
	disp := mime.FormatMediaType(kind, map[string]string{"filename": name})
	if disp == "" {
		disp = kind
	}
	return &FileOut{ContentType: contentType, Disposition: disp, CSP: "default-src 'none'; style-src 'unsafe-inline'; sandbox", Body: data}
}

// handle registers an authenticated JSON endpoint.
func handle[I, O any](api huma.API, o huma.Operation, f func(ctx context.Context, p access.Principal, in *I) (O, error)) {
	huma.Register(api, o, func(ctx context.Context, in *I) (*Out[O], error) {
		p, err := auth(ctx)
		if err != nil {
			return nil, err
		}
		v, err := f(ctx, p, in)
		return wrap(ctx, v, err)
	})
}

// handleNC registers an authenticated endpoint that answers 204.
func handleNC[I any](api huma.API, o huma.Operation, f func(ctx context.Context, p access.Principal, in *I) error) {
	o.DefaultStatus = http.StatusNoContent
	huma.Register(api, o, func(ctx context.Context, in *I) (*struct{}, error) {
		p, err := auth(ctx)
		if err != nil {
			return nil, err
		}
		return done(ctx, f(ctx, p, in))
	})
}

// handleFile registers an authenticated binary download.
func handleFile[I any](api huma.API, o huma.Operation, f func(ctx context.Context, p access.Principal, in *I) (*FileOut, error)) {
	o.Responses = map[string]*huma.Response{"200": {Description: "Datei", Content: map[string]*huma.MediaType{"application/octet-stream": {}}}}
	huma.Register(api, o, func(ctx context.Context, in *I) (*FileOut, error) {
		p, err := auth(ctx)
		if err != nil {
			return nil, err
		}
		out, err := f(ctx, p, in)
		if err != nil {
			return nil, fail(ctx, err)
		}
		return out, nil
	})
}

const (
	GET    = http.MethodGet
	POST   = http.MethodPost
	PUT    = http.MethodPut
	PATCH  = http.MethodPatch
	DELETE = http.MethodDelete
)

// Register adds every public operation to api without a backing service; it is
// used to print the OpenAPI document.
func Register(api huma.API) {
	(&Server{cfg: &config.Config{}, loginLimit: newLimiter(1, time.Minute), userLimit: newLimiter(1, time.Minute), uploadLimit: newLimiter(1, time.Minute)}).registerAPI(api)
}
