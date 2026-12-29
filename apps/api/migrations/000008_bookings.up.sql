BEGIN;

CREATE TABLE booking_resources (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    name text NOT NULL,
    kind text NOT NULL CHECK (kind IN ('bay', 'lift', 'post', 'other')),
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (auto_service_point_id, name),
    UNIQUE (id, auto_service_point_id)
);

-- Booking hours. As in auto_service_point_opening_hours, a day may have several intervals, a closing
-- time of 00:00 is the end of the day, and 00:00-00:00 is the whole day. Time after midnight belongs
-- to the next weekday.
CREATE TABLE schedules (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_resource_id uuid NOT NULL REFERENCES booking_resources(id) ON DELETE CASCADE,
    weekday smallint NOT NULL CHECK (weekday BETWEEN 0 AND 6),
    opens_at time NOT NULL,
    closes_at time NOT NULL,
    time_zone text NOT NULL,
    slot_duration_minutes integer NOT NULL CHECK (slot_duration_minutes > 0),
    valid_from date NOT NULL DEFAULT current_date,
    valid_until date,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    local_minutes int4range GENERATED ALWAYS AS (int4range(
        EXTRACT(EPOCH FROM opens_at)::integer / 60,
        CASE WHEN closes_at = time '00:00' THEN 1440 ELSE EXTRACT(EPOCH FROM closes_at)::integer / 60 END,
        '[)'
    )) STORED,
    CONSTRAINT schedules_time_check CHECK (
        EXTRACT(SECOND FROM opens_at) = 0 AND EXTRACT(SECOND FROM closes_at) = 0
        AND (closes_at = time '00:00' OR opens_at < closes_at)
    ),
    CHECK (valid_until IS NULL OR valid_until >= valid_from),
    CONSTRAINT schedules_no_overlap EXCLUDE USING gist (
        booking_resource_id WITH =, weekday WITH =, local_minutes WITH &&,
        daterange(valid_from, valid_until, '[]') WITH &&
    )
);

CREATE INDEX schedules_resource_idx
    ON schedules (booking_resource_id, weekday, valid_from, valid_until);

-- Keeps the time zone and duration even when every weekday is closed and has no row in schedules.
CREATE TABLE local_booking_schedule_settings (
    booking_resource_id uuid PRIMARY KEY
        REFERENCES booking_resources(id) ON DELETE CASCADE,
    time_zone text NOT NULL,
    slot_duration_minutes integer NOT NULL CHECK (slot_duration_minutes > 0),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Booking by day: the client leaves the car in the drop-off window, and the service says later when
-- it is ready. Times are in the time zone of the card.
CREATE TABLE day_booking_settings (
    auto_service_point_id uuid PRIMARY KEY REFERENCES auto_service_points(id) ON DELETE CASCADE,
    is_enabled boolean NOT NULL,
    -- Cars per weekday, Monday first.
    places smallint[] NOT NULL
        CHECK (cardinality(places) = 7 AND array_position(places, NULL) IS NULL AND 0 <= ALL (places) AND 50 >= ALL (places)),
    drop_off_from time NOT NULL,
    drop_off_until time NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (drop_off_from < drop_off_until)
);

-- A booking takes either time of a resource or, with kind 'day', one place on each of its days. Its
-- time_range then goes from the start of the drop-off window to the midnight after the last day.
CREATE TABLE bookings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE RESTRICT,
    kind text NOT NULL DEFAULT 'time' CHECK (kind IN ('time', 'day')),
    booking_resource_id uuid REFERENCES booking_resources(id) ON DELETE RESTRICT,
    service_id uuid REFERENCES services(id) ON DELETE RESTRICT,
    -- Empty when the service added the visit itself. Without a customer name it is time that the
    -- service keeps for itself.
    client_id uuid REFERENCES users(id),
    customer_name text NOT NULL,
    customer_phone text NOT NULL,
    garage_vehicle_id uuid,
    vehicle_description text NOT NULL DEFAULT '',
    vehicle_plate text NOT NULL DEFAULT '',
    comment text NOT NULL DEFAULT '',
    time_range tstzrange NOT NULL,
    drop_off_until timestamptz,
    status text NOT NULL DEFAULT 'confirmed'
        CHECK (status IN ('confirmed', 'cancelled', 'completed', 'no_show')),
    cancellation_reason text NOT NULL DEFAULT '',
    cancelled_at timestamptz,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, auto_service_point_id),
    FOREIGN KEY (booking_resource_id, auto_service_point_id)
        REFERENCES booking_resources(id, auto_service_point_id),
    FOREIGN KEY (service_id, auto_service_point_id)
        REFERENCES services(id, auto_service_point_id),
    CONSTRAINT bookings_garage_vehicle_fkey
        FOREIGN KEY (garage_vehicle_id, client_id) REFERENCES garage_vehicles(id, user_id)
        ON DELETE SET NULL (garage_vehicle_id),
    CHECK (NOT isempty(time_range)),
    CHECK (lower_inc(time_range) AND NOT upper_inc(time_range)),
    CONSTRAINT bookings_occupies_check CHECK (
        (kind = 'time' AND booking_resource_id IS NOT NULL AND drop_off_until IS NULL)
        OR (kind = 'day' AND booking_resource_id IS NULL AND drop_off_until IS NOT NULL
            AND drop_off_until > lower(time_range) AND drop_off_until < upper(time_range))
    ),
    CHECK (
        (status = 'cancelled' AND cancelled_at IS NOT NULL)
        OR (status <> 'cancelled' AND cancelled_at IS NULL)
    ),
    EXCLUDE USING gist (booking_resource_id WITH =, time_range WITH &&)
        WHERE (status = 'confirmed')
);

