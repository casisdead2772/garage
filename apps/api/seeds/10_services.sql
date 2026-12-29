-- 24 fictional services in Warsaw: hours, tags, offers and prices.
-- The search quality test loads this file alone, so it must not depend on the others.
-- Search columns are filled afterwards by rebuild-search.
-- Existing demo services are found by their source record and skipped.

-- hours: 'week' Mon-Fri 8-18; 'sat' also Sat 9-14; 'late' daily 10-22;
-- 'night' daily 18-02; 'lunch' Mon-Fri 8-18 with a break at 13; 'always' round the clock; 'none' unknown.
CREATE TEMP TABLE mock (
    id uuid DEFAULT gen_random_uuid(), n int, name text, category text, street text, house text, lat float8, lon float8,
    hours text, booking text, price text, verified boolean, tags text[], description text
) ON COMMIT DROP;

INSERT INTO mock (n, name, category, street, house, lat, lon, hours, booking, price, verified, tags, description) VALUES
( 1,'Warsztat Mokotów','car_repair','ul. Puławska','901',52.1935,21.0230,'sat','both','medium',true,'{oil-change,brake-pad-replacement,suspension-repair,volkswagen,audi,skoda}','Плановое обслуживание и ремонт подвески. Работаем с группой VAG, показываем снятые детали.'),
( 2,'Bawaria Garage','car_repair','ul. Wołoska','902',52.1862,21.0005,'week','both','premium',true,'{engine-repair,computer-diagnostics,oil-change,bmw}','Мастерская только для BMW: диагностика, цепи ГРМ, обслуживание двигателей.'),
( 3,'Auto Serwis Wola','car_repair','ul. Wolska','903',52.2327,20.9605,'sat','slots','economy',true,'{oil-change,brake-pad-replacement,general-maintenance,opel,ford,renault}','Недорогой ремонт массовых марок. Можно приехать со своими запчастями.'),
( 4,'Skrzynia Lab','car_repair','ul. Połczyńska','904',52.2269,20.9120,'week','request','premium',true,'{automatic-transmission-repair,computer-diagnostics,audi,bmw,mercedes-benz}','Диагностика и ремонт автоматических коробок. Срок и цену называем после дефектовки.'),
( 5,'Elektro Auto Praga','car_repair','ul. Grochowska','905',52.2442,21.0870,'week','both','medium',false,'{auto-electric,computer-diagnostics,car-air-conditioning}','Поиск утечек тока, стартеры, генераторы, заправка кондиционеров.'),
( 6,'Blacharz Ursus','car_repair','ul. Ryżowa','906',52.1868,20.9110,'week','request','medium',true,'{body-repair,car-painting}','Кузовной ремонт и подбор краски. Оценка по фотографиям.'),
( 7,'Gwiazda Service','car_repair','al. Krakowska','907',52.1780,20.9440,'sat','both','premium',true,'{oil-change,suspension-diagnostics,brake-system-diagnostics,mercedes-benz}','Обслуживание Mercedes-Benz: регламентное ТО, тормоза, пневмоподвеска.'),
( 8,'Szybki Olej','car_repair','ul. Modlińska','908',52.3205,20.9680,'late','slots','economy',true,'{oil-change,oil-filter-replacement,air-filter-replacement,cabin-filter-replacement}','Замена масла и фильтров за 30–40 минут, пока вы пьёте кофе.'),
( 9,'Warsztat u Tomka','car_repair','ul. Radzymińska','909',52.2660,21.0610,'lunch','none','economy',false,'{suspension-repair,brake-pad-replacement,toyota,ford}','Небольшая мастерская на два поста. Запись по телефону.'),
(10,'Nocny Mechanik','car_repair','ul. Marywilska','910',52.3100,21.0070,'night','both','medium',false,'{general-maintenance,computer-diagnostics,brake-pad-replacement}','Работаем вечером и ночью: диагностика и мелкий ремонт.'),
(11,'Toyo Serwis Bemowo','car_repair','ul. Górczewska','911',52.2400,20.9080,'sat','both','medium',true,'{oil-change,brake-pad-replacement,suspension-diagnostics,toyota}','Обслуживание Toyota, в том числе гибридов.'),
(12,'Opony Express','tyres','ul. Ostrobramska','912',52.2330,21.1100,'late','slots','economy',true,'{tyre-fitting,wheel-alignment}','Сезонная замена шин, балансировка и хранение.'),
(13,'Guma 24','tyres','al. Jerozolimskie','913',52.2065,20.9400,'always','both','medium',true,'{tyre-fitting}','Круглосуточный шиномонтаж и ремонт проколов.'),
(14,'Koła i Zbieżność','tyres','ul. Radiowa','914',52.2530,20.9020,'sat','both','medium',true,'{tyre-fitting,wheel-alignment,suspension-diagnostics}','3D-стенд развал-схождения, правка литых дисков.'),
(15,'Opony Żoliborz','tyres','ul. Powązkowska','915',52.2625,20.9640,'week','none','economy',false,'{tyre-fitting}','Шиномонтаж легковых автомобилей до R19.'),
(16,'Myjnia Czysta Wisła','car_wash','ul. Wał Miedzeszyński','916',52.2230,21.0690,'late','slots','economy',true,'{}','Ручная мойка, уборка салона, чистка дисков.'),
(17,'Bąbel Myjnia','car_wash','ul. Conrada','917',52.2745,20.9330,'always','none','economy',false,'{}','Мойка самообслуживания на шесть постов. Оплата картой и монетами.'),
(18,'Pianka Premium','car_wash','ul. Sobieskiego','918',52.1850,21.0480,'sat','both','premium',true,'{}','Бережная двухфазная мойка и сушка воздухом.'),
(19,'Stacja Kontroli Włochy','vehicle_inspection','ul. Łopuszańska','919',52.1905,20.9480,'sat','slots','medium',true,'{brake-system-diagnostics}','Периодический техосмотр легковых автомобилей и мотоциклов.'),
(20,'Przegląd Targówek','vehicle_inspection','ul. Księcia Ziemowita','920',52.2720,21.0790,'week','both','medium',true,'{brake-system-diagnostics,suspension-diagnostics}','Техосмотр и проверка автомобиля перед покупкой.'),
(21,'SKP Białołęka','vehicle_inspection','ul. Płochocińska','921',52.3260,21.0260,'week','none','medium',false,'{}','Станция техосмотра. Живая очередь.'),
(22,'Lustro Detailing','car_detailing','ul. Domaniewska','922',52.1815,21.0100,'week','request','premium',true,'{}','Полировка, керамика и защита кузова плёнкой.'),
(23,'Salon Świeżość','car_detailing','ul. Kasprzaka','923',52.2275,20.9680,'sat','both','medium',true,'{}','Химчистка салона, уход за кожей, удаление запахов.'),
(24,'Detail Studio Wilanów','car_detailing','ul. Przyczółkowa','924',52.1580,21.0800,'none','request','premium',false,'{}','Подготовка автомобиля к продаже и восстановление лака.');

