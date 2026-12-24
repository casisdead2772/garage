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
    website text,
    opening_hours text,
    description text,
    operator_name text,
    brand text,
    image_url text,
    claim_status text NOT NULL DEFAULT 'unclaimed'
        CHECK (claim_status IN ('unclaimed', 'pending', 'claimed')),
    verification_status text NOT NULL DEFAULT 'unverified'
        CHECK (verification_status IN ('unverified', 'verified', 'rejected')),
    quality_flags text[] NOT NULL DEFAULT '{}',
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX auto_service_points_location_idx
    ON auto_service_points USING gist (location);
CREATE INDEX auto_service_points_category_idx
    ON auto_service_points (category) WHERE is_active;
CREATE INDEX auto_service_points_city_idx
    ON auto_service_points (city) WHERE is_active;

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
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (source, external_id)
);

CREATE INDEX auto_service_point_sources_point_idx
    ON auto_service_point_sources (auto_service_point_id);

COMMIT;
