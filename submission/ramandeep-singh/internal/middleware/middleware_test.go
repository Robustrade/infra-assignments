package middleware_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/ramandeep-singh/config-service/internal/metrics"
	"github.com/ramandeep-singh/config-service/internal/middleware"
)

func TestObservabilityMiddleware(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			t.Error("expected X-Request-ID in request header")
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	wrapped := middleware.Observability(handler, logger)

	req := httptest.NewRequest(http.MethodPost, "/configs", nil)
	rec := httptest.NewRecorder()

	initialCount := testutil.ToFloat64(metrics.HTTPRequestsTotal.WithLabelValues("POST", "/configs", "201"))

	wrapped.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rec.Code)
	}

	if rec.Header().Get("X-Request-ID") == "" {
		t.Error("expected X-Request-ID in response header")
	}

	newCount := testutil.ToFloat64(metrics.HTTPRequestsTotal.WithLabelValues("POST", "/configs", "201"))
	if newCount != initialCount+1 {
		t.Errorf("expected metric to increment by 1, got %f -> %f", initialCount, newCount)
	}
}

func TestObservabilityMiddleware_NormalizedPath(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	wrapped := middleware.Observability(handler, logger)

	req := httptest.NewRequest(http.MethodGet, "/configs/some-dynamic-id", nil)
	rec := httptest.NewRecorder()

	initialCount := testutil.ToFloat64(metrics.HTTPRequestsTotal.WithLabelValues("GET", "/configs/:id", "200"))

	wrapped.ServeHTTP(rec, req)

	newCount := testutil.ToFloat64(metrics.HTTPRequestsTotal.WithLabelValues("GET", "/configs/:id", "200"))
	if newCount != initialCount+1 {
		t.Errorf("expected normalized /configs/:id metric to increment, got %f -> %f", initialCount, newCount)
	}
}
