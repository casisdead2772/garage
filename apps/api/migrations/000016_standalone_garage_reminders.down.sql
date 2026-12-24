BEGIN;

UPDATE garage_vehicles SET current_odometer_km = 0 WHERE current_odometer_km IS NULL;
ALTER TABLE garage_vehicles
    ALTER COLUMN current_odometer_km SET NOT NULL;

DELETE FROM garage_maintenance_reminders
WHERE repeat_every_km IS NULL AND repeat_every_months IS NULL;

ALTER TABLE garage_maintenance_reminders
    DROP CONSTRAINT IF EXISTS garage_maintenance_reminders_schedule_check,
    DROP COLUMN next_due_date,
    DROP COLUMN next_due_odometer_km,
    ADD CONSTRAINT garage_maintenance_reminders_check CHECK (repeat_every_km IS NOT NULL OR repeat_every_months IS NOT NULL);

COMMIT;