CREATE INDEX bookings_client_idx ON bookings (client_id, created_at DESC);
CREATE INDEX bookings_point_schedule_idx
    ON bookings (auto_service_point_id, lower(time_range), status);
CREATE INDEX bookings_garage_vehicle_idx
    ON bookings (garage_vehicle_id) WHERE garage_vehicle_id IS NOT NULL;

-- The notification scheduler looks for confirmed visits of the next day across all services.
CREATE INDEX bookings_confirmed_start_idx
    ON bookings (lower(time_range)) WHERE status = 'confirmed';

-- Numbered places of a day. The unique key keeps two bookings from taking the last place at the same
-- moment. The API writes the rows together with booking_resource_intervals.
CREATE TABLE booking_day_places (
    auto_service_point_id uuid NOT NULL,
    day date NOT NULL,
    place integer NOT NULL CHECK (place > 0),
    booking_id uuid NOT NULL,
    PRIMARY KEY (auto_service_point_id, day, place),
    UNIQUE (booking_id, day),
    FOREIGN KEY (booking_id, auto_service_point_id)
        REFERENCES bookings(id, auto_service_point_id) ON DELETE CASCADE
);

CREATE TABLE booking_requests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE RESTRICT,
    booking_resource_id uuid REFERENCES booking_resources(id) ON DELETE RESTRICT,
    service_id uuid REFERENCES services(id) ON DELETE RESTRICT,
    client_id uuid NOT NULL REFERENCES users(id),
    customer_name text NOT NULL,
    customer_phone text NOT NULL,
    garage_vehicle_id uuid,
    vehicle_description text NOT NULL,
    vehicle_plate text NOT NULL DEFAULT '',
    comment text NOT NULL DEFAULT '',
    desired_time_range tstzrange NOT NULL,
    proposed_time_range tstzrange,
    agreed_time_range tstzrange,
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'proposed', 'confirmed', 'rejected', 'cancelled', 'completed', 'no_show')),
    decision_comment text NOT NULL DEFAULT '',
    decided_by uuid REFERENCES users(id),
    decided_at timestamptz,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, auto_service_point_id),
    FOREIGN KEY (booking_resource_id, auto_service_point_id)
        REFERENCES booking_resources(id, auto_service_point_id),
    FOREIGN KEY (service_id, auto_service_point_id)
        REFERENCES services(id, auto_service_point_id),
    CONSTRAINT booking_requests_garage_vehicle_fkey
        FOREIGN KEY (garage_vehicle_id, client_id) REFERENCES garage_vehicles(id, user_id)
        ON DELETE SET NULL (garage_vehicle_id),
    CHECK (NOT isempty(desired_time_range)),
    CHECK (lower_inc(desired_time_range) AND NOT upper_inc(desired_time_range)),
    CHECK (proposed_time_range IS NULL OR (
        NOT isempty(proposed_time_range)
        AND lower_inc(proposed_time_range) AND NOT upper_inc(proposed_time_range)
    )),
    CHECK (agreed_time_range IS NULL OR (
        NOT isempty(agreed_time_range)
        AND lower_inc(agreed_time_range) AND NOT upper_inc(agreed_time_range)
    )),
    CHECK (status = 'proposed' AND proposed_time_range IS NOT NULL OR status <> 'proposed'),
    CHECK (status = 'confirmed' AND agreed_time_range IS NOT NULL AND decided_by IS NOT NULL AND decided_at IS NOT NULL
        OR status <> 'confirmed'),
    EXCLUDE USING gist (booking_resource_id WITH =, agreed_time_range WITH &&)
        WHERE (status = 'confirmed' AND booking_resource_id IS NOT NULL)
);

