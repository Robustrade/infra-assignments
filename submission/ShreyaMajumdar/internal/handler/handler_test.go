package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"config-service/internal/domain"
	"config-service/internal/handler"
	"config-service/internal/metrics"
	"config-service/internal/repository"
	"config-service/internal/service"
)

func newTestMux() *http.ServeMux {
	return newMuxWithRepo(repository.NewInMemory())
}

func newMuxWithRepo(repo repository.Repository) *http.ServeMux {
	svc := service.New(repo)
	h := handler.New(svc, metrics.New(), nil)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	return mux
}

// unhealthyRepo simulates a database that cannot be reached.
type unhealthyRepo struct {
	*repository.InMemory
}

func (unhealthyRepo) Ping(context.Context) error {
	return errors.New("database unreachable")
}

func do(t *testing.T, mux *http.ServeMux, method, path string, body []byte) *httptest.ResponseRecorder {
	t.Helper()

	var req *http.Request
	if body == nil {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, bytes.NewReader(body))
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()

	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	return b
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

func TestReadyWhenStoreReachable(t *testing.T) {
	rec := do(t, newTestMux(), http.MethodGet, "/healthz/ready", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

// The point of a separate readiness endpoint: an unreachable database must
// report 503 so the pod leaves the Service endpoints, while liveness keeps
// passing so the container is not restarted.
func TestReadyWhenStoreUnreachable(t *testing.T) {
	mux := newMuxWithRepo(unhealthyRepo{repository.NewInMemory()})

	rec := do(t, mux, http.MethodGet, "/healthz/ready", nil)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}

	if live := do(t, mux, http.MethodGet, "/ping", nil); live.Code != http.StatusOK {
		t.Fatalf("liveness should stay healthy, got %d", live.Code)
	}
}

func TestUpsertConfig(t *testing.T) {
	cfg := domain.Config{
		ID:       "cfg_1",
		Host:     "localhost",
		Port:     8080,
		AppName:  "test-app",
		LogLevel: "INFO",
	}

	rec := do(t, newTestMux(), http.MethodPost, "/configs", mustJSON(t, cfg))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestGetConfig(t *testing.T) {
	mux := newTestMux()
	cfg := domain.Config{
		ID:       "cfg_2",
		Host:     "db.internal",
		Port:     5432,
		AppName:  "my-app",
		LogLevel: "DEBUG",
	}

	if rec := do(t, mux, http.MethodPost, "/configs", mustJSON(t, cfg)); rec.Code != http.StatusOK {
		t.Fatalf("upsert: expected 200, got %d", rec.Code)
	}

	rec := do(t, mux, http.MethodGet, "/configs/cfg_2", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get: expected 200, got %d", rec.Code)
	}

	var got domain.Config
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if got.ID != cfg.ID {
		t.Fatalf("expected id %q, got %q", cfg.ID, got.ID)
	}

	if got.Host != cfg.Host {
		t.Fatalf("expected host %q, got %q", cfg.Host, got.Host)
	}
}

func TestUpsertOverwritesExisting(t *testing.T) {
	mux := newTestMux()
	cfg := domain.Config{ID: "cfg_3", Host: "old", Port: 1, AppName: "app", LogLevel: "INFO"}

	if rec := do(t, mux, http.MethodPost, "/configs", mustJSON(t, cfg)); rec.Code != http.StatusOK {
		t.Fatalf("first upsert: got %d", rec.Code)
	}

	cfg.Host = "new"
	if rec := do(t, mux, http.MethodPost, "/configs", mustJSON(t, cfg)); rec.Code != http.StatusOK {
		t.Fatalf("second upsert: got %d", rec.Code)
	}

	rec := do(t, mux, http.MethodGet, "/configs/cfg_3", nil)

	var got domain.Config
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if got.Host != "new" {
		t.Fatalf("expected host to be updated, got %q", got.Host)
	}
}

func TestGetConfigNotFound(t *testing.T) {
	rec := do(t, newTestMux(), http.MethodGet, "/configs/does-not-exist", nil)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestUpsertConfigMissingID(t *testing.T) {
	rec := do(t, newTestMux(), http.MethodPost, "/configs", []byte(`{"host":"localhost","port":8080}`))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUpsertConfigInvalidBody(t *testing.T) {
	rec := do(t, newTestMux(), http.MethodPost, "/configs", []byte("not-json"))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUpsertConfigRejectsBadPort(t *testing.T) {
	body := []byte(`{"id":"cfg_bad","host":"h","port":70000,"app_name":"a","log_level":"INFO"}`)

	rec := do(t, newTestMux(), http.MethodPost, "/configs", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUpsertConfigDefaultsLogLevel(t *testing.T) {
	mux := newTestMux()
	body := []byte(`{"id":"cfg_default","host":"h","port":80,"app_name":"a"}`)

	if rec := do(t, mux, http.MethodPost, "/configs", body); rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	rec := do(t, mux, http.MethodGet, "/configs/cfg_default", nil)

	var got domain.Config
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if got.LogLevel != "INFO" {
		t.Fatalf("expected log level to default to INFO, got %q", got.LogLevel)
	}
}

func TestMetricsEndpointCountsRequests(t *testing.T) {
	reg := metrics.New()
	reg.ObserveRequest(http.MethodGet, "/ping", http.StatusOK)

	var buf bytes.Buffer
	reg.Render(&buf)

	if !bytes.Contains(buf.Bytes(), []byte(`http_requests_total{method="GET",route="/ping",status="200"} 1`)) {
		t.Fatalf("expected request counter in output, got:\n%s", buf.String())
	}
}
