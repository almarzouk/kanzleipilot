// Package service implements the use cases. Every method receives the caller's
// Principal and enforces capabilities and client scope before touching data.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/aiclient"
	"github.com/almarzouk/kanzleipilot/api/internal/auth"
	"github.com/almarzouk/kanzleipilot/api/internal/config"
	"github.com/almarzouk/kanzleipilot/api/internal/db"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/storage"
)

type Service struct {
	Store  *db.Store
	Files  *storage.Local
	AI     *aiclient.Client
	Cfg    *config.Config
	Log    *slog.Logger
	Tokens *auth.Issuer
	Now    func() time.Time
}

func New(store *db.Store, files *storage.Local, ai *aiclient.Client, cfg *config.Config, log *slog.Logger) *Service {
	return &Service{Store: store, Files: files, AI: ai, Cfg: cfg, Log: log, Tokens: auth.NewIssuer(cfg.JWTSecret, cfg.AccessTTL), Now: time.Now}
}

// ───── Errors ─────

// ValidationError carries field-level messages that become a 422 problem.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

func invalid(field, msg string) error { return &ValidationError{Field: field, Message: msg} }

// ConflictError becomes a 409 problem.
type ConflictError struct{ Message string }

func (e *ConflictError) Error() string { return e.Message }

func conflict(format string, args ...any) error {
	return &ConflictError{Message: fmt.Sprintf(format, args...)}
}

// LimitError becomes a 429 problem (daily upload limit, LLM budget).
type LimitError struct{ Message string }

func (e *LimitError) Error() string { return e.Message }

var (
	ErrForbidden = access.ErrForbidden
	ErrNotFound  = access.ErrNotFound
	ErrAuth      = errors.New("authentication failed")
	ErrLocked    = errors.New("account temporarily locked")
)

// notFound maps "no rows" to ErrNotFound and passes other errors through.
func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// isUniqueViolation reports a unique constraint error.
func isUniqueViolation(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

// ───── Helpers ─────

type checker struct{ q *sqlc.Queries }

func (c checker) IsAssigned(ctx context.Context, clientID, userID uuid.UUID) (bool, error) {
	return c.q.IsAssigned(ctx, sqlc.IsAssignedParams{ClientID: clientID, UserID: userID})
}

func (c checker) ClientFirm(ctx context.Context, clientID uuid.UUID) (uuid.UUID, error) {
	return c.q.GetClientFirm(ctx, clientID)
}

// clientScope verifies capability and client visibility in one step.
func (s *Service) clientScope(ctx context.Context, p access.Principal, clientID uuid.UUID, caps ...access.Capability) error {
	if err := p.Require(caps...); err != nil {
		return err
	}
	return access.CheckClient(ctx, checker{s.Store.Queries}, p, clientID)
}

// optionalClient validates an optional client filter for list endpoints.
func (s *Service) optionalClient(ctx context.Context, p access.Principal, clientID *uuid.UUID) error {
	if clientID == nil {
		return nil
	}
	return access.CheckClient(ctx, checker{s.Store.Queries}, p, *clientID)
}

// audit records a business event. Failures are logged, never returned, so the
// audit trail cannot block the user; the insert normally runs in the same tx.
func (s *Service) audit(ctx context.Context, q *sqlc.Queries, p access.Principal, action, entity string, id any, clientID *uuid.UUID, details map[string]any) {
	if q == nil {
		q = s.Store.Queries
	}
	b, _ := json.Marshal(details)
	if details == nil {
		b = []byte("{}")
	}
	firm := p.FirmID
	actor := p.UserID
	err := q.InsertAuditEvent(ctx, sqlc.InsertAuditEventParams{
		FirmID: &firm, ActorID: &actor, Action: action, EntityType: entity, EntityID: fmt.Sprint(id),
		ClientID: clientID, Details: b, Ip: ipFrom(ctx),
	})
	if err != nil {
		s.Log.ErrorContext(ctx, "audit insert failed", "action", action, "err", err)
	}
}

func (s *Service) notify(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, kind, title, body, link string) {
	if q == nil {
		q = s.Store.Queries
	}
	if err := q.InsertNotification(ctx, sqlc.InsertNotificationParams{UserID: userID, Kind: kind, Title: title, Body: body, Link: link}); err != nil {
		s.Log.ErrorContext(ctx, "notification insert failed", "err", err)
	}
}

// notifyClientUsers informs every portal login of a client.
func (s *Service) notifyClientUsers(ctx context.Context, q *sqlc.Queries, clientID uuid.UUID, kind, title, body, link string) {
	if q == nil {
		q = s.Store.Queries
	}
	users, err := q.ListClientUsers(ctx, clientID)
	if err != nil {
		return
	}
	for _, u := range users {
		s.notify(ctx, q, u.ID, kind, title, body, link)
	}
}

// notifyAssignees informs the staff assigned to a client.
func (s *Service) notifyAssignees(ctx context.Context, q *sqlc.Queries, clientID uuid.UUID, kind, title, body, link string) {
	if q == nil {
		q = s.Store.Queries
	}
	rows, err := q.ListAssignmentsForClient(ctx, clientID)
	if err != nil {
		return
	}
	for _, r := range rows {
		s.notify(ctx, q, r.UserID, kind, title, body, link)
	}
}

type ctxKey int

const ipKey ctxKey = iota

// WithIP stores the client IP for audit records.
func WithIP(ctx context.Context, ip string) context.Context { return context.WithValue(ctx, ipKey, ip) }

func ipFrom(ctx context.Context) string {
	if v, ok := ctx.Value(ipKey).(string); ok {
		return v
	}
	return ""
}

// Page is a generic paginated result.
type Page[T any] struct {
	Items   []T   `json:"items"`
	Total   int64 `json:"total"`
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
}

// MaxPage keeps OFFSET well inside int32.
const MaxPage = 10000

// PageReq is a validated page request.
type PageReq struct{ Page, PerPage int }

// Limit and Offset are bounded by NewPageReq (≤100 and ≤ 999,900).
func (r PageReq) Limit() int32  { return int32(r.PerPage) }                //nolint:gosec // bounded
func (r PageReq) Offset() int32 { return int32((r.Page - 1) * r.PerPage) } //nolint:gosec // bounded

func NewPageReq(page, perPage int) PageReq {
	if page < 1 {
		page = 1
	}
	if page > MaxPage {
		page = MaxPage
	}
	if perPage < 1 || perPage > 100 {
		perPage = 25
	}
	return PageReq{Page: page, PerPage: perPage}
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func (s *Service) today() time.Time { return dateOnly(s.Now().In(s.Cfg.Location)) }
