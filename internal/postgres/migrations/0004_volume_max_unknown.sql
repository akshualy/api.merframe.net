-- +goose Up
ALTER TABLE prices
    ALTER COLUMN volume_30d_max DROP NOT NULL,
    ALTER COLUMN volume_30d_max DROP DEFAULT;

UPDATE prices SET volume_30d_max = NULL WHERE statistics_at < '2026-11-18 21:19:00+00';

-- +goose Down
UPDATE prices SET volume_30d_max = 0 WHERE volume_30d_max IS NULL;

ALTER TABLE prices
    ALTER COLUMN volume_30d_max SET DEFAULT 0,
    ALTER COLUMN volume_30d_max SET NOT NULL;
