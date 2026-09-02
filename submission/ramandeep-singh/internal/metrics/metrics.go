package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTPRequestsTotal tracks total incoming HTTP requests partitioned by method, path, and status code.
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "config_service",
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "Total number of HTTP requests handled by the config service.",
		},
		[]string{"method", "path", "status"},
	)

	// HTTPRequestDuration tracks latency distribution of HTTP requests.
	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "config_service",
			Subsystem: "http",
			Name:      "request_duration_seconds",
			Help:      "Histogram of HTTP request durations in seconds.",
			Buckets:   []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		},
		[]string{"method", "path"},
	)

	// DBOperationsTotal tracks total database queries partitioned by operation and status (success/error).
	DBOperationsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "config_service",
			Subsystem: "db",
			Name:      "operations_total",
			Help:      "Total number of database operations executed.",
		},
		[]string{"operation", "status"},
	)

	// DBOperationDuration tracks latency distribution of database operations.
	DBOperationDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "config_service",
			Subsystem: "db",
			Name:      "operation_duration_seconds",
			Help:      "Histogram of database operation durations in seconds.",
			Buckets:   []float64{0.0005, 0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2},
		},
		[]string{"operation"},
	)
)
