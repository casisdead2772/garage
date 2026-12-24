-- Garage of the driver. The mileage of a car grows evenly up to today, so every record gets the
-- mileage of its day and all of them agree with each other. The mileage of the Yaris was last
-- updated read_days_ago, so the application offers an estimate. The VINs are invented.
CREATE TEMP TABLE demo_car (
    car text PRIMARY KEY, id uuid, make text, make_slug text, model text, year int, plate text,
    vin text, odometer int, read_days_ago int, km_per_day numeric, liters_per_100 numeric, price numeric, notes text
) ON COMMIT DROP;
INSERT INTO demo_car VALUES
    ('octavia', 'ca400000-0000-4000-8000-000000000001', 'Škoda', 'skoda', 'Octavia 1.5 TSI', 2018, 'WX 10010', 'DEMSKDA0000000001', 96400, 0, 49, 6.6, 6.09, 'Основная машина. Масло 5W-30.'),
    ('bmw',     'ca400000-0000-4000-8000-000000000002', 'BMW', 'bmw', '320d', 2016, 'WX 20020', 'DEMBMW00000000002', 154200, 0, 33, 5.9, 6.24, 'Дизель, задний привод.'),
    ('yaris',   'ca400000-0000-4000-8000-000000000003', 'Toyota', 'toyota', 'Yaris', 2012, 'WX 30030', '', 118300, 40, 14, NULL, NULL, 'Машина для города.');

-- On a repeated run nothing is added: old and new dates would contradict each other.
DELETE FROM demo_car WHERE EXISTS (SELECT 1 FROM garage_vehicles WHERE id::text LIKE 'ca400000-%');

INSERT INTO garage_vehicles (id, user_id, make, make_tag_id, model, model_year, license_plate, vin, current_odometer_km, notes, created_at)
SELECT c.id, u.id, c.make, t.id, c.model, c.year, c.plate, c.vin, c.odometer - c.read_days_ago * c.km_per_day, c.notes, now() - interval '400 days' + row_number() OVER (ORDER BY c.car DESC) * interval '1 hour'
FROM demo_car c JOIN demo_user u ON u.key = 'driver' LEFT JOIN tags t ON t.kind = 'vehicle_make' AND t.slug = c.make_slug
ON CONFLICT DO NOTHING;

INSERT INTO garage_odometer_readings (vehicle_id, recorded_on, odometer_km, created_at)
SELECT c.id, (now() AT TIME ZONE 'Europe/Warsaw')::date - d, round(c.odometer - d * c.km_per_day), now() - make_interval(days => d)
FROM demo_car c CROSS JOIN LATERAL unnest(ARRAY[400, 170, c.read_days_ago]) AS d;

-- state: how it looks today. An interval counts from the last record with the same key.
-- slug is the work from the dictionary.
CREATE TEMP TABLE demo_reminder (
    k int, car text, key text, title text, slug text, km int, months int, due_days int, due_km int, active boolean, state text
) ON COMMIT DROP;
INSERT INTO demo_reminder VALUES
    ( 1, 'octavia', 'oil',    'Замена масла',             'oil-change',               10000,   12, NULL,   NULL, true,  'soon'),
    ( 2, 'octavia', 'cabin',  'Замена салонного фильтра', 'cabin-filter-replacement', NULL,    12, NULL,   NULL, true,  'overdue'),
    ( 3, 'octavia', 'tyres',  'Сезонная замена шин',      'tyre-fitting',             NULL,     6, NULL,   NULL, true,  'planned'),
    ( 4, 'octavia', 'fluid',  'Замена тормозной жидкости', 'brake-fluid-replacement', NULL,    24,  100,   NULL, true,  'planned'),
    ( 5, 'bmw',     'oil',    'Замена масла',             'oil-change',               15000,   12, NULL,   NULL, true,  'planned'),
    ( 6, 'bmw',     'check',  'Техосмотр',                'technical-inspection',     NULL,    12, NULL,   NULL, true,  'overdue'),
    ( 7, 'bmw',     'gear',   'Замена масла в коробке передач', 'transmission-fluid-replacement', 60000, NULL, NULL, 155000, true, 'soon'),
    ( 8, 'yaris',   'policy', 'Продлить страховку',       NULL,                       NULL,    12,   10,   NULL, true,  'soon'),
    ( 9, 'yaris',   'belt',   'Замена приводного ремня',  'accessory-belt-replacement', 90000, NULL, NULL, 121000, true,  'planned'),
    (10, 'yaris',   'wash',   'Полировка фар',            'headlight-polishing',      NULL,    12, NULL,   NULL, false, 'off'),
    -- One-off and done: record 8 completed it.
    (11, 'octavia', 'battery', 'Заменить аккумулятор до морозов', 'battery-replacement', NULL, NULL, -30, NULL, true,  'done'),
    (12, 'octavia', 'air',    'Замена воздушного фильтра', 'air-filter-replacement',  NULL,    24, NULL,   NULL, true,  'planned');

