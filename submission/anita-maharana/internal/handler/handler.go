package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"config-service/internal/domain"
)

// configService is the subset of behavior the HTTP layer needs, kept as an
// interface so handlers can be tested against a fake without a real DB.
type configService interface {
	GetConfig(ctx context.Context, id string) (*domain.Config, error)
	UpsertConfig(ctx context.Context, cfg *domain.Config) (created bool, err error)
	ReadinessCheck(ctx context.Context) error
}

type Handler struct {
	svc configService
	log *slog.Logger
}

func New(svc configService, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

// Routes wires the handler's endpoints onto a stdlib ServeMux.
func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", h.Ping)
	mux.HandleFunc("GET /healthz/ready", h.Ready)
	mux.HandleFunc("GET /configs/{id}", h.GetConfig)
	mux.HandleFunc("POST /configs", h.UpsertConfig)
	return mux
}

func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("pong"))
}

func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.ReadinessCheck(r.Context()); err != nil {
		h.log.Warn("readiness check failed", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) GetConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id is required"})
		return
	}

	cfg, err := h.svc.GetConfig(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "config not found"})
			return
		}
		h.log.Error("get config failed", "id", id, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	writeJSON(w, http.StatusOK, cfg)
}

func (h *Handler) UpsertConfig(w http.ResponseWriter, r *http.Request) {
	var cfg domain.Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	created, err := h.svc.UpsertConfig(r.Context(), &cfg)
	if err != nil {
		if isValidationError(err) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		h.log.Error("upsert config failed", "id", cfg.ID, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, cfg)
}

func isValidationError(err error) bool {
	switch {
	case errors.Is(err, domain.ErrInvalidID),
		errors.Is(err, domain.ErrInvalidHost),
		errors.Is(err, domain.ErrInvalidPort),
		errors.Is(err, domain.ErrInvalidAppName),
		errors.Is(err, domain.ErrInvalidLogLevel):
		return true
	default:
		return false
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
