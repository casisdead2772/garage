BEGIN;

CREATE TABLE garage_vehicles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    make text NOT NULL CHECK (btrim(make) <> ''),
    -- The dictionary make behind the typed one, when it is known.
    make_tag_id uuid REFERENCES tags(id) ON DELETE SET NULL,
    model text NOT NULL CHECK (btrim(model) <> ''),
    model_year smallint CHECK (model_year >= 1900 AND model_year <= 2200),
    license_plate text NOT NULL DEFAULT '',
    vin text NOT NULL DEFAULT '',
    current_odometer_km integer DEFAULT 0 CHECK (current_odometer_km >= 0),
    notes text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    -- Bookings reference a vehicle together with its owner, so a vehicle of another client is refused.
    UNIQUE (id, user_id)
);

CREATE INDEX garage_vehicles_user_idx
    ON garage_vehicles (user_id, created_at, id);

COMMIT;
