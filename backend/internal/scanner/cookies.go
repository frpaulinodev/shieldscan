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
			f = append(f, Finding{"cookie-" + c.Name, "Cookie insegura: " + c.Name, "medium", "Le falta Secure y/o HttpOnly.", "Marca las cookies con Secure; HttpOnly; SameSite=Lax."})
		}
	}
	return f
}
