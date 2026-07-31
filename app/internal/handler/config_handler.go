package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"config-service/internal/model"
	"config-service/internal/repository"
	"config-service/internal/service"
)

type ConfigHandler struct {
	svc *service.ConfigService
}

func NewConfigHandler(svc *service.ConfigService) *ConfigHandler {
	return &ConfigHandler{svc: svc}
}

// GetConfig handles GET /configs/{id}.
//
// Response shape on success (200):
//   {"id": "...", "host": "...", "port": 8080, "app_name": "...",
//    "log_level": "...", "created_at": "...", "updated_at": "..."}
//
// On missing record: 404 with {"error": "config not found"}.
// On missing id in path: 400.
func (h *ConfigHandler) GetConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "id path parameter is required")
		return
	}

	cfg, err := h.svc.GetConfig(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "config not found")
			return
		}
		log.Printf("error fetching config %s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, cfg)
}

// UpsertConfig handles POST /configs.
//
// Request body must include id, host, port, app_name, log_level.
// Behavior: if a record with the same id exists, it is fully
// overwritten (last write wins on the fields we own); otherwise a
// new record is created. Returns the stored record with timestamps.
//
// 201 on create semantics aren't distinguished from update — we
// return 200 with the resulting record either way, since the
// operation is explicitly an upsert and the caller already knows
// the intent.
func (h *ConfigHandler) UpsertConfig(w http.ResponseWriter, r *http.Request) {
	var in model.Config
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	out, err := h.svc.UpsertConfig(r.Context(), &in)
	if err != nil {
		var verr *service.ValidationError
		if errors.As(err, &verr) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"errors": verr.Errors})
			return
		}
		log.Printf("error upserting config %s: %v", in.ID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, out)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
