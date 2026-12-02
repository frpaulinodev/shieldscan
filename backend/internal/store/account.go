package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// TermsVersion es la versión vigente de Términos y Privacidad que acepta el usuario al registrarse.
const TermsVersion = "2026-12-02"

// ErrTermsNotAccepted se devuelve si se intenta registrar sin aceptar los términos.
var ErrTermsNotAccepted = errors.New("store: hay que aceptar los Términos y la Política de Privacidad")

// CreateUserWithConsent crea el usuario y guarda cuándo y qué versión de los términos aceptó.
func (s *Store) CreateUserWithConsent(ctx context.Context, email, passwordHash string, accepted bool, now time.Time) (string, error) {
	if !accepted {
		return "", ErrTermsNotAccepted
	}
	var id string
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO users (email, password_hash, terms_accepted_at, terms_version) VALUES ($1,$2,$3,$4) RETURNING id`,
		email, passwordHash, now, TermsVersion).Scan(&id)
	return id, err
}

// UserBySession resuelve el usuario de una sesión vigente a partir del hash del token.
func (s *Store) UserBySession(ctx context.Context, tokenHash string, now time.Time) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx,
		`SELECT u.id FROM sessions s JOIN users u ON u.id=s.user_id
		 WHERE s.token_hash=$1 AND s.expires_at>$2 AND u.deleted_at IS NULL`, tokenHash, now).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// UserExport es la copia de datos personales de un usuario (derecho de acceso/exportación).
// Nunca incluye password_hash, hashes de sesión ni de API keys.
type UserExport struct {
	Email           string          `json:"email"`
	Plan            string          `json:"plan"`
	CreatedAt       time.Time       `json:"createdAt"`
	TermsAcceptedAt *time.Time      `json:"termsAcceptedAt,omitempty"`
	TermsVersion    string          `json:"termsVersion,omitempty"`
	Scans           []ExportScan    `json:"scans"`
	Monitors        []ExportMonitor `json:"monitors"`
}

// ExportScan es un escaneo dentro de la exportación.
type ExportScan struct {
	Host      string          `json:"host"`
	Score     int             `json:"score"`
	Grade     string          `json:"grade"`
	Findings  json.RawMessage `json:"findings"`
	CreatedAt time.Time       `json:"createdAt"`
}

// ExportMonitor es un monitor dentro de la exportación.
type ExportMonitor struct {
	Host       string     `json:"host"`
	Frequency  string     `json:"frequency"`
	LastRunAt  *time.Time `json:"lastRunAt,omitempty"`
	AlertEmail string     `json:"alertEmail"`
}

// ExportUser reúne todos los datos del usuario.
func (s *Store) ExportUser(ctx context.Context, userID string) (*UserExport, error) {
	e := &UserExport{Scans: []ExportScan{}, Monitors: []ExportMonitor{}}
	var accepted sql.NullTime
	var ver sql.NullString
	err := s.db.QueryRowContext(ctx,
		`SELECT email, plan, created_at, terms_accepted_at, terms_version FROM users WHERE id=$1 AND deleted_at IS NULL`, userID).
		Scan(&e.Email, &e.Plan, &e.CreatedAt, &accepted, &ver)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if accepted.Valid {
		e.TermsAcceptedAt = &accepted.Time
	}
	e.TermsVersion = ver.String
	if e.Scans, err = s.exportScans(ctx, userID); err != nil {
		return nil, err
	}
	if e.Monitors, err = s.exportMonitors(ctx, userID); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Store) exportScans(ctx context.Context, userID string) ([]ExportScan, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT target_host, score, grade, findings, created_at FROM scans WHERE user_id=$1 ORDER BY created_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ExportScan{}
	for rows.Next() {
		var x ExportScan
		var f []byte
		if err := rows.Scan(&x.Host, &x.Score, &x.Grade, &f, &x.CreatedAt); err != nil {
			return nil, err
		}
		x.Findings = f
		out = append(out, x)
	}
	return out, rows.Err()
}

func (s *Store) exportMonitors(ctx context.Context, userID string) ([]ExportMonitor, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT target_host, frequency, last_run_at, alert_email FROM monitors WHERE user_id=$1 ORDER BY target_host`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ExportMonitor{}
	for rows.Next() {
		var m ExportMonitor
		var last sql.NullTime
		if err := rows.Scan(&m.Host, &m.Frequency, &last, &m.AlertEmail); err != nil {
			return nil, err
		}
		if last.Valid {
			m.LastRunAt = &last.Time
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
