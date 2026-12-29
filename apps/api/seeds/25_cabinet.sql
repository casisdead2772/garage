-- Booking hours, two more cards, phones, invitations, access history and appeals.

-- Free time exists only where a service has saved booking hours. They follow the opening hours, so
-- 10 books from 18:00 to 02:00 and 13 round the clock. 1 stops booking an hour earlier and 14 has a
-- lunch break. The owners of 15 (booking is off), 4 (requests only), 20 and 23 have not saved any.
CREATE TEMP TABLE demo_hours (n int, slot_minutes int, last_at time, lunch_at time) ON COMMIT DROP;
INSERT INTO demo_hours VALUES
    (1, 60, '17:00', NULL), (2, 60, NULL, NULL), (3, 60, NULL, NULL), (7, 60, NULL, NULL), (8, 30, NULL, NULL),
    (10, 60, NULL, NULL), (11, 60, NULL, NULL), (12, 60, NULL, NULL), (13, 60, NULL, NULL), (14, 60, NULL, '13:00'),
    (16, 60, NULL, NULL), (18, 60, NULL, NULL), (19, 30, NULL, NULL);

INSERT INTO booking_resources (auto_service_point_id, name, kind)
SELECT p.id, 'Основной пост', 'post' FROM demo_hours h JOIN demo_point p USING (n)
ON CONFLICT DO NOTHING;

CREATE TEMP TABLE demo_post ON COMMIT DROP AS
SELECT h.n, h.slot_minutes, h.last_at, h.lunch_at, p.id AS point_id, p.time_zone, r.id AS resource_id
FROM demo_hours h JOIN demo_point d USING (n)
JOIN auto_service_points p ON p.id = d.id
JOIN booking_resources r ON r.auto_service_point_id = p.id AND r.name = 'Основной пост'
WHERE NOT EXISTS (SELECT 1 FROM local_booking_schedule_settings s WHERE s.booking_resource_id = r.id);

INSERT INTO schedules (booking_resource_id, weekday, opens_at, closes_at, time_zone, slot_duration_minutes, valid_from)
SELECT d.resource_id, h.weekday, part.opens_at, part.closes_at,
    d.time_zone, d.slot_minutes, (now() AT TIME ZONE d.time_zone)::date - 120
FROM demo_post d JOIN auto_service_point_opening_hours h ON h.point_id = d.point_id AND NOT h.is_closed
CROSS JOIN LATERAL (SELECT CASE WHEN h.closes_at > d.last_at THEN d.last_at ELSE h.closes_at END AS closes_at) e
CROSS JOIN LATERAL (
    SELECT h.opens_at, COALESCE(d.lunch_at, e.closes_at) AS closes_at
    UNION ALL
    SELECT d.lunch_at + interval '1 hour', e.closes_at WHERE d.lunch_at + interval '1 hour' < e.closes_at
) part;

INSERT INTO local_booking_schedule_settings (booking_resource_id, time_zone, slot_duration_minutes)
SELECT resource_id, time_zone, slot_minutes FROM demo_post;

-- Repairs are booked by day at 1 and 2, inspections and tyres are not.
INSERT INTO day_booking_settings (auto_service_point_id, is_enabled, places, drop_off_from, drop_off_until)
SELECT id, true, CASE n WHEN 1 THEN '{2,2,2,2,2,0,0}'::smallint[] ELSE '{3,3,3,3,2,0,0}' END, '08:00', '10:00'
FROM demo_point WHERE n IN (1, 2)
ON CONFLICT DO NOTHING;

-- 101 was created by its owner in the cabinet, so it is claimed but not verified.
-- 102 is hidden by an administrator.
CREATE TEMP TABLE demo_card ON COMMIT DROP AS
SELECT format('5e700000-0000-4000-8000-%s', lpad(n::text, 12, '0'))::uuid AS id, * FROM (VALUES
    (101, 'Garaż na Targowej', 'ul. Targowa', '925', 52.2540, 21.0370, 'partner', true, '{approximate_location}'::text[],
        'owner_manual', 'Добавлено владельцем сервиса', 'Новая мастерская: владелец ещё не указал часы и точное место.'),
    (102, 'Auto Serwis Zamknięty', 'ul. Bartycka', '926', 52.2100, 21.0560, NULL, false, '{}',
        'admin_manual', 'Добавлено администратором', 'Мастерская закрылась, карточка скрыта.')
) AS c(n, name, street, house, lat, lon, creator, is_active, flags, source, attribution, description);

