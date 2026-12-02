package scanner

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeSite levanta un servidor HTTPS (:443) y otro HTTP (:80) locales y redirige hacia ellos
// todo el tráfico del escáner. Nada sale a internet. El host "example.com" está en el
// certificado de httptest.
type fakeSite struct {
	tls, plain *httptest.Server
}

func newFakeSite(t *testing.T, https, http_ http.HandlerFunc) *fakeSite {
	t.Helper()
	s := &fakeSite{tls: httptest.NewTLSServer(https), plain: httptest.NewServer(http_)}
	pool := x509.NewCertPool()
	pool.AddCert(s.tls.Certificate())
	testRoots = pool
	testRewrite = func(addr string) string {
		_, port, _ := net.SplitHostPort(addr)
		if port == "80" {
			return s.plain.Listener.Addr().String()
		}
		return s.tls.Listener.Addr().String()
	}
	allowForTest = func(ip net.IP, p int) bool { return ip.IsLoopback() }
	lookupIP = func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
	}
	t.Cleanup(func() {
		s.tls.Close()
		s.plain.Close()
		testRoots, testRewrite, allowForTest = nil, nil, nil
		lookupIP = net.DefaultResolver.LookupIPAddr
	})
	return s
}

func okHandler(h map[string]string, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/security.txt" {
			_, _ = w.Write([]byte("Contact: mailto:a@b.c\n"))
			return
		}
		for k, v := range h {
			w.Header().Set(k, v)
		}
		http.SetCookie(w, &http.Cookie{Name: "sid", Value: "1"})
		_, _ = w.Write([]byte(body))
	}
}

func byID(fs []Finding, id string) *Finding {
	for i := range fs {
		if fs[i].ID == id {
			return &fs[i]
		}
	}
	return nil
}

func redirectTo443(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "https://example.com/", http.StatusMovedPermanently)
}

func TestChecksContraSitioInseguro(t *testing.T) {
	newFakeSite(t, okHandler(map[string]string{"Server": "nginx/1.18", "Content-Security-Policy": "default-src *"},
		`<img src="http://cdn/x.png">`), func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("hola")) })
	tg, _ := NewTarget("example.com")
	ctx := context.Background()

	if f := (RedirectCheck{}).Run(ctx, tg); sev(f) != "medium" {
		t.Errorf("redirect: %+v", f)
	}
	f := (TLSCheck{}).Run(ctx, tg)
	if c := byID(f, "cert"); c == nil || c.DaysLeft == nil {
		t.Errorf("tls: %+v", f)
	}
	if byID(f, "tlsver") == nil || byID(f, "tlsver").Severity != "ok" {
		t.Errorf("tlsver: %+v", f)
	}
	if f := (HeadersCheck{}).Run(ctx, tg); byID(f, "hdr-Content-Security-Policy").Severity != "ok" || byID(f, "hdr-Strict-Transport-Security").Severity != "medium" {
		t.Errorf("headers: %+v", f)
	}
	if f := (LeakCheck{}).Run(ctx, tg); sev(f) != "low" {
		t.Errorf("leak: %+v", f)
	}
	if f := (CookiesCheck{}).Run(ctx, tg); byID(f, "cookie-sid") == nil || byID(f, "samesite-sid") == nil {
		t.Errorf("cookies: %+v", f)
	}
	if f := (CSPCheck{}).Run(ctx, tg); sev(f) != "medium" {
		t.Errorf("csp: %+v", f)
	}
	if f := (MixedContentCheck{}).Run(ctx, tg); sev(f) != "medium" {
		t.Errorf("mixed: %+v", f)
	}
	if f := (SecurityTxtCheck{}).Run(ctx, tg); sev(f) != "ok" {
		t.Errorf("security.txt: %+v", f)
	}
	// certificado de httptest: autofirmado
	if f := (ChainCheck{}).Run(ctx, tg); sev(f) != "high" {
		t.Errorf("chain: %+v", f)
	}
}

func TestRedirectOK(t *testing.T) {
	newFakeSite(t, okHandler(nil, ""), redirectTo443)
	tg, _ := NewTarget("example.com")
	if f := (RedirectCheck{}).Run(context.Background(), tg); sev(f) != "ok" {
		t.Errorf("%+v", f)
	}
}

