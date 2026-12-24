BEGIN;

-- Keep the original modes so the down migration can restore them without
-- deleting services, schedules or slots that may already have been used.
CREATE TABLE IF NOT EXISTS local_booking_skeleton_modes (
    auto_service_point_id uuid PRIMARY KEY
        REFERENCES auto_service_points(id) ON DELETE CASCADE,
    previous_booking_mode text NOT NULL
        CHECK (previous_booking_mode IN ('none', 'slots', 'request', 'both'))
);

INSERT INTO local_booking_skeleton_modes (auto_service_point_id, previous_booking_mode)
SELECT id, booking_mode
FROM auto_service_points
WHERE is_active
ON CONFLICT (auto_service_point_id) DO NOTHING;

UPDATE auto_service_points
SET booking_mode = 'both', updated_at = now()
WHERE is_active
    AND booking_mode <> 'both'
    AND id IN (SELECT auto_service_point_id FROM local_booking_skeleton_modes);

INSERT INTO services (
    auto_service_point_id, name, description, duration_minutes, currency
)
SELECT id, 'Обслуживание автомобиля', 'Базовая услуга локального этапа записи', 60, 'PLN'
FROM auto_service_points
WHERE is_active
ON CONFLICT (auto_service_point_id, name) DO NOTHING;

INSERT INTO booking_resources (auto_service_point_id, name, kind)
SELECT id, 'Основной пост', 'post'
FROM auto_service_points
WHERE is_active
ON CONFLICT (auto_service_point_id, name) DO NOTHING;

-- Do not replace or duplicate an existing resource schedule for a weekday.
INSERT INTO schedules (
    booking_resource_id, weekday, opens_at, closes_at, time_zone,
    slot_duration_minutes, valid_from
)
SELECT r.id, weekdays.weekday, '09:00'::time, '18:00'::time,
    'UTC', 60, current_date
FROM booking_resources r
JOIN auto_service_points p ON p.id = r.auto_service_point_id AND p.is_active
CROSS JOIN (VALUES (0::smallint), (1), (2), (3), (4)) AS weekdays(weekday)
WHERE NOT EXISTS (
    SELECT 1
    FROM schedules existing
    WHERE existing.booking_resource_id = r.id
        AND existing.weekday = weekdays.weekday
);

-- Pre-generate hourly [) slots for today and the next 13 days. Existing
-- slots (including blocked or user-created ones) are deliberately preserved.
INSERT INTO slots (booking_resource_id, time_range)
SELECT r.id, tstzrange(
    generated.starts_at,
    generated.starts_at + make_interval(mins => s.slot_duration_minutes),
    '[)'
)
FROM schedules s
JOIN booking_resources r ON r.id = s.booking_resource_id
JOIN auto_service_points p ON p.id = r.auto_service_point_id AND p.is_active
CROSS JOIN LATERAL generate_series(current_date, current_date + 13, interval '1 day') AS days(day)
CROSS JOIN LATERAL generate_series(
    (days.day + s.opens_at) AT TIME ZONE s.time_zone,
    (days.day + s.closes_at - make_interval(mins => s.slot_duration_minutes)) AT TIME ZONE s.time_zone,
    make_interval(mins => s.slot_duration_minutes)
) AS generated(starts_at)
WHERE s.weekday = (EXTRACT(ISODOW FROM days.day)::smallint - 1)
    AND s.valid_from <= days.day
    AND (s.valid_until IS NULL OR s.valid_until >= days.day)
ON CONFLICT (booking_resource_id, starts_at) DO NOTHING;

COMMIT;
