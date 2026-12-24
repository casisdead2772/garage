BEGIN;

ALTER TABLE auto_service_points
    ADD COLUMN time_zone text NOT NULL DEFAULT 'UTC',
    ADD COLUMN price_category text CHECK (price_category IN ('economy', 'medium', 'premium')),
    ADD COLUMN booking_mode text NOT NULL DEFAULT 'none'
        CHECK (booking_mode IN ('none', 'slots', 'request', 'both'));

ALTER TABLE auto_service_point_sources
    ADD COLUMN status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'missing', 'error')),
    ADD COLUMN last_seen_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN last_attempt_at timestamptz NOT NULL DEFAULT now();

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    phone text NOT NULL UNIQUE CHECK (phone ~ '^\+[1-9][0-9]{7,14}$'),
    display_name text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'blocked')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE user_roles (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('client', 'service_staff', 'admin')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, role)
);

CREATE TABLE auth_otp_challenges (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    phone text NOT NULL CHECK (phone ~ '^\+[1-9][0-9]{7,14}$'),
    code_hash bytea NOT NULL CHECK (octet_length(code_hash) = 32),
    expires_at timestamptz NOT NULL,
    consumed_at timestamptz,
    attempts smallint NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    max_attempts smallint NOT NULL DEFAULT 5 CHECK (max_attempts > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (expires_at > created_at),
    CHECK (attempts <= max_attempts)
);

CREATE INDEX auth_otp_challenges_phone_idx
    ON auth_otp_challenges (phone, created_at DESC);

CREATE TABLE auth_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    refresh_token_hash bytea NOT NULL UNIQUE CHECK (octet_length(refresh_token_hash) = 32),
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    replaced_by_session_id uuid REFERENCES auth_sessions(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (expires_at > created_at)
);

CREATE INDEX auth_sessions_user_idx ON auth_sessions (user_id, expires_at);

CREATE TABLE auto_service_point_memberships (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('owner', 'manager', 'staff')),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (auto_service_point_id, user_id)
);

CREATE INDEX auto_service_point_memberships_user_idx
    ON auto_service_point_memberships (user_id, auto_service_point_id)
    WHERE status = 'active';

CREATE TABLE claim_requests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    requester_id uuid NOT NULL REFERENCES users(id),
    verification_method text NOT NULL
        CHECK (verification_method IN ('company_phone', 'document', 'manual')),
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected', 'cancelled')),
    requester_comment text NOT NULL DEFAULT '',
    decision_comment text NOT NULL DEFAULT '',
    reviewer_id uuid REFERENCES users(id),
    decided_at timestamptz,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (
        (status = 'pending' AND reviewer_id IS NULL AND decided_at IS NULL)
        OR (status IN ('approved', 'rejected') AND reviewer_id IS NOT NULL AND decided_at IS NOT NULL)
        OR status = 'cancelled'
    )
);

CREATE UNIQUE INDEX claim_requests_one_pending_per_requester_idx
    ON claim_requests (auto_service_point_id, requester_id)
    WHERE status = 'pending';
CREATE INDEX claim_requests_moderation_idx
    ON claim_requests (status, created_at, id);

CREATE TABLE claim_request_evidence (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    claim_request_id uuid NOT NULL REFERENCES claim_requests(id) ON DELETE CASCADE,
    storage_key text NOT NULL UNIQUE,
    original_filename text NOT NULL,
    content_type text NOT NULL
        CHECK (content_type IN ('image/jpeg', 'image/png', 'application/pdf')),
    size_bytes integer NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 10485760),
    sha256 bytea NOT NULL CHECK (octet_length(sha256) = 32),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX claim_request_evidence_claim_idx
    ON claim_request_evidence (claim_request_id);

CREATE TABLE tags (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind text NOT NULL CHECK (kind IN ('specialization', 'feature', 'amenity')),
    slug text NOT NULL CHECK (slug ~ '^[a-z0-9]+(?:-[a-z0-9]+)*$'),
    name_ru text NOT NULL,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (kind, slug)
);

CREATE TABLE auto_service_point_tags (
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    tag_id uuid NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'rejected')),
    requested_by uuid NOT NULL REFERENCES users(id),
    evidence jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(evidence) = 'object'),
    verified_by uuid REFERENCES users(id),
    verified_at timestamptz,
    rejection_reason text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (auto_service_point_id, tag_id),
    CHECK (
        (status = 'pending' AND verified_by IS NULL AND verified_at IS NULL)
        OR (status = 'verified' AND verified_by IS NOT NULL AND verified_at IS NOT NULL)
        OR (status = 'rejected' AND verified_by IS NOT NULL AND verified_at IS NOT NULL)
    )
);

