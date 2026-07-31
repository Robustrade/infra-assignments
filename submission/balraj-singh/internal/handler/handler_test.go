// Endpoint behaviour tests for the HTTP layer, run against the in-memory
// repository so the suite is hermetic: no database, no network, no sleeps, and
// therefore safe under -race in CI. It covers the liveness and readiness
// endpoints, the create-then-read round trip that proves the wiring, and the
// error mapping for missing records, rejected fields and malformed bodies.
// Postgres behaviour is not covered here by design — it is validated end to end
// by scripts/smoke.sh against the deployed stack.

package handler_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"config-service/internal/domain"
	"config-service/internal/handler"
	"config-service/internal/repository"
	"config-service/internal/service"
)

func newTestRouter() http.Handler {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	h := handler.New(service.New(repository.NewMemory()), log)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	return mux
}

func do(t *testing.T, router http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	return rec
}

func TestPing(t *testing.T) {
	rec := do(t, newTestRouter(), http.MethodGet, "/ping", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if got := rec.Body.String(); got != "pong" {
		t.Fatalf("body = %q, want %q", got, "pong")
	}
}

func TestHealthz(t *testing.T) {
	rec := do(t, newTestRouter(), http.MethodGet, "/healthz", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	if body["status"] != "ok" {
		t.Fatalf("status field = %q, want %q", body["status"], "ok")
	}
}

func TestUpsertAndGetRoundTrip(t *testing.T) {
	router := newTestRouter()
	payload := `{"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}`

	created := do(t, router, http.MethodPost, "/configs", payload)
	if created.Code != http.StatusOK {
		t.Fatalf("upsert status = %d, want %d", created.Code, http.StatusOK)
	}

	fetched := do(t, router, http.MethodGet, "/configs/cfg_1", "")
	if fetched.Code != http.StatusOK {
		t.Fatalf("get status = %d, want %d", fetched.Code, http.StatusOK)
	}

	var got domain.Config
	if err := json.Unmarshal(fetched.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	want := domain.Config{ID: "cfg_1", Host: "localhost", Port: 8080, AppName: "config-service", LogLevel: "INFO"}
	if got != want {
		t.Fatalf("record = %+v, want %+v", got, want)
	}
}

func TestUpsertOverwritesExistingRecord(t *testing.T) {
	router := newTestRouter()
	first := `{"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}`
	second := `{"id":"cfg_1","host":"db.internal","port":9090,"app_name":"config-service","log_level":"debug"}`

	do(t, router, http.MethodPost, "/configs", first)
	do(t, router, http.MethodPost, "/configs", second)

	var got domain.Config
	if err := json.Unmarshal(do(t, router, http.MethodGet, "/configs/cfg_1", "").Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	want := domain.Config{ID: "cfg_1", Host: "db.internal", Port: 9090, AppName: "config-service", LogLevel: "DEBUG"}
	if got != want {
		t.Fatalf("record = %+v, want %+v", got, want)
	}
}

func TestGetNotFound(t *testing.T) {
	rec := do(t, newTestRouter(), http.MethodGet, "/configs/missing", "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestUpsertValidation(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"missing id", `{"host":"localhost","port":8080,"app_name":"svc","log_level":"INFO"}`},
		{"missing host", `{"id":"cfg_1","port":8080,"app_name":"svc","log_level":"INFO"}`},
		{"missing app_name", `{"id":"cfg_1","host":"localhost","port":8080,"log_level":"INFO"}`},
		{"port zero", `{"id":"cfg_1","host":"localhost","port":0,"app_name":"svc","log_level":"INFO"}`},
		{"port above range", `{"id":"cfg_1","host":"localhost","port":70000,"app_name":"svc","log_level":"INFO"}`},
		{"unknown log level", `{"id":"cfg_1","host":"localhost","port":8080,"app_name":"svc","log_level":"TRACE"}`},
	}

	router := newTestRouter()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, router, http.MethodPost, "/configs", tc.body)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}

			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode body: %v", err)
			}

			if body["error"] == "" {
				t.Fatal("error field is empty")
			}
		})
	}
}

func TestUpsertInvalidJSON(t *testing.T) {
	rec := do(t, newTestRouter(), http.MethodPost, "/configs", `{"id":`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
