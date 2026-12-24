BEGIN;

CREATE TABLE work_orders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE RESTRICT,
    document_number text NOT NULL,
    client_id uuid REFERENCES users(id),
    customer_name text NOT NULL,
    customer_phone text NOT NULL,
    vehicle_make text NOT NULL DEFAULT '',
    vehicle_model text NOT NULL DEFAULT '',
    vehicle_year smallint CHECK (vehicle_year >= 1900 AND vehicle_year <= 2200),
    vehicle_plate text NOT NULL DEFAULT '',
    vehicle_vin text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'in_progress', 'completed', 'cancelled')),
    labor_total_minor bigint NOT NULL DEFAULT 0 CHECK (labor_total_minor >= 0),
    parts_total_minor bigint NOT NULL DEFAULT 0 CHECK (parts_total_minor >= 0),
    total_minor bigint NOT NULL DEFAULT 0 CHECK (total_minor >= 0),
    currency text CHECK (currency ~ '^[A-Z]{3}$'),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    completed_at timestamptz,
    created_by uuid NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (auto_service_point_id, document_number),
    UNIQUE (id, auto_service_point_id),
    CHECK (total_minor = labor_total_minor + parts_total_minor),
    CHECK ((status = 'completed') = (completed_at IS NOT NULL))
);

CREATE INDEX work_orders_point_list_idx
    ON work_orders (auto_service_point_id, created_at DESC, id);

CREATE TABLE work_order_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    work_order_id uuid NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('labor', 'part')),
    title text NOT NULL,
    quantity numeric(12,3) NOT NULL CHECK (quantity > 0),
    unit text NOT NULL,
    unit_price_minor bigint NOT NULL CHECK (unit_price_minor >= 0),
    total_minor bigint NOT NULL CHECK (total_minor >= 0),
    position integer NOT NULL CHECK (position > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (work_order_id, position),
    CHECK (total_minor = round(quantity * unit_price_minor))
);

CREATE TABLE work_order_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    work_order_id uuid NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
    actor_id uuid REFERENCES users(id),
    version integer NOT NULL CHECK (version > 0),
    changes jsonb NOT NULL CHECK (jsonb_typeof(changes) = 'object'),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (work_order_id, version)
);

CREATE TABLE work_order_documents (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    work_order_id uuid NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
    work_order_version integer NOT NULL CHECK (work_order_version > 0),
    format text NOT NULL CHECK (format IN ('pdf', 'docx')),
    storage_key text NOT NULL UNIQUE,
    sha256 bytea NOT NULL CHECK (octet_length(sha256) = 32),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (work_order_id, work_order_version, format)
);

CREATE TABLE visits (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE RESTRICT,
    booking_id uuid REFERENCES bookings(id) ON DELETE RESTRICT,
    booking_request_id uuid REFERENCES booking_requests(id) ON DELETE RESTRICT,
    work_order_id uuid REFERENCES work_orders(id) ON DELETE RESTRICT,
    client_id uuid REFERENCES users(id),
    completed_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (booking_id),
    UNIQUE (booking_request_id),
    UNIQUE (work_order_id),
    FOREIGN KEY (booking_id, auto_service_point_id)
        REFERENCES bookings(id, auto_service_point_id),
    FOREIGN KEY (booking_request_id, auto_service_point_id)
        REFERENCES booking_requests(id, auto_service_point_id),
    FOREIGN KEY (work_order_id, auto_service_point_id)
        REFERENCES work_orders(id, auto_service_point_id),
    CHECK (num_nonnulls(booking_id, booking_request_id, work_order_id) = 1)
);

CREATE INDEX visits_completed_idx
    ON visits (auto_service_point_id, completed_at);

COMMIT;
