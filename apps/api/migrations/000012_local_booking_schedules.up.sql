BEGIN;

-- Metadata keeps the selected time zone and duration even when every weekday
-- is closed (closed days have no row in schedules). is_custom protects schedules
-- explicitly edited through the local booking-schedule API from later backfills.
CREATE TABLE IF NOT EXISTS local_booking_schedule_settings (
    booking_resource_id uuid PRIMARY KEY
        REFERENCES booking_resources(id) ON DELETE CASCADE,
    time_zone text NOT NULL,
    slot_duration_minutes integer NOT NULL CHECK (slot_duration_minutes > 0),
    is_custom boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Classify pre-existing schedules conservatively. Only the complete, untouched
-- 000011 template is automatic; partial or otherwise different schedules are
-- considered custom and are not rewritten below.
INSERT INTO local_booking_schedule_settings (
    booking_resource_id, time_zone, slot_duration_minutes, is_custom
)
SELECT r.id,
    COALESCE((
        SELECT s.time_zone FROM schedules s
        WHERE s.booking_resource_id = r.id
        ORDER BY s.weekday, s.valid_from, s.id LIMIT 1
    ), p.time_zone),
    COALESCE((
        SELECT s.slot_duration_minutes FROM schedules s
        WHERE s.booking_resource_id = r.id
        ORDER BY s.weekday, s.valid_from, s.id LIMIT 1
    ), 60),
    EXISTS (SELECT 1 FROM schedules s WHERE s.booking_resource_id = r.id)
        AND NOT (
            (SELECT count(*) FROM schedules s WHERE s.booking_resource_id = r.id) = 5
            AND NOT EXISTS (
                SELECT 1 FROM schedules s
                WHERE s.booking_resource_id = r.id
                    AND (
                        s.weekday NOT BETWEEN 0 AND 4
                        OR s.opens_at <> time '09:00'
                        OR s.closes_at <> time '18:00'
                        OR s.time_zone <> 'UTC'
                        OR s.slot_duration_minutes <> 60
                        OR s.valid_until IS NOT NULL
                        OR s.valid_from <> (s.created_at AT TIME ZONE current_setting('TimeZone'))::date
                    )
            )
        )
FROM booking_resources r
JOIN auto_service_points p ON p.id = r.auto_service_point_id
WHERE r.name = 'Основной пост'
ON CONFLICT (booking_resource_id) DO NOTHING;

-- Migrate each remaining 000011 template. Full-day 00:00-00:00 opening-hours
-- rules are skipped: the legacy schedules schema cannot represent 24:00 and
-- this task deliberately does not add overnight/full-day booking semantics.
DO $$
DECLARE
    target record;
BEGIN
    FOR target IN
        SELECT r.id AS resource_id, p.id AS point_id, p.time_zone
        FROM booking_resources r
        JOIN auto_service_points p ON p.id = r.auto_service_point_id AND p.is_active
        JOIN local_booking_schedule_settings settings
            ON settings.booking_resource_id = r.id AND NOT settings.is_custom
        WHERE r.name = 'Основной пост'
            AND (SELECT count(*) FROM schedules s WHERE s.booking_resource_id = r.id) = 5
            AND NOT EXISTS (
                SELECT 1 FROM schedules s
                WHERE s.booking_resource_id = r.id
                    AND (
                        s.weekday NOT BETWEEN 0 AND 4
                        OR s.opens_at <> time '09:00'
                        OR s.closes_at <> time '18:00'
                        OR s.time_zone <> 'UTC'
                        OR s.slot_duration_minutes <> 60
                        OR s.valid_until IS NOT NULL
                        OR s.valid_from <> (s.created_at AT TIME ZONE current_setting('TimeZone'))::date
                    )
            )
    LOOP
        -- Never remove occupied, blocked, past or booking-referenced slots.
        DELETE FROM slots s
        WHERE s.booking_resource_id = target.resource_id
            AND s.starts_at > now()
            AND NOT s.is_blocked
            AND NOT EXISTS (
                SELECT 1 FROM booking_resource_intervals occupied
                WHERE occupied.booking_resource_id = s.booking_resource_id
                    AND occupied.time_range && s.time_range
            )
            AND NOT EXISTS (SELECT 1 FROM bookings b WHERE b.slot_id = s.id);

        DELETE FROM schedules WHERE booking_resource_id = target.resource_id;

        -- One booking interval per weekday: earliest opening and latest closing
        -- across non-closed structured rules. Midnight closing sorts as 24:00.
        INSERT INTO schedules (
            booking_resource_id, weekday, opens_at, closes_at, time_zone,
            slot_duration_minutes, valid_from
        )
        SELECT target.resource_id, h.weekday, min(h.opens_at),
            CASE WHEN bool_or(h.closes_at = time '00:00')
                THEN time '00:00' ELSE max(h.closes_at) END,
            target.time_zone, 60, (now() AT TIME ZONE target.time_zone)::date
        FROM auto_service_point_opening_hours h
        WHERE h.point_id = target.point_id
            AND NOT h.is_closed
            AND NOT (h.opens_at = time '00:00' AND h.closes_at = time '00:00')
        GROUP BY h.weekday
        HAVING NOT (
            min(h.opens_at) = time '00:00'
            AND bool_or(h.closes_at = time '00:00')
        );

        -- Raw opening_hours is deliberately never interpreted. The fallback is
        -- used only when the card has no structured rules at all.
        IF NOT EXISTS (
            SELECT 1 FROM auto_service_point_opening_hours h
            WHERE h.point_id = target.point_id
        ) THEN
            INSERT INTO schedules (
                booking_resource_id, weekday, opens_at, closes_at, time_zone,
                slot_duration_minutes, valid_from
            )
            SELECT target.resource_id, weekdays.weekday, time '09:00', time '18:00',
                target.time_zone, 60, (now() AT TIME ZONE target.time_zone)::date
            FROM generate_series(0, 4) AS weekdays(weekday);
        END IF;

        UPDATE local_booking_schedule_settings
        SET time_zone = target.time_zone, slot_duration_minutes = 60, updated_at = now()
        WHERE booking_resource_id = target.resource_id AND NOT is_custom;

        INSERT INTO slots (booking_resource_id, time_range)
        SELECT target.resource_id, tstzrange(
            generated.starts_at,
            generated.starts_at + make_interval(mins => s.slot_duration_minutes),
            '[)'
        )
        FROM schedules s
        CROSS JOIN LATERAL generate_series(
            (now() AT TIME ZONE s.time_zone)::date,
            (now() AT TIME ZONE s.time_zone)::date + 13,
            interval '1 day'
        ) AS days(day)
        CROSS JOIN LATERAL generate_series(
            (days.day + s.opens_at) AT TIME ZONE s.time_zone,
            (days.day + s.closes_at
                + CASE WHEN s.closes_at = time '00:00' THEN interval '1 day' ELSE interval '0' END
                - make_interval(mins => s.slot_duration_minutes)) AT TIME ZONE s.time_zone,
            make_interval(mins => s.slot_duration_minutes)
        ) AS generated(starts_at)
        WHERE s.booking_resource_id = target.resource_id
            AND s.weekday = (EXTRACT(ISODOW FROM days.day)::smallint - 1)
            AND s.valid_from <= days.day
            AND (s.valid_until IS NULL OR s.valid_until >= days.day)
        ON CONFLICT (booking_resource_id, starts_at) DO NOTHING;
    END LOOP;
END $$;

COMMIT;