DELETE FROM mock WHERE EXISTS (
    SELECT 1 FROM auto_service_point_sources s
    WHERE s.source = 'dev-mock' AND s.external_id = mock.n::text
);

INSERT INTO auto_service_points (
    id, name, category, phone, phone_normalized, address, street, housenumber, city, location,
    description, verification_status, time_zone, price_category, booking_mode, quality_flags, opening_hours_origin
)
SELECT id, name, category, '+48220000' || lpad(n::text, 3, '0'), '+48220000' || lpad(n::text, 3, '0'),
    street || ' ' || house, street, house, 'Warszawa',
    ST_SetSRID(ST_MakePoint(lon, lat), 4326)::geography, description,
    CASE WHEN verified THEN 'verified' ELSE 'unverified' END, 'Europe/Warsaw', price, booking,
    -- Without the flag saving the booking hours in the cabinet turns the mode into "both".
    CASE WHEN booking = 'both' THEN '{}' ELSE '{booking_mode_manual}' END::text[], 'import'
FROM mock;

INSERT INTO service_point_phones (auto_service_point_id, phone, is_primary)
SELECT id, '+48220000' || lpad(n::text, 3, '0'), true FROM mock;

INSERT INTO auto_service_point_sources (
    auto_service_point_id, source, external_id, source_url, source_attribution,
    source_license, source_license_url, retrieved_at
)
SELECT id, 'dev-mock', n::text, 'https://garage.example/', 'Вымышленные данные для разработки',
    'none', 'https://garage.example/', now()
FROM mock;

INSERT INTO auto_service_point_opening_hours (point_id, weekday, is_closed, opens_at, closes_at)
SELECT m.id, d, false, h.opens, h.closes
FROM mock m
CROSS JOIN generate_series(0, 6) AS d
JOIN (VALUES
    ('week', 0, 4, time '08:00', time '18:00'),
    ('sat', 0, 4, time '08:00', time '18:00'),
    ('sat', 5, 5, time '09:00', time '14:00'),
    ('lunch', 0, 4, time '08:00', time '13:00'),
    ('lunch', 0, 4, time '14:00', time '18:00'),
    ('late', 0, 6, time '10:00', time '22:00'),
    ('night', 0, 6, time '00:00', time '02:00'),
    ('night', 0, 6, time '18:00', time '00:00'),
    ('always', 0, 6, time '00:00', time '00:00')
) AS h(hours, first_day, last_day, opens, closes)
    ON h.hours = m.hours AND d BETWEEN h.first_day AND h.last_day;

