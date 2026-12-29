-- Accounts, cabinet access and claims. Everybody signs in with the development code (OTP_TEST_CODE).

-- demo_user and demo_point give the later files the ids behind short names and service numbers.
CREATE TEMP TABLE demo_user (key text PRIMARY KEY, phone text, name text, id uuid) ON COMMIT DROP;
INSERT INTO demo_user (key, phone, name) VALUES
    ('admin',     '+48501002003', 'Анна Админ'),
    ('driver',    '+48501002010', 'Дмитрий Водитель'),
    ('newcomer',  '+48501002011', 'Нина Новикова'),
    ('owner',     '+48501002012', 'Олег Мокотов'),
    ('network',   '+48501002013', 'Наталья Сетевая'),
    ('manager',   '+48501002014', 'Максим Менеджер'),
    ('staff',     '+48501002015', 'Степан Мастер'),
    ('claimant',  '+48501002016', 'Томаш Заявитель'),
    ('client',    '+48501002017', 'Кристина Клиент'),
    ('partner',   '+48501002018', 'Павел Партнёров');

INSERT INTO users (phone, display_name) SELECT phone, name FROM demo_user ON CONFLICT (phone) DO NOTHING;
UPDATE users u SET display_name = d.name FROM demo_user d WHERE u.phone = d.phone AND u.display_name = '';
UPDATE demo_user d SET id = u.id FROM users u WHERE u.phone = d.phone;

CREATE TEMP TABLE demo_point ON COMMIT DROP AS
SELECT external_id::int AS n, auto_service_point_id AS id FROM auto_service_point_sources WHERE source = 'dev-mock';

CREATE TEMP TABLE demo_member (n int, key text, role text) ON COMMIT DROP;
INSERT INTO demo_member VALUES
    (1, 'owner', 'owner'), (1, 'manager', 'manager'), (1, 'staff', 'staff'),
    (2, 'network', 'owner'), (4, 'network', 'owner'), (7, 'network', 'owner'), (12, 'network', 'owner'),
    (14, 'network', 'owner'), (15, 'network', 'owner'), (19, 'network', 'owner'), (20, 'network', 'owner'),
    (3, 'partner', 'owner'), (8, 'partner', 'owner'), (10, 'partner', 'owner'), (11, 'partner', 'owner'), (13, 'partner', 'owner'),
    (16, 'partner', 'owner'), (18, 'partner', 'owner'), (23, 'partner', 'owner');

INSERT INTO user_roles (user_id, role)
SELECT id, 'client' FROM demo_user
UNION SELECT id, 'admin' FROM demo_user WHERE key = 'admin'
UNION SELECT u.id, 'service_staff' FROM demo_member m JOIN demo_user u USING (key)
ON CONFLICT DO NOTHING;

INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role)
SELECT p.id, u.id, m.role FROM demo_member m JOIN demo_user u USING (key) JOIN demo_point p USING (n)
ON CONFLICT DO NOTHING;

-- Claims: the owners above were approved, most of the partner's by a code sent to the number of
-- the card; two wait for a decision, one was declined.
CREATE TEMP TABLE demo_claim (
    k int, n int, key text, method text, status text, days_ago int, comment text, decision text
) ON COMMIT DROP;
INSERT INTO demo_claim VALUES
    (1,  1, 'owner',    'company_phone', 'approved', 200, 'Я владелец мастерской.', 'Подтверждено звонком на номер сервиса.'),
    (2,  2, 'network',  'document',      'approved', 150, 'Компания владеет несколькими сервисами.', 'Документы проверены.'),
    (3, 12, 'network',  'document',      'approved', 149, 'Второй сервис компании.', 'Документы проверены.'),
    (4, 19, 'network',  'document',      'approved', 148, 'Третий сервис компании.', 'Документы проверены.'),
    (5,  9, 'claimant', 'manual',        'pending',    2, 'Мастерская принадлежит мне, могу показать договор аренды.', ''),
    (6, 21, 'claimant', 'company_phone', 'pending',    1, 'Работаю начальником станции, номер на карточке наш.', ''),
    (7, 17, 'client',   'manual',        'rejected',  20, 'Хочу управлять этой мойкой.', 'Не удалось подтвердить связь с сервисом.'),
    (8,  4, 'network',  'document',      'approved', 147, 'Сервис той же компании.', 'Документы проверены.'),
    (9,  7, 'network',  'document',      'approved', 146, 'Сервис той же компании.', 'Документы проверены.'),
    (10, 14, 'network', 'document',      'approved', 145, 'Сервис той же компании.', 'Документы проверены.'),
    (11, 15, 'network', 'document',      'approved', 144, 'Сервис той же компании.', 'Документы проверены.'),
    (12, 20, 'network', 'document',      'approved', 143, 'Сервис той же компании.', 'Документы проверены.'),
    (13,  3, 'partner', 'company_phone', 'approved', 130, 'Я владелец сервиса.', 'Подтверждено звонком на номер сервиса.'),
    (14,  8, 'partner', 'phone_code',    'approved', 100, '', ''),
    (15, 11, 'partner', 'phone_code',    'approved',  99, '', ''),
    (16, 13, 'partner', 'phone_code',    'approved',  98, '', ''),
    (17, 16, 'partner', 'phone_code',    'approved',  97, '', ''),
    (18, 18, 'partner', 'phone_code',    'approved',  96, '', ''),
    (19, 23, 'partner', 'phone_code',    'approved',  95, '', ''),
    (20, 10, 'partner', 'phone_code',    'approved',  94, '', '');

