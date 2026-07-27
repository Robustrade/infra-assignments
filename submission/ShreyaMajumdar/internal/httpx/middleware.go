// Package httpx holds HTTP plumbing that is not specific to any one route.
package httpx

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"config-service/internal/metrics"
)

// recorder captures the status code so it can be logged and counted.
type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Observe wraps next with structured request logging and request counting.
func Observe(next http.Handler, reg *metrics.Registry, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		route := Route(r.URL.Path)
		reg.ObserveRequest(r.Method, route, rec.status)

		log.Info("request",
			"method", r.Method,
			"route", route,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

// Route maps a request path onto the route pattern that served it.
//
// Metrics and logs use this instead of the raw path: /configs/{id} would
// otherwise create one time series per config ID.
func Route(path string) string {
	switch {
	case path == "/ping", path == "/metrics", path == "/healthz/ready":
		return path
	case path == "/configs":
		return "/configs"
	case strings.HasPrefix(path, "/configs/"):
		return "/configs/{id}"
	default:
		return "other"
	}
}
