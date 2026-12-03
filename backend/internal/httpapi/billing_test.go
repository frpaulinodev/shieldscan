package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"shieldscan/internal/auth"
	"shieldscan/internal/billing"
	"shieldscan/internal/config"
	"shieldscan/internal/scanner"
	"shieldscan/internal/store"
)

type fakeBilling struct {
	acc       billing.Account
	trialErr  error
	apiKeyFor map[string]string
	keys      []string
}

func (f *fakeBilling) AccountByID(context.Context, string) (billing.Account, error) {
	return f.acc, nil
}
func (f *fakeBilling) StartTrial(_ context.Context, _ string, now time.Time, d int) (time.Time, error) {
	return now.Add(time.Duration(d) * 24 * time.Hour), f.trialErr
}
func (f *fakeBilling) CreateAPIKey(_ context.Context, _, _, h string) error {
	f.keys = append(f.keys, h)
	return nil
}
func (f *fakeBilling) UserByAPIKey(_ context.Context, h string, _ time.Time) (string, error) {
	if id, ok := f.apiKeyFor[h]; ok {
		return id, nil
	}
	return "", store.ErrNotFound
}

type fakePay struct{ plan string }

func (f *fakePay) CreateCheckout(_ context.Context, _ billing.Account, plan, _ string) (string, error) {
	if plan == "malo" {
		return "", errors.New("plan no disponible")
	}
	return "https://checkout.test/" + plan, nil
}
func (f *fakePay) CreatePortal(_ context.Context, c string) (string, error) {
	if c == "" {
		return "", errors.New("todavía no tienes una suscripción")
	}
	return "https://portal.test/" + c, nil
}

type fakeHook struct{ err error }

func (f fakeHook) Handle(context.Context, []byte, string) error { return f.err }

type fakeMon struct{ n int }

func (f *fakeMon) CountMonitors(context.Context, string) (int, error) { return f.n, nil }
func (f *fakeMon) CreateMonitor(context.Context, string, string, string, string) (string, error) {
	return "m1", nil
}

func billingServer(acc billing.Account) (*Server, *fakeBilling) {
	s := New(config.Config{FreeDailyMax: 3}, nil)
	fb := &fakeBilling{acc: acc, apiKeyFor: map[string]string{}}
	s.SetAccountStore(&fakeAccounts{tokenHash: auth.HashToken("tok")})
	s.SetBilling(fb, &fakePay{}, fakeHook{})
	s.scan = func(context.Context, string, []scanner.Check) (*scanner.Report, error) {
		return &scanner.Report{URL: "https://ejemplo.com", Score: 90, Grade: "A"}, nil
	}
	return s, fb
}

func call(s *Server, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: "ss_session", Value: "tok"})
	req.AddCookie(&http.Cookie{Name: "ss_csrf", Value: "t"})
	req.Header.Set("X-CSRF-Token", "t")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestCheckoutYPortal(t *testing.T) {
	s, fb := billingServer(billing.Account{ID: "u1", Email: "a@b.com", Plan: "free"})
	if r := call(s, "POST", "/api/billing/checkout", `{"plan":"pro"}`); r.Code != 200 || !strings.Contains(r.Body.String(), "checkout.test/pro") {
		t.Fatalf("checkout: %d %s", r.Code, r.Body)
	}
	if r := call(s, "POST", "/api/billing/checkout", `{"plan":"malo"}`); r.Code != 400 {
		t.Errorf("plan malo: %d", r.Code)
	}
	if r := call(s, "POST", "/api/billing/portal", ``); r.Code != 400 {
		t.Errorf("portal sin suscripción: %d", r.Code)
	}
	fb.acc.CustomerID = "cus_1"
	if r := call(s, "POST", "/api/billing/portal", ``); r.Code != 200 || !strings.Contains(r.Body.String(), "portal.test/cus_1") {
		t.Errorf("portal: %d %s", r.Code, r.Body)
	}
}

func TestBillingRequiresSessionAndConfig(t *testing.T) {
	s, _ := billingServer(billing.Account{ID: "u1"})
	req := httptest.NewRequest("GET", "/api/billing/status", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Errorf("sin sesión: %d", rec.Code)
	}
	bare := New(config.Config{}, nil)
	rec = httptest.NewRecorder()
	bare.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/billing/status", nil))
	if rec.Code != 503 {
		t.Errorf("sin configurar: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	bare.Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/billing/webhook", strings.NewReader("{}")))
	if rec.Code != 503 {
		t.Errorf("webhook sin configurar: %d", rec.Code)
	}
}

func TestTrial(t *testing.T) {
	s, fb := billingServer(billing.Account{ID: "u1", Plan: "free"})
	if r := call(s, "POST", "/api/billing/trial", ``); r.Code != 200 || !strings.Contains(r.Body.String(), `"pro"`) {
		t.Errorf("trial: %d %s", r.Code, r.Body)
	}
	fb.trialErr = billing.ErrTrialUsed
	if r := call(s, "POST", "/api/billing/trial", ``); r.Code != 409 {
		t.Errorf("trial repetido: %d", r.Code)
	}
}

