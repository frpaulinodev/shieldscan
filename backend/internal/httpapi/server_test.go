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

func TestRetryAfterAndHeaders(t *testing.T) {
	h := New(config.Config{FreeDailyMax: 1, AllowOrigin: "https://app.example"}, nil).Handler()
	var rec *httptest.ResponseRecorder
	for i := 0; i < 2; i++ {
		rec = httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/scan", strings.NewReader(`{}`))
		req.Header.Set("Origin", "https://app.example")
		h.ServeHTTP(rec, req)
	}
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("429 con Retry-After esperado: %d %v", rec.Code, rec.Header())
	}
	for _, k := range []string{"Strict-Transport-Security", "Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy"} {
		if rec.Header().Get(k) == "" {
			t.Errorf("falta %s", k)
		}
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://app.example" {
		t.Error("CORS debe devolver solo el origen permitido")
	}
}

func TestCORSNeverWildcardForOtherOrigins(t *testing.T) {
	h := New(config.Config{FreeDailyMax: 1, AllowOrigin: "https://app.example"}, nil).Handler()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/health", nil)
	req.Header.Set("Origin", "https://evil.example")
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("origen no permitido no debe recibir CORS")
	}
}

func TestSecurityTxt(t *testing.T) {
	h := New(config.Config{}, nil).Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/.well-known/security.txt", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Contact:") {
		t.Fatalf("security.txt: %d", rec.Code)
	}
}
