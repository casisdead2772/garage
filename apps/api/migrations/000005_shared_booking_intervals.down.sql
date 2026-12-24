BEGIN;

DROP TRIGGER booking_requests_resource_interval_sync ON booking_requests;
DROP TRIGGER bookings_resource_interval_sync ON bookings;
DROP FUNCTION sync_booking_resource_interval();
DROP TABLE booking_resource_intervals;

COMMIT;
