-- ShieldScan · by FR · FRPROGRAMITY
-- +goose Up
ALTER TABLE users ADD COLUMN terms_accepted_at timestamptz;
ALTER TABLE users ADD COLUMN terms_version text;

-- +goose Down
ALTER TABLE users DROP COLUMN terms_version;
ALTER TABLE users DROP COLUMN terms_accepted_at;
