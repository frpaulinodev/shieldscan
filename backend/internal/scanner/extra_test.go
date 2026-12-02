package scanner

import (
	"context"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func sev(fs []Finding) string {
	if len(fs) == 0 {
		return ""
	}
	return fs[0].Severity
}

func TestCSP(t *testing.T) {
	if len(cspFindings("")) != 0 {
		t.Error("sin CSP no debe reportar")
	}
	if fs := cspFindings("default-src 'self' *; script-src 'unsafe-inline'"); len(fs) != 2 || fs[0].Severity != "medium" {
		t.Errorf("%+v", fs)
	}
	if sev(cspFindings("default-src 'self'")) != "ok" {
		t.Error("CSP buena debe ser ok")
	}
}

func TestMixed(t *testing.T) {
	if sev(mixedFindings([]byte(`<img src="https://a/b.png">`))) != "ok" {
		t.Error("esperaba ok")
	}
	if sev(mixedFindings([]byte(`<script src='http://x/a.js'></script>`))) != "medium" {
		t.Error("esperaba medium")
	}
}

func TestSecurityTxt(t *testing.T) {
	if sev(securityTxtFindings(200, []byte("Contact: mailto:a@b.c"))) != "ok" || sev(securityTxtFindings(404, nil)) != "low" {
		t.Error("security.txt")
	}
}

func TestDNSFindings(t *testing.T) {
	cases := []struct {
		fs   []Finding
		want string
	}{
		{spfFindings([]string{"v=spf1 -all"}), "ok"}, {spfFindings([]string{"v=spf1 +all"}), "high"}, {spfFindings(nil), "medium"},
		{dmarcFindings([]string{"v=DMARC1; p=reject"}), "ok"}, {dmarcFindings([]string{"v=DMARC1; p=none"}), "low"}, {dmarcFindings(nil), "medium"},
		{caaFindings([]string{"0 issue x"}), "ok"}, {caaFindings(nil), "low"},
		{dnssecFindings(true), "ok"}, {dnssecFindings(false), "low"},
	}
	for i, c := range cases {
		if sev(c.fs) != c.want {
			t.Errorf("caso %d: %+v", i, c.fs)
		}
	}
}

func TestDoH(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"AD": true, "Answer": []map[string]any{{"type": 257, "data": "0 issue x"}}})
	}))
	defer srv.Close()
	old, oc := dohBase, http.DefaultClient
	dohBase, http.DefaultClient = srv.URL, srv.Client()
	defer func() { dohBase, http.DefaultClient = old, oc }()
	a, ad, err := dohQuery(context.Background(), "x.com", "CAA")
	if err != nil || !ad || len(a) != 1 {
		t.Fatalf("%v %v %v", a, ad, err)
	}
}

func TestChain(t *testing.T) {
	self := &x509.Certificate{Subject: pkix.Name{CommonName: "a"}, Issuer: pkix.Name{CommonName: "a"}}
	ca := &x509.Certificate{Subject: pkix.Name{CommonName: "R3"}, Issuer: pkix.Name{CommonName: "Root"}}
	leaf := &x509.Certificate{Subject: pkix.Name{CommonName: "x"}, Issuer: pkix.Name{CommonName: "R3"}}
	if sev(chainFindings([]*x509.Certificate{self})) != "high" || sev(chainFindings([]*x509.Certificate{leaf})) != "low" || sev(chainFindings([]*x509.Certificate{leaf, ca})) != "ok" {
		t.Error("cadena")
	}
}

func TestEnrich(t *testing.T) {
	fs := Enrich([]Finding{{ID: "hdr-X-Frame-Options", Severity: "low"}, {ID: "samesite-a", Severity: "low"}, {ID: "x", Severity: "ok"}})
	for _, k := range []string{"nginx", "apache", "cloudflare", "vercel", "wordpress"} {
		if fs[0].Guides[k] == "" || fs[1].Guides[k] == "" {
			t.Errorf("falta guía %s", k)
		}
	}
	if fs[0].Docs == "" || fs[2].Guides != nil {
		t.Error("docs/ok")
	}
}
