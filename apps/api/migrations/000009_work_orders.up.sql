BEGIN;

CREATE TABLE work_orders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE RESTRICT,
    document_number text NOT NULL,
    -- The visit behind the report; both are empty for a customer who came without a booking.
    booking_id uuid UNIQUE,
    booking_request_id uuid UNIQUE,
    -- Empty until a customer without a booking signs in with customer_phone and accepts the report.
    client_id uuid REFERENCES users(id),
    customer_name text NOT NULL,
    customer_phone text NOT NULL,
    garage_vehicle_id uuid,
    vehicle_description text NOT NULL DEFAULT '',
    vehicle_make text NOT NULL DEFAULT '',
    vehicle_model text NOT NULL DEFAULT '',
    vehicle_year smallint CHECK (vehicle_year >= 1900 AND vehicle_year <= 2200),
    vehicle_plate text NOT NULL DEFAULT '',
    vehicle_vin text NOT NULL DEFAULT '',
    odometer_km integer CHECK (odometer_km BETWEEN 0 AND 2000000),
    performed_on date NOT NULL,
    recommendations text NOT NULL DEFAULT '',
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
    CHECK (num_nonnulls(booking_id, booking_request_id) <= 1),
    FOREIGN KEY (booking_id, auto_service_point_id)
        REFERENCES bookings(id, auto_service_point_id),
    FOREIGN KEY (booking_request_id, auto_service_point_id)
        REFERENCES booking_requests(id, auto_service_point_id),
    CONSTRAINT work_orders_garage_vehicle_fkey
        FOREIGN KEY (garage_vehicle_id, client_id) REFERENCES garage_vehicles(id, user_id)
        ON DELETE SET NULL (garage_vehicle_id),
    CHECK (total_minor = labor_total_minor + parts_total_minor),
    CHECK ((status = 'completed') = (completed_at IS NOT NULL))
);

CREATE INDEX work_orders_point_list_idx
    ON work_orders (auto_service_point_id, created_at DESC, id);
CREATE INDEX work_orders_client_idx
    ON work_orders (client_id, completed_at DESC) WHERE status = 'completed';
CREATE INDEX work_orders_unknown_client_idx
    ON work_orders (customer_phone) WHERE status = 'completed' AND client_id IS NULL;

CREATE TABLE work_order_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    work_order_id uuid NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('labor', 'part')),
    title text NOT NULL,
    work_tag_id uuid REFERENCES tags(id) ON DELETE SET NULL,
    -- When the service advises to repeat the work.
    repeat_every_km integer CHECK (repeat_every_km > 0),
    repeat_every_months integer CHECK (repeat_every_months > 0),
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

-- Photos of the paper work sheet. The content is on the disk in the private directory, under storage_key.
CREATE TABLE work_order_photos (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    work_order_id uuid NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
    storage_key text NOT NULL UNIQUE CHECK (storage_key ~ '^[0-9a-f]{64}$'),
    name text NOT NULL,
    content_type text NOT NULL CHECK (content_type IN ('image/jpeg', 'image/png', 'application/pdf')),
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    recognition_status text NOT NULL DEFAULT 'none'
        CHECK (recognition_status IN ('none', 'complete', 'partial', 'unreadable')),
    recognition jsonb CHECK (jsonb_typeof(recognition) = 'object'),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((recognition_status = 'none') = (recognition IS NULL))
);

CREATE INDEX work_order_photos_order_idx ON work_order_photos (work_order_id, created_at);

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

-- A link for a customer without an account. The token itself is never stored.
CREATE TABLE work_order_shares (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    work_order_id uuid NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX work_order_shares_order_idx ON work_order_shares (work_order_id);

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
    CHECK (num_nonnulls(booking_id, booking_request_id, work_order_id) >= 1)
);

CREATE INDEX visits_completed_idx
    ON visits (auto_service_point_id, completed_at);

COMMIT;
