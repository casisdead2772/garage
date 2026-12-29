BEGIN;

CREATE TABLE tags (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind text NOT NULL CHECK (kind IN ('specialization', 'vehicle_make', 'feature', 'amenity')),
    slug text NOT NULL CHECK (slug ~ '^[a-z0-9]+(?:-[a-z0-9]+)*$'),
    name_ru text NOT NULL,
    is_active boolean NOT NULL DEFAULT true,
    sort_order integer NOT NULL DEFAULT 1000,
    work_level text,
    work_group text,
    default_interval_km integer CHECK (default_interval_km > 0),
    default_interval_months integer CHECK (default_interval_months > 0),
    -- Every service of this category does the work, even without a tag or an offer.
    service_category text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (kind, slug),
    CONSTRAINT tags_work_level_check CHECK (
        (kind = 'specialization' AND work_level IS NOT NULL AND work_level IN ('basic', 'specialized'))
        OR (kind <> 'specialization' AND work_level IS NULL)
    ),
    CONSTRAINT tags_work_group_check CHECK (
        work_group IS NULL
        OR (kind = 'specialization' AND work_group IN (
            'maintenance', 'brakes', 'wheels', 'engine', 'electrics', 'body', 'care'
        ))
    ),
    CONSTRAINT tags_work_details_check CHECK (
        kind = 'specialization'
        OR (default_interval_km IS NULL AND default_interval_months IS NULL AND service_category IS NULL)
    )
);

-- One alias may belong to several tags: "то" means both maintenance and inspection.
CREATE TABLE tag_aliases (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tag_id uuid NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    alias text NOT NULL CHECK (char_length(alias) BETWEEN 1 AND 80),
    -- textmatch.Normalize(alias), written by the API.
    normalized text NOT NULL CHECK (normalized <> ''),
    locale text NOT NULL DEFAULT 'ru' CHECK (locale ~ '^[a-z]{2}$'),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tag_id, normalized)
);

CREATE INDEX tag_aliases_normalized_idx ON tag_aliases (normalized);

COMMIT;