CREATE INDEX booking_requests_moderation_idx
    ON booking_requests (auto_service_point_id, status, created_at, id);
CREATE INDEX booking_requests_client_idx
    ON booking_requests (client_id, created_at DESC);
CREATE INDEX booking_requests_garage_vehicle_idx
    ON booking_requests (garage_vehicle_id) WHERE garage_vehicle_id IS NOT NULL;
CREATE INDEX booking_requests_confirmed_start_idx
    ON booking_requests (lower(agreed_time_range)) WHERE status = 'confirmed';

CREATE TABLE booking_status_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id uuid NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    actor_id uuid REFERENCES users(id),
    actor_side text NOT NULL
        CHECK (actor_side IN ('client', 'service', 'administrator', 'system')),
    from_status text,
    to_status text NOT NULL,
    from_time_range tstzrange,
    to_time_range tstzrange NOT NULL,
    reason text NOT NULL DEFAULT '',
    version integer NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (booking_id, version)
);

CREATE TABLE booking_request_status_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_request_id uuid NOT NULL REFERENCES booking_requests(id) ON DELETE CASCADE,
    actor_id uuid REFERENCES users(id),
    actor_side text NOT NULL
        CHECK (actor_side IN ('client', 'service', 'administrator', 'system')),
    from_status text,
    to_status text NOT NULL,
    from_time_range tstzrange,
    to_time_range tstzrange NOT NULL,
    reason text NOT NULL DEFAULT '',
    version integer NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (booking_request_id, version)
);

-- Time taken on a resource by bookings and confirmed requests together. The exclusion constraint
-- refuses overlaps between the two tables, also when they are written at the same moment. The API
-- writes a row in the transaction that confirms, moves, cancels or completes the record.
CREATE TABLE booking_resource_intervals (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_resource_id uuid NOT NULL REFERENCES booking_resources(id) ON DELETE CASCADE,
    booking_id uuid REFERENCES bookings(id) ON DELETE CASCADE,
    booking_request_id uuid REFERENCES booking_requests(id) ON DELETE CASCADE,
    time_range tstzrange NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (num_nonnulls(booking_id, booking_request_id) = 1),
    CHECK (NOT isempty(time_range)),
    CHECK (lower_inc(time_range) AND NOT upper_inc(time_range)),
    EXCLUDE USING gist (booking_resource_id WITH =, time_range WITH &&)
);

CREATE UNIQUE INDEX booking_resource_intervals_booking_idx
    ON booking_resource_intervals (booking_id) WHERE booking_id IS NOT NULL;
CREATE UNIQUE INDEX booking_resource_intervals_request_idx
    ON booking_resource_intervals (booking_request_id) WHERE booking_request_id IS NOT NULL;
CREATE INDEX booking_resource_intervals_resource_idx
    ON booking_resource_intervals (booking_resource_id, lower(time_range));

COMMIT;