func TestChecksSitioCaido(t *testing.T) {
	s := newFakeSite(t, okHandler(nil, ""), redirectTo443)
	s.tls.Close()
	s.plain.Close()
	tg, _ := NewTarget("example.com")
	ctx := context.Background()
	if f := (TLSCheck{}).Run(ctx, tg); sev(f) != "high" {
		t.Errorf("tls caído: %+v", f)
	}
	if f := (ChainCheck{}).Run(ctx, tg); f != nil {
		t.Errorf("chain caído: %+v", f)
	}
	if f := (RedirectCheck{}).Run(ctx, tg); f != nil {
		t.Errorf("redirect caído: %+v", f)
	}
	if f := (SecurityTxtCheck{}).Run(ctx, tg); sev(f) != "low" {
		t.Errorf("security.txt caído: %+v", f)
	}
	for _, c := range []Check{HeadersCheck{}, LeakCheck{}, CookiesCheck{}, CSPCheck{}, MixedContentCheck{}} {
		tg2, _ := NewTarget("example.com")
		if f := c.Run(ctx, tg2); f != nil {
			t.Errorf("%s caído: %+v", c.ID(), f)
		}
	}
}

func TestScanCompleto(t *testing.T) {
	newFakeSite(t, okHandler(map[string]string{"Strict-Transport-Security": "max-age=1"}, "ok"), redirectTo443)
	old := dohBase
	doh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"AD": true, "Answer": []map[string]any{{"type": 257, "data": `0 issue "letsencrypt.org"`}}})
	}))
	defer doh.Close()
	dohBase = doh.URL
	defer func() { dohBase = old }()

	checks := DefaultChecks()
	if len(checks) < 10 {
		t.Fatalf("checks: %d", len(checks))
	}
	ids := map[string]bool{}
	for _, c := range checks {
		if c.ID() == "" || ids[c.ID()] {
			t.Errorf("ID repetido o vacío: %q", c.ID())
		}
		ids[c.ID()] = true
	}
	rep, err := Scan(context.Background(), "example.com", checks)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Score <= 0 || rep.Score > 100 || rep.Grade == "" || len(rep.Findings) == 0 || rep.ScannedAt.IsZero() {
		t.Errorf("%+v", rep)
	}
	for _, f := range rep.Findings {
		if f.Severity != "ok" && f.Severity != "low" && f.Severity != "medium" && f.Severity != "high" {
			t.Errorf("severidad inválida: %+v", f)
		}
	}
}

func TestScanErrores(t *testing.T) {
	if _, err := Scan(context.Background(), "://", nil); err == nil {
		t.Error("URL inválida")
	}
	s := newFakeSite(t, okHandler(nil, ""), redirectTo443)
	s.tls.Close()
	s.plain.Close()
	if _, err := Scan(context.Background(), "example.com", nil); err == nil || !strings.Contains(err.Error(), "no respondió") {
		t.Errorf("sitio caído: %v", err)
	}
	lookupIP = func(context.Context, string) ([]net.IPAddr, error) { return nil, nil }
	if err := CheckPublicHost(context.Background(), "example.com"); err == nil {
		t.Error("sin IPs")
	}
	lookupIP = func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("10.0.0.1")}}, nil
	}
	if err := CheckPublicHost(context.Background(), "example.com"); err == nil {
		t.Error("IP privada")
	}
}

func TestFetchFallbackHTTP(t *testing.T) {
	s := newFakeSite(t, okHandler(nil, ""), func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("plano")) })
	s.tls.Close()
	tg, _ := NewTarget("http://example.com/x")
	r, err := tg.Fetch(context.Background())
	if err != nil || string(r.Body) != "plano" {
		t.Errorf("%v %v", r, err)
	}
}

func TestDNSCheckConDoH(t *testing.T) {
	old := dohBase
	defer func() { dohBase = old }()
	doh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"AD": false, "Answer": []map[string]any{{"type": 1, "data": "1.2.3.4"}}})
	}))
	defer doh.Close()
	dohBase = doh.URL
	ans, ad, err := dohQuery(context.Background(), "x.invalid", "A")
	if err != nil || ad || len(ans) != 1 {
		t.Errorf("%v %v %v", ans, ad, err)
	}
	tg, _ := NewTarget("nada.invalid")
	if f := (DNSCheck{}).Run(context.Background(), tg); byID(f, "dnssec") == nil && len(f) == 0 {
		t.Errorf("dns: %+v", f)
	}
	dohBase = "http://127.0.0.1:1"
	if _, _, err := dohQuery(context.Background(), "x", "A"); err == nil {
		t.Error("DoH caído")
	}
	dohBase = "://mal"
	if _, _, err := dohQuery(context.Background(), "x", "A"); err == nil {
		t.Error("URL mala")
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("no json")) }))
	defer bad.Close()
	dohBase = bad.URL
	if _, _, err := dohQuery(context.Background(), "x", "A"); err == nil {
		t.Error("json malo")
	}
}

func TestSafeControlErrores(t *testing.T) {
	if err := safeControl("tcp", "sin-puerto", nil); err == nil {
		t.Error("dirección inválida")
	}
	if err := safeControl("tcp", "1.2.3.4:abc", nil); err == nil {
		t.Error("puerto inválido")
	}
	if err := safeControl("tcp", "8.8.8.8:443", nil); err != nil {
		t.Errorf("IP pública 443: %v", err)
	}
}