INSERT INTO garage_maintenance_reminders (
    id, vehicle_id, title, work_tag_id, repeat_every_km, repeat_every_months, next_due_date, next_due_odometer_km,
    is_active, due_date_set_at, due_odometer_set_at, created_at
)
SELECT format('4e300000-0000-4000-8000-%s', lpad(r.k::text, 12, '0'))::uuid, c.id, r.title, t.id, r.km, r.months,
    (now() AT TIME ZONE 'Europe/Warsaw')::date + r.due_days, r.due_km, r.active, s.at, s.at, s.at
FROM demo_reminder r JOIN demo_car c USING (car) LEFT JOIN tags t ON t.kind = 'specialization' AND t.slug = r.slug
CROSS JOIN (SELECT now() - interval '399 days' AS at) s
ON CONFLICT DO NOTHING;

CREATE TEMP TABLE demo_entry (
    k int, car text, days_ago int, keys text[], title text, slug text, cost numeric, notes text
) ON COMMIT DROP;
-- keys: the reminders the visit completed. Record 13 has no price, record 14 no mileage.
INSERT INTO demo_entry VALUES
    ( 1, 'octavia', 385, '{oil}', 'Замена масла',              'oil-change',               420, 'Масло 5W-30 и фильтр.'),
    ( 2, 'octavia', 380, '{cabin}', 'Замена салонного фильтра',  'cabin-filter-replacement', 110, 'Угольный фильтр.'),
    ( 3, 'octavia', 300, NULL,    'Замена тормозных колодок',  'brake-pad-replacement',    560, 'Передняя ось, колодки и датчик износа.'),
    ( 4, 'octavia', 245, '{tyres}', 'Сезонная замена шин',       'tyre-fitting',             180, 'Комплект с балансировкой.'),
    ( 5, 'octavia', 190, '{oil,air}', 'Замена масла',              'oil-change',               490, 'Масло 5W-30, масляный и воздушный фильтры.'),
    ( 6, 'octavia', 120, NULL,    'Заправка кондиционера',     'ac-recharge',              260, 'Проверили герметичность.'),
    ( 7, 'octavia',  60, '{tyres}', 'Сезонная замена шин',       'tyre-fitting',             190, 'Шины сданы на хранение.'),
    ( 8, 'octavia',  35, '{battery}', 'Замена аккумулятора',       'battery-replacement',      610, '70 А·ч, старый сдан.'),
    ( 9, 'bmw',     371, '{check}', 'Техосмотр',                 'technical-inspection',     149, 'Без замечаний.'),
    (10, 'bmw',     330, NULL,    'Ремонт подвески',           'suspension-repair',       1350, 'Передние рычаги.'),
    (11, 'bmw',     200, '{oil}', 'Замена масла',              'oil-change',               690, 'Масло LL-04, масляный и воздушный фильтры.'),
    (12, 'bmw',      90, NULL,    'Компьютерная диагностика',  'computer-diagnostics',     270, 'Ошибка датчика давления, датчик заменён.'),
    (13, 'yaris',   310, NULL,    'Замена масла',              'oil-change',              NULL, ''),
    (14, 'yaris',   150, NULL,    'Замена свечей зажигания',   'spark-plug-replacement',   240, ''),
    (15, 'yaris',    45, NULL,    'Развал-схождение',          'wheel-alignment',          200, 'После замены наконечников.');

INSERT INTO garage_maintenance_entries (
    id, vehicle_id, work_tag_id, title, performed_on, odometer_km, cost_minor, currency, notes, created_at
)
SELECT format('e4700000-0000-4000-8000-%s', lpad(e.k::text, 12, '0'))::uuid, c.id, t.id,
    e.title, (now() AT TIME ZONE 'Europe/Warsaw')::date - e.days_ago,
    CASE WHEN e.k <> 14 THEN round(c.odometer - e.days_ago * c.km_per_day) END,
    round(e.cost * 100), 'PLN', e.notes, now() - make_interval(days => e.days_ago)
