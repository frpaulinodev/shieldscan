package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"shieldscan/internal/billing"
)

// BeginEvent registra el evento de Stripe; first=false si ya estaba (idempotencia).
func (s *Store) BeginEvent(ctx context.Context, id, typ string) (bool, error) {
	r, err := s.db.ExecContext(ctx, `INSERT INTO stripe_events (id, type) VALUES ($1,$2) ON CONFLICT (id) DO NOTHING`, id, typ)
	if err != nil {
		return false, err
	}
	n, _ := r.RowsAffected()
	return n == 1, nil
}

// ForgetEvent permite a Stripe reintentar un evento cuyo procesamiento falló.
func (s *Store) ForgetEvent(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM stripe_events WHERE id=$1`, id)
	return err
}

// UserIDByCustomer busca el usuario dueño de un cliente de Stripe.
func (s *Store) UserIDByCustomer(ctx context.Context, customerID string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT user_id FROM subscriptions WHERE stripe_customer_id=$1 LIMIT 1`, customerID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// UpsertSubscription guarda la suscripción y fija users.plan según el plan que otorga.
func (s *Store) UpsertSubscription(ctx context.Context, sub billing.Subscription) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO subscriptions (user_id, stripe_customer_id, stripe_sub_id, status, current_period_end)
		 VALUES ($1,$2,$3,$4,$5)
		 ON CONFLICT (stripe_sub_id) DO UPDATE SET status=EXCLUDED.status,
		   current_period_end=COALESCE(EXCLUDED.current_period_end, subscriptions.current_period_end)`,
		sub.UserID, sub.CustomerID, sub.SubID, sub.Status, sub.PeriodEnd); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET plan=$2 WHERE id=$1`, sub.UserID, sub.GrantedPlan()); err != nil {
		return err
	}
	return tx.Commit()
}

// AccountByID devuelve el usuario visto desde la facturación.
func (s *Store) AccountByID(ctx context.Context, userID string) (billing.Account, error) {
	var a billing.Account
	var trial sql.NullTime
	var cust sql.NullString
	err := s.db.QueryRowContext(ctx,
		`SELECT u.id, u.email, u.plan, u.trial_ends_at,
		   (SELECT stripe_customer_id FROM subscriptions WHERE user_id=u.id ORDER BY current_period_end DESC NULLS LAST LIMIT 1)
		 FROM users u WHERE u.id=$1 AND u.deleted_at IS NULL`, userID).Scan(&a.ID, &a.Email, &a.Plan, &trial, &cust)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNotFound
	}
	if trial.Valid {
		a.TrialEndsAt = &trial.Time
	}
	a.CustomerID = cust.String
	return a, err
}

// StartTrial inicia la prueba de Pro (7 días, sin tarjeta) una sola vez por cuenta.
func (s *Store) StartTrial(ctx context.Context, userID string, now time.Time, days int) (time.Time, error) {
	end := now.Add(time.Duration(days) * 24 * time.Hour)
	r, err := s.db.ExecContext(ctx,
		`UPDATE users SET trial_ends_at=$2 WHERE id=$1 AND trial_ends_at IS NULL AND plan='free' AND deleted_at IS NULL`, userID, end)
	if err != nil {
		return time.Time{}, err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return time.Time{}, billing.ErrTrialUsed
	}
	return end, nil
}

// TrialsEnding lista cuentas gratis con prueba vigente que termina antes de `before` y sin aviso enviado.
func (s *Store) TrialsEnding(ctx context.Context, now, before time.Time) ([]billing.Account, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, email, plan, trial_ends_at FROM users
		 WHERE plan='free' AND deleted_at IS NULL AND trial_notified_at IS NULL
		   AND trial_ends_at > $1 AND trial_ends_at <= $2`, now, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []billing.Account
	for rows.Next() {
		var a billing.Account
		var t time.Time
		if err := rows.Scan(&a.ID, &a.Email, &a.Plan, &t); err != nil {
			return nil, err
		}
		a.TrialEndsAt = &t
		out = append(out, a)
	}
	return out, rows.Err()
}

// MarkTrialNotified evita avisar dos veces.
func (s *Store) MarkTrialNotified(ctx context.Context, userID string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET trial_notified_at=$2 WHERE id=$1`, userID, now)
	return err
}

// UserByEmail devuelve id y hash de contraseña para el login.
func (s *Store) UserByEmail(ctx context.Context, email string) (id, hash string, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT id, password_hash FROM users WHERE email=$1 AND deleted_at IS NULL`, email).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", ErrNotFound
	}
	return
}

// CreateSession guarda una sesión (solo el hash del token).
func (s *Store) CreateSession(ctx context.Context, userID, tokenHash string, expires time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO sessions (user_id, token_hash, expires_at) VALUES ($1,$2,$3)`, userID, tokenHash, expires)
	return err
}

// DeleteSession cierra una sesión.
func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash=$1`, tokenHash)
	return err
}

// CountMonitors cuenta los monitores del usuario.
func (s *Store) CountMonitors(ctx context.Context, userID string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM monitors WHERE user_id=$1`, userID).Scan(&n)
	return n, err
}

// CreateMonitor crea un monitor.
func (s *Store) CreateMonitor(ctx context.Context, userID, host, freq, email string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO monitors (user_id, target_host, frequency, alert_email) VALUES ($1,$2,$3,$4) RETURNING id`,
		userID, host, freq, email).Scan(&id)
	return id, err
}

// CreateAPIKey guarda el hash de una API key (el texto plano se muestra una sola vez).
func (s *Store) CreateAPIKey(ctx context.Context, userID, prefix, hash string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO api_keys (user_id, key_hash, prefix) VALUES ($1,$2,$3)`, userID, hash, prefix)
	return err
}

// UserByAPIKey resuelve el usuario de una API key vigente y marca su último uso.
func (s *Store) UserByAPIKey(ctx context.Context, hash string, now time.Time) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx,
		`UPDATE api_keys SET last_used_at=$2 WHERE key_hash=$1 AND revoked_at IS NULL RETURNING user_id`, hash, now).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}