INSERT INTO auto_service_points (
    id, name, category, phone, phone_normalized, address, street, housenumber, city, location, description,
    claim_status, time_zone, booking_mode, quality_flags, is_active, created_by
)
SELECT c.id, c.name, 'car_repair', '+48220000' || c.n, '+48220000' || c.n, c.street || ' ' || c.house, c.street, c.house, 'Warszawa',
    ST_SetSRID(ST_MakePoint(c.lon, c.lat), 4326)::geography, c.description,
    CASE WHEN u.id IS NULL THEN 'unclaimed' ELSE 'claimed' END, 'Europe/Warsaw',
    CASE WHEN u.id IS NULL THEN 'none' ELSE 'both' END, c.flags, c.is_active, u.id
FROM demo_card c LEFT JOIN demo_user u ON u.key = c.creator
ON CONFLICT DO NOTHING;

INSERT INTO auto_service_point_sources (
    auto_service_point_id, source, external_id, source_url, source_attribution, source_license, source_license_url, retrieved_at
)
SELECT id, source, id::text, '', attribution, 'not stated', '', now() FROM demo_card
ON CONFLICT DO NOTHING;

INSERT INTO services (auto_service_point_id, work_tag_id, name, duration_minutes, currency, price_kind, price_minor, price_includes, price_updated_at)
SELECT c.id, t.id, t.name_ru, 60, 'PLN', 'from', 15000, 'labor', now()
FROM demo_card c JOIN tags t ON t.kind = 'specialization' AND t.slug = 'oil-change'
WHERE NOT EXISTS (SELECT 1 FROM services s WHERE s.auto_service_point_id = c.id);

INSERT INTO demo_point SELECT n, id FROM demo_card;
INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role)
SELECT c.id, u.id, 'owner' FROM demo_card c JOIN demo_user u ON u.key = c.creator
ON CONFLICT DO NOTHING;
INSERT INTO demo_member SELECT n, creator, 'owner' FROM demo_card WHERE creator IS NOT NULL;

-- 10_services.sql has added the primary numbers of its cards. The extra one belongs to the owner.
INSERT INTO service_point_phones (auto_service_point_id, phone, is_primary)
SELECT id, '+48220000' || n, true FROM demo_card
ON CONFLICT DO NOTHING;
INSERT INTO service_point_phones (auto_service_point_id, phone, label, source)
SELECT p.id, u.phone, 'Владелец', 'member' FROM demo_point p JOIN demo_user u ON u.key = 'owner' WHERE p.n = 1
ON CONFLICT DO NOTHING;

-- The manager and the staff member joined by invitation; the client has not signed in since.
INSERT INTO service_point_invitations (id, auto_service_point_id, phone, role, status, invited_by, accepted_by, created_at, resolved_at)
SELECT format('17000000-0000-4000-8000-%s', lpad(i.k::text, 12, '0'))::uuid, p.id, u.phone, i.role, i.status, o.id,
    CASE WHEN i.status = 'accepted' THEN u.id END, now() - make_interval(days => i.days_ago),
    CASE WHEN i.status = 'accepted' THEN now() - make_interval(days => i.days_ago - 1) END
FROM (VALUES
    (1,  1, 'owner',   'manager', 'manager', 'accepted', 180),
    (2,  1, 'owner',   'staff',   'staff',   'accepted', 120),
    (3, 12, 'network', 'client',  'staff',   'pending',    1)
) AS i(k, n, inviter, key, role, status, days_ago)
JOIN demo_point p USING (n) JOIN demo_user u USING (key) JOIN demo_user o ON o.key = i.inviter
ON CONFLICT DO NOTHING;

