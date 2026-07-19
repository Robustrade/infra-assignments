package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"config-service/internal/domain"
)

// fakeService is an in-memory stand-in for the service layer so handler
// tests never touch a real database.
type fakeService struct {
	configs  map[string]*domain.Config
	readyErr error
}

func newFakeService() *fakeService {
	return &fakeService{configs: map[string]*domain.Config{}}
}

func (f *fakeService) GetConfig(ctx context.Context, id string) (*domain.Config, error) {
	cfg, ok := f.configs[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cfg, nil
}

func (f *fakeService) UpsertConfig(ctx context.Context, cfg *domain.Config) (bool, error) {
	if err := cfg.Validate(); err != nil {
		return false, err
	}
	_, existed := f.configs[cfg.ID]
	f.configs[cfg.ID] = cfg
	return !existed, nil
}

func (f *fakeService) ReadinessCheck(ctx context.Context) error {
	return f.readyErr
}

func newTestHandler() (*Handler, *fakeService) {
	svc := newFakeService()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(svc, log), svc
}

func TestPing(t *testing.T) {
	h, _ := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "pong" {
		t.Fatalf("expected body 'pong', got %q", rec.Body.String())
	}
}

func TestReady_DatabaseUp(t *testing.T) {
	h, _ := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/healthz/ready", nil)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestReady_DatabaseDown(t *testing.T) {
	h, svc := newTestHandler()
	svc.readyErr = errors.New("connection refused")

	req := httptest.NewRequest(http.MethodGet, "/healthz/ready", nil)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}
}

func TestUpsertThenGet(t *testing.T) {
	h, _ := newTestHandler()

	body, _ := json.Marshal(map[string]any{
		"id": "cfg_1", "host": "localhost", "port": 8080,
		"app_name": "config-service", "log_level": "INFO",
	})

	createReq := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(body))
	createRec := httptest.NewRecorder()
	h.Routes().ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on first create, got %d: %s", createRec.Code, createRec.Body.String())
	}

	getReq := httptest.NewRequest(http.MethodGet, "/configs/cfg_1", nil)
	getRec := httptest.NewRecorder()
	h.Routes().ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on get, got %d", getRec.Code)
	}

	var got domain.Config
	if err := json.Unmarshal(getRec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.Host != "localhost" || got.Port != 8080 {
		t.Fatalf("unexpected config returned: %+v", got)
	}

	// second upsert with same id should update, not create
	updateBody, _ := json.Marshal(map[string]any{
		"id": "cfg_1", "host": "otherhost", "port": 9090,
		"app_name": "config-service", "log_level": "DEBUG",
	})
	updateReq := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(updateBody))
	updateRec := httptest.NewRecorder()
	h.Routes().ServeHTTP(updateRec, updateReq)

	if updateRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on update, got %d", updateRec.Code)
	}
}

func TestGetConfig_NotFound(t *testing.T) {
	h, _ := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/configs/does_not_exist", nil)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestUpsertConfig_ValidationError(t *testing.T) {
	h, _ := newTestHandler()

	body, _ := json.Marshal(map[string]any{
		"id": "cfg_bad", "host": "localhost", "port": 99999,
		"app_name": "config-service", "log_level": "INFO",
	})
	req := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid port, got %d", rec.Code)
	}
}