INSERT INTO auto_service_point_opening_hours (point_id, weekday, is_closed)
SELECT m.id, d, true
FROM mock m
CROSS JOIN generate_series(0, 6) AS d
WHERE m.hours <> 'none' AND NOT EXISTS (
    SELECT 1 FROM auto_service_point_opening_hours o WHERE o.point_id = m.id AND o.weekday = d
);

INSERT INTO auto_service_point_tags (auto_service_point_id, tag_id, status, evidence, verified_at)
SELECT m.id, t.id, 'verified', '{"curation": "manual_source_review"}', now()
FROM mock m JOIN tags t ON t.slug = ANY (m.tags);

-- One offer per specialization, plus typical offers for categories without works.
-- Prices are in grosze and vary with the price category of the service.
INSERT INTO services (
    auto_service_point_id, work_tag_id, name, duration_minutes, currency,
    price_kind, price_minor, price_to_minor, price_includes, price_conditions, price_updated_at
)
SELECT m.id, t.id, COALESCE(t.name_ru, o.name), o.minutes, 'PLN', o.kind,
    round(o.price * f.factor / 10) * 1000,
    CASE WHEN o.kind = 'range' THEN round(o.price_to * f.factor / 10) * 1000 END,
    o.includes, o.conditions, now()
FROM mock m
JOIN (VALUES ('economy', 0.8), ('medium', 1.0), ('premium', 1.5)) AS f(price, factor) ON f.price = m.price
JOIN (VALUES
    ('oil-change', NULL, NULL, 60, 'from', 150, NULL, 'labor', 'Масло и фильтр оплачиваются отдельно.'),
    ('oil-filter-replacement', NULL, NULL, 30, 'exact', 60, NULL, 'labor', ''),
    ('air-filter-replacement', NULL, NULL, 30, 'exact', 50, NULL, 'labor', ''),
    ('cabin-filter-replacement', NULL, NULL, 30, 'exact', 60, NULL, 'labor', ''),
    ('brake-pad-replacement', NULL, NULL, 60, 'from', 180, NULL, 'labor', 'Цена за одну ось.'),
    ('brake-system-diagnostics', NULL, NULL, 30, 'exact', 100, NULL, 'labor', ''),
    ('suspension-diagnostics', NULL, NULL, 30, 'exact', 100, NULL, 'labor', ''),
    ('suspension-repair', NULL, NULL, 120, 'range', 250, 900, 'labor', 'Зависит от модели и состояния.'),
    ('general-maintenance', NULL, NULL, 90, 'from', 300, NULL, 'labor', ''),
    ('computer-diagnostics', NULL, NULL, 60, 'exact', 180, NULL, 'labor', ''),
    ('engine-repair', NULL, NULL, 240, 'unknown', NULL, NULL, 'labor', ''),
    ('automatic-transmission-repair', NULL, NULL, 240, 'from', 2500, NULL, 'labor_and_parts', 'Точная цена после дефектовки.'),
    ('auto-electric', NULL, NULL, 60, 'from', 200, NULL, 'labor', ''),
    ('car-air-conditioning', NULL, NULL, 60, 'range', 200, 350, 'labor_and_parts', 'Зависит от типа хладагента.'),
    ('body-repair', NULL, NULL, 240, 'from', 500, NULL, 'labor', 'Цена за один элемент.'),
    ('car-painting', NULL, NULL, 240, 'from', 800, NULL, 'labor_and_parts', 'Цена за один элемент.'),
    ('tyre-fitting', NULL, NULL, 60, 'range', 140, 260, 'labor', 'Комплект из четырёх колёс, зависит от диаметра.'),
    ('wheel-alignment', NULL, NULL, 60, 'exact', 200, NULL, 'labor', ''),
    (NULL, 'car_wash', 'Мойка кузова', 60, 'from', 60, NULL, 'labor', ''),
    (NULL, 'car_wash', 'Мойка кузова и уборка салона', 60, 'range', 110, 180, 'labor', 'Зависит от размера автомобиля.'),
    (NULL, 'vehicle_inspection', 'Техосмотр легкового автомобиля', 30, 'unknown', NULL, NULL, 'labor', ''),
    (NULL, 'car_detailing', 'Химчистка салона', 240, 'from', 450, NULL, 'labor_and_parts', ''),
    (NULL, 'car_detailing', 'Полировка кузова', 240, 'from', 900, NULL, 'labor_and_parts', '')
) AS o(slug, category, name, minutes, kind, price, price_to, includes, conditions)
    ON o.slug = ANY (m.tags) OR o.category = m.category
LEFT JOIN tags t ON t.kind = 'specialization' AND t.slug = o.slug;
