
CREATE TABLE IF NOT EXISTS owners (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name TEXT NOT NULL,
    phone TEXT,
    email TEXT,
    address TEXT,

    contact_person_name TEXT,
    contact_person_phone TEXT,

    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_banned BOOLEAN NOT NULL DEFAULT FALSE,

    registered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    deleted_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_owners_name
    ON owners (name);

CREATE INDEX IF NOT EXISTS idx_owners_phone
    ON owners (phone);

CREATE INDEX IF NOT EXISTS idx_owners_email
    ON owners (email);

CREATE INDEX IF NOT EXISTS idx_owners_deleted
    ON owners (is_deleted);
