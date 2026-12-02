-- ShieldScan · by FR · FRPROGRAMITY
-- Contadores públicos de impacto: agregados, sin datos personales ni dominios en claro.
-- +goose Up
CREATE TABLE impact_stats (
  id                smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
  findings_detected bigint NOT NULL DEFAULT 0,
  scans_total       bigint NOT NULL DEFAULT 0,
  sites_improved    bigint NOT NULL DEFAULT 0
);
INSERT INTO impact_stats (id) VALUES (1);

CREATE TABLE impact_hosts (
  host_hash  text PRIMARY KEY, -- SHA-256 con sal; nunca el dominio
  last_score int NOT NULL,
  improved   boolean NOT NULL DEFAULT false,
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE impact_hosts;
DROP TABLE impact_stats;
