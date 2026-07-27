// Package metrics exposes a small set of Prometheus-format counters.
//
// This is deliberately hand-rolled rather than pulling in
// prometheus/client_golang. The service needs three series, and the only
// third-party dependency in this project is the database driver, which keeps
// the image small and the vulnerability surface minimal. A service that grew
// real histograms or exemplars should use client_golang instead.
package metrics

import (
	"fmt"
	"io"
	"sort"
	"sync"
)

type key struct {
	method string
	route  string
	status int
}

// Registry collects request counts and database availability.
type Registry struct {
	mu       sync.Mutex
	requests map[key]uint64
	dbUp     bool
}

// New returns an empty Registry.
func New() *Registry {
	return &Registry{requests: make(map[key]uint64)}
}

// ObserveRequest records one handled HTTP request. The route label is the
// matched pattern rather than the raw path, so an unbounded number of config
// IDs cannot blow up label cardinality.
func (r *Registry) ObserveRequest(method, route string, status int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.requests[key{method: method, route: route, status: status}]++
}

// SetDBUp records the outcome of the most recent readiness check.
func (r *Registry) SetDBUp(up bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.dbUp = up
}

// Render writes the current values in Prometheus text exposition format.
func (r *Registry) Render(w io.Writer) {
	r.mu.Lock()

	lines := make([]string, 0, len(r.requests))
	for k, v := range r.requests {
		lines = append(lines, fmt.Sprintf(
			"http_requests_total{method=%q,route=%q,status=\"%d\"} %d",
			k.method, k.route, k.status, v))
	}

	dbUp := 0
	if r.dbUp {
		dbUp = 1
	}

	r.mu.Unlock()

	sort.Strings(lines)

	_, _ = fmt.Fprintln(w, "# HELP http_requests_total Total HTTP requests handled.")
	_, _ = fmt.Fprintln(w, "# TYPE http_requests_total counter")

	for _, l := range lines {
		_, _ = fmt.Fprintln(w, l)
	}

	_, _ = fmt.Fprintln(w, "# HELP config_service_db_up Database reachable at the last readiness check.")
	_, _ = fmt.Fprintln(w, "# TYPE config_service_db_up gauge")
	_, _ = fmt.Fprintf(w, "config_service_db_up %d\n", dbUp)
}
