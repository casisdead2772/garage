BEGIN;

DROP TABLE auto_service_point_opening_hours;

ALTER TABLE auto_service_point_sources
    DROP COLUMN opening_hours_raw;

ALTER TABLE auto_service_points
    DROP COLUMN opening_hours_origin;

COMMIT;
