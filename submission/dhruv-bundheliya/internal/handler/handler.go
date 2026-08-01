package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"config-service/internal/domain"
	"config-service/internal/repository"
	"config-service/internal/service"
)

// Handler wires HTTP routes to service calls. It stays thin: parse the
// request, delegate to the service, translate the result into a response.
type Handler struct {
	svc *service.Service
	log *slog.Logger
}

// New creates a Handler backed by the given service.
func New(svc *service.Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

// RegisterRoutes attaches all routes to mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /ping", h.ping)
	mux.HandleFunc("GET /readyz", h.readyz)
	mux.HandleFunc("GET /configs/{id}", h.getConfig)
	mux.HandleFunc("POST /configs", h.upsertConfig)
}

// ping is the liveness endpoint: it reports the process is up and serving
// requests, with no dependency checks. Kubernetes uses it to decide
// whether to restart the container.
func (h *Handler) ping(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("pong"))
}

// readyz is the readiness endpoint: it additionally checks the database is
// reachable. Kubernetes uses it to decide whether to route traffic to the
// pod, so a database outage removes the pod from the Service's endpoints
// without killing and restarting it.
func (h *Handler) readyz(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Ready(r.Context()); err != nil {
		h.log.Warn("readiness check failed", "error", err)
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ready"))
}

func (h *Handler) getConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	cfg, err := h.svc.GetConfig(r.Context(), id)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		http.Error(w, "config not found", http.StatusNotFound)
		return
	case err != nil:
		h.log.Error("get config failed", "id", id, "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cfg)
}

func (h *Handler) upsertConfig(w http.ResponseWriter, r *http.Request) {
	var cfg domain.Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err := h.svc.UpsertConfig(r.Context(), &cfg)
	switch {
	case errors.Is(err, domain.ErrValidation):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case err != nil:
		h.log.Error("upsert config failed", "id", cfg.ID, "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(cfg)
}
