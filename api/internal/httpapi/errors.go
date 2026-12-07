package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

// Problem is an RFC 9457 problem document with a stable machine-readable code,
// so the frontend never has to parse German messages.
type Problem struct {
	Type   string              `json:"type,omitempty" default:"about:blank"`
	Title  string              `json:"title"`
	Status int                 `json:"status"`
	Detail string              `json:"detail,omitempty"`
	Code   string              `json:"code" doc:"Stabiler Fehlercode, z. B. validation_failed, demo_read_only"`
	Errors []*huma.ErrorDetail `json:"errors,omitempty"`
}

func (p *Problem) Error() string             { return p.Detail }
func (p *Problem) GetStatus() int            { return p.Status }
func (p *Problem) ContentType(string) string { return "application/problem+json" }

var defaultCodes = map[int]string{
	400: "bad_request", 401: "unauthenticated", 403: "forbidden", 404: "not_found", 405: "method_not_allowed",
	409: "conflict", 413: "too_large", 415: "unsupported_media_type", 422: "validation_failed", 429: "rate_limited",
	500: "internal", 502: "upstream", 503: "unavailable",
}

var titles = map[int]string{
	400: "Ungültige Anfrage", 401: "Nicht angemeldet", 403: "Keine Berechtigung", 404: "Nicht gefunden",
	409: "Konflikt", 413: "Datei zu groß", 415: "Dateityp nicht unterstützt", 422: "Eingaben prüfen", 429: "Zu viele Anfragen",
	500: "Interner Fehler", 503: "Dienst nicht verfügbar",
}

func newProblem(status int, code, detail string, errs ...*huma.ErrorDetail) *Problem {
	if code == "" {
		code = defaultCodes[status]
		if code == "" {
			code = "error"
		}
	}
	t := titles[status]
	if t == "" {
		t = http.StatusText(status)
	}
	return &Problem{Title: t, Status: status, Detail: detail, Code: code, Errors: errs}
}

func init() {
	huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
		details := make([]*huma.ErrorDetail, 0, len(errs))
		for _, e := range errs {
			if d, ok := e.(huma.ErrorDetailer); ok {
				details = append(details, d.ErrorDetail())
			} else if e != nil {
				details = append(details, &huma.ErrorDetail{Message: e.Error()})
			}
		}
		if status == http.StatusUnprocessableEntity && msg == "validation failed" {
			msg = "Bitte prüfen Sie die markierten Eingaben."
		}
		return newProblem(status, "", msg, details...)
	}
}

// fail converts service errors into problems. Unknown errors are logged with
// the request id and answered with a generic message.
func fail(ctx context.Context, err error) error {
	var ve *service.ValidationError
	var ce *service.ConflictError
	var le *service.LimitError
	var pe *Problem
	switch {
	case err == nil:
		return nil
	case errors.As(err, &pe):
		return pe
	case errors.As(err, &ve):
		return newProblem(422, "validation_failed", ve.Message, &huma.ErrorDetail{Location: "body." + ve.Field, Message: ve.Message})
	case errors.As(err, &ce):
		return newProblem(409, "conflict", ce.Message)
	case errors.As(err, &le):
		return newProblem(429, "limit_exceeded", le.Message)
	case errors.Is(err, service.ErrAuth):
		return newProblem(401, "invalid_credentials", "E-Mail oder Passwort ist falsch.")
	case errors.Is(err, service.ErrLocked):
		return newProblem(429, "account_locked", "Zu viele Fehlversuche. Bitte versuchen Sie es in 15 Minuten erneut.")
	case errors.Is(err, service.ErrForbidden):
		return newProblem(403, "forbidden", "Für diese Aktion fehlt Ihnen die Berechtigung.")
	case errors.Is(err, service.ErrNotFound):
		return newProblem(404, "not_found", "Der Eintrag wurde nicht gefunden.")
	case errors.Is(err, context.Canceled):
		return newProblem(499, "cancelled", "Anfrage abgebrochen.")
	}
	slog.ErrorContext(ctx, "unhandled error", "err", err, "request_id", requestID(ctx))
	return newProblem(500, "internal", "Ein unerwarteter Fehler ist aufgetreten. Bitte versuchen Sie es erneut.")
}

// writeProblem is used by plain chi middleware outside huma.
func writeProblem(w http.ResponseWriter, p *Problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	_ = jsonEncode(w, p)
}
