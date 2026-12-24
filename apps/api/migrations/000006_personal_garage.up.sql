BEGIN;

CREATE TABLE garage_vehicles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    make text NOT NULL CHECK (btrim(make) <> ''),
    model text NOT NULL CHECK (btrim(model) <> ''),
    model_year smallint CHECK (model_year >= 1900 AND model_year <= 2200),
    license_plate text NOT NULL DEFAULT '',
    current_odometer_km integer NOT NULL DEFAULT 0 CHECK (current_odometer_km >= 0),
    notes text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX garage_vehicles_user_idx
    ON garage_vehicles (user_id, created_at, id);

CREATE TABLE garage_maintenance_reminders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id uuid NOT NULL REFERENCES garage_vehicles(id) ON DELETE CASCADE,
    title text NOT NULL CHECK (btrim(title) <> ''),
    repeat_every_km integer CHECK (repeat_every_km > 0),
    repeat_every_months integer CHECK (repeat_every_months > 0),
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, vehicle_id),
    CHECK (repeat_every_km IS NOT NULL OR repeat_every_months IS NOT NULL)
);

CREATE INDEX garage_maintenance_reminders_vehicle_idx
    ON garage_maintenance_reminders (vehicle_id, is_active, created_at, id);

CREATE TABLE garage_maintenance_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id uuid NOT NULL REFERENCES garage_vehicles(id) ON DELETE CASCADE,
    reminder_id uuid REFERENCES garage_maintenance_reminders(id) ON DELETE SET NULL,
    title text NOT NULL CHECK (btrim(title) <> ''),
    performed_on date NOT NULL,
    odometer_km integer NOT NULL CHECK (odometer_km >= 0),
    cost_minor bigint CHECK (cost_minor >= 0),
    currency text CHECK (currency ~ '^[A-Z]{3}$'),
    notes text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (reminder_id, vehicle_id)
        REFERENCES garage_maintenance_reminders(id, vehicle_id) ON DELETE RESTRICT
);

CREATE INDEX garage_maintenance_entries_vehicle_idx
    ON garage_maintenance_entries (vehicle_id, performed_on DESC, created_at DESC, id);
CREATE INDEX garage_maintenance_entries_reminder_idx
    ON garage_maintenance_entries (reminder_id, performed_on DESC, odometer_km DESC, created_at DESC)
    WHERE reminder_id IS NOT NULL;

COMMIT;
