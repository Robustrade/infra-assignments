package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/ramandeep-singh/config-service/internal/domain"
	"github.com/ramandeep-singh/config-service/internal/service"
)

// Handler wires HTTP routes to service calls.
type Handler struct {
	svc    *service.Service
	logger *slog.Logger
}

// New creates a Handler backed by the given service and logger.
func New(svc *service.Service, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

// RegisterRoutes attaches all application routes to mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /ping", h.ping)
	mux.HandleFunc("GET /ready", h.ready)
	mux.HandleFunc("GET /configs/{id}", h.logging(h.getConfig))
	mux.HandleFunc("POST /configs", h.logging(h.upsertConfig))
}

// --------------------------------------------------------------------------
// Route handlers
// --------------------------------------------------------------------------

// ping responds to liveness probes. No database call; always fast.
func (h *Handler) ping(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("pong"))
}

// ready responds to readiness probes by checking DB connectivity.
func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Ping(r.Context()); err != nil {
		h.logger.ErrorContext(r.Context(), "readiness check failed", "error", err)
		h.writeError(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

// getConfig handles GET /configs/{id}.
func (h *Handler) getConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	cfg, err := h.svc.GetConfig(r.Context(), id)
	if err != nil {
		switch {
		case service.IsValidation(err):
			h.writeError(w, err.Error(), http.StatusBadRequest)
		case service.IsNotFound(err):
			h.writeError(w, "config not found", http.StatusNotFound)
		default:
			h.logger.ErrorContext(r.Context(), "getConfig: unexpected error", "error", err, "id", id)
			h.writeError(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	h.writeJSON(w, cfg, http.StatusOK)
}

// upsertConfig handles POST /configs.
// Returns 201 Created on insert, 200 OK on update.
func (h *Handler) upsertConfig(w http.ResponseWriter, r *http.Request) {
	var cfg domain.Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		h.writeError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	inserted, err := h.svc.UpsertConfig(r.Context(), &cfg)
	if err != nil {
		if service.IsValidation(err) {
			h.writeError(w, err.Error(), http.StatusBadRequest)
			return
		}
		h.logger.ErrorContext(r.Context(), "upsertConfig: unexpected error", "error", err, "id", cfg.ID)
		h.writeError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	status := http.StatusOK
	if inserted {
		status = http.StatusCreated
	}
	h.writeJSON(w, cfg, status)
}

// --------------------------------------------------------------------------
// Middleware
// --------------------------------------------------------------------------

// logging wraps a handler with structured request/response logging.
func (h *Handler) logging(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next(rw, r)
		h.logger.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rw.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}
}

// --------------------------------------------------------------------------
// Helpers
// --------------------------------------------------------------------------

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

// writeJSON encodes v as JSON and writes it with the given status code.
func (h *Handler) writeJSON(w http.ResponseWriter, v any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		h.logger.Error("writeJSON: encode failed", "error", err)
	}
}

// writeError writes a structured JSON error body.
func (h *Handler) writeError(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
