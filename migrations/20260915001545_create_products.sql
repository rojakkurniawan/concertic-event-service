-- +goose Up
CREATE TABLE products (
    id UUID PRIMARY KEY,
    organizer_id UUID NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    venue VARCHAR(200) NOT NULL,
    starts_at TIMESTAMPTZ NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT products_status_check
        CHECK (status IN ('draft', 'published', 'cancelled'))
);

CREATE INDEX products_organizer_id_idx ON products (organizer_id) WHERE deleted_at IS NULL;

INSERT INTO products (
    id,
    organizer_id,
    title,
    description,
    venue,
    starts_at,
    status
) VALUES (
    '11111111-1111-1111-1111-111111111111',
    '22222222-2222-2222-2222-222222222222',
    'Summer Night Live',
    'An outdoor concert in Jakarta.',
    'Istora Senayan',
    '2026-07-01T12:00:00Z',
    'published'
);

-- +goose Down
DROP TABLE IF EXISTS products;