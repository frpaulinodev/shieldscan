package scanner

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// ---- CSP: calidad ----

type CSPCheck struct{}

func (CSPCheck) ID() string { return "csp" }

func (CSPCheck) Run(ctx context.Context, t *Target) []Finding {
	r, err := t.Fetch(ctx)
	if err != nil {
		return nil
	}
	return cspFindings(r.Header.Get("Content-Security-Policy"))
}

func cspFindings(csp string) []Finding {
	if csp == "" {
		return nil // la ausencia ya la reporta HeadersCheck
	}
	var f []Finding
	for _, d := range strings.Split(csp, ";") {
		parts := strings.Fields(d)
		if len(parts) < 2 || (parts[0] != "default-src" && parts[0] != "script-src") {
			continue
		}
		for _, v := range parts[1:] {
			switch v {
			case "'unsafe-inline'":
				f = append(f, Finding{ID: "csp-unsafe-inline", Title: "CSP débil: unsafe-inline", Severity: "medium", Detail: "En " + parts[0] + " permite scripts en línea, lo que anula la protección contra XSS.", Fix: "Quita 'unsafe-inline' y usa nonces o hashes."})
			case "*":
				f = append(f, Finding{ID: "csp-wildcard", Title: "CSP débil: comodín *", Severity: "medium", Detail: "En " + parts[0] + " permite cargar recursos desde cualquier origen.", Fix: "Lista solo los orígenes que necesitas."})
			}
		}
	}
	if len(f) == 0 {
		f = append(f, Finding{ID: "csp-quality", Title: "Calidad de la CSP", Severity: "ok", Detail: "Sin unsafe-inline ni comodines."})
	}
	return f
}

// ---- Contenido mixto ----

type MixedContentCheck struct{}

func (MixedContentCheck) ID() string { return "mixed" }

var mixedRe = regexp.MustCompile(`(?i)<(?:script|img|iframe|link|source|audio|video)\b[^>]*?\b(?:src|href)\s*=\s*["']?http://[^"'\s>]+`)

func (MixedContentCheck) Run(ctx context.Context, t *Target) []Finding {
	r, err := t.Fetch(ctx)
	if err != nil {
		return nil
	}
	return mixedFindings(r.Body)
}

func mixedFindings(body []byte) []Finding {
	n := len(mixedRe.FindAll(body, -1))
	if n == 0 {
		return []Finding{{ID: "mixed", Title: "Contenido mixto", Severity: "ok", Detail: "No se cargan recursos http:// en la página."}}
	}
	return []Finding{{ID: "mixed", Title: "Contenido mixto", Severity: "medium", Detail: fmt.Sprintf("%d recurso(s) se cargan por http:// dentro de una página https://.", n), Fix: "Cambia esas URL a https:// (o a rutas relativas)."}}
}

// ---- security.txt ----

type SecurityTxtCheck struct{}

func (SecurityTxtCheck) ID() string { return "securitytxt" }

func (SecurityTxtCheck) Run(ctx context.Context, t *Target) []Finding {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+t.Host+"/.well-known/security.txt", nil)
	if err != nil {
		return nil
	}
	resp, err := newClient(true).Do(req)
	if err != nil {
		return securityTxtFindings(0, nil)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	return securityTxtFindings(resp.StatusCode, b)
}

func securityTxtFindings(status int, body []byte) []Finding {
	if status == 200 && strings.Contains(strings.ToLower(string(body)), "contact:") {
		return []Finding{{ID: "securitytxt", Title: "security.txt", Severity: "ok", Detail: "Presente con campo Contact."}}
	}
	return []Finding{{ID: "securitytxt", Title: "security.txt", Severity: "low", Detail: "No hay /.well-known/security.txt válido.", Fix: "Publica /.well-known/security.txt con Contact: y Expires: (ver securitytxt.org)."}}
}

// ---- DNS: SPF, DMARC, CAA, DNSSEC ----

type DNSCheck struct{}

func (DNSCheck) ID() string { return "dns" }

func (DNSCheck) Run(ctx context.Context, t *Target) []Finding {
	txt, _ := net.DefaultResolver.LookupTXT(ctx, t.Host)
	dmarc, _ := net.DefaultResolver.LookupTXT(ctx, "_dmarc."+t.Host)
	f := append(spfFindings(txt), dmarcFindings(dmarc)...)
	if caa, _, err := dohQuery(ctx, t.Host, "CAA"); err == nil {
		f = append(f, caaFindings(caa)...)
	}
	if _, ad, err := dohQuery(ctx, t.Host, "A"); err == nil {
		f = append(f, dnssecFindings(ad)...)
	}
	return f
}

