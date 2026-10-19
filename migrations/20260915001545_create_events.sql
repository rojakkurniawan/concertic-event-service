-- +goose Up
CREATE TABLE events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id UUID NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    banner_url TEXT,
    venue VARCHAR(200) NOT NULL,
    city VARCHAR(100),
    province VARCHAR(100),
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ,
    status VARCHAR(50) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX events_organizer_id_idx
    ON events (organizer_id)
    WHERE deleted_at IS NULL;

CREATE INDEX events_status_starts_at_idx
    ON events (status, starts_at)
    WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS events;
