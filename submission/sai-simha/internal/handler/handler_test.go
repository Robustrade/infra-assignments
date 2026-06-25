package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"config-service/internal/domain"
	"config-service/internal/handler"
	"config-service/internal/repository"
	"config-service/internal/service"
)

type mockRepo struct {
	configs   map[string]*domain.Config
	upsertErr error
}

func newMockRepo() *mockRepo {
	return &mockRepo{configs: make(map[string]*domain.Config)}
}

func (m *mockRepo) Get(_ context.Context, id string) (*domain.Config, error) {
	cfg, ok := m.configs[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return cfg, nil
}

func (m *mockRepo) Upsert(_ context.Context, cfg *domain.Config) (*domain.Config, error) {
	if m.upsertErr != nil {
		return nil, m.upsertErr
	}
	m.configs[cfg.ID] = cfg
	return cfg, nil
}

func (m *mockRepo) Ping(_ context.Context) error {
	return nil
}

func setupHandler() (*handler.Handler, *http.ServeMux) {
	repo := newMockRepo()
	svc := service.New(repo)
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	h := handler.New(svc, logger)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	return h, mux
}

func TestPing(t *testing.T) {
	_, mux := setupHandler()

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
	if rec.Body.String() != "pong" {
		t.Errorf("expected body 'pong', got %q", rec.Body.String())
	}
}

func TestGetConfig_NotFound(t *testing.T) {
	_, mux := setupHandler()

	req := httptest.NewRequest(http.MethodGet, "/configs/nonexistent", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func TestUpsertAndGetConfig(t *testing.T) {
	_, mux := setupHandler()

	body := map[string]any{
		"id":        "cfg_1",
		"host":      "localhost",
		"port":      8080,
		"app_name":  "config-service",
		"log_level": "INFO",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("POST expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/configs/cfg_1", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET expected 200, got %d", rec.Code)
	}

	var cfg domain.Config
	if err := json.NewDecoder(rec.Body).Decode(&cfg); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if cfg.ID != "cfg_1" {
		t.Errorf("expected id cfg_1, got %s", cfg.ID)
	}
	if cfg.Host != "localhost" {
		t.Errorf("expected host localhost, got %s", cfg.Host)
	}
}

func TestUpsertConfig_InvalidBody(t *testing.T) {
	_, mux := setupHandler()

	req := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader([]byte("invalid")))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestUpsertConfig_MissingFields(t *testing.T) {
	_, mux := setupHandler()

	body := map[string]any{"id": "cfg_1"}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestUpsertConfig_DatabaseError(t *testing.T) {
	repo := newMockRepo()
	repo.upsertErr = fmt.Errorf("connection refused")
	svc := service.New(repo)
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	h := handler.New(svc, logger)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	body := map[string]any{
		"id":        "cfg_1",
		"host":      "localhost",
		"port":      8080,
		"app_name":  "test-app",
		"log_level": "INFO",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500 for db error, got %d", rec.Code)
	}

	var resp map[string]string
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["error"] != "internal server error" {
		t.Errorf("expected generic error message, got %q", resp["error"])
	}
}
