package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"shieldscan/internal/config"
	"shieldscan/internal/scanner"
	"shieldscan/internal/store"
)

type fakeImpact struct {
	hashes   []string
	findings int
}

func (f *fakeImpact) RecordImpact(_ context.Context, h string, _, n int) error {
	f.hashes = append(f.hashes, h)
	f.findings += n
	return nil
}
func (f *fakeImpact) ImpactTotals(context.Context) (store.Impact, error) {
	return store.Impact{FindingsDetected: int64(f.findings), ScansTotal: int64(len(f.hashes))}, nil
}

func TestImpactEndpointYRegistro(t *testing.T) {
	s := New(config.Config{FreeDailyMax: 10}, nil)
	s.scan = func(context.Context, string, []scanner.Check) (*scanner.Report, error) {
		return &scanner.Report{URL: "https://Example.com/", Score: 80, Findings: make([]scanner.Finding, 4)}, nil
	}
	fi := &fakeImpact{}
	s.SetImpactSource(fi, "sal")
	h := s.Handler()

	req := httptest.NewRequest("POST", "/api/scan", strings.NewReader(`{"url":"example.com"}`))
	req.RemoteAddr = "1.2.3.4:5"
	h.ServeHTTP(httptest.NewRecorder(), req)
	if len(fi.hashes) != 1 || strings.Contains(fi.hashes[0], "example") {
		t.Fatalf("debe registrar un hash, no el dominio: %v", fi.hashes)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/impact", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"findingsDetected":4`) {
		t.Fatalf("respuesta inesperada: %d %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Cache-Control") == "" {
		t.Fatal("falta Cache-Control")
	}
}

func TestImpactSinFuenteDevuelveCeros(t *testing.T) {
	rec := httptest.NewRecorder()
	New(config.Config{}, nil).Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/impact", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"sitesImproved":0`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
