-- Event Service Database
--
-- Auth lives in a separate database. organizer_id is users.id from the JWT
-- (claim user_id). Organizer name and social handles live on
-- organizer_profiles in auth, not on this table.
-- There is no foreign key to the auth schema.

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