FROM demo_entry e JOIN demo_car c USING (car) LEFT JOIN tags t ON t.kind = 'specialization' AND t.slug = e.slug
ON CONFLICT DO NOTHING;

INSERT INTO garage_entry_reminders (entry_id, reminder_id, vehicle_id, linked_at)
SELECT format('e4700000-0000-4000-8000-%s', lpad(e.k::text, 12, '0'))::uuid,
    format('4e300000-0000-4000-8000-%s', lpad(r.k::text, 12, '0'))::uuid, c.id, now() - make_interval(days => e.days_ago)
FROM demo_entry e JOIN demo_car c USING (car) JOIN demo_reminder r ON r.car = e.car AND r.key = ANY (e.keys)
ON CONFLICT DO NOTHING;

-- A year of refuelling about every 9 days. Consumption is higher from November to March. Every
-- ninth stop fills the tank only partly and the next one takes the rest. One stop of the BMW was
-- forgotten, and the stop after it says so.
WITH stops AS (
    SELECT c.*, i, 5 + i * 9 + (i * 7) % 4 AS days_ago FROM demo_car c CROSS JOIN generate_series(0, 39) AS i
    WHERE c.liters_per_100 IS NOT NULL
), days AS (
    SELECT *, (now() AT TIME ZONE 'Europe/Warsaw')::date - days_ago AS fueled_on,
        km_per_day * (lead(days_ago) OVER (PARTITION BY car ORDER BY i) - days_ago) AS distance
    FROM stops
), need AS (
    SELECT *, COALESCE(distance, km_per_day * 9) * liters_per_100 / 100
        * CASE WHEN EXTRACT(month FROM fueled_on) IN (11, 12, 1, 2, 3) THEN 1.09 ELSE 0.97 END
        * (1 + ((i * 5) % 7 - 3) * 0.012) AS liters
    FROM days
), tank AS (
    SELECT *, i % 9 <> 5 AS is_full, round(CASE
        WHEN i % 9 = 5 THEN liters * 0.85
        WHEN i % 9 = 4 THEN liters + lead(liters) OVER (PARTITION BY car ORDER BY i) * 0.15
        ELSE liters
    END, 2) AS filled
    FROM need
)
INSERT INTO garage_fuel_entries (
    id, vehicle_id, fueled_on, odometer_km, liters, cost_minor, currency, full_tank, missed_previous, station, created_at
)
SELECT format('f0e10000-0000-4000-8000-%s', lpad((CASE car WHEN 'octavia' THEN 1000 ELSE 2000 END + i)::text, 12, '0'))::uuid,
    id, fueled_on, round(odometer - days_ago * km_per_day), filled,
    round(filled * (price + ((i * 3) % 8 - 4) * 0.04) * 100), 'PLN', is_full, car = 'bmw' AND i = 11,
    (ARRAY['Заправка на Пулавской', 'Заправка у дома', 'Заправка на трассе S8'])[1 + i % 3],
    now() - make_interval(days => days_ago)
FROM tank WHERE NOT (car = 'bmw' AND i = 12)
ON CONFLICT DO NOTHING;

-- Documents without files: a row without its file in the private directory would be a broken
-- download. For the same reason there are no share links, whose tokens are never stored.
INSERT INTO garage_documents (id, vehicle_id, kind, title, expires_on, notes, created_at, updated_at)
SELECT format('d0c00000-0000-4000-8000-%s', lpad(d.k::text, 12, '0'))::uuid, c.id, d.kind, d.title,
    (now() AT TIME ZONE 'Europe/Warsaw')::date + d.expires_in, d.notes, s.at, s.at
FROM (VALUES
    (1, 'octavia', 'insurance',    'OC и AC',                  12, 'Продлить до окончания срока.', 353),
    (2, 'octavia', 'inspection',   '',                        190, '', 175),
    (3, 'octavia', 'registration', '',                       NULL, 'Оригинал дома, копия в машине.', 390),
    (4, 'octavia', 'other',        'Гарантия на аккумулятор', 695, 'Чек нужен вместе с талоном.', 35),
    (5, 'bmw',     'insurance',    'OC',                      150, '', 215)
) AS d(k, car, kind, title, expires_in, notes, days_ago)
JOIN demo_car c USING (car) CROSS JOIN LATERAL (SELECT now() - make_interval(days => d.days_ago) AS at) s
ON CONFLICT DO NOTHING;
