-- Bookings and requests in every status. A day is a number of working days (Monday to Friday) from
-- today at the service: 0 is today, -1 the previous one, 1 the next one. Rows for today are left
-- out at a weekend, except for services that work every day (their days are calendar days).
CREATE TEMP TABLE demo_visit (
    k int, kind text, n int, day int, at time, slug text, key text, car text, status text, comment text, answer text, version int
) ON COMMIT DROP;
INSERT INTO demo_visit VALUES
    -- Warsztat Mokotów: a full calendar
    ( 1, 'booking',  1, -44, '09:00', 'oil-change',             'client',   NULL,      'completed', '', '', 2),
    ( 2, 'booking',  1, -12, '11:00', 'brake-pad-replacement',  'client',   NULL,      'no_show',   'Скрип спереди.', '', 2),
    ( 3, 'booking',  1,  -3, '10:00', 'oil-change',             'newcomer', NULL,      'completed', '', '', 2),
    ( 4, 'booking',  1,   0, '09:00', 'oil-change',             'client',   NULL,      'confirmed', '', '', 1),
    ( 5, 'booking',  1,   0, '15:00', 'suspension-repair',      'driver',   'octavia', 'confirmed', 'Стук на кочках справа.', '', 1),
    ( 6, 'booking',  1,   1, '10:00', 'brake-pad-replacement',  'client',   NULL,      'confirmed', '', '', 1),
    ( 7, 'booking',  1,   3, '09:00', 'oil-change',             'driver',   'octavia', 'confirmed', 'Масло привезу своё.', '', 1),
    ( 8, 'booking',  1,   4, '12:00', 'oil-change',             'driver',   'yaris',   'cancelled', '', 'Планы изменились', 2),
    ( 9, 'request',  1,   2, '11:00', 'suspension-repair',      'newcomer', NULL,      'pending',   'Машину ведёт вправо.', '', 1),
    (10, 'request',  1,   2, '14:00', 'brake-pad-replacement',  'client',   NULL,      'pending',   'Можно в тот же день?', '', 1),
    (11, 'request',  1,   3, '12:00', 'suspension-repair',      'driver',   'octavia', 'proposed',  '', 'На это время пост занят, можем позже в тот же день.', 2),
    (12, 'request',  1,   5, '09:00', 'suspension-repair',      'client',   NULL,      'confirmed', 'Замена амортизаторов.', '', 2),
    -- Bawaria Garage
    (13, 'booking',  2, -64, '10:00', 'computer-diagnostics',   'driver',   'bmw',     'completed', 'Горит ошибка двигателя.', '', 2),
    (14, 'booking',  2,   2, '13:00', 'oil-change',             'driver',   'bmw',     'confirmed', '', '', 1),
    (15, 'request',  2, -20, '09:00', 'engine-repair',          'driver',   'bmw',     'completed', 'Подтекает масло.', '', 3),
    (16, 'request',  2,   3, '10:00', 'engine-repair',          'driver',   'bmw',     'pending',   'Шум на холодном двигателе.', '', 1),
    (17, 'request',  2,  -6, '12:00', 'computer-diagnostics',   'client',   NULL,      'rejected',  'Не BMW, но нужно только прочитать ошибки.', 'Работаем только с BMW.', 2),
    (18, 'request',  2,   6, '09:00', 'computer-diagnostics',   'driver',   'bmw',     'cancelled', '', '', 2),
    -- Opony Express, every day from 10 to 22
    (19, 'booking', 12, -60, '12:00', 'tyre-fitting',           'driver',   'octavia', 'completed', 'Шины оставлю на хранение.', '', 2),
    (20, 'booking', 12,   0, '10:00', 'tyre-fitting',           'client',   NULL,      'confirmed', '', '', 1),
    (21, 'booking', 12,   0, '19:00', 'wheel-alignment',        'newcomer', NULL,      'confirmed', '', '', 1),
    (22, 'booking', 12,   1, '11:00', 'tyre-fitting',           'client',   NULL,      'cancelled', '', 'Сервис закрыт по техническим причинам', 2),
    -- Stacja Kontroli Włochy
    (23, 'booking', 19,   1, '09:00', 'brake-system-diagnostics', 'driver', 'bmw',     'confirmed', 'Перед техосмотром.', '', 1);

