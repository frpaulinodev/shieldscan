// Package scanner contiene los chequeos pasivos de seguridad. by FR · FRPROGRAMITY
package scanner

import (
	"context"
	"errors"
	"time"
)

type Finding struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Severity string `json:"severity"` // ok | low | medium | high
	Detail   string `json:"detail"`
	Fix      string `json:"fix,omitempty"`
	// Guides: cómo arreglarlo por plataforma (nginx, apache, cloudflare, vercel, wordpress).
	Guides map[string]string `json:"guides,omitempty"`
	Docs   string            `json:"docs,omitempty"`
	// DaysLeft: solo en el hallazgo "cert" (días hasta el vencimiento); lo usa el monitoreo.
	DaysLeft *int `json:"daysLeft,omitempty"`
}

type Report struct {
	URL       string    `json:"url"`
	Score     int       `json:"score"`
	Grade     string    `json:"grade"`
	ScannedAt time.Time `json:"scannedAt"`
	Findings  []Finding `json:"findings"`
}

// Check es un chequeo pasivo. Para agregar uno nuevo basta implementarlo
// y añadirlo a DefaultChecks, sin tocar el núcleo.
type Check interface {
	ID() string
	Run(ctx context.Context, t *Target) []Finding
}

// DefaultChecks devuelve los chequeos activos, en orden.
func DefaultChecks() []Check {
	return []Check{RedirectCheck{}, TLSCheck{}, HeadersCheck{}, LeakCheck{}, CookiesCheck{}, CSPCheck{}, MixedContentCheck{}, SecurityTxtCheck{}, DNSCheck{}, ChainCheck{}}
}

var penalty = map[string]int{"ok": 0, "low": 4, "medium": 10, "high": 20}

// Scan valida el destino y ejecuta todos los chequeos.
func Scan(ctx context.Context, raw string, checks []Check) (*Report, error) {
	t, err := NewTarget(raw)
	if err != nil {
		return nil, err
	}
	if err := CheckPublicHost(ctx, t.Host); err != nil {
		return nil, err
	}
	var all []Finding
	for _, c := range checks {
		all = append(all, c.Run(ctx, t)...)
	}
	if _, err := t.Fetch(ctx); err != nil {
		return nil, errors.New("el sitio no respondió")
	}
	all = Enrich(all)
	score, grade := Score(all)
	return &Report{URL: t.URL.String(), Score: score, Grade: grade, ScannedAt: time.Now().UTC(), Findings: all}, nil
}

// Score calcula la nota (0-100) y la letra a partir de los hallazgos.
func Score(fs []Finding) (int, string) {
	score := 100
	for _, f := range fs {
		score -= penalty[f.Severity]
	}
	if score < 0 {
		score = 0
	}
	for _, g := range []struct {
		min int
		g   string
	}{{90, "A"}, {80, "B"}, {65, "C"}, {50, "D"}} {
		if score >= g.min {
			return score, g.g
		}
	}
	return score, "F"
}
