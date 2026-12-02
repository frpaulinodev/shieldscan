package httpapi

import (
	"context"
	"log/slog"
	"net/http"

	"shieldscan/internal/store"
)

// ImpactSource guarda y entrega los contadores públicos de impacto (lo implementa *store.Store).
type ImpactSource interface {
	RecordImpact(ctx context.Context, hostHash string, score, findings int) error
	ImpactTotals(ctx context.Context) (store.Impact, error)
}

// SetImpactSource habilita el contador público; sin fuente devuelve ceros.
func (s *Server) SetImpactSource(i ImpactSource, salt string) { s.impact, s.impactSalt = i, salt }

func (s *Server) recordImpact(ctx context.Context, host string, score, findings int) {
	if s.impact == nil {
		return
	}
	if err := s.impact.RecordImpact(ctx, store.HashIP(s.impactSalt, host), score, findings); err != nil {
		slog.Warn("no se pudo registrar el impacto", "err", err)
	}
}

func (s *Server) handleImpact(w http.ResponseWriter, r *http.Request) {
	var t store.Impact
	if s.impact != nil {
		var err error
		if t, err = s.impact.ImpactTotals(r.Context()); err != nil {
			slog.Warn("impacto no disponible", "err", err)
			writeError(w, http.StatusServiceUnavailable, "Contadores no disponibles")
			return
		}
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, t)
}
