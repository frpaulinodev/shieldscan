package scanner

import (
	"context"
	"net/http"
	"strings"
)

type RedirectCheck struct{}

func (RedirectCheck) ID() string { return "redirect" }

func (RedirectCheck) Run(ctx context.Context, t *Target) []Finding {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+t.Host, nil)
	if err != nil {
		return nil
	}
	r, err := newClient(false).Do(req)
	if err != nil {
		return nil
	}
	loc := r.Header.Get("Location")
	r.Body.Close()
	if r.StatusCode >= 300 && r.StatusCode < 400 && strings.HasPrefix(loc, "https://") {
		return []Finding{{"redirect", "Redirección a HTTPS", "ok", "HTTP redirige a HTTPS.", ""}}
	}
	return []Finding{{"redirect", "Redirección a HTTPS", "medium", "La versión HTTP no redirige a HTTPS.", "Configura un redirect 301 de http:// a https://."}}
}
