package handler

import (
	"context"
	"net/http"
	"time"

	"config-service/internal/repository"
)

type HealthHandler struct {
	repo *repository.ConfigRepository
}

func NewHealthHandler(repo *repository.ConfigRepository) *HealthHandler {
	return &HealthHandler{repo: repo}
}

// Ping is the liveness endpoint required by the assignment:
// GET /ping -> "pong"
//
// This intentionally does NOT touch the database. Liveness answers
// "is the process itself alive and able to serve HTTP", not "is
// everything downstream healthy". If /ping depended on the DB, a
// slow or down database would cause Kubernetes to kill and restart
// otherwise-healthy pods, which makes outages worse, not better.
func (h *HealthHandler) Ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("pong"))
}

// Ready is the readiness endpoint: GET /readyz.
// This DOES check the database, because readiness answers
// "can this pod currently serve real traffic". If the DB is
// unreachable, we want Kubernetes to pull the pod out of the
// Service's endpoint list (not restart it — restarting won't fix a
// downed database, it will just cycle pods pointlessly).
func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.repo.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status": "not ready",
			"reason": "database unreachable",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
