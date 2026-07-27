package handler_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"config-service/internal/domain"
	"config-service/internal/handler"
	"config-service/internal/observability"
	"config-service/internal/repository"
	"config-service/internal/service"
)

func newTestMux() *http.ServeMux {
	repo := repository.NewInMemory()
	svc := service.New(repo)
	logger := observability.NewLogger("ERROR")
	metrics := observability.NewMetrics("config-service", "test")
	h := handler.New(svc, logger, metrics)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	return mux
}

func do(t *testing.T, mux *http.ServeMux, method, target string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req := httptest.NewRequest(method, target, r)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestPing(t *testing.T) {
	rec := do(t, newTestMux(), http.MethodGet, "/ping", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "pong" {
		t.Fatalf("expected body pong, got %q", rec.Body.String())
	}
}

func TestReadyWithInMemoryIsAlwaysReady(t *testing.T) {
	rec := do(t, newTestMux(), http.MethodGet, "/ready", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestUpsertAndGetRoundTrip(t *testing.T) {
	mux := newTestMux()

	cfg := domain.Config{ID: "cfg_2", Host: "db.internal", Port: 5432, AppName: "my-app", LogLevel: "DEBUG"}
	body, _ := json.Marshal(cfg)

	if rec := do(t, mux, http.MethodPost, "/configs", body); rec.Code != http.StatusOK {
		t.Fatalf("upsert: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	rec := do(t, mux, http.MethodGet, "/configs/cfg_2", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get: expected 200, got %d", rec.Code)
	}

	var got domain.Config
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.ID != cfg.ID || got.Host != cfg.Host || got.Port != cfg.Port {
		t.Fatalf("round-trip mismatch: got %+v want %+v", got, cfg)
	}
}

func TestGetConfigNotFound(t *testing.T) {
	rec := do(t, newTestMux(), http.MethodGet, "/configs/does-not-exist", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestUpsertValidation(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"missing id", `{"host":"localhost","port":8080,"app_name":"a","log_level":"INFO"}`},
		{"empty host", `{"id":"c","host":"","port":8080,"app_name":"a","log_level":"INFO"}`},
		{"port too high", `{"id":"c","host":"h","port":70000,"app_name":"a","log_level":"INFO"}`},
		{"port zero", `{"id":"c","host":"h","port":0,"app_name":"a","log_level":"INFO"}`},
		{"missing app_name", `{"id":"c","host":"h","port":8080,"log_level":"INFO"}`},
		{"bad log level", `{"id":"c","host":"h","port":8080,"app_name":"a","log_level":"TRACE"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, newTestMux(), http.MethodPost, "/configs", []byte(tc.body))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestUpsertInvalidJSON(t *testing.T) {
	rec := do(t, newTestMux(), http.MethodPost, "/configs", []byte("not-json"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestLogLevelNormalisedToUpper(t *testing.T) {
	mux := newTestMux()
	body := []byte(`{"id":"cfg_lc","host":"h","port":8080,"app_name":"a","log_level":"info"}`)
	if rec := do(t, mux, http.MethodPost, "/configs", body); rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	rec := do(t, mux, http.MethodGet, "/configs/cfg_lc", nil)
	var got domain.Config
	_ = json.NewDecoder(rec.Body).Decode(&got)
	if got.LogLevel != "INFO" {
		t.Fatalf("expected normalised INFO, got %q", got.LogLevel)
	}
}

func TestMetricsEndpointExposesCounters(t *testing.T) {
	mux := newTestMux()
	_ = do(t, mux, http.MethodGet, "/ping", nil)

	rec := do(t, mux, http.MethodGet, "/metrics", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "config_service_http_requests_total") {
		t.Fatalf("metrics output missing request counter:\n%s", rec.Body.String())
	}
}