func spfFindings(txt []string) []Finding {
	for _, r := range txt {
		if strings.HasPrefix(strings.ToLower(r), "v=spf1") {
			if strings.Contains(r, "+all") {
				return []Finding{{ID: "spf", Title: "SPF", Severity: "high", Detail: "El SPF termina en +all: cualquiera puede enviar correo como tu dominio.", Fix: "Termina con -all o ~all."}}
			}
			return []Finding{{ID: "spf", Title: "SPF", Severity: "ok", Detail: "Registro SPF presente."}}
		}
	}
	return []Finding{{ID: "spf", Title: "SPF", Severity: "medium", Detail: "No hay registro SPF; es fácil suplantar tu correo.", Fix: "Crea un TXT: v=spf1 include:<tu-proveedor> -all"}}
}

func dmarcFindings(txt []string) []Finding {
	for _, r := range txt {
		l := strings.ToLower(strings.ReplaceAll(r, " ", ""))
		if strings.HasPrefix(l, "v=dmarc1") {
			if strings.Contains(l, "p=none") {
				return []Finding{{ID: "dmarc", Title: "DMARC", Severity: "low", Detail: "DMARC en modo p=none: solo monitorea, no bloquea.", Fix: "Sube a p=quarantine o p=reject cuando los informes estén limpios."}}
			}
			return []Finding{{ID: "dmarc", Title: "DMARC", Severity: "ok", Detail: "Política DMARC activa."}}
		}
	}
	return []Finding{{ID: "dmarc", Title: "DMARC", Severity: "medium", Detail: "No hay registro DMARC.", Fix: "Crea un TXT en _dmarc: v=DMARC1; p=quarantine; rua=mailto:dmarc@tudominio.com"}}
}

func caaFindings(records []string) []Finding {
	if len(records) == 0 {
		return []Finding{{ID: "caa", Title: "CAA", Severity: "low", Detail: "Sin registros CAA: cualquier autoridad puede emitir certificados.", Fix: `Añade un registro CAA: 0 issue "letsencrypt.org"`}}
	}
	return []Finding{{ID: "caa", Title: "CAA", Severity: "ok", Detail: "Registros CAA presentes."}}
}

func dnssecFindings(ad bool) []Finding {
	if ad {
		return []Finding{{ID: "dnssec", Title: "DNSSEC", Severity: "ok", Detail: "Respuestas DNS validadas con DNSSEC."}}
	}
	return []Finding{{ID: "dnssec", Title: "DNSSEC", Severity: "low", Detail: "El dominio no está firmado con DNSSEC.", Fix: "Activa DNSSEC en tu registrador/DNS (en Cloudflare: DNS > Settings > DNSSEC)."}}
}

var dohBase = "https://dns.google/resolve"

// dohQuery consulta DNS por HTTPS (la stdlib no soporta CAA ni el bit AD).
func dohQuery(ctx context.Context, name, typ string) (answers []string, ad bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dohBase+"?name="+url.QueryEscape(name)+"&type="+typ, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Accept", "application/dns-json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()
	var out struct {
		AD     bool `json:"AD"`
		Answer []struct {
			Type int    `json:"type"`
			Data string `json:"data"`
		} `json:"Answer"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out); err != nil {
		return nil, false, err
	}
	want := map[string]int{"CAA": 257, "A": 1}[typ]
	for _, a := range out.Answer {
		if a.Type == want {
			answers = append(answers, a.Data)
		}
	}
	return answers, out.AD, nil
}

// ---- Cadena del certificado y emisor ----

type ChainCheck struct{}

func (ChainCheck) ID() string { return "chain" }

func (ChainCheck) Run(ctx context.Context, t *Target) []Finding {
	d := &tls.Dialer{NetDialer: safeDialer(), Config: &tls.Config{ServerName: t.Host, RootCAs: testRoots, MinVersion: tls.VersionTLS12}}
	conn, err := d.DialContext(ctx, "tcp", tlsAddr(t.Host))
	if err != nil {
		return nil // TLSCheck ya reporta el fallo
	}
	st := conn.(*tls.Conn).ConnectionState()
	conn.Close()
	return chainFindings(st.PeerCertificates)
}

func chainFindings(certs []*x509.Certificate) []Finding {
	if len(certs) == 0 {
		return nil
	}
	leaf := certs[0]
	issuer := leaf.Issuer.CommonName
	if issuer == "" && len(leaf.Issuer.Organization) > 0 {
		issuer = leaf.Issuer.Organization[0]
	}
	if leaf.Issuer.String() == leaf.Subject.String() {
		return []Finding{{ID: "chain", Title: "Cadena del certificado", Severity: "high", Detail: "Certificado autofirmado.", Fix: "Usa un certificado de una CA pública (Let's Encrypt es gratis)."}}
	}
	if len(certs) < 2 {
		return []Finding{{ID: "chain", Title: "Cadena del certificado", Severity: "low", Detail: "Emisor: " + issuer + ". El servidor no envía certificados intermedios.", Fix: "Instala el fullchain.pem (certificado + intermedios)."}}
	}
	return []Finding{{ID: "chain", Title: "Cadena del certificado", Severity: "ok", Detail: fmt.Sprintf("Emisor: %s; cadena de %d certificados.", issuer, len(certs))}}
}