INSERT INTO claim_requests (
    id, auto_service_point_id, requester_id, verification_method, status, requester_comment,
    decision_comment, reviewer_id, decided_at, version, created_at, updated_at
)
SELECT format('c1a00000-0000-4000-8000-%s', lpad(c.k::text, 12, '0'))::uuid, p.id, u.id, c.method, c.status, c.comment,
    c.decision, CASE WHEN c.status <> 'pending' AND c.method <> 'phone_code' THEN a.id END, d.decided_at,
    CASE WHEN c.status = 'pending' OR c.method = 'phone_code' THEN 1 ELSE 2 END, d.created_at, COALESCE(d.decided_at, d.created_at)
FROM demo_claim c
JOIN demo_point p USING (n) JOIN demo_user u USING (key) JOIN demo_user a ON a.key = 'admin'
CROSS JOIN LATERAL (SELECT now() - make_interval(days => c.days_ago) AS created_at,
    CASE WHEN c.method = 'phone_code' THEN now() - make_interval(days => c.days_ago)
        WHEN c.status <> 'pending' THEN now() - make_interval(days => c.days_ago - 1) END AS decided_at) d
ON CONFLICT DO NOTHING;

INSERT INTO claim_request_status_history (claim_request_id, actor_id, from_status, to_status, reason, version, created_at)
SELECT c.id, c.requester_id, NULL, CASE c.verification_method WHEN 'phone_code' THEN 'approved' ELSE 'pending' END, c.requester_comment, 1, c.created_at
FROM claim_requests c WHERE c.id::text LIKE 'c1a00000-%'
UNION ALL
SELECT c.id, c.reviewer_id, 'pending', c.status, c.decision_comment, 2, c.decided_at
FROM claim_requests c WHERE c.id::text LIKE 'c1a00000-%' AND c.reviewer_id IS NOT NULL
ON CONFLICT DO NOTHING;

UPDATE auto_service_points p
SET claim_status = CASE c.status WHEN 'approved' THEN 'claimed' ELSE 'pending' END,
    verification_status = CASE c.status WHEN 'approved' THEN 'verified' ELSE p.verification_status END
FROM claim_requests c
WHERE c.auto_service_point_id = p.id AND c.id::text LIKE 'c1a00000-%'
    AND c.status IN ('approved', 'pending') AND p.claim_status = 'unclaimed';

-- Requests for tags: two wait in the admin panel, one was declined.
INSERT INTO auto_service_point_tags (
    auto_service_point_id, tag_id, status, requested_by, evidence, verified_by, verified_at, rejection_reason, created_at
)
SELECT p.id, t.id, r.status, u.id, jsonb_build_object('url', 'https://garage.example/', 'comment', r.comment),
    CASE WHEN r.status = 'rejected' THEN a.id END,
    CASE WHEN r.status = 'rejected' THEN now() - make_interval(days => r.days_ago - 1) END,
    r.reason, now() - make_interval(days => r.days_ago)
FROM (VALUES
    ( 1, 'owner',   'specialization', 'timing-belt-replacement', 'pending',  2, 'Меняем ремни ГРМ на моторах VAG, есть стопоры валов.', ''),
    (12, 'network', 'specialization', 'puncture-repair',         'pending',  1, 'Ремонтируем проколы грибком и жгутом.', ''),
    ( 2, 'network', 'vehicle_make',   'mini',                    'rejected', 9, 'Иногда приезжают MINI.', 'Нужны фотографии или примеры работ.')
) AS r(n, key, kind, slug, status, days_ago, comment, reason)
JOIN demo_point p USING (n) JOIN demo_user u USING (key)
JOIN tags t ON t.kind = r.kind AND t.slug = r.slug
JOIN demo_user a ON a.key = 'admin'
ON CONFLICT DO NOTHING;

INSERT INTO service_favorites (user_id, service_point_id, created_at)
SELECT u.id, p.id, now() - make_interval(days => f.days_ago)
FROM (VALUES ('driver', 1, 90), ('driver', 2, 60), ('driver', 12, 40), ('driver', 22, 5), ('newcomer', 3, 1), ('client', 16, 12))
    AS f(key, n, days_ago)
JOIN demo_user u USING (key) JOIN demo_point p USING (n)
ON CONFLICT DO NOTHING;

