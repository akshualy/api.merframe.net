-- +goose Up
ALTER TABLE prices
    ADD COLUMN trade_reference double precision,
    ADD COLUMN trade_reference_max double precision,
    ADD COLUMN volume_30d_max integer NOT NULL DEFAULT 0,
    ADD COLUMN mark double precision,
    ADD COLUMN mark_max double precision,
    ADD COLUMN bid double precision,
    ADD COLUMN bid_max double precision;

-- +goose Down
ALTER TABLE prices
    DROP COLUMN bid_max,
    DROP COLUMN bid,
    DROP COLUMN mark_max,
    DROP COLUMN mark,
    DROP COLUMN volume_30d_max,
    DROP COLUMN trade_reference_max,
    DROP COLUMN trade_reference;
