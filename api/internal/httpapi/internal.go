package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

// internalRoutes serve the AI worker only. They are not part of the public
// OpenAPI document; the reverse proxy never forwards /internal.
func (s *Server) internalRoutes(r chi.Router) {
	r.Use(s.requireInternalToken)
	r.Post("/jobs/claim", s.claimJob)
	r.Get("/jobs/{id}", s.jobInfo)
	r.Get("/jobs/{id}/file", s.jobFile)
	r.Post("/jobs/{id}/result", s.jobResult)
	r.Post("/jobs/{id}/fail", s.jobFail)
}

func (s *Server) requireInternalToken(next http.Handler) http.Handler {
	want := []byte("Bearer " + s.cfg.InternalToken)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := []byte(r.Header.Get("Authorization"))
		if s.cfg.InternalToken == "" || subtle.ConstantTimeCompare(got, want) != 1 {
			writeProblem(w, newProblem(401, "unauthenticated", "Ungültiges internes Token."))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) writeInternalErr(w http.ResponseWriter, r *http.Request, err error) {
	var pr *Problem
	if errors.As(fail(r.Context(), err), &pr) {
		writeProblem(w, pr)
		return
	}
	writeProblem(w, newProblem(500, "internal", "Fehler"))
}

func jobID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeProblem(w, newProblem(404, "not_found", "Job nicht gefunden."))
		return id, false
	}
	return id, true
}

func (s *Server) claimJob(w http.ResponseWriter, r *http.Request) {
	worker := strings.TrimSpace(r.URL.Query().Get("worker"))
	job, err := s.svc.ClaimJob(r.Context(), worker)
	if err != nil {
		s.writeInternalErr(w, r, err)
		return
	}
	if job == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = jsonEncode(w, job)
}

func (s *Server) jobInfo(w http.ResponseWriter, r *http.Request) {
	id, ok := jobID(w, r)
	if !ok {
		return
	}
	info, err := s.svc.JobInfo(r.Context(), id)
	if err != nil {
		s.writeInternalErr(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = jsonEncode(w, info)
}

func (s *Server) jobFile(w http.ResponseWriter, r *http.Request) {
	id, ok := jobID(w, r)
	if !ok {
		return
	}
	info, read, err := s.svc.OpenJobFile(r.Context(), id)
	if err != nil {
		s.writeInternalErr(w, r, err)
		return
	}
	b, err := read()
	if err != nil {
		s.writeInternalErr(w, r, err)
		return
	}
	w.Header().Set("Content-Type", info.MimeType)
	_, _ = w.Write(b)
}

func (s *Server) jobResult(w http.ResponseWriter, r *http.Request) {
	id, ok := jobID(w, r)
	if !ok {
		return
	}
	var res service.JobResult
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 20<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&res); err != nil {
		writeProblem(w, newProblem(400, "bad_request", "Ungültiges Ergebnis: "+err.Error()))
		return
	}
	if err := s.svc.IngestJobResult(r.Context(), id, res); err != nil {
		s.writeInternalErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) jobFail(w http.ResponseWriter, r *http.Request) {
	id, ok := jobID(w, r)
	if !ok {
		return
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
		writeProblem(w, newProblem(400, "bad_request", "Ungültige Anfrage."))
		return
	}
	if err := s.svc.FailJob(r.Context(), id, body.Error); err != nil {
		s.writeInternalErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
