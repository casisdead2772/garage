BEGIN;

CREATE TABLE services (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    work_tag_id uuid REFERENCES tags(id) ON DELETE RESTRICT,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    duration_minutes integer NOT NULL CHECK (duration_minutes > 0),
    price_kind text NOT NULL DEFAULT 'unknown'
        CHECK (price_kind IN ('unknown', 'exact', 'from', 'range')),
    price_minor bigint CHECK (price_minor >= 0),
    price_to_minor bigint,
    currency text CHECK (currency ~ '^[A-Z]{3}$'),
    price_includes text NOT NULL DEFAULT 'labor'
        CHECK (price_includes IN ('labor', 'labor_and_parts')),
    price_conditions text NOT NULL DEFAULT '',
    price_updated_at timestamptz,
    price_updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
    price_source_type text NOT NULL DEFAULT 'owner',
    price_source_url text NOT NULL DEFAULT '',
    price_source_attribution text NOT NULL DEFAULT '',
    price_source_sha256 bytea,
    price_source_retrieved_at timestamptz,
    import_source text NOT NULL DEFAULT '',
    import_external_id text NOT NULL DEFAULT '',
    import_managed boolean NOT NULL DEFAULT false,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    -- Written by the API (internal/searchindex), like the search columns of a card.
    search_document tsvector NOT NULL DEFAULT '',
    UNIQUE (auto_service_point_id, name),
    UNIQUE (id, auto_service_point_id),
    CONSTRAINT services_price_range_check CHECK (
        (price_kind = 'unknown' AND price_minor IS NULL AND price_to_minor IS NULL)
        OR (price_kind IN ('exact', 'from') AND price_minor IS NOT NULL AND price_to_minor IS NULL)
        OR (
            price_kind = 'range' AND price_minor IS NOT NULL AND price_to_minor IS NOT NULL
            AND price_to_minor >= price_minor
        )
    ),
    CONSTRAINT services_price_source_check CHECK (
        (
            price_source_type = 'owner'
            AND price_source_url = ''
            AND price_source_retrieved_at IS NULL
            AND price_source_attribution = ''
            AND price_source_sha256 IS NULL
        )
        OR (
            price_source_type = 'external_url'
            AND price_source_url ~ '^https?://'
            AND price_source_retrieved_at IS NOT NULL
            AND price_source_attribution = ''
            AND price_source_sha256 IS NULL
        )
        OR (
            price_source_type = 'local_document'
            AND price_source_url = ''
            AND price_source_retrieved_at IS NOT NULL
            AND price_source_attribution <> ''
            AND price_source_sha256 IS NOT NULL
            AND octet_length(price_source_sha256) = 32
        )
    ),
    CONSTRAINT services_import_identity_check CHECK (
        (import_source = '' AND import_external_id = '')
        OR (import_source <> '' AND import_external_id <> '')
    )
);

CREATE INDEX services_point_active_idx
    ON services (auto_service_point_id, id) WHERE is_active;
CREATE INDEX services_public_offers_idx
    ON services (auto_service_point_id, name, id)
    WHERE is_active;
CREATE INDEX services_work_tag_idx ON services (work_tag_id);
CREATE UNIQUE INDEX services_import_identity_idx
    ON services (import_source, import_external_id)
    WHERE import_source <> '';
CREATE INDEX services_search_document_idx
    ON services USING gin (search_document) WHERE is_active;

COMMIT;
