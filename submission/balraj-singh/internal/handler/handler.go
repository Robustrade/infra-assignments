// HTTP layer: routing, request decoding, status mapping and response encoding.
// Handlers stay thin — they translate between HTTP and the service, and hold no
// business rules of their own. writeJSON and writeError are the only response
// encoders in the codebase, so every success body and every error body has the
// same shape. Internal failures are logged with their cause and reported to the
// caller generically, so storage details never leak into a response.

package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"config-service/internal/domain"
	"config-service/internal/repository"
	"config-service/internal/service"
)

type Handler struct {
	svc *service.Service
	log *slog.Logger
}

type healthResponse struct {
	Status string `json:"status"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func New(svc *service.Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /ping", h.ping)
	mux.HandleFunc("GET /healthz", h.healthz)
	mux.HandleFunc("GET /configs/{id}", h.getConfig)
	mux.HandleFunc("POST /configs", h.upsertConfig)
}

func (h *Handler) WithLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(recorder, r)

		h.log.Info("request served",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", recorder.status),
			slog.Duration("duration", time.Since(started)),
		)
	})
}

func (w *statusRecorder) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (h *Handler) ping(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("pong"))
}

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.HealthCheck(r.Context()); err != nil {
		h.log.Error("readiness check failed", slog.String("error", err.Error()))
		h.writeJSON(w, http.StatusServiceUnavailable, healthResponse{Status: "unavailable"})

		return
	}

	h.writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (h *Handler) getConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := h.svc.GetConfig(r.Context(), r.PathValue("id"))
	if errors.Is(err, repository.ErrNotFound) {
		h.writeError(w, http.StatusNotFound, "config not found")

		return
	}

	if err != nil {
		h.log.Error("get config failed", slog.String("error", err.Error()))
		h.writeError(w, http.StatusInternalServerError, "internal error")

		return
	}

	h.writeJSON(w, http.StatusOK, cfg)
}

func (h *Handler) upsertConfig(w http.ResponseWriter, r *http.Request) {
	var cfg domain.Config

	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")

		return
	}

	if err := cfg.Validate(); err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if err := h.svc.UpsertConfig(r.Context(), &cfg); err != nil {
		h.log.Error("upsert config failed", slog.String("error", err.Error()))
		h.writeError(w, http.StatusInternalServerError, "internal error")

		return
	}

	h.writeJSON(w, http.StatusOK, cfg)
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.log.Error("write response failed", slog.String("error", err.Error()))
	}
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, errorResponse{Error: message})
}
