package scanner

import (
	"context"
	"net/http"
	"strings"
)

type HeadersCheck struct{}

func (HeadersCheck) ID() string { return "headers" }

var securityHeaders = []struct{ name, sev, fix string }{
	{"Strict-Transport-Security", "medium", "Añade: Strict-Transport-Security: max-age=31536000; includeSubDomains"},
	{"Content-Security-Policy", "medium", "Define una CSP, p. ej.: default-src 'self'"},
	{"X-Frame-Options", "low", "Añade: X-Frame-Options: DENY (evita clickjacking)"},
	{"X-Content-Type-Options", "low", "Añade: X-Content-Type-Options: nosniff"},
	{"Referrer-Policy", "low", "Añade: Referrer-Policy: strict-origin-when-cross-origin"},
	{"Permissions-Policy", "low", "Añade: Permissions-Policy: camera=(), microphone=(), geolocation=()"},
}

func (HeadersCheck) Run(ctx context.Context, t *Target) []Finding {
	r, err := t.Fetch(ctx)
	if err != nil {
		return nil
	}
	return headerFindings(r.Header)
}

func headerFindings(h http.Header) []Finding {
	var f []Finding
	for _, hd := range securityHeaders {
		if h.Get(hd.name) != "" {
			f = append(f, Finding{ID: "hdr-" + hd.name, Title: hd.name, Severity: "ok", Detail: "Presente.", Fix: ""})
		} else {
			f = append(f, Finding{ID: "hdr-" + hd.name, Title: hd.name, Severity: hd.sev, Detail: "Falta esta cabecera.", Fix: hd.fix})
		}
	}
	return f
}

// LeakCheck detecta versiones de servidor expuestas.
type LeakCheck struct{}

func (LeakCheck) ID() string { return "leak" }

func (LeakCheck) Run(ctx context.Context, t *Target) []Finding {
	r, err := t.Fetch(ctx)
	if err != nil {
		return nil
	}
	if s := r.Header.Get("Server") + r.Header.Get("X-Powered-By"); strings.ContainsAny(s, "0123456789") {
		return []Finding{{ID: "leak", Title: "Versión del servidor expuesta", Severity: "low", Detail: "Revela: " + s, Fix: "Oculta versiones (server_tokens off / quitar X-Powered-By)."}}
	}
	return nil
}
