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

// Monitor es una fila de la tabla monitors.
type Monitor struct {
	ID         string
	UserID     string
	Host       string
	Frequency  string // weekly | daily
	LastRunAt  *time.Time
	AlertEmail string
}

// DueMonitors devuelve los monitores que toca correr (nunca corridos, diarios > 1 d, semanales > 7 d).
func (s *Store) DueMonitors(ctx context.Context, now time.Time, limit int) ([]Monitor, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, target_host, frequency, last_run_at, alert_email FROM monitors
		 WHERE last_run_at IS NULL
		    OR (frequency='daily'  AND last_run_at <= $1)
		    OR (frequency='weekly' AND last_run_at <= $2)
		 ORDER BY last_run_at NULLS FIRST LIMIT $3`,
		now.Add(-24*time.Hour), now.Add(-7*24*time.Hour), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Monitor
	for rows.Next() {
		var m Monitor
		if err := rows.Scan(&m.ID, &m.UserID, &m.Host, &m.Frequency, &m.LastRunAt, &m.AlertEmail); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// PreviousScore devuelve la nota del último escaneo del usuario para ese host.
func (s *Store) PreviousScore(ctx context.Context, userID, host string) (int, bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT score FROM scans WHERE user_id=$1 AND target_host=$2 ORDER BY created_at DESC LIMIT 1`,
		userID, host).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return n, err == nil, err
}

// RecordRun marca el monitor como corrido y, si hay resultado, guarda el escaneo (misma transacción).
func (s *Store) RecordRun(ctx context.Context, m Monitor, score int, grade string, findingsJSON []byte, ok bool, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if ok {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO scans (user_id, target_host, score, grade, findings) VALUES ($1,$2,$3,$4,$5)`,
			m.UserID, m.Host, score, grade, findingsJSON); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE monitors SET last_run_at=$1 WHERE id=$2`, now, m.ID); err != nil {
		return err
	}
	return tx.Commit()
}

// PublicGrade devuelve la última nota de un host solo si algún usuario tiene un monitor sobre él
// (el dueño opta por mostrar el badge). Se usa en el badge público.
func (s *Store) PublicGrade(ctx context.Context, host string) (string, bool, error) {
	var g string
	err := s.db.QueryRowContext(ctx,
		`SELECT grade FROM scans WHERE target_host=$1
		   AND user_id IN (SELECT user_id FROM monitors WHERE target_host=$1)
		 ORDER BY created_at DESC LIMIT 1`, host).Scan(&g)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return g, err == nil, err
}
