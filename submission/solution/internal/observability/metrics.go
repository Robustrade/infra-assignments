package observability

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"
)

// durationBuckets are cumulative histogram upper bounds in seconds.
var durationBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5}

// Metrics is a tiny, dependency-free metrics registry that exposes an HTTP
// request counter and a latency histogram in Prometheus text exposition
// format. It intentionally avoids pulling in client_golang to keep the
// dependency surface (and image size) minimal for this assignment; in a larger
// service the official client would be the right call.
type Metrics struct {
	mu          sync.Mutex
	reqTotal    map[labelKey]int64
	durCount    map[routeKey]int64
	durSum      map[routeKey]float64
	durBuckets  map[routeKey][]int64
	inFlight    int64
	serviceName string
	version     string
}

type labelKey struct {
	method string
	route  string
	status int
}

type routeKey struct {
	method string
	route  string
}

// NewMetrics creates an empty registry tagged with service metadata.
func NewMetrics(serviceName, version string) *Metrics {
	return &Metrics{
		reqTotal:    make(map[labelKey]int64),
		durCount:    make(map[routeKey]int64),
		durSum:      make(map[routeKey]float64),
		durBuckets:  make(map[routeKey][]int64),
		serviceName: serviceName,
		version:     version,
	}
}

func (m *Metrics) observe(method, route string, status int, dur time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.reqTotal[labelKey{method, route, status}]++
	rk := routeKey{method, route}
	m.durCount[rk]++
	m.durSum[rk] += dur.Seconds()
	if _, ok := m.durBuckets[rk]; !ok {
		m.durBuckets[rk] = make([]int64, len(durationBuckets))
	}
	secs := dur.Seconds()
	for i, b := range durationBuckets {
		if secs <= b {
			m.durBuckets[rk][i]++
		}
	}
}

// statusRecorder captures the response status code for metrics.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Middleware records request count, latency, and in-flight gauge for each
// request. Route is the labeled pattern to avoid unbounded cardinality.
func (m *Metrics) Middleware(route string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.inFlight++
		m.mu.Unlock()

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()
		next(rec, r)
		m.observe(r.Method, route, rec.status, time.Since(start))

		m.mu.Lock()
		m.inFlight--
		m.mu.Unlock()
	}
}

// Handler serves the metrics in Prometheus text exposition format.
func (m *Metrics) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()

		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")

		fmt.Fprintf(w, "# HELP config_service_build_info Build metadata.\n")
		fmt.Fprintf(w, "# TYPE config_service_build_info gauge\n")
		fmt.Fprintf(w, "config_service_build_info{service=%q,version=%q} 1\n", m.serviceName, m.version)

		fmt.Fprintf(w, "# HELP config_service_http_requests_total Total HTTP requests.\n")
		fmt.Fprintf(w, "# TYPE config_service_http_requests_total counter\n")
		for _, k := range sortedLabelKeys(m.reqTotal) {
			fmt.Fprintf(w, "config_service_http_requests_total{method=%q,route=%q,status=%q} %d\n",
				k.method, k.route, strconv.Itoa(k.status), m.reqTotal[k])
		}

		fmt.Fprintf(w, "# HELP config_service_http_request_duration_seconds Request latency.\n")
		fmt.Fprintf(w, "# TYPE config_service_http_request_duration_seconds histogram\n")
		for _, rk := range sortedRouteKeys(m.durCount) {
			buckets := m.durBuckets[rk]
			for i, b := range durationBuckets {
				fmt.Fprintf(w,
					"config_service_http_request_duration_seconds_bucket{method=%q,route=%q,le=%q} %d\n",
					rk.method, rk.route, strconv.FormatFloat(b, 'g', -1, 64), buckets[i])
			}
			fmt.Fprintf(w,
				"config_service_http_request_duration_seconds_bucket{method=%q,route=%q,le=\"+Inf\"} %d\n",
				rk.method, rk.route, m.durCount[rk])
			fmt.Fprintf(w,
				"config_service_http_request_duration_seconds_sum{method=%q,route=%q} %g\n",
				rk.method, rk.route, m.durSum[rk])
			fmt.Fprintf(w,
				"config_service_http_request_duration_seconds_count{method=%q,route=%q} %d\n",
				rk.method, rk.route, m.durCount[rk])
		}

		fmt.Fprintf(w, "# HELP config_service_http_requests_in_flight In-flight requests.\n")
		fmt.Fprintf(w, "# TYPE config_service_http_requests_in_flight gauge\n")
		fmt.Fprintf(w, "config_service_http_requests_in_flight %d\n", m.inFlight)
	}
}

func sortedLabelKeys(m map[labelKey]int64) []labelKey {
	keys := make([]labelKey, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].route != keys[j].route {
			return keys[i].route < keys[j].route
		}
		if keys[i].method != keys[j].method {
			return keys[i].method < keys[j].method
		}
		return keys[i].status < keys[j].status
	})
	return keys
}

func sortedRouteKeys(m map[routeKey]int64) []routeKey {
	keys := make([]routeKey, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].route != keys[j].route {
			return keys[i].route < keys[j].route
		}
		return keys[i].method < keys[j].method
	})
	return keys
}