INSERT INTO service_point_access_history (auto_service_point_id, event, user_id, actor_id, role, created_at)
SELECT e.* FROM (
    SELECT c.auto_service_point_id AS point_id, CASE c.verification_method WHEN 'phone_code' THEN 'claimed_by_phone' ELSE 'claim_approved' END,
        c.requester_id, COALESCE(c.reviewer_id, c.requester_id), 'owner', c.decided_at AS at
    FROM claim_requests c WHERE c.id::text LIKE 'c1a00000-%' AND c.status = 'approved'
    UNION ALL
    SELECT c.id, 'created', u.id, u.id, 'owner', now() FROM demo_card c JOIN demo_user u ON u.key = c.creator
    UNION ALL
    SELECT auto_service_point_id, 'invited', NULL, invited_by, role, created_at
    FROM service_point_invitations WHERE id::text LIKE '17000000-%'
    UNION ALL
    SELECT auto_service_point_id, 'joined', accepted_by, accepted_by, role, resolved_at
    FROM service_point_invitations WHERE id::text LIKE '17000000-%' AND status = 'accepted'
) e
WHERE NOT EXISTS (SELECT 1 FROM service_point_access_history h WHERE h.auto_service_point_id = e.point_id)
ORDER BY e.at;

-- Two appeals: one was sent just now and waits three days for the answer of the owner (less than a
-- day before the deadline the API sends a real reminder), one was declined. Their documents are left
-- out, because a row without its file in the private directory would be a broken download.
CREATE TEMP TABLE demo_appeal ON COMMIT DROP AS
SELECT format('a9900000-0000-4000-8000-%s', lpad(a.k::text, 12, '0'))::uuid AS id, p.id AS point_id,
    u.id AS applicant_id, o.id AS owner_id, d.id AS admin_id, a.*, now() - make_interval(days => a.days_ago) AS sent_at
FROM (VALUES
    (1,  7, 'claimant', 'network',  0, 'sent',     'Совладелец мастерской', 'Доступ оформлен на бывшего партнёра. Компания зарегистрирована на меня, выписку приложу.', '', ''),
    (2, 12, 'client',   'network', 15, 'declined', 'Администратор зала',    'Раньше отвечал за запись клиентов, прошу вернуть мне доступ к карточке.',
        'Этот человек у нас больше не работает.', 'Владелец подтвердил свои права, у заявителя их нет.')
) AS a(k, n, key, owner_key, days_ago, status, position, comment, response, decision)
JOIN demo_point p USING (n) JOIN demo_user u USING (key)
JOIN demo_user o ON o.key = a.owner_key JOIN demo_user d ON d.key = 'admin';
DELETE FROM demo_appeal d WHERE EXISTS (SELECT 1 FROM ownership_appeals a WHERE a.id = d.id);

INSERT INTO ownership_appeals (
    id, auto_service_point_id, applicant_id, status, applicant_position, comment, owner_deadline,
    owner_response, owner_responded_by, owner_responded_at, decision_comment, reviewer_id, decided_at, version, created_at, updated_at
)
SELECT id, point_id, applicant_id, status, position, comment, sent_at + interval '3 days',
    response, CASE WHEN response <> '' THEN owner_id END, CASE WHEN response <> '' THEN sent_at + interval '1 day' END,
    decision, CASE WHEN status = 'declined' THEN admin_id END, CASE WHEN status = 'declined' THEN sent_at + interval '4 days' END,
    CASE WHEN status = 'declined' THEN 4 ELSE 1 END, sent_at, CASE WHEN status = 'declined' THEN sent_at + interval '4 days' ELSE sent_at END
FROM demo_appeal;

INSERT INTO ownership_appeal_history (appeal_id, actor_id, event, comment, created_at)
SELECT a.id, e.actor, e.event, e.comment, a.sent_at + e.after
FROM demo_appeal a CROSS JOIN LATERAL (VALUES
    (1, a.applicant_id, 'sent', '', interval '0', true),
    (2, NULL, 'owner_asked', '', interval '0', true),
    (3, a.owner_id, 'owner_responded', a.response, interval '1 day', a.response <> ''),
    (4, a.admin_id, 'under_review', '', interval '2 days', a.status = 'declined'),
    (5, a.admin_id, 'declined', a.decision, interval '4 days', a.status = 'declined')
) AS e(step, actor, event, comment, after, happened)
WHERE e.happened
ORDER BY a.k, e.step;