-- On a repeated run nothing is added: the new days could overlap the old ones.
DELETE FROM demo_visit WHERE EXISTS (SELECT 1 FROM bookings WHERE id::text LIKE 'b0000000-%');

CREATE TEMP TABLE demo_visit_time ON COMMIT DROP AS
WITH calendar AS (
    SELECT p.n, p.id AS point_id, s.time_zone, d::date AS day, t.today, p.n = 12 OR EXTRACT(isodow FROM d) < 6 AS works
    FROM demo_point p
    JOIN auto_service_points s ON s.id = p.id
    CROSS JOIN LATERAL (SELECT (now() AT TIME ZONE s.time_zone)::date AS today) t
    CROSS JOIN LATERAL generate_series((t.today - 120)::timestamp, (t.today + 20)::timestamp, interval '1 day') AS d
    WHERE p.n IN (SELECT n FROM demo_visit)
), numbered AS (
    SELECT *, CASE
        WHEN day = today THEN 0
        WHEN day > today THEN row_number() OVER (PARTITION BY n, sign(day - today) ORDER BY day)
        ELSE -row_number() OVER (PARTITION BY n, sign(day - today) ORDER BY day DESC)
    END AS day_number
    FROM calendar WHERE works
)
SELECT v.*, c.point_id, r.id AS resource_id, o.id AS service_id, u.id AS client_id, u.name AS client_name, u.phone AS client_phone,
    tstzrange(b.starts_at, b.starts_at + make_interval(mins => GREATEST(60, o.duration_minutes)), '[)') AS time_range,
    LEAST(b.starts_at - interval '4 days', now() - interval '1 day') AS created_at,
    LEAST(b.starts_at - interval '3 days', now() - interval '3 hours') AS answered_at
FROM demo_visit v
JOIN numbered c ON c.n = v.n AND c.day_number = v.day
JOIN booking_resources r ON r.auto_service_point_id = c.point_id AND r.name = 'Основной пост'
JOIN tags t ON t.kind = 'specialization' AND t.slug = v.slug
JOIN services o ON o.auto_service_point_id = c.point_id AND o.work_tag_id = t.id
JOIN demo_user u ON u.key = v.key
CROSS JOIN LATERAL (SELECT (c.day + v.at) AT TIME ZONE c.time_zone AS starts_at) b;

-- Another car is only described in words, as a client without a garage would do it.
CREATE TEMP TABLE demo_visit_car ON COMMIT DROP AS
SELECT v.k, c.id AS vehicle_id,
    COALESCE(c.make || ' ' || c.model || ', ' || c.year, CASE v.key WHEN 'client' THEN 'Volkswagen Golf, 2015' ELSE 'Opel Astra, 2011' END) AS description,
    COALESCE(c.plate, CASE v.key WHEN 'client' THEN 'WX 40040' ELSE '' END) AS plate
FROM demo_visit v LEFT JOIN demo_car c USING (car);

INSERT INTO bookings (
    id, auto_service_point_id, booking_resource_id, service_id, client_id, customer_name, customer_phone,
    garage_vehicle_id, vehicle_description, vehicle_plate, comment, time_range, status,
    cancellation_reason, cancelled_at, version, created_at, updated_at
)
SELECT format('b0000000-0000-4000-8000-%s', lpad(k::text, 12, '0'))::uuid, point_id, resource_id, service_id, client_id,
    client_name, client_phone, vehicle_id, description, plate, comment, time_range, status,
    answer, CASE WHEN status = 'cancelled' THEN answered_at END, version, created_at,
    CASE status WHEN 'confirmed' THEN created_at WHEN 'cancelled' THEN answered_at ELSE upper(time_range) END
FROM demo_visit_time JOIN demo_visit_car USING (k)
WHERE kind = 'booking'
ON CONFLICT DO NOTHING;

