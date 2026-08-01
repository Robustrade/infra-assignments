package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"config-service/internal/domain"
	"config-service/internal/repository"
	"config-service/internal/service"
)

// Handler wires HTTP routes to the service. It just parses requests and
// writes responses — no business logic lives here.
type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /ping", h.ping)
	mux.HandleFunc("GET /readyz", h.readyz)
	mux.HandleFunc("GET /configs/{id}", h.getConfig)
	mux.HandleFunc("POST /configs", h.upsertConfig)
}

// ping is the liveness check: the process is up. It never touches the
// database, so a slow/unavailable Postgres never gets this endpoint killed.
func (h *Handler) ping(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("pong"))
}

// readyz is the readiness check: process up AND database reachable.
// Kubernetes stops sending traffic here (not a restart) if this fails.
func (h *Handler) readyz(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Ready(r.Context()); err != nil {
		log.Printf("readiness check failed: %v", err)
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
		log.Printf("get config %q failed: %v", id, err)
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
		log.Printf("upsert config %q failed: %v", cfg.ID, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(cfg)
}
