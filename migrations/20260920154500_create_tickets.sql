-- +goose Up
CREATE TABLE tickets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL REFERENCES events (id),
    category VARCHAR(100),
    name VARCHAR(255) NOT NULL,
    price NUMERIC(12, 0) NOT NULL,
    stock INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(50) CHECK (status IS NULL OR status IN ('paused', 'ended')),
    is_bundle BOOLEAN NOT NULL DEFAULT FALSE,
    bundle_amount INTEGER NOT NULL DEFAULT 1,
    max_per_transaction INTEGER NOT NULL DEFAULT 1,
    valid_on TIMESTAMPTZ NOT NULL,
    sale_starts_at TIMESTAMPTZ,
    sale_ends_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX tickets_event_id_idx
    ON tickets (event_id)
    WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS tickets;
