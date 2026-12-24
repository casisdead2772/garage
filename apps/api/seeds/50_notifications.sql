-- In-app notifications and settings. SMS is off for every demo account: the scheduler also sees
-- demo visits, and these numbers may belong to real people. No outbox events and no Telegram rows.
INSERT INTO notification_preferences (user_id, sms_changes, sms_reminders, quiet_from, quiet_to)
SELECT id, false, false, CASE key WHEN 'driver' THEN time '23:30' ELSE '22:00' END, CASE key WHEN 'driver' THEN time '06:30' ELSE '08:00' END
FROM demo_user
ON CONFLICT DO NOTHING;

-- The staff member only wants new bookings; the others have the defaults, but without SMS.
INSERT INTO service_notification_settings (auto_service_point_id, user_id, new_bookings, changes, morning_list, sms)
SELECT p.id, u.id, true, m.key <> 'staff', m.key <> 'staff', false
FROM demo_member m JOIN demo_user u USING (key) JOIN demo_point p USING (n)
ON CONFLICT DO NOTHING;

-- Texts look like those of internal/notifications/text.go. A service message goes to every member
-- who wants it. Nothing is added when the visits were not added by this run.
INSERT INTO notifications (user_id, auto_service_point_id, kind, title, body, link, deduplication_key, created_at, read_at)
SELECT u.id, CASE WHEN r.to_service THEN v.point_id END, e.kind, e.title,
    concat_ws(E'\n', CASE WHEN NOT r.to_service THEN p.name END,
        (ARRAY['пн', 'вт', 'ср', 'чт', 'пт', 'сб', 'вс'])[EXTRACT(isodow FROM l.starts)::int] || ', ' || EXTRACT(day FROM l.starts) || ' '
            || (ARRAY['января', 'февраля', 'марта', 'апреля', 'мая', 'июня', 'июля', 'августа', 'сентября', 'октября', 'ноября', 'декабря'])[EXTRACT(month FROM l.starts)::int]
            || ', ' || to_char(l.starts, 'HH24:MI'),
        o.name, CASE WHEN r.to_service THEN c.description END),
    CASE WHEN r.to_service THEN '/cabinet/bookings?point_id=' || v.point_id ELSE '/bookings' END,
    'demo:' || v.k || ':' || e.kind || ':' || r.to_service,
    moment.at, CASE WHEN e.is_read THEN moment.at + interval '20 minutes' END
FROM (VALUES
    ( 6, true,  'booking.created',   'Новая запись', true),
    ( 8, true,  'booking.cancelled', 'Клиент отменил запись', true),
    ( 9, true,  'request.created',   'Новая заявка', false),
    (10, true,  'request.created',   'Новая заявка', false),
    (16, true,  'request.created',   'Новая заявка', false),
    (20, true,  'booking.created',   'Новая запись', true),
    ( 7, false, 'booking.created',   'Вы записаны', true),
    (14, false, 'booking.created',   'Вы записаны', true),
    (11, false, 'request.proposed',  'Сервис предлагает другое время', false),
    (12, false, 'request.confirmed', 'Сервис подтвердил запись', false)
) AS e(k, to_service, kind, title, is_read)
JOIN demo_visit_time v ON v.k = e.k
JOIN demo_visit_car c ON c.k = v.k
JOIN auto_service_points p ON p.id = v.point_id
JOIN services o ON o.id = v.service_id
CROSS JOIN LATERAL (
    SELECT true AS to_service, m.key FROM demo_member m
    WHERE e.to_service AND m.n = v.n AND (m.key <> 'staff' OR e.kind IN ('booking.created', 'request.created'))
    UNION ALL
    SELECT false, v.key WHERE NOT e.to_service
) r
JOIN demo_user u ON u.key = r.key
CROSS JOIN LATERAL (SELECT lower(v.time_range) + CASE WHEN v.status = 'proposed' THEN interval '3 hours' ELSE interval '0' END AS at) t
CROSS JOIN LATERAL (SELECT t.at AT TIME ZONE p.time_zone AS starts) l
CROSS JOIN LATERAL (SELECT CASE WHEN e.kind IN ('booking.created', 'request.created') THEN v.created_at ELSE v.answered_at END AS at) moment
ON CONFLICT DO NOTHING;

INSERT INTO notifications (user_id, kind, title, body, link, deduplication_key, created_at)
SELECT u.id, 'maintenance.due', 'Пора: ' || r.title, c.make || ' ' || c.model, '/garage', 'demo:maintenance.due', now() - interval '2 hours'
FROM demo_reminder r JOIN demo_car c USING (car) JOIN demo_user u ON u.key = 'driver'
WHERE r.car = 'octavia' AND r.key = 'cabin'
ON CONFLICT DO NOTHING;