CREATE INDEX auto_service_point_tags_verified_idx
    ON auto_service_point_tags (tag_id, auto_service_point_id)
    WHERE status = 'verified';
CREATE INDEX auto_service_point_tags_moderation_idx
    ON auto_service_point_tags (status, created_at);

CREATE TABLE auto_service_point_duplicates (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    left_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    right_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'rejected')),
    score numeric(5,4) CHECK (score >= 0 AND score <= 1),
    reasons jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(reasons) = 'array'),
    reviewed_by uuid REFERENCES users(id),
    reviewed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (left_point_id < right_point_id),
    UNIQUE (left_point_id, right_point_id),
    CHECK (
        (status = 'pending' AND reviewed_by IS NULL AND reviewed_at IS NULL)
        OR (status IN ('confirmed', 'rejected') AND reviewed_by IS NOT NULL AND reviewed_at IS NOT NULL)
    )
);

CREATE TABLE services (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    duration_minutes integer NOT NULL CHECK (duration_minutes > 0),
    price_minor bigint CHECK (price_minor >= 0),
    currency text CHECK (currency ~ '^[A-Z]{3}$'),
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (auto_service_point_id, name),
    UNIQUE (id, auto_service_point_id)
);

CREATE INDEX services_point_active_idx
    ON services (auto_service_point_id, id) WHERE is_active;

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
    CHECK (opens_at <> closes_at),
    CHECK (valid_until IS NULL OR valid_until >= valid_from)
);

CREATE INDEX schedules_resource_idx
    ON schedules (booking_resource_id, weekday, valid_from, valid_until);

CREATE TABLE schedule_breaks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    schedule_id uuid NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
    starts_at time NOT NULL,
    ends_at time NOT NULL,
    CHECK (starts_at < ends_at)
);

CREATE TABLE schedule_exceptions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_resource_id uuid NOT NULL REFERENCES booking_resources(id) ON DELETE CASCADE,
    exception_date date NOT NULL,
    time_zone text NOT NULL,
    is_closed boolean NOT NULL DEFAULT false,
    opens_at time,
    closes_at time,
    reason text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (booking_resource_id, exception_date),
    CHECK (
        (is_closed AND opens_at IS NULL AND closes_at IS NULL)
        OR (NOT is_closed AND opens_at IS NOT NULL AND closes_at IS NOT NULL AND opens_at <> closes_at)
    )
);

CREATE TABLE slots (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_resource_id uuid NOT NULL REFERENCES booking_resources(id) ON DELETE CASCADE,
    time_range tstzrange NOT NULL,
    starts_at timestamptz GENERATED ALWAYS AS (lower(time_range)) STORED,
    ends_at timestamptz GENERATED ALWAYS AS (upper(time_range)) STORED,
    is_blocked boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (booking_resource_id, starts_at),
    UNIQUE (id, booking_resource_id),
    CHECK (NOT isempty(time_range)),
    CHECK (lower_inc(time_range) AND NOT upper_inc(time_range))
);

CREATE INDEX slots_available_idx
    ON slots (booking_resource_id, starts_at) WHERE NOT is_blocked;

CREATE TABLE bookings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE RESTRICT,
    booking_resource_id uuid NOT NULL REFERENCES booking_resources(id) ON DELETE RESTRICT,
    slot_id uuid REFERENCES slots(id) ON DELETE RESTRICT,
    service_id uuid REFERENCES services(id) ON DELETE RESTRICT,
    client_id uuid NOT NULL REFERENCES users(id),
    customer_name text NOT NULL,
    customer_phone text NOT NULL,
    vehicle_description text NOT NULL DEFAULT '',
    comment text NOT NULL DEFAULT '',
    time_range tstzrange NOT NULL,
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
    FOREIGN KEY (slot_id, booking_resource_id)
        REFERENCES slots(id, booking_resource_id),
    FOREIGN KEY (service_id, auto_service_point_id)
        REFERENCES services(id, auto_service_point_id),
    CHECK (NOT isempty(time_range)),
    CHECK (lower_inc(time_range) AND NOT upper_inc(time_range)),
    CHECK (
        (status = 'cancelled' AND cancelled_at IS NOT NULL)
        OR (status <> 'cancelled' AND cancelled_at IS NULL)
    ),
    EXCLUDE USING gist (booking_resource_id WITH =, time_range WITH &&)
        WHERE (status = 'confirmed')
);

CREATE UNIQUE INDEX bookings_one_active_per_slot_idx
    ON bookings (slot_id) WHERE status = 'confirmed' AND slot_id IS NOT NULL;
CREATE INDEX bookings_client_idx ON bookings (client_id, created_at DESC);
CREATE INDEX bookings_point_schedule_idx
    ON bookings (auto_service_point_id, lower(time_range), status);