INSERT INTO booking_requests (
    id, auto_service_point_id, booking_resource_id, service_id, client_id, customer_name, customer_phone,
    garage_vehicle_id, vehicle_description, vehicle_plate, comment, desired_time_range, proposed_time_range,
    agreed_time_range, status, decision_comment, decided_by, decided_at, version, created_at, updated_at
)
SELECT format('b1000000-0000-4000-8000-%s', lpad(v.k::text, 12, '0'))::uuid, v.point_id,
    CASE WHEN v.status IN ('confirmed', 'completed') THEN v.resource_id END, v.service_id, v.client_id,
    v.client_name, v.client_phone, c.vehicle_id, c.description, c.plate, v.comment, v.time_range,
    CASE WHEN v.status = 'proposed' THEN tstzrange(lower(v.time_range) + interval '3 hours', upper(v.time_range) + interval '3 hours', '[)') END,
    CASE WHEN v.status IN ('confirmed', 'completed') THEN v.time_range END,
    v.status, v.answer, o.user_id, CASE WHEN o.user_id IS NOT NULL THEN v.answered_at END,
    v.version, v.created_at, CASE WHEN v.status = 'pending' THEN v.created_at ELSE v.answered_at END
FROM demo_visit_time v JOIN demo_visit_car c USING (k)
LEFT JOIN auto_service_point_memberships o ON o.auto_service_point_id = v.point_id AND o.role = 'owner'
    AND o.status = 'active' AND v.status IN ('proposed', 'confirmed', 'rejected', 'completed')
WHERE v.kind = 'request'
ON CONFLICT DO NOTHING;

-- Bookings by day at Warsztat Mokotów (25) and Bawaria Garage (26, for two days), on the next free
-- working days. They have no post: a car takes a numbered place on each of its days.
CREATE TEMP TABLE demo_day_visit ON COMMIT DROP AS
SELECT v.*, p.id AS point_id, s.time_zone, u.id AS client_id, u.name AS client_name, u.phone AS client_phone,
    d.day, d.day + v.days AS until_day
FROM (VALUES
    (25, 1, 'client',   NULL,  2, 1, 'Volkswagen Golf, 2015', 'WX 40040', 'Замена сцепления, машину оставлю на день.'),
    (26, 2, 'driver',   'bmw', 4, 2, '', '', 'Течь масла из-под клапанной крышки.')
) AS v(k, n, key, car, workday, days, description, plate, comment)
JOIN demo_point p USING (n) JOIN auto_service_points s ON s.id = p.id JOIN demo_user u USING (key)
CROSS JOIN LATERAL (
    SELECT day::date AS day FROM generate_series((now() AT TIME ZONE s.time_zone)::date + 1, (now() AT TIME ZONE s.time_zone)::date + 14, interval '1 day') day
    -- The second day of a stay must be a working day too.
    WHERE EXTRACT(isodow FROM day) + v.days - 1 < 6
    ORDER BY day OFFSET v.workday - 1 LIMIT 1
) d
WHERE NOT EXISTS (SELECT 1 FROM bookings WHERE id::text LIKE 'b0000000-%' AND kind = 'day');

INSERT INTO bookings (
    id, kind, auto_service_point_id, client_id, customer_name, customer_phone, garage_vehicle_id,
    vehicle_description, vehicle_plate, comment, time_range, drop_off_until
)
SELECT format('b0000000-0000-4000-8000-%s', lpad(v.k::text, 12, '0'))::uuid, 'day', v.point_id, v.client_id, v.client_name, v.client_phone, c.id,
    COALESCE(c.make || ' ' || c.model || ', ' || c.year, v.description), COALESCE(c.plate, v.plate), v.comment,
    tstzrange((v.day + time '08:00') AT TIME ZONE v.time_zone, v.until_day::timestamp AT TIME ZONE v.time_zone, '[)'),
    (v.day + time '10:00') AT TIME ZONE v.time_zone
FROM demo_day_visit v LEFT JOIN demo_car c ON c.car = v.car;

