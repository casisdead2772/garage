BEGIN;

CREATE TABLE auto_service_points (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    name_ru text,
    category text NOT NULL CHECK (category IN (
        'car_repair',
        'car_wash',
        'tyres',
        'vehicle_inspection',
        'car_detailing'
    )),
    phone text,
    phone_normalized text,
    address text,
    street text,
    housenumber text,
    postcode text,
    city text NOT NULL DEFAULT 'Город',
    location geography(Point, 4326) NOT NULL,
    time_zone text NOT NULL DEFAULT 'UTC',
    website text,
    opening_hours text,
    opening_hours_origin text NOT NULL DEFAULT 'manual'
        CHECK (opening_hours_origin IN ('import', 'manual')),
    description text,
    operator_name text,
    brand text,
    image_url text,
    price_category text CHECK (price_category IN ('economy', 'medium', 'premium')),
    booking_mode text NOT NULL DEFAULT 'none'
        CHECK (booking_mode IN ('none', 'slots', 'request', 'both')),
    -- Switches free time off without losing the saved booking hours.
    time_booking_enabled boolean NOT NULL DEFAULT true,
    claim_status text NOT NULL DEFAULT 'unclaimed'
        CHECK (claim_status IN ('unclaimed', 'pending', 'claimed')),
    verification_status text NOT NULL DEFAULT 'unverified'
        CHECK (verification_status IN ('unverified', 'verified', 'rejected')),
    quality_flags text[] NOT NULL DEFAULT '{}',
    is_active boolean NOT NULL DEFAULT true,
    -- Who created the card in the cabinet. Empty for imported and admin cards.
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    -- Written by the API (internal/searchindex) in the transaction that changes the card. After
    -- loading data with plain SQL run rebuild-search.
    -- Weights of the document: A name and brand, B address, C description.
    search_name text NOT NULL DEFAULT '',
    search_address text NOT NULL DEFAULT '',
    search_document tsvector NOT NULL DEFAULT ''
);

CREATE INDEX auto_service_points_location_idx
    ON auto_service_points USING gist (location);
CREATE INDEX auto_service_points_category_idx
    ON auto_service_points (category) WHERE is_active;
CREATE INDEX auto_service_points_city_idx
    ON auto_service_points (city) WHERE is_active;
CREATE INDEX auto_service_points_search_document_idx
    ON auto_service_points USING gin (search_document);
CREATE INDEX auto_service_points_search_trgm_idx
    ON auto_service_points USING gin (search_name gin_trgm_ops, search_address gin_trgm_ops);

-- A phone is matched by its last digits. The phone of a card may be not in E.164, and then it has
-- no row in service_point_phones.
CREATE INDEX auto_service_points_phone_suffix_idx
    ON auto_service_points (reverse(regexp_replace(COALESCE(phone_normalized, phone, ''), '[^0-9]', '', 'g')) text_pattern_ops);

CREATE TABLE auto_service_point_sources (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    source text NOT NULL,
    external_id text NOT NULL,
    source_url text NOT NULL,
    source_attribution text NOT NULL,
    source_license text NOT NULL,
    source_license_url text NOT NULL,
    retrieved_at timestamptz NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'missing', 'error')),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    last_attempt_at timestamptz NOT NULL DEFAULT now(),
    opening_hours_raw text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (source, external_id)
);

CREATE INDEX auto_service_point_sources_point_idx
    ON auto_service_point_sources (auto_service_point_id);

-- All numbers of a card. The primary one is the public auto_service_points.phone and is written
-- together with it; the others only help the owner to claim the card.
CREATE TABLE service_point_phones (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    phone text NOT NULL CHECK (phone ~ '^\+[1-9][0-9]{7,14}$'),
    label text NOT NULL DEFAULT '' CHECK (char_length(label) <= 60),
    source text NOT NULL DEFAULT 'card' CHECK (source IN ('card', 'member', 'admin')),
    is_primary boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (auto_service_point_id, phone)
);

CREATE UNIQUE INDEX service_point_phones_one_primary_idx
    ON service_point_phones (auto_service_point_id) WHERE is_primary;
CREATE INDEX service_point_phones_phone_idx ON service_point_phones (phone);
CREATE INDEX service_point_phones_suffix_idx
    ON service_point_phones (reverse(phone) text_pattern_ops);

CREATE TABLE auto_service_point_opening_hours (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    weekday smallint NOT NULL CHECK (weekday BETWEEN 0 AND 6),
    is_closed boolean NOT NULL DEFAULT false,
    opens_at time,
    closes_at time,
    local_minutes int4range GENERATED ALWAYS AS (
        CASE
            WHEN is_closed OR (opens_at = time '00:00' AND closes_at = time '00:00')
                THEN int4range(0, 1440, '[)')
            ELSE int4range(
                (EXTRACT(EPOCH FROM opens_at)::integer / 60),
                CASE
                    WHEN closes_at = time '00:00' THEN 1440
                    ELSE EXTRACT(EPOCH FROM closes_at)::integer / 60
                END,
                '[)'
            )
        END
    ) STORED,
    CHECK (
        (is_closed AND opens_at IS NULL AND closes_at IS NULL)
        OR (
            NOT is_closed AND opens_at IS NOT NULL AND closes_at IS NOT NULL
            AND EXTRACT(SECOND FROM opens_at) = 0
            AND EXTRACT(SECOND FROM closes_at) = 0
            AND (closes_at = time '00:00' OR opens_at < closes_at)
        )
    ),
    EXCLUDE USING gist (point_id WITH =, weekday WITH =, local_minutes WITH &&)
);

CREATE INDEX auto_service_point_opening_hours_point_idx
    ON auto_service_point_opening_hours (point_id, weekday, opens_at);

CREATE TABLE auto_service_point_tags (
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    tag_id uuid NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'rejected')),
    requested_by uuid REFERENCES users(id),
    evidence jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(evidence) = 'object'),
    verified_by uuid REFERENCES users(id),
    verified_at timestamptz,
    rejection_reason text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (auto_service_point_id, tag_id),
    -- Only an import checked by hand may have no requester and no verifier.
    CONSTRAINT auto_service_point_tags_check CHECK (
        (requested_by IS NOT NULL OR evidence->>'curation' = 'manual_source_review')
        AND (
            (status = 'pending' AND verified_by IS NULL AND verified_at IS NULL)
            OR (
                status = 'verified'
                AND verified_at IS NOT NULL
                AND (
                    verified_by IS NOT NULL
                    OR (requested_by IS NULL AND evidence->>'curation' = 'manual_source_review')
                )
            )
            OR (status = 'rejected' AND verified_by IS NOT NULL AND verified_at IS NOT NULL)
        )
    )
);

CREATE INDEX auto_service_point_tags_verified_idx
    ON auto_service_point_tags (tag_id, auto_service_point_id)
    WHERE status = 'verified';
CREATE INDEX auto_service_point_tags_moderation_idx
    ON auto_service_point_tags (status, created_at);

CREATE TABLE service_favorites (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, service_point_id)
);

CREATE INDEX service_favorites_user_created_idx
    ON service_favorites (user_id, created_at DESC, service_point_id);

-- Districts. An area is a circle, a rough approximation that is good enough to say "in Mokotów"
-- without borders of districts, which would need a licensed source.
CREATE TABLE search_areas (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(?:-[a-z0-9]+)*$'),
    name text NOT NULL,
    name_ru text NOT NULL,
    aliases text[] NOT NULL DEFAULT '{}',
    center geography(Point, 4326) NOT NULL,
    radius_meters integer NOT NULL CHECK (radius_meters > 0)
);

COMMIT;
