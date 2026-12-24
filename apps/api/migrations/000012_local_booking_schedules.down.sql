BEGIN;

-- Schedules, slots, bookings and requests are intentionally left untouched:
-- they may have acquired references or administrator changes since rollout.
DROP TABLE IF EXISTS local_booking_schedule_settings;

COMMIT;
