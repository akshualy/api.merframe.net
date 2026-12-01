-- +goose Up
ALTER TABLE riven ADD COLUMN trash_prices_updated_at timestamptz;
ALTER TABLE riven ADD COLUMN trash_prices jsonb NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE riven DROP COLUMN trash_prices;
ALTER TABLE riven DROP COLUMN trash_prices_updated_at;
