package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"config-service/internal/domain"
	"config-service/internal/observability"
	"config-service/internal/repository"
	"config-service/internal/service"
)

// Handler wires HTTP routes to service calls. It stays thin: parse, delegate,
// translate errors to status codes.
type Handler struct {
	svc     *service.Service
	logger  *slog.Logger
	metrics *observability.Metrics
}

// New creates a Handler backed by the given service, logger, and metrics.
func New(svc *service.Service, logger *slog.Logger, metrics *observability.Metrics) *Handler {
	return &Handler{svc: svc, logger: logger, metrics: metrics}
}

// RegisterRoutes attaches all routes to mux, wrapping request-serving routes
// with metrics instrumentation.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /ping", h.metrics.Middleware("/ping", h.ping))
	mux.HandleFunc("GET /ready", h.metrics.Middleware("/ready", h.ready))
	mux.HandleFunc("GET /configs/{id}", h.metrics.Middleware("/configs/{id}", h.getConfig))
	mux.HandleFunc("POST /configs", h.metrics.Middleware("/configs", h.upsertConfig))
	mux.HandleFunc("GET /metrics", h.metrics.Handler())
}

// ping is the liveness probe: it reports only that the process is serving.
func (h *Handler) ping(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("pong"))
}

// ready is the readiness probe: it reports whether backing dependencies
// (e.g. the database) are reachable, so traffic is only routed to pods that
// can actually serve it.
func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.svc.Ready(ctx); err != nil {
		h.logger.WarnContext(ctx, "readiness check failed", slog.String("error", err.Error()))
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ready"))
}

func (h *Handler) getConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	cfg, err := h.svc.GetConfig(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, errorBody{Error: "config not found", ID: id})
			return
		}
		h.logger.ErrorContext(r.Context(), "get config failed",
			slog.String("id", id), slog.String("error", err.Error()))
		writeJSON(w, http.StatusInternalServerError, errorBody{Error: "internal error"})
		return
	}

	writeJSON(w, http.StatusOK, cfg)
}

func (h *Handler) upsertConfig(w http.ResponseWriter, r *http.Request) {
	var cfg domain.Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid request body: must be JSON"})
		return
	}

	if err := h.svc.UpsertConfig(r.Context(), &cfg); err != nil {
		var verr *domain.ValidationError
		if errors.As(err, &verr) {
			writeJSON(w, http.StatusBadRequest, errorBody{Error: verr.Error()})
			return
		}
		h.logger.ErrorContext(r.Context(), "upsert config failed",
			slog.String("id", cfg.ID), slog.String("error", err.Error()))
		writeJSON(w, http.StatusInternalServerError, errorBody{Error: "internal error"})
		return
	}

	h.logger.InfoContext(r.Context(), "config upserted", slog.String("id", cfg.ID))
	writeJSON(w, http.StatusOK, cfg)
}

type errorBody struct {
	Error string `json:"error"`
	ID    string `json:"id,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
