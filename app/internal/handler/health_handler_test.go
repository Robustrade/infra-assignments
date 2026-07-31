package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestPing_DoesNotTouchDB verifies /ping responds correctly even
// when constructed with a nil repository — proving liveness truly
// has no database dependency, which is the whole point of splitting
// it from /readyz.
func TestPing_DoesNotTouchDB(t *testing.T) {
	h := NewHealthHandler(nil)

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()

	h.Ping(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "pong" {
		t.Fatalf("expected body 'pong', got %q", rec.Body.String())
	}
}
