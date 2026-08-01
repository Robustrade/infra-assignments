package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/example/k8s-config-service/internal/domain"
	"github.com/example/k8s-config-service/internal/handler"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ── Fake service ─────────────────────────────────────────────────────────────

type fakeConfigService struct {
	configs map[string]*domain.Config
}

func newFakeService() *fakeConfigService {
	return &fakeConfigService{configs: make(map[string]*domain.Config)}
}

func (f *fakeConfigService) GetConfig(_ context.Context, id string) (*domain.Config, error) {
	cfg, ok := f.configs[id]
	if !ok {
		return nil, domain.ErrConfigNotFound
	}
	return cfg, nil
}

func (f *fakeConfigService) UpsertConfig(_ context.Context, req *domain.UpsertConfigRequest) (*domain.Config, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	cfg := &domain.Config{
		ID:        req.ID,
		Host:      req.Host,
		Port:      req.Port,
		AppName:   req.AppName,
		LogLevel:  req.LogLevel,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	f.configs[cfg.ID] = cfg
	return cfg, nil
}

// ── Test setup ────────────────────────────────────────────────────────────────

func setupRouter(svc *fakeConfigService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	logger := zap.NewNop()
	h := handler.NewConfigHandler(svc, logger)
	r := gin.New()
	r.GET("/configs/:id", h.GetConfig)
	r.POST("/configs", h.UpsertConfig)
	return r
}

// ── Tests ─────────────────────────────────────────────────────────────────────

func TestGetConfig_NotFound(t *testing.T) {
	r := setupRouter(newFakeService())
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/configs/missing", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestUpsertAndGetConfig(t *testing.T) {
	svc := newFakeService()
	r := setupRouter(svc)

	body := map[string]any{
		"id":       "cfg_1",
		"host":     "localhost",
		"port":     8080,
		"app_name": "test-app",
		"log_level": "INFO",
	}
	b, _ := json.Marshal(body)

	// Upsert
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/configs", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("upsert: expected 200, got %d — body: %s", w.Code, w.Body.String())
	}

	// Get
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest(http.MethodGet, "/configs/cfg_1", nil)
	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("get: expected 200, got %d", w2.Code)
	}

	var cfg domain.Config
	if err := json.Unmarshal(w2.Body.Bytes(), &cfg); err != nil {
		t.Fatal("failed to parse response:", err)
	}
	if cfg.ID != "cfg_1" || cfg.Port != 8080 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestUpsertConfig_BadRequest(t *testing.T) {
	r := setupRouter(newFakeService())

	// Missing required fields
	body := `{"id":"cfg_bad"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/configs", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestUpsertConfig_InvalidLogLevel(t *testing.T) {
	r := setupRouter(newFakeService())

	body := `{"id":"x","host":"h","port":80,"app_name":"a","log_level":"TRACE"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/configs", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid log_level, got %d", w.Code)
	}
}

func TestPing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHealthHandler(nil) // nil pool — Ping doesn't use it
	r := gin.New()
	r.GET("/ping", h.Ping)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if w.Body.String() != "pong" {
		t.Fatalf("expected 'pong', got '%s'", w.Body.String())
	}
}
