package scanner

import (
	"crypto/tls"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestScore(t *testing.T) {
	six := []Finding{{Severity: "high"}, {Severity: "high"}, {Severity: "high"}, {Severity: "high"}, {Severity: "high"}, {Severity: "high"}}
	cases := []struct {
		fs    []Finding
		score int
		grade string
	}{
		{nil, 100, "A"},
		{[]Finding{{Severity: "medium"}}, 90, "A"},
		{[]Finding{{Severity: "high"}, {Severity: "medium"}}, 70, "C"},
		{six, 0, "F"},
	}
	for _, c := range cases {
		s, g := Score(c.fs)
		if s != c.score || g != c.grade {
			t.Errorf("Score=%d,%s; quería %d,%s", s, g, c.score, c.grade)
		}
	}
}

func TestNewTarget(t *testing.T) {
	if tg, err := NewTarget("ejemplo.com"); err != nil || tg.Host != "ejemplo.com" || tg.URL.Scheme != "https" {
		t.Fatalf("esperaba https://ejemplo.com, got %v %v", tg, err)
	}
	for _, bad := range []string{"", "ftp://x.com", "://"} {
		if _, err := NewTarget(bad); err == nil {
			t.Errorf("%q debería ser inválida", bad)
		}
	}
}

func TestIsBlocked(t *testing.T) {
	for ip, want := range map[string]bool{"127.0.0.1": true, "10.0.0.1": true, "192.168.1.1": true, "::1": true, "169.254.1.1": true, "8.8.8.8": false} {
		if got := isBlocked(net.ParseIP(ip)); got != want {
			t.Errorf("%s: got %v", ip, got)
		}
	}
}

func TestHeaderFindings(t *testing.T) {
	h := http.Header{}
	h.Set("Strict-Transport-Security", "max-age=1")
	fs := headerFindings(h)
	if len(fs) != len(securityHeaders) || fs[0].Severity != "ok" || fs[1].Severity != "medium" {
		t.Fatalf("hallazgos inesperados: %+v", fs)
	}
}

func TestCookieFindings(t *testing.T) {
	fs := cookieFindings([]*http.Cookie{{Name: "a"}, {Name: "b", Secure: true, HttpOnly: true}})
	if len(fs) != 3 || fs[0].ID != "cookie-a" {
		t.Fatalf("inesperado: %+v", fs)
	}
}

func TestTLSFindings(t *testing.T) {
	fs := tlsFindings(time.Now().Add(-time.Hour), tls.VersionTLS10)
	if fs[0].Severity != "high" || fs[1].Severity != "high" {
		t.Fatalf("inesperado: %+v", fs)
	}
	fs = tlsFindings(time.Now().Add(90*24*time.Hour), tls.VersionTLS13)
	if fs[0].Severity != "ok" || fs[1].Severity != "ok" {
		t.Fatalf("inesperado: %+v", fs)
	}
}
