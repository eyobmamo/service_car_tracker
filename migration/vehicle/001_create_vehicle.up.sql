
CREATE TABLE IF NOT EXISTS vehicles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    vehicle_plate TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,

    owner UUID NOT NULL REFERENCES owners(id),
    gps_device_id TEXT,

    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_vehicles_owner
    ON vehicles(owner);

CREATE INDEX IF NOT EXISTS idx_vehicles_plate
    ON vehicles(vehicle_plate);

CREATE INDEX IF NOT EXISTS idx_vehicles_deleted
    ON vehicles(is_deleted);