func TestStatusMuestraPlanEfectivo(t *testing.T) {
	end := time.Now().Add(48 * time.Hour)
	s, _ := billingServer(billing.Account{ID: "u1", Plan: "free", TrialEndsAt: &end})
	r := call(s, "GET", "/api/billing/status", ``)
	if r.Code != 200 || !strings.Contains(r.Body.String(), `"plan":"pro"`) {
		t.Errorf("status: %d %s", r.Code, r.Body)
	}
}

func TestWebhookStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{{nil, 200}, {billing.ErrBadSignature, 400}, {errors.New("db"), 500}} {
		s, _ := billingServer(billing.Account{})
		s.hook = fakeHook{err: tc.err}
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/billing/webhook", strings.NewReader("{}")))
		if rec.Code != tc.want {
			t.Errorf("err=%v: %d != %d", tc.err, rec.Code, tc.want)
		}
	}
}

func TestPlanGatingEnBackend(t *testing.T) {
	// Gratis: sin PDF.
	s, _ := billingServer(billing.Account{ID: "u1", Plan: "free"})
	if r := call(s, "POST", "/api/report", `{"url":"https://ejemplo.com"}`); r.Code != http.StatusPaymentRequired {
		t.Errorf("free PDF: %d", r.Code)
	}
	// Pro: PDF sí, marca no.
	s, _ = billingServer(billing.Account{ID: "u1", Plan: "pro"})
	if r := call(s, "POST", "/api/report", `{"url":"https://ejemplo.com","brand":{"name":"X","color":"#112233"}}`); r.Code != http.StatusForbidden {
		t.Errorf("pro con marca: %d", r.Code)
	}
	// API key solo Agency.
	if r := call(s, "POST", "/api/account/apikey", ``); r.Code != http.StatusForbidden {
		t.Errorf("pro apikey: %d", r.Code)
	}
	s, fb := billingServer(billing.Account{ID: "u1", Plan: "agency"})
	r := call(s, "POST", "/api/account/apikey", ``)
	if r.Code != 201 || !strings.Contains(r.Body.String(), "ss_live_") || len(fb.keys) != 1 {
		t.Errorf("agency apikey: %d %s", r.Code, r.Body)
	}
	if strings.Contains(fb.keys[0], "ss_live_") {
		t.Error("se guardó la clave en claro")
	}
}

func TestAPIKeyDeCuentaDaPlan(t *testing.T) {
	s, fb := billingServer(billing.Account{ID: "u1", Plan: "agency"})
	fb.apiKeyFor[auth.HashToken("ss_live_abc")] = "u1"
	req := httptest.NewRequest("POST", "/api/report", strings.NewReader(`{"url":"https://ejemplo.com"}`))
	req.Header.Set("X-Api-Key", "ss_live_abc")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("API key Agency debe generar PDF: %d %s", rec.Code, rec.Body)
	}
}

func TestEscaneosGratisPorUsuarioYProIlimitado(t *testing.T) {
	s, _ := billingServer(billing.Account{ID: "u1", Plan: "free"})
	for i := 0; i < 3; i++ {
		if r := call(s, "POST", "/api/scan", `{"url":"https://ejemplo.com"}`); r.Code != 200 {
			t.Fatalf("escaneo %d: %d", i, r.Code)
		}
	}
	r := call(s, "POST", "/api/scan", `{"url":"https://ejemplo.com"}`)
	if r.Code != 429 || r.Header().Get("Retry-After") == "" {
		t.Errorf("4º escaneo: %d", r.Code)
	}
	s, _ = billingServer(billing.Account{ID: "u1", Plan: "pro"})
	for i := 0; i < 6; i++ {
		if r := call(s, "POST", "/api/scan", `{"url":"https://ejemplo.com"}`); r.Code != 200 {
			t.Fatalf("pro escaneo %d: %d", i, r.Code)
		}
	}
}

func TestLimitesDeMonitores(t *testing.T) {
	cases := []struct {
		plan string
		have int
		freq string
		want int
	}{
		{"free", 0, "weekly", http.StatusPaymentRequired},
		{"pro", 2, "weekly", 201},
		{"pro", 3, "weekly", http.StatusPaymentRequired},
		{"pro", 0, "daily", http.StatusForbidden},
		{"agency", 24, "daily", 201},
		{"agency", 25, "daily", http.StatusPaymentRequired},
	}
	for _, c := range cases {
		s, _ := billingServer(billing.Account{ID: "u1", Email: "a@b.com", Plan: c.plan})
		s.SetMonitors(&fakeMon{n: c.have})
		r := call(s, "POST", "/api/monitors", `{"host":"ejemplo.com","frequency":"`+c.freq+`"}`)
		if r.Code != c.want {
			t.Errorf("%s/%d/%s: %d != %d", c.plan, c.have, c.freq, r.Code, c.want)
		}
	}
	s, _ := billingServer(billing.Account{ID: "u1", Plan: "pro"})
	s.SetMonitors(&fakeMon{})
	if r := call(s, "POST", "/api/monitors", `{"host":"nada","frequency":"weekly"}`); r.Code != 400 {
		t.Errorf("host inválido: %d", r.Code)
	}
}
