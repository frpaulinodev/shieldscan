-- ShieldScan · by FR · FRPROGRAMITY
-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email         text NOT NULL UNIQUE,
  password_hash text NOT NULL, -- argon2id
  plan          text NOT NULL DEFAULT 'free' CHECK (plan IN ('free','pro','agency')),
  created_at    timestamptz NOT NULL DEFAULT now(),
  deleted_at    timestamptz
);

CREATE TABLE sessions (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash text NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL
);

CREATE TABLE api_keys (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  key_hash     text NOT NULL UNIQUE, -- SHA-256
  prefix       text NOT NULL,
  last_used_at timestamptz,
  revoked_at   timestamptz
);

CREATE TABLE scans (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     uuid REFERENCES users(id) ON DELETE CASCADE,
  target_host text NOT NULL,
  score       int NOT NULL,
  grade       text NOT NULL,
  findings    jsonb NOT NULL DEFAULT '[]',
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX scans_user_created_idx ON scans (user_id, created_at);

CREATE TABLE monitors (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  target_host text NOT NULL,
  frequency   text NOT NULL CHECK (frequency IN ('weekly','daily')),
  last_run_at timestamptz,
  alert_email text NOT NULL
);
CREATE INDEX monitors_last_run_idx ON monitors (last_run_at);

CREATE TABLE subscriptions (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id            uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  stripe_customer_id text NOT NULL,
  stripe_sub_id      text NOT NULL UNIQUE,
  status             text NOT NULL,
  current_period_end timestamptz
);

-- key = ip_hash (con sal) o user_id; created_at permite borrar IPs a los 30 días
CREATE TABLE usage_daily (
  key        text NOT NULL,
  date       date NOT NULL,
  count      int NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (key, date)
);

CREATE TABLE audit_log (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    uuid REFERENCES users(id) ON DELETE SET NULL,
  action     text NOT NULL,
  metadata   jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE audit_log;
DROP TABLE usage_daily;
DROP TABLE subscriptions;
DROP TABLE monitors;
DROP TABLE scans;
DROP TABLE api_keys;
DROP TABLE sessions;
DROP TABLE users;
