package store

import (
	"context"
	"database/sql"
	"errors"
)

// Impact son los contadores públicos de impacto (Fase 10).
type Impact struct {
	FindingsDetected int64 `json:"findingsDetected"`
	ScansTotal       int64 `json:"scansTotal"`
	SitesImproved    int64 `json:"sitesImproved"`
}

// RecordImpact suma un escaneo. hostHash es el hash con sal del dominio. Un sitio "mejora" la
// primera vez que su nota sube respecto al escaneo anterior; solo se cuenta una vez por sitio.
func (s *Store) RecordImpact(ctx context.Context, hostHash string, score, findings int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var last int
	var improved bool
	err = tx.QueryRowContext(ctx, `SELECT last_score, improved FROM impact_hosts WHERE host_hash=$1 FOR UPDATE`, hostHash).
		Scan(&last, &improved)
	newlyImproved := false
	switch {
	case errors.Is(err, sql.ErrNoRows):
		_, err = tx.ExecContext(ctx, `INSERT INTO impact_hosts (host_hash, last_score) VALUES ($1,$2)`, hostHash, score)
	case err == nil:
		newlyImproved = !improved && score > last
		_, err = tx.ExecContext(ctx, `UPDATE impact_hosts SET last_score=$2, improved=$3, updated_at=now() WHERE host_hash=$1`,
			hostHash, score, improved || newlyImproved)
	}
	if err != nil {
		return err
	}
	inc := 0
	if newlyImproved {
		inc = 1
	}
	if _, err = tx.ExecContext(ctx,
		`UPDATE impact_stats SET findings_detected=findings_detected+$1, scans_total=scans_total+1, sites_improved=sites_improved+$2 WHERE id=1`,
		findings, inc); err != nil {
		return err
	}
	return tx.Commit()
}

// ImpactTotals devuelve los contadores públicos.
func (s *Store) ImpactTotals(ctx context.Context) (Impact, error) {
	var i Impact
	err := s.db.QueryRowContext(ctx,
		`SELECT findings_detected, scans_total, sites_improved FROM impact_stats WHERE id=1`).
		Scan(&i.FindingsDetected, &i.ScansTotal, &i.SitesImproved)
	return i, err
}

// PurgeImpactHosts borra hashes de sitios sin actividad (retención de 30 días, como las IPs).
func (s *Store) PurgeImpactHosts(ctx context.Context) (int64, error) {
	r, err := s.db.ExecContext(ctx, `DELETE FROM impact_hosts WHERE updated_at < now() - interval '30 days'`)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}
