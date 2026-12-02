// Package store: acceso a datos. by FR · FRPROGRAMITY
package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

// Retención de datos (Fase 2).
const (
	AnonScanTTL = 7 * 24 * time.Hour
	IPHashTTL   = 30 * 24 * time.Hour
)

// ErrNotFound se devuelve cuando no existe el registro.
var ErrNotFound = errors.New("store: no encontrado")

// Store envuelve *sql.DB (el driver pgx se registra en cmd/api).
type Store struct{ db *sql.DB }

func New(db *sql.DB) *Store { return &Store{db: db} }

// HashIP devuelve SHA-256(sal|ip) en hex; las IPs nunca se guardan en claro.
func HashIP(salt, ip string) string {
	sum := sha256.Sum256([]byte(salt + "|" + ip))
	return hex.EncodeToString(sum[:])
}

// nullable convierte "" en NULL.
func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// CreateUser inserta un usuario (el hash argon2id lo calcula internal/auth).
func (s *Store) CreateUser(ctx context.Context, email, passwordHash string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1,$2) RETURNING id`,
		email, passwordHash).Scan(&id)
	return id, err
}

// SaveScan guarda un escaneo; userID vacío = anónimo.
func (s *Store) SaveScan(ctx context.Context, userID, host string, score int, grade string, findingsJSON []byte) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO scans (user_id, target_host, score, grade, findings) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		nullable(userID), host, score, grade, findingsJSON).Scan(&id)
	return id, err
}

// ScanRow es una fila del historial.
type ScanRow struct {
	ID        string
	Host      string
	Score     int
	Grade     string
	CreatedAt time.Time
}

// ListScans devuelve el historial de un usuario, el más reciente primero.
func (s *Store) ListScans(ctx context.Context, userID string, limit int) ([]ScanRow, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, target_host, score, grade, created_at FROM scans
		 WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ScanRow
	for rows.Next() {
		var r ScanRow
		if err := rows.Scan(&r.ID, &r.Host, &r.Score, &r.Grade, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// IncrementUsage suma 1 al contador diario de una clave (ip_hash o user_id).
func (s *Store) IncrementUsage(ctx context.Context, key string, day time.Time) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO usage_daily (key, date, count) VALUES ($1,$2,1)
		 ON CONFLICT (key, date) DO UPDATE SET count = usage_daily.count + 1
		 RETURNING count`, key, day.UTC().Format("2006-01-02")).Scan(&n)
	return n, err
}

// Audit registra una acción en audit_log.
func (s *Store) Audit(ctx context.Context, userID, action string, metaJSON []byte) error {
	if metaJSON == nil {
		metaJSON = []byte("{}")
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO audit_log (user_id, action, metadata) VALUES ($1,$2,$3)`,
		nullable(userID), action, metaJSON)
	return err
}

// Cleanup borra escaneos anónimos > 7 días y contadores por IP > 30 días.
func (s *Store) Cleanup(ctx context.Context, now time.Time) (scans, usage int64, err error) {
	r, err := s.db.ExecContext(ctx,
		`DELETE FROM scans WHERE user_id IS NULL AND created_at < $1`, now.Add(-AnonScanTTL))
	if err != nil {
		return 0, 0, err
	}
	scans, _ = r.RowsAffected()
	r, err = s.db.ExecContext(ctx,
		`DELETE FROM usage_daily WHERE created_at < $1`, now.Add(-IPHashTTL))
	if err != nil {
		return scans, 0, err
	}
	usage, _ = r.RowsAffected()
	return scans, usage, nil
}

// DeleteUser borra la cuenta y, por cascada, sus escaneos, sesiones, claves y monitores.
func (s *Store) DeleteUser(ctx context.Context, userID string) error {
	r, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE id=$1`, userID)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
