package handler_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ramandeep-singh/config-service/internal/domain"
	"github.com/ramandeep-singh/config-service/internal/handler"
	"github.com/ramandeep-singh/config-service/internal/repository"
	"github.com/ramandeep-singh/config-service/internal/service"
)

func newTestMux() *http.ServeMux {
	repo := repository.NewInMemory()
	svc := service.New(repo)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := handler.New(svc, logger)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	return mux
}

// --------------------------------------------------------------------------
// /ping
// --------------------------------------------------------------------------

func TestPing(t *testing.T) {
	mux := newTestMux()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "pong" {
		t.Fatalf("expected body pong, got %q", rec.Body.String())
	}
}

// --------------------------------------------------------------------------
// /ready
// --------------------------------------------------------------------------

func TestReady(t *testing.T) {
	mux := newTestMux()
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

// --------------------------------------------------------------------------
// POST /configs
// --------------------------------------------------------------------------

func TestUpsertConfig_Insert(t *testing.T) {
	mux := newTestMux()

	cfg := domain.Config{ID: "cfg_1", Host: "localhost", Port: 8080, AppName: "svc", LogLevel: "INFO"}
	body, _ := json.Marshal(cfg)
	req := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on insert, got %d: %s", rec.Code, rec.Body.String())
	}

	var got domain.Config
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID != cfg.ID {
		t.Fatalf("id: want %q, got %q", cfg.ID, got.ID)
	}
}

func TestUpsertConfig_Update(t *testing.T) {
	mux := newTestMux()

	seed := domain.Config{ID: "cfg_u", Host: "a", Port: 80, AppName: "x", LogLevel: "INFO"}
	body, _ := json.Marshal(seed)
	req := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(body))
	mux.ServeHTTP(httptest.NewRecorder(), req)

	seed.Host = "b"
	body, _ = json.Marshal(seed)
	req = httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on update, got %d", rec.Code)
	}
}

func TestUpsertConfig_MissingID(t *testing.T) {
	mux := newTestMux()
	body := []byte(`{"host":"h","port":80,"app_name":"a","log_level":"INFO"}`)
	req := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUpsertConfig_InvalidJSON(t *testing.T) {
	mux := newTestMux()
	req := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader([]byte("not-json")))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUpsertConfig_InvalidPort(t *testing.T) {
	mux := newTestMux()
	body := []byte(`{"id":"x","host":"h","port":99999,"app_name":"a","log_level":"INFO"}`)
	req := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUpsertConfig_InvalidLogLevel(t *testing.T) {
	mux := newTestMux()
	body := []byte(`{"id":"x","host":"h","port":80,"app_name":"a","log_level":"VERBOSE"}`)
	req := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// --------------------------------------------------------------------------
// GET /configs/{id}
// --------------------------------------------------------------------------

func TestGetConfig_Found(t *testing.T) {
	mux := newTestMux()

	// seed
	cfg := domain.Config{ID: "cfg_g", Host: "db.internal", Port: 5432, AppName: "myapp", LogLevel: "DEBUG"}
	body, _ := json.Marshal(cfg)
	req := httptest.NewRequest(http.MethodPost, "/configs", bytes.NewReader(body))
	mux.ServeHTTP(httptest.NewRecorder(), req)

	// retrieve
	req = httptest.NewRequest(http.MethodGet, "/configs/cfg_g", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var got domain.Config
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Host != cfg.Host {
		t.Fatalf("host: want %q, got %q", cfg.Host, got.Host)
	}
}

func TestGetConfig_NotFound(t *testing.T) {
	mux := newTestMux()
	req := httptest.NewRequest(http.MethodGet, "/configs/does-not-exist", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestGetConfig_ErrorBodyIsJSON(t *testing.T) {
	mux := newTestMux()
	req := httptest.NewRequest(http.MethodGet, "/configs/missing", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("error body is not JSON: %v", err)
	}
	if _, ok := body["error"]; !ok {
		t.Fatal("error body missing 'error' key")
	}
}
