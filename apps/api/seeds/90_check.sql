-- Nothing in the database derives or checks these rows, so the seed confirms them itself.
-- Hours, mileage and SMS settings are checked only on the first run: later they may be edited in the application.
-- Any broken rule stops the script and the transaction leaves nothing behind.
DO $$
DECLARE
    broken text;
BEGIN
    SELECT string_agg(rule || ': ' || rows, '; ') INTO broken FROM (
        SELECT 'confirmed visits without the same booked interval' AS rule, count(*) AS rows FROM (
            SELECT b.id FROM bookings b LEFT JOIN booking_resource_intervals i ON i.booking_id = b.id
            WHERE b.id::text LIKE 'b0000000-%' AND b.status = 'confirmed' AND b.kind = 'time'
                AND (i.id IS NULL OR i.time_range <> b.time_range OR i.booking_resource_id <> b.booking_resource_id)
            UNION ALL
            SELECT r.id FROM booking_requests r LEFT JOIN booking_resource_intervals i ON i.booking_request_id = r.id
            WHERE r.id::text LIKE 'b1000000-%' AND r.status = 'confirmed'
                AND (i.id IS NULL OR i.time_range <> r.agreed_time_range OR i.booking_resource_id <> r.booking_resource_id)
        ) missing
        UNION ALL
        SELECT 'booked intervals of visits that are not confirmed', count(*)
        FROM booking_resource_intervals i
        LEFT JOIN bookings b ON b.id = i.booking_id LEFT JOIN booking_requests r ON r.id = i.booking_request_id
        WHERE (i.booking_id::text LIKE 'b0000000-%' OR i.booking_request_id::text LIKE 'b1000000-%')
            AND COALESCE(b.status, r.status) <> 'confirmed'
        UNION ALL
        SELECT 'confirmed bookings by day without a place on each day', count(*) FROM bookings b
        JOIN auto_service_points p ON p.id = b.auto_service_point_id
        WHERE b.id::text LIKE 'b0000000-%' AND b.kind = 'day' AND b.status = 'confirmed'
            AND (upper(b.time_range) AT TIME ZONE p.time_zone)::date - (lower(b.time_range) AT TIME ZONE p.time_zone)::date
                <> (SELECT count(*) FROM booking_day_places d WHERE d.booking_id = b.id)
        UNION ALL
        SELECT 'visits outside booking hours', count(*) FROM (
            SELECT auto_service_point_id, time_range FROM bookings WHERE id::text LIKE 'b0000000-%' AND kind = 'time'
            UNION ALL
            SELECT auto_service_point_id, unnest(ARRAY[desired_time_range, proposed_time_range, agreed_time_range])
            FROM booking_requests WHERE id::text LIKE 'b1000000-%'
        ) v JOIN auto_service_points p ON p.id = v.auto_service_point_id
        CROSS JOIN LATERAL (SELECT lower(v.time_range) AT TIME ZONE p.time_zone AS starts, upper(v.time_range) AT TIME ZONE p.time_zone AS ends) l
        WHERE EXISTS (SELECT 1 FROM demo_visit) AND v.time_range IS NOT NULL AND NOT EXISTS (
            SELECT 1 FROM schedules h JOIN booking_resources r ON r.id = h.booking_resource_id
            WHERE r.auto_service_point_id = p.id AND h.weekday = EXTRACT(isodow FROM l.starts) - 1
                AND h.valid_from <= l.starts::date AND h.opens_at <= l.starts::time AND l.ends <= l.starts::date + h.closes_at
                    + CASE WHEN h.closes_at = time '00:00' THEN interval '1 day' ELSE interval '0' END
        )
        UNION ALL
        SELECT 'visits whose history does not end in their status', count(*) FROM (
            SELECT b.id FROM bookings b LEFT JOIN booking_status_history h ON h.booking_id = b.id AND h.version = b.version
            WHERE b.id::text LIKE 'b0000000-%' AND h.to_status IS DISTINCT FROM b.status
            UNION ALL
            SELECT r.id FROM booking_requests r LEFT JOIN booking_request_status_history h ON h.booking_request_id = r.id AND h.version = r.version
            WHERE r.id::text LIKE 'b1000000-%' AND h.to_status IS DISTINCT FROM r.status
        ) h WHERE EXISTS (SELECT 1 FROM demo_visit)
        UNION ALL
        SELECT 'work reports without lines, with a wrong total or without a visit', count(*) FROM work_orders o
        WHERE o.id::text LIKE 'e5000000-%' AND (
            o.total_minor IS DISTINCT FROM (SELECT sum(i.total_minor) FROM work_order_items i WHERE i.work_order_id = o.id)
            OR NOT EXISTS (SELECT 1 FROM visits v WHERE v.work_order_id = o.id)
        )
        UNION ALL
        SELECT 'saved booking hours of a service without an active member', count(*)
        FROM local_booking_schedule_settings s JOIN booking_resources r ON r.id = s.booking_resource_id
        JOIN demo_point d ON d.id = r.auto_service_point_id
        WHERE EXISTS (SELECT 1 FROM demo_visit) AND NOT EXISTS (
            SELECT 1 FROM auto_service_point_memberships m WHERE m.auto_service_point_id = d.id AND m.status = 'active'
        )
        UNION ALL
        SELECT 'cards whose phone is not their primary number', count(*)
        FROM auto_service_points p JOIN demo_point d ON d.id = p.id
        LEFT JOIN service_point_phones n ON n.auto_service_point_id = p.id AND n.is_primary
        WHERE n.phone IS DISTINCT FROM p.phone
        UNION ALL
        SELECT 'claimed services without an active owner who has an approved claim or created the card', count(*)
        FROM auto_service_points p JOIN demo_point d ON d.id = p.id
        WHERE p.claim_status = 'claimed' AND NOT EXISTS (
            SELECT 1 FROM auto_service_point_memberships m
            WHERE m.auto_service_point_id = p.id AND m.role = 'owner' AND m.status = 'active' AND (m.user_id = p.created_by OR EXISTS (
                SELECT 1 FROM claim_requests c
                WHERE c.auto_service_point_id = p.id AND c.requester_id = m.user_id AND c.status = 'approved'
            ))
        )
        UNION ALL
        SELECT 'offers linked to a tag that is not a work', count(*)
        FROM services s JOIN demo_point d ON d.id = s.auto_service_point_id JOIN tags t ON t.id = s.work_tag_id
        WHERE t.kind <> 'specialization'
        UNION ALL
        SELECT 'demo accounts that would get SMS', count(*) FROM demo_user u
        WHERE EXISTS (SELECT 1 FROM demo_visit) AND (NOT EXISTS (SELECT 1 FROM notification_preferences q WHERE q.user_id = u.id AND NOT q.sms_changes AND NOT q.sms_reminders)
            OR EXISTS (
                SELECT 1 FROM auto_service_point_memberships m
                LEFT JOIN service_notification_settings n USING (auto_service_point_id, user_id)
                WHERE m.user_id = u.id AND m.status = 'active' AND COALESCE(n.sms, m.role = 'owner')
            ))
        UNION ALL
        SELECT 'unknown time zones', count(*) FROM auto_service_points p JOIN demo_point d ON d.id = p.id
        WHERE NOT EXISTS (SELECT 1 FROM pg_timezone_names z WHERE z.name = p.time_zone)
        UNION ALL
        SELECT 'garage rows without the tag of their slug', count(*) FROM (
            SELECT 1 FROM demo_car c JOIN garage_vehicles v ON v.id = c.id WHERE v.make_tag_id IS NULL
            UNION ALL SELECT 1 FROM demo_reminder d WHERE d.slug IS NOT NULL AND NOT EXISTS (SELECT 1 FROM tags t WHERE t.kind = 'specialization' AND t.slug = d.slug)
            UNION ALL SELECT 1 FROM demo_entry d WHERE NOT EXISTS (SELECT 1 FROM tags t WHERE t.kind = 'specialization' AND t.slug = d.slug)
        ) g
        UNION ALL
        SELECT 'garage records with mileage that goes back', count(*) FROM (
            SELECT odometer_km, lag(odometer_km) OVER (PARTITION BY vehicle_id ORDER BY day, odometer_km) AS previous
            FROM (
                SELECT vehicle_id, performed_on AS day, odometer_km FROM garage_maintenance_entries WHERE id::text LIKE 'e4700000-%' AND odometer_km IS NOT NULL
                UNION ALL SELECT vehicle_id, fueled_on, odometer_km FROM garage_fuel_entries WHERE id::text LIKE 'f0e10000-%'
                UNION ALL SELECT vehicle_id, recorded_on, odometer_km FROM garage_odometer_readings WHERE vehicle_id::text LIKE 'ca400000-%'
                UNION ALL SELECT id, 'infinity', current_odometer_km FROM garage_vehicles WHERE id::text LIKE 'ca400000-%'
            ) r
        ) m WHERE EXISTS (SELECT 1 FROM demo_car) AND odometer_km < previous
    ) checks WHERE rows > 0;
    IF broken IS NOT NULL THEN
        RAISE EXCEPTION 'Demo data is inconsistent: %', broken;
    END IF;
END $$;
