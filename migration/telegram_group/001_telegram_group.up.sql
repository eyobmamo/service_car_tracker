
-- 1. Telegram groups
CREATE TABLE IF NOT EXISTS telegram_groups (
    id BIGSERIAL PRIMARY KEY,

    telegram_chat_id BIGINT NOT NULL UNIQUE,
    group_name VARCHAR(255) NOT NULL,

    registered_by UUID
        REFERENCES owners(id)
        ON DELETE SET NULL,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- 2. Vehicle to Telegram group mapping
CREATE TABLE IF NOT EXISTS vehicle_telegram_groups (
    id BIGSERIAL PRIMARY KEY,

    vehicle_id UUID NOT NULL
        REFERENCES vehicles(id)
        ON DELETE CASCADE,

    telegram_group_id BIGINT NOT NULL
        REFERENCES telegram_groups(id)
        ON DELETE CASCADE,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (vehicle_id)
);


-- 3. Latest vehicle location
CREATE TABLE IF NOT EXISTS vehicle_locations (
    vehicle_id UUID PRIMARY KEY
        REFERENCES vehicles(id)
        ON DELETE CASCADE,

    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,

    heading DOUBLE PRECISION NOT NULL DEFAULT 0,
    speed_kmh DOUBLE PRECISION NOT NULL DEFAULT 0,

    status VARCHAR(50) NOT NULL DEFAULT 'moving',

    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- Indexes
CREATE INDEX IF NOT EXISTS idx_vehicle_telegram_group
    ON vehicle_telegram_groups(vehicle_id);

CREATE INDEX IF NOT EXISTS idx_telegram_group_vehicle
    ON vehicle_telegram_groups(telegram_group_id);
