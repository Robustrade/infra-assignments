package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/ramandeep-singh/config-service/internal/metrics"
)

type contextKey string

const RequestIDKey contextKey = "request_id"

// statusResponseWriter captures the HTTP status code written by downstream handlers.
type statusResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusResponseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func generateRequestID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(b)
}

// Observability wraps an http.Handler with structured logging, Request-ID injection, and Prometheus metrics.
func Observability(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			reqID = generateRequestID()
		}

		// Inject Request-ID into context, request header, and response header
		r.Header.Set("X-Request-ID", reqID)
		ctx := context.WithValue(r.Context(), RequestIDKey, reqID)
		r = r.WithContext(ctx)
		w.Header().Set("X-Request-ID", reqID)

		sw := &statusResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(sw, r)

		duration := time.Since(start)

		// Record Prometheus metrics (normalize path to avoid high cardinality)
		path := r.URL.Path
		if len(path) > 9 && path[:9] == "/configs/" {
			path = "/configs/:id"
		}

		statusStr := strconv.Itoa(sw.statusCode)
		metrics.HTTPRequestsTotal.WithLabelValues(r.Method, path, statusStr).Inc()
		metrics.HTTPRequestDuration.WithLabelValues(r.Method, path).Observe(duration.Seconds())

		// Log request execution (omit /ping and /metrics from info logs to avoid spam)
		if path == "/ping" || path == "/metrics" {
			logger.Debug("http request handled",
				slog.String("request_id", reqID),
				slog.String("method", r.Method),
				slog.String("path", path),
				slog.Int("status", sw.statusCode),
				slog.Duration("duration", duration),
			)
		} else {
			logger.Info("http request handled",
				slog.String("request_id", reqID),
				slog.String("method", r.Method),
				slog.String("path", path),
				slog.Int("status", sw.statusCode),
				slog.Duration("duration", duration),
			)
		}
	})
}
