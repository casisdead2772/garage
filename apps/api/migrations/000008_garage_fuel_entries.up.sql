BEGIN;

CREATE TABLE garage_fuel_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id uuid NOT NULL REFERENCES garage_vehicles(id) ON DELETE CASCADE,
    fueled_on date NOT NULL,
    odometer_km integer NOT NULL CHECK (odometer_km >= 0),
    liters numeric(8,3) NOT NULL CHECK (liters > 0),
    cost_minor bigint CHECK (cost_minor >= 0),
    currency text CHECK (currency ~ '^[A-Z]{3}$'),
    full_tank boolean NOT NULL DEFAULT true,
    station text NOT NULL DEFAULT '',
    notes text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX garage_fuel_entries_vehicle_consumption_idx
    ON garage_fuel_entries (vehicle_id, fueled_on, odometer_km, created_at, id);

COMMIT;
