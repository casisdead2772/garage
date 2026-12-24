BEGIN;

-- Safe rollback for a data-backfill migration: restore only modes recorded by
-- the up migration. Seeded services, resources, schedules and slots are left
-- untouched because users may have changed or referenced them since rollout.
UPDATE auto_service_points p
SET booking_mode = saved.previous_booking_mode, updated_at = now()
FROM local_booking_skeleton_modes saved
WHERE saved.auto_service_point_id = p.id
    AND p.booking_mode IS DISTINCT FROM saved.previous_booking_mode;

DROP TABLE local_booking_skeleton_modes;

COMMIT;
