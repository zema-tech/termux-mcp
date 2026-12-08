package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAllowDangerousRateLimit(t *testing.T) {
	dangerousMu.Lock()
	dangerousCalls = nil
	dangerousMu.Unlock()
	if !allowDangerous(2) || !allowDangerous(2) {
		t.Fatal("first calls within limit should pass")
	}
	if allowDangerous(2) {
		t.Fatal("call over the per-minute limit should be rejected")
	}
	if !allowDangerous(0) {
		t.Fatal("limit 0 means disabled and should always pass")
	}
	// Old calls fall out of the window.
	dangerousMu.Lock()
	dangerousCalls = []time.Time{time.Now().Add(-2 * time.Minute)}
	dangerousMu.Unlock()
	if !allowDangerous(1) {
		t.Fatal("expired calls should not count against the limit")
	}
}

func TestWithMaxBody(t *testing.T) {
	h := withMaxBody(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 64)
		_, err := r.Body.Read(buf)
		if err != nil && err.Error() == "http: request body too large" {
			http.Error(w, "too large", http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusOK)
	}), 8)
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(strings.Repeat("x", 64)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status=%d, want 413", rec.Code)
	}
}

func TestWithCORSPreflight(t *testing.T) {
	h := withCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("preflight must not reach the next handler")
	}))
	req := httptest.NewRequest("OPTIONS", "/mcp", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d, want 204", rec.Code)
	}
}
