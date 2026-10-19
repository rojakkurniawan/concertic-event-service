-- Ticket tables for Event Service.
-- event_id is a foreign key to events.id. Tickets are not cascade-deleted;
-- archive the event (deleted_at) instead of removing rows.
--
-- status is set by the application:
--   not_started | on_sale | paused | sold_out | ended
-- sold_out = inventory is 0
-- ended    = sale window closed (stock may still be left)
--
-- bundle_amount 0 from source data is stored as 1 (non-bundle).

CREATE TABLE tickets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL REFERENCES events (id),
    category VARCHAR(100),
    name VARCHAR(255) NOT NULL,
    price NUMERIC(12, 2) NOT NULL,
    stock INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(50) NOT NULL DEFAULT 'not_started',
    is_bundle BOOLEAN NOT NULL DEFAULT FALSE,
    bundle_amount INTEGER NOT NULL DEFAULT 1,
    max_per_transaction INTEGER NOT NULL DEFAULT 1,
    sale_starts_at TIMESTAMPTZ,
    sale_ends_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX tickets_event_id_idx
    ON tickets (event_id)
    WHERE deleted_at IS NULL;
