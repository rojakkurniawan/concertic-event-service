-- +goose Up
CREATE TABLE ticket_reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL,
    ticket_id UUID NOT NULL REFERENCES tickets (id),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    price NUMERIC(12, 0) NOT NULL,
    ticket_name VARCHAR(255) NOT NULL,
    event_name VARCHAR(200) NOT NULL,
    valid_on TIMESTAMPTZ NOT NULL,
    status VARCHAR(50) NOT NULL CHECK (status IN ('held', 'consumed', 'released')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (order_id, ticket_id)
);

CREATE INDEX ticket_reservations_order_id_idx
    ON ticket_reservations (order_id);

-- +goose Down
DROP TABLE IF EXISTS ticket_reservations;
