package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"shieldscan/internal/config"
	"shieldscan/internal/scanner"
)

type fakeBadges struct {
	grade string
	ok    bool
	err   error
	asked string
}

func (f *fakeBadges) PublicGrade(_ context.Context, host string) (string, bool, error) {
	f.asked = host
	return f.grade, f.ok, f.err
}

func testServer() *Server {
	s := New(config.Config{FreeDailyMax: 3, ProKey: "pro-key", AgencyKey: "agency-key"}, nil)
	s.scan = func(context.Context, string, []scanner.Check) (*scanner.Report, error) {
		return &scanner.Report{URL: "https://ejemplo.com", Score: 88, Grade: "B", ScannedAt: time.Now(),
			Findings: []scanner.Finding{{ID: "h", Title: "HSTS", Severity: "medium", Detail: "falta"}}}, nil
	}
	return s
}

func do(s *Server, method, path, key, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if key != "" {
		req.Header.Set("X-Api-Key", key)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestBadge(t *testing.T) {
	fb := &fakeBadges{grade: "A", ok: true}
	s := testServer()
	s.SetBadgeSource(fb)

	rec := do(s, "GET", "/badge/Ejemplo.COM.svg", "", "")
	if rec.Code != 200 || fb.asked != "ejemplo.com" {
		t.Fatalf("code=%d asked=%q", rec.Code, fb.asked)
	}
	h := rec.Header()
	if h.Get("Content-Type") != "image/svg+xml; charset=utf-8" || h.Get("Cross-Origin-Resource-Policy") != "cross-origin" ||
		!strings.Contains(h.Get("Cache-Control"), "max-age") || !strings.Contains(rec.Body.String(), "nota A") {
		t.Fatalf("headers=%v body=%s", h, rec.Body)
	}

	fb.ok = false // host sin monitor
	if body := do(s, "GET", "/badge/otro.com.svg", "", "").Body.String(); !strings.Contains(body, "sin verificar") {
		t.Fatalf("esperaba sin verificar: %s", body)
	}
	fb.err = errors.New("db caída") // un error de BD no rompe la página del cliente
	if rec := do(s, "GET", "/badge/otro.com", "", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "sin verificar") {
		t.Fatalf("code=%d", rec.Code)
	}
	fb.err = nil
	fb.grade, fb.ok = "<x>", true // nota corrupta en BD
	if body := do(s, "GET", "/badge/otro.com.svg", "", "").Body.String(); !strings.Contains(body, "sin verificar") {
		t.Fatal("una nota inválida no debe mostrarse")
	}
}

func TestBadgeRejectsBadHosts(t *testing.T) {
	s := testServer()
	for _, h := range []string{"localhost", "a..com", "-a.com", "a_b.com", "x.com%2F..", strings.Repeat("a", 64) + ".com"} {
		if rec := do(s, "GET", "/badge/"+h+".svg", "", ""); rec.Code != http.StatusBadRequest {
			t.Errorf("%q: esperaba 400, got %d", h, rec.Code)
		}
	}
}

func TestBadgeWithoutSource(t *testing.T) {
	rec := do(testServer(), "GET", "/badge/ejemplo.com.svg", "", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "sin verificar") {
		t.Fatalf("code=%d", rec.Code)
	}
}

func TestReportPlanGating(t *testing.T) {
	s := testServer()
	if rec := do(s, "POST", "/api/report", "", `{"url":"ejemplo.com"}`); rec.Code != http.StatusPaymentRequired {
		t.Fatalf("free: esperaba 402, got %d", rec.Code)
	}
	if rec := do(s, "POST", "/api/report", "mala", `{"url":"ejemplo.com"}`); rec.Code != http.StatusPaymentRequired {
		t.Fatalf("clave inválida: esperaba 402, got %d", rec.Code)
	}
	if rec := do(s, "POST", "/api/report", "pro-key", `{"url":"ejemplo.com","brand":{"name":"X"}}`); rec.Code != http.StatusForbidden {
		t.Fatalf("pro con marca: esperaba 403, got %d", rec.Code)
	}
}

func TestReportPro(t *testing.T) {
	rec := do(testServer(), "POST", "/api/report", "pro-key", `{"url":"ejemplo.com"}`)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(rec.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("code=%d ct=%s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if !strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Fatal("falta Content-Disposition")
	}
}

func TestReportAgencyBranding(t *testing.T) {
	var img bytes.Buffer
	_ = jpeg.Encode(&img, image.NewRGBA(image.Rect(0, 0, 40, 20)), nil)
	logo := base64.StdEncoding.EncodeToString(img.Bytes())
	ok := `{"url":"ejemplo.com","brand":{"name":"Mi Agencia","color":"#112233","logoJpeg":"` + logo + `"}}`
	rec := do(testServer(), "POST", "/api/report", "agency-key", ok)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Mi Agencia") {
		t.Fatalf("code=%d body=%.200s", rec.Code, rec.Body)
	}
	for name, body := range map[string]string{
		"color":   `{"url":"a.com","brand":{"color":"rojo"}}`,
		"base64":  `{"url":"a.com","brand":{"logoJpeg":"***"}}`,
		"no jpeg": `{"url":"a.com","brand":{"logoJpeg":"` + base64.StdEncoding.EncodeToString([]byte("hola")) + `"}}`,
		"nombre":  `{"url":"a.com","brand":{"name":"` + strings.Repeat("x", 61) + `"}}`,
		"json":    `{`,
	} {
		if rec := do(testServer(), "POST", "/api/report", "agency-key", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: esperaba 400, got %d", name, rec.Code)
		}
	}
}

func TestReportScanError(t *testing.T) {
	s := testServer()
	s.scan = func(context.Context, string, []scanner.Check) (*scanner.Report, error) {
		return nil, errors.New("destino no permitido")
	}
	if rec := do(s, "POST", "/api/report", "pro-key", `{"url":"http://127.0.0.1"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestPlanResolution(t *testing.T) {
	s := New(config.Config{}, nil) // sin claves configuradas: "" nunca debe equivaler a un plan
	req := httptest.NewRequest("GET", "/", nil)
	if s.plan(req) != planFree {
		t.Fatal("sin claves configuradas todo es free")
	}
	req.Header.Set("X-Api-Key", "")
	if s.plan(req) != planFree {
		t.Fatal("clave vacía no debe dar plan")
	}
}
