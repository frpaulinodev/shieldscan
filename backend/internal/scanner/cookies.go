package scanner

import (
	"context"
	"net/http"
)

type CookiesCheck struct{}

func (CookiesCheck) ID() string { return "cookies" }

func (CookiesCheck) Run(ctx context.Context, t *Target) []Finding {
	r, err := t.Fetch(ctx)
	if err != nil {
		return nil
	}
	return cookieFindings(r.Cookies)
}

func cookieFindings(cs []*http.Cookie) []Finding {
	var f []Finding
	for _, c := range cs {
		if !c.Secure || !c.HttpOnly {
			f = append(f, Finding{ID: "cookie-" + c.Name, Title: "Cookie insegura: " + c.Name, Severity: "medium", Detail: "Le falta Secure y/o HttpOnly.", Fix: "Marca las cookies con Secure; HttpOnly; SameSite=Lax."})
		}
		if c.SameSite == 0 {
			f = append(f, Finding{ID: "samesite-" + c.Name, Title: "Cookie sin SameSite: " + c.Name, Severity: "low", Detail: "No define SameSite; el navegador decide y puede exponerla a CSRF.", Fix: "Añade SameSite=Lax (o Strict)."})
		}
	}
	return f
}
