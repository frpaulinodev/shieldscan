-- ShieldScan · by FR · FRPROGRAMITY — Fase 6: facturación, prueba gratis y webhooks idempotentes
-- +goose Up
ALTER TABLE users
  ADD COLUMN trial_ends_at     timestamptz,
  ADD COLUMN trial_notified_at timestamptz;

CREATE INDEX subscriptions_customer_idx ON subscriptions (stripe_customer_id);
CREATE INDEX subscriptions_user_idx ON subscriptions (user_id);

-- Un evento de Stripe se procesa una sola vez (idempotencia).
CREATE TABLE stripe_events (
  id           text PRIMARY KEY,
  type         text NOT NULL,
  processed_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE stripe_events;
DROP INDEX subscriptions_user_idx;
DROP INDEX subscriptions_customer_idx;
ALTER TABLE users DROP COLUMN trial_notified_at, DROP COLUMN trial_ends_at;
