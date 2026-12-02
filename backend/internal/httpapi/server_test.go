package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"shieldscan/internal/config"
)

func TestHealthAndInvalidScan(t *testing.T) {
	h := New(config.Config{FreeDailyMax: 3, AllowOrigin: "*"}, nil).Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))
	if rec.Code != 200 || rec.Body.String() != "ok" {
		t.Fatalf("health: %d %q", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/scan", strings.NewReader(`{"url":"ftp://x"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperaba 400, got %d", rec.Code)
	}
}

func TestRateLimit(t *testing.T) {
	h := New(config.Config{FreeDailyMax: 1}, nil).Handler()
	var last int
	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/scan", strings.NewReader(`{}`)))
		last = rec.Code
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("esperaba 429, got %d", last)
	}
}