CREATE TABLE booking_requests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE RESTRICT,
    booking_resource_id uuid REFERENCES booking_resources(id) ON DELETE RESTRICT,
    service_id uuid REFERENCES services(id) ON DELETE RESTRICT,
    client_id uuid NOT NULL REFERENCES users(id),
    customer_name text NOT NULL,
    customer_phone text NOT NULL,
    vehicle_description text NOT NULL,
    comment text NOT NULL DEFAULT '',
    desired_time_range tstzrange NOT NULL,
    proposed_time_range tstzrange,
    agreed_time_range tstzrange,
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'proposed', 'confirmed', 'rejected', 'cancelled', 'completed')),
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

CREATE TABLE booking_status_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id uuid NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    actor_id uuid REFERENCES users(id),
    from_status text,
    to_status text NOT NULL,
    reason text NOT NULL DEFAULT '',
    version integer NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (booking_id, version)
);

CREATE TABLE booking_request_status_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_request_id uuid NOT NULL REFERENCES booking_requests(id) ON DELETE CASCADE,
    actor_id uuid REFERENCES users(id),
    from_status text,
    to_status text NOT NULL,
    reason text NOT NULL DEFAULT '',
    version integer NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (booking_request_id, version)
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

CREATE TABLE idempotency_keys (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key uuid NOT NULL,
    operation text NOT NULL,
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    response_status integer CHECK (response_status BETWEEN 100 AND 599),
    response_body jsonb,
    resource_id uuid,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    UNIQUE (owner_user_id, key),
    CHECK (expires_at > created_at),
    CHECK (
        (completed_at IS NULL AND response_status IS NULL AND response_body IS NULL)
        OR (completed_at IS NOT NULL AND response_status IS NOT NULL)
    )
);

CREATE INDEX idempotency_keys_expiry_idx ON idempotency_keys (expires_at);

CREATE TABLE outbox_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type text NOT NULL,
    aggregate_type text NOT NULL,
    aggregate_id uuid NOT NULL,
    deduplication_key text NOT NULL UNIQUE,
    payload jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'processing', 'delivered', 'dead_letter')),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    available_at timestamptz NOT NULL DEFAULT now(),
    locked_at timestamptz,
    delivered_at timestamptz,
    last_error text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX outbox_events_delivery_idx
    ON outbox_events (available_at, created_at)
    WHERE status = 'pending';

CREATE TABLE analytics_events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_name text NOT NULL
        CHECK (event_name IN ('search', 'booking_created', 'request_created', 'visit_completed')),
    anonymous_id uuid,
    auto_service_point_id uuid REFERENCES auto_service_points(id) ON DELETE SET NULL,
    properties jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(properties) = 'object'),
    occurred_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX analytics_events_funnel_idx
    ON analytics_events (event_name, occurred_at);

CREATE FUNCTION validate_time_zone() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    PERFORM now() AT TIME ZONE NEW.time_zone;
    RETURN NEW;
EXCEPTION WHEN invalid_parameter_value THEN
    RAISE EXCEPTION 'Unknown time zone: %', NEW.time_zone
        USING ERRCODE = '22023';
END;
$$;

CREATE TRIGGER auto_service_points_time_zone_validation
    BEFORE INSERT OR UPDATE OF time_zone ON auto_service_points
    FOR EACH ROW EXECUTE FUNCTION validate_time_zone();
CREATE TRIGGER schedules_time_zone_validation
    BEFORE INSERT OR UPDATE OF time_zone ON schedules
    FOR EACH ROW EXECUTE FUNCTION validate_time_zone();
CREATE TRIGGER schedule_exceptions_time_zone_validation
    BEFORE INSERT OR UPDATE OF time_zone ON schedule_exceptions
    FOR EACH ROW EXECUTE FUNCTION validate_time_zone();

CREATE FUNCTION ensure_claimed_point_is_confirmed() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.claim_status = 'claimed'
        AND (TG_OP = 'INSERT' OR OLD.claim_status IS DISTINCT FROM 'claimed')
        AND NOT EXISTS (
            SELECT 1
            FROM auto_service_point_memberships m
            JOIN claim_requests c
                ON c.auto_service_point_id = m.auto_service_point_id
                AND c.requester_id = m.user_id
                AND c.status = 'approved'
            WHERE m.auto_service_point_id = NEW.id
                AND m.role = 'owner'
                AND m.status = 'active'
        ) THEN
        RAISE EXCEPTION 'Claimed point requires an approved claim and an active owner';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER auto_service_points_claim_validation
    BEFORE INSERT OR UPDATE OF claim_status ON auto_service_points
    FOR EACH ROW EXECUTE FUNCTION ensure_claimed_point_is_confirmed();

COMMIT;
