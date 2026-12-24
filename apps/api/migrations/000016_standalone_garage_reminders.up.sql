BEGIN;

ALTER TABLE garage_vehicles
    ALTER COLUMN current_odometer_km DROP NOT NULL;

ALTER TABLE garage_maintenance_reminders
    ADD COLUMN next_due_date date,
    ADD COLUMN next_due_odometer_km integer CHECK (next_due_odometer_km >= 0 AND next_due_odometer_km <= 2000000),
    DROP CONSTRAINT IF EXISTS garage_maintenance_reminders_check,
    ADD CONSTRAINT garage_maintenance_reminders_schedule_check CHECK (
        repeat_every_km IS NOT NULL OR repeat_every_months IS NOT NULL OR
        next_due_date IS NOT NULL OR next_due_odometer_km IS NOT NULL
    );

COMMIT;
