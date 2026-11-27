-- +goose Up
CREATE TABLE IF NOT EXISTS products(id TEXT PRIMARY KEY DEFAULT md5(random()::text||clock_timestamp()::text),name TEXT NOT NULL,description TEXT NOT NULL DEFAULT '',image_id TEXT,price BIGINT NOT NULL,currency_id INTEGER NOT NULL,rating INTEGER NOT NULL DEFAULT 0,category_id TEXT NOT NULL,specification TEXT NOT NULL DEFAULT '',created_at TIMESTAMPTZ NOT NULL DEFAULT now(),updated_at TIMESTAMPTZ);
-- +goose Down
DROP TABLE IF EXISTS products;
