BEGIN;

DROP TRIGGER auto_service_points_claim_validation ON auto_service_points;
DROP FUNCTION ensure_claimed_point_is_confirmed();
DROP TRIGGER auto_service_points_time_zone_validation ON auto_service_points;
DROP TRIGGER schedules_time_zone_validation ON schedules;
DROP TRIGGER schedule_exceptions_time_zone_validation ON schedule_exceptions;
DROP FUNCTION validate_time_zone();

DROP TABLE analytics_events;
DROP TABLE outbox_events;
DROP TABLE idempotency_keys;
DROP TABLE visits;
DROP TABLE booking_request_status_history;
DROP TABLE booking_status_history;
DROP TABLE booking_requests;
DROP TABLE bookings;
DROP TABLE slots;
DROP TABLE schedule_exceptions;
DROP TABLE schedule_breaks;
DROP TABLE schedules;
DROP TABLE booking_resources;
DROP TABLE work_order_documents;
DROP TABLE work_order_history;
DROP TABLE work_order_items;
DROP TABLE work_orders;
DROP TABLE services;
DROP TABLE auto_service_point_duplicates;
DROP TABLE auto_service_point_tags;
DROP TABLE tags;
DROP TABLE claim_request_evidence;
DROP TABLE claim_requests;
DROP TABLE auto_service_point_memberships;
DROP TABLE auth_sessions;
DROP TABLE auth_otp_challenges;
DROP TABLE user_roles;
DROP TABLE users;

ALTER TABLE auto_service_point_sources
    DROP COLUMN last_attempt_at,
    DROP COLUMN last_seen_at,
    DROP COLUMN status;

ALTER TABLE auto_service_points
    DROP COLUMN booking_mode,
    DROP COLUMN price_category,
    DROP COLUMN time_zone;

COMMIT;
