package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/sisap/bpm-backend/internal/storage"
)

// Repo is the persistence surface used by handlers. Defined here (consumer
// side) to keep the storage package free of HTTP coupling.
type Repo interface {
	ListKeywords(ctx context.Context) ([]storage.Keyword, error)
	AddKeyword(ctx context.Context, value string) (storage.Keyword, error)
	DeleteKeyword(ctx context.Context, id int) error

	ListMatches(ctx context.Context, opts storage.ListMatchesOpts) ([]storage.Match, int, error)
	StreamMatchesCSV(ctx context.Context, w io.Writer) error

	GetStatus(ctx context.Context, active bool) (storage.Status, error)
}

// PollerStatus exposes the live state of the background poller to the /status
// endpoint.
type PollerStatus interface {
	Running() bool
}

// Server wires handlers to a router and middleware stack.
type Server struct {
	repo    Repo
	poller  PollerStatus
	log     *slog.Logger
	origins []string
}

// NewServer builds an HTTP server with routing, CORS, logging, and recovery.
func NewServer(repo Repo, poller PollerStatus, logger *slog.Logger, allowedOrigins []string) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		repo:    repo,
		poller:  poller,
		log:     logger.With("component", "http"),
		origins: allowedOrigins,
	}
}

// Handler returns an http.Handler with all routes and middleware applied.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", s.handleHealth)

	mux.HandleFunc("GET /api/v1/keywords", s.handleListKeywords)
	mux.HandleFunc("POST /api/v1/keywords", s.handleCreateKeyword)
	mux.HandleFunc("DELETE /api/v1/keywords/{id}", s.handleDeleteKeyword)

	mux.HandleFunc("GET /api/v1/matches", s.handleListMatches)
	mux.HandleFunc("GET /api/v1/status", s.handleStatus)
	mux.HandleFunc("GET /api/v1/export.csv", s.handleExportCSV)

	return chain(mux,
		recoverMiddleware(s.log),
		logMiddleware(s.log),
		corsMiddleware(s.origins),
	)
}

// -----------------------------------------------------------------------------
// Handlers
// -----------------------------------------------------------------------------

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleListKeywords(w http.ResponseWriter, r *http.Request) {
	items, err := s.repo.ListKeywords(r.Context())
	if err != nil {
		s.internal(w, "list_keywords", err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

type createKeywordRequest struct {
	Value string `json:"value"`
}

func (s *Server) handleCreateKeyword(w http.ResponseWriter, r *http.Request) {
	var body createKeywordRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	value := strings.TrimSpace(body.Value)
	if value == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "value is required")
		return
	}
	if len(value) > 255 {
		writeError(w, http.StatusBadRequest, "validation_error", "value must be <= 255 characters")
		return
	}

	kw, err := s.repo.AddKeyword(r.Context(), value)
	if err != nil {
		if errors.Is(err, storage.ErrDuplicate) {
			writeError(w, http.StatusConflict, "duplicate", "keyword already exists")
			return
		}
		s.internal(w, "add_keyword", err)
		return
	}
	writeJSON(w, http.StatusCreated, kw)
}

func (s *Server) handleDeleteKeyword(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid id")
		return
	}
	if err := s.repo.DeleteKeyword(r.Context(), id); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "keyword not found")
			return
		}
		s.internal(w, "delete_keyword", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type matchesPage struct {
	Items []storage.Match `json:"items"`
	Total int             `json:"total"`
}

func (s *Server) handleListMatches(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	items, total, err := s.repo.ListMatches(r.Context(), storage.ListMatchesOpts{
		Limit:  limit,
		Offset: offset,
		Query:  q.Get("q"),
	})
	if err != nil {
		s.internal(w, "list_matches", err)
		return
	}
	writeJSON(w, http.StatusOK, matchesPage{Items: items, Total: total})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	status, err := s.repo.GetStatus(r.Context(), s.poller != nil && s.poller.Running())
	if err != nil {
		s.internal(w, "status", err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (s *Server) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="matches.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	if err := s.repo.StreamMatchesCSV(r.Context(), w); err != nil {
		// Headers already sent; log and bail out silently.
		s.log.Error("export csv", "err", err)
	}
}

func (s *Server) internal(w http.ResponseWriter, op string, err error) {
	s.log.Error("handler failed", "op", op, "err", err)
	writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
}
