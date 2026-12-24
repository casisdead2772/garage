BEGIN;

ALTER TABLE auto_service_points
    ADD COLUMN opening_hours_origin text NOT NULL DEFAULT 'manual'
        CHECK (opening_hours_origin IN ('import', 'manual'));

ALTER TABLE auto_service_point_sources
    ADD COLUMN opening_hours_raw text;

UPDATE auto_service_point_sources src
SET opening_hours_raw = s.opening_hours
FROM auto_service_points s
WHERE s.id = src.auto_service_point_id
    AND src.source = 'openstreetmap';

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

COMMIT;