INSERT INTO booking_day_places (auto_service_point_id, day, place, booking_id)
SELECT point_id, day::date + d, 1, format('b0000000-0000-4000-8000-%s', lpad(k::text, 12, '0'))::uuid
FROM demo_day_visit CROSS JOIN LATERAL generate_series(0, days - 1) d;

INSERT INTO booking_status_history (booking_id, version, actor_side, actor_id, to_status, to_time_range)
SELECT b.id, 1, 'client', b.client_id, b.status, b.time_range
FROM bookings b JOIN demo_day_visit v ON b.id = format('b0000000-0000-4000-8000-%s', lpad(v.k::text, 12, '0'))::uuid;

-- The API occupies the time in the transaction of the booking; the demo rows need the same.
INSERT INTO booking_resource_intervals (booking_resource_id, booking_id, time_range)
SELECT b.booking_resource_id, b.id, b.time_range FROM bookings b
WHERE b.id::text LIKE 'b0000000-%' AND b.status = 'confirmed' AND b.kind = 'time'
    AND NOT EXISTS (SELECT 1 FROM booking_resource_intervals i WHERE i.booking_id = b.id);
INSERT INTO booking_resource_intervals (booking_resource_id, booking_request_id, time_range)
SELECT r.booking_resource_id, r.id, r.agreed_time_range FROM booking_requests r
WHERE r.id::text LIKE 'b1000000-%' AND r.status = 'confirmed'
    AND NOT EXISTS (SELECT 1 FROM booking_resource_intervals i WHERE i.booking_request_id = r.id);

-- History of the visits, as the API writes it: one row per version, the time after a proposal is the
-- proposed one.
CREATE TEMP TABLE demo_visit_step ON COMMIT DROP AS
SELECT v.k, v.kind, s.*, CASE WHEN s.actor_id = v.client_id THEN 'client' ELSE 'service' END AS actor_side,
    CASE WHEN s.version > 1 THEN v.time_range END AS from_time_range,
    CASE WHEN s.to_status = 'proposed'
        THEN tstzrange(lower(v.time_range) + interval '3 hours', upper(v.time_range) + interval '3 hours', '[)')
        ELSE v.time_range END AS to_time_range
FROM demo_visit_time v
LEFT JOIN auto_service_point_memberships o ON o.auto_service_point_id = v.point_id AND o.role = 'owner' AND o.status = 'active'
CROSS JOIN LATERAL (SELECT CASE v.kind WHEN 'booking' THEN 'confirmed' ELSE 'pending' END AS first_status,
    CASE WHEN v.status = 'cancelled' AND v.k <> 22 THEN v.client_id ELSE o.user_id END AS decided_by) x
CROSS JOIN LATERAL (VALUES
    (1, NULL, x.first_status, v.client_id, '', v.created_at),
    (2, x.first_status, CASE WHEN v.version = 3 THEN 'confirmed' ELSE v.status END, x.decided_by, v.answer,
        CASE WHEN v.kind = 'booking' AND v.status IN ('completed', 'no_show') THEN upper(v.time_range) ELSE v.answered_at END),
    (3, 'confirmed', v.status, x.decided_by, '', upper(v.time_range))
) AS s(version, from_status, to_status, actor_id, reason, at)
WHERE s.version <= v.version;

INSERT INTO booking_status_history (
    booking_id, version, actor_side, actor_id, from_status, to_status, from_time_range, to_time_range, reason, created_at
)
SELECT format('b0000000-0000-4000-8000-%s', lpad(k::text, 12, '0'))::uuid, version, actor_side, actor_id, from_status, to_status,
    from_time_range, to_time_range, reason, at
FROM demo_visit_step WHERE kind = 'booking' ORDER BY at, k, version;
INSERT INTO booking_request_status_history (
    booking_request_id, version, actor_side, actor_id, from_status, to_status, from_time_range, to_time_range, reason, created_at
)
SELECT format('b1000000-0000-4000-8000-%s', lpad(k::text, 12, '0'))::uuid, version, actor_side, actor_id, from_status, to_status,
    from_time_range, to_time_range, reason, at
FROM demo_visit_step WHERE kind = 'request' ORDER BY at, k, version;
