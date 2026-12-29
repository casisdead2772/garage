BEGIN;

CREATE TABLE garage_maintenance_reminders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id uuid NOT NULL REFERENCES garage_vehicles(id) ON DELETE CASCADE,
    title text NOT NULL CHECK (btrim(title) <> ''),
    work_tag_id uuid REFERENCES tags(id) ON DELETE SET NULL,
    repeat_every_km integer CHECK (repeat_every_km > 0),
    repeat_every_months integer CHECK (repeat_every_months > 0),
    next_due_date date,
    next_due_odometer_km integer CHECK (next_due_odometer_km >= 0 AND next_due_odometer_km <= 2000000),
    -- When the driver typed the due values. A work linked later replaces them; internal/garage computes the result.
    due_date_set_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    due_odometer_set_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    UNIQUE (id, vehicle_id),
    CONSTRAINT garage_maintenance_reminders_schedule_check CHECK (
        repeat_every_km IS NOT NULL OR repeat_every_months IS NOT NULL
        OR next_due_date IS NOT NULL OR next_due_odometer_km IS NOT NULL
    )
);

CREATE INDEX garage_maintenance_reminders_vehicle_idx
    ON garage_maintenance_reminders (vehicle_id, is_active, created_at, id);

CREATE TABLE garage_maintenance_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id uuid NOT NULL REFERENCES garage_vehicles(id) ON DELETE CASCADE,
    work_tag_id uuid REFERENCES tags(id) ON DELETE SET NULL,
    title text NOT NULL CHECK (btrim(title) <> ''),
    performed_on date NOT NULL,
    -- Work without a known mileage is allowed: it moves only the date of a reminder.
    odometer_km integer CHECK (odometer_km >= 0),
    cost_minor bigint CHECK (cost_minor >= 0),
    currency text CHECK (currency ~ '^[A-Z]{3}$'),
    notes text NOT NULL DEFAULT '',
    -- The service report behind the record. The version is the accepted one; it is empty after the
    -- driver has changed the facts, so the record no longer counts as confirmed by the service.
    work_order_id uuid UNIQUE REFERENCES work_orders(id) ON DELETE SET NULL,
    work_order_version integer CHECK (work_order_version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    UNIQUE (id, vehicle_id)
);

CREATE INDEX garage_maintenance_entries_vehicle_idx
    ON garage_maintenance_entries (vehicle_id, performed_on DESC, created_at DESC, id);

-- One visit may complete several reminders, so the link is a table of its own.
CREATE TABLE garage_entry_reminders (
    entry_id uuid NOT NULL,
    reminder_id uuid NOT NULL,
    vehicle_id uuid NOT NULL,
    linked_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (entry_id, reminder_id),
    FOREIGN KEY (entry_id, vehicle_id) REFERENCES garage_maintenance_entries (id, vehicle_id) ON DELETE CASCADE,
    FOREIGN KEY (reminder_id, vehicle_id) REFERENCES garage_maintenance_reminders (id, vehicle_id) ON DELETE CASCADE
);

CREATE INDEX garage_entry_reminders_reminder_idx ON garage_entry_reminders (reminder_id);

CREATE TABLE garage_fuel_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id uuid NOT NULL REFERENCES garage_vehicles(id) ON DELETE CASCADE,
    fueled_on date NOT NULL,
    odometer_km integer NOT NULL CHECK (odometer_km >= 0),
    liters numeric(8,3) NOT NULL CHECK (liters > 0),
    cost_minor bigint CHECK (cost_minor >= 0),
    currency text CHECK (currency ~ '^[A-Z]{3}$'),
    full_tank boolean NOT NULL DEFAULT true,
    -- The driver forgot to record a refuelling before this one, so consumption cannot be computed across it.
    missed_previous boolean NOT NULL DEFAULT false,
    station text NOT NULL DEFAULT '',
    notes text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE INDEX garage_fuel_entries_vehicle_consumption_idx
    ON garage_fuel_entries (vehicle_id, fueled_on, odometer_km, created_at, id);

-- Mileage entered on its own; records and refuellings carry their own.
CREATE TABLE garage_odometer_readings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id uuid NOT NULL REFERENCES garage_vehicles(id) ON DELETE CASCADE,
    recorded_on date NOT NULL,
    odometer_km integer NOT NULL CHECK (odometer_km BETWEEN 0 AND 2000000),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX garage_odometer_readings_vehicle_idx ON garage_odometer_readings (vehicle_id, recorded_on);

CREATE TABLE garage_documents (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id uuid NOT NULL REFERENCES garage_vehicles(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('insurance', 'inspection', 'registration', 'other')),
    title text NOT NULL DEFAULT '',
    expires_on date,
    notes text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CHECK (kind <> 'other' OR btrim(title) <> '')
);

CREATE INDEX garage_documents_vehicle_idx ON garage_documents (vehicle_id, expires_on);

-- The content is on the disk in the private directory, under storage_key.
CREATE TABLE garage_files (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id uuid NOT NULL REFERENCES garage_vehicles(id) ON DELETE CASCADE,
    entry_id uuid REFERENCES garage_maintenance_entries(id) ON DELETE CASCADE,
    fuel_entry_id uuid REFERENCES garage_fuel_entries(id) ON DELETE CASCADE,
    document_id uuid REFERENCES garage_documents(id) ON DELETE CASCADE,
    storage_key text NOT NULL UNIQUE CHECK (storage_key ~ '^[0-9a-f]{64}$'),
    name text NOT NULL,
    content_type text NOT NULL CHECK (content_type IN ('image/jpeg', 'image/png', 'application/pdf')),
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CHECK (num_nonnulls(entry_id, fuel_entry_id, document_id) = 1)
);

CREATE INDEX garage_files_vehicle_idx ON garage_files (vehicle_id, created_at);
CREATE INDEX garage_files_entry_idx ON garage_files (entry_id) WHERE entry_id IS NOT NULL;
CREATE INDEX garage_files_fuel_entry_idx ON garage_files (fuel_entry_id) WHERE fuel_entry_id IS NOT NULL;
CREATE INDEX garage_files_document_idx ON garage_files (document_id) WHERE document_id IS NOT NULL;

-- Links to the service history of a car for a buyer. The token itself is never stored.
CREATE TABLE garage_history_shares (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id uuid NOT NULL REFERENCES garage_vehicles(id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    show_plate boolean NOT NULL DEFAULT false,
    show_vin boolean NOT NULL DEFAULT false,
    show_prices boolean NOT NULL DEFAULT false,
    show_notes boolean NOT NULL DEFAULT false,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX garage_history_shares_vehicle_idx ON garage_history_shares (vehicle_id, created_at);

COMMIT;
