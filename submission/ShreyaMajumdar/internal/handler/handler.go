package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"config-service/internal/domain"
	"config-service/internal/metrics"
	"config-service/internal/repository"
	"config-service/internal/service"
)

// readinessTimeout bounds the database check so a hung connection cannot hold
// the probe open until kubelet's own timeout fires.
const readinessTimeout = 2 * time.Second

// Handler wires HTTP routes to service calls.
type Handler struct {
	svc     *service.Service
	metrics *metrics.Registry
	log     *slog.Logger
}

// New creates a Handler backed by the given service.
func New(svc *service.Service, reg *metrics.Registry, log *slog.Logger) *Handler {
	if reg == nil {
		reg = metrics.New()
	}

	if log == nil {
		log = slog.Default()
	}

	return &Handler{svc: svc, metrics: reg, log: log}
}

// RegisterRoutes attaches all routes to mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /ping", h.ping)
	mux.HandleFunc("GET /healthz/ready", h.ready)
	mux.HandleFunc("GET /metrics", h.metricsHandler)
	mux.HandleFunc("GET /configs/{id}", h.getConfig)
	mux.HandleFunc("POST /configs", h.upsertConfig)
}

// ping is the liveness probe: it answers as long as the process is serving.
// It deliberately does not touch the database, so a database outage does not
// get the container restarted.
func (h *Handler) ping(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("pong"))
}

// ready is the readiness probe: it reports whether the service can actually
// serve traffic, which means reaching the store. Returning 503 pulls the pod
// out of the Service endpoints until the database comes back.
func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
	defer cancel()

	if err := h.svc.Health(ctx); err != nil {
		h.metrics.SetDBUp(false)
		h.log.Warn("readiness check failed", "error", err)
		http.Error(w, "not ready", http.StatusServiceUnavailable)

		return
	}

	h.metrics.SetDBUp(true)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ready"))
}

func (h *Handler) metricsHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	h.metrics.Render(w)
}

func (h *Handler) getConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	cfg, err := h.svc.GetConfig(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "config not found", http.StatusNotFound)

			return
		}

		h.log.Error("get config failed", "id", id, "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return
	}

	writeJSON(w, http.StatusOK, cfg)
}

func (h *Handler) upsertConfig(w http.ResponseWriter, r *http.Request) {
	var cfg domain.Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)

		return
	}

	if cfg.ID == "" {
		http.Error(w, "id is required", http.StatusBadRequest)

		return
	}

	if err := h.svc.UpsertConfig(r.Context(), &cfg); err != nil {
		// Validation failures are the caller's problem, not ours.
		if errors.Is(err, domain.ErrValidation) {
			http.Error(w, err.Error(), http.StatusBadRequest)

			return
		}

		h.log.Error("upsert config failed", "id", cfg.ID, "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return
	}

	writeJSON(w, http.StatusOK, &cfg)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
