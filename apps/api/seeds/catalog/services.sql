-- A large optional catalog for trying search, filters, the map and free time by hand: `make seed-catalog`.
-- 216 generated services in every district, 14 awkward cards, and bookings that fill the calendars.
-- It is not part of `make seed`: the search quality test and the other seeds rely on the small set.
-- The result is the same on every run except for dates; services that exist are skipped.

CREATE TEMP TABLE big_area ON COMMIT DROP AS
SELECT row_number() OVER (ORDER BY slug)::int - 1 AS area, slug, streets,
    ST_Y(center::geometry) AS lat, ST_X(center::geometry) AS lon, radius_meters AS radius
FROM search_areas JOIN (VALUES
    ('warsaw-srodmiescie', '{ul. Solec,ul. Tamka,ul. Hoża}'::text[]), ('warsaw-mokotow', '{ul. Czerniakowska,ul. Bukowińska,ul. Idzikowskiego}'),
    ('warsaw-wola', '{ul. Obozowa,ul. Prądzyńskiego,ul. Ordona}'), ('warsaw-ochota', '{ul. Grójecka,ul. Szczęśliwicka,ul. Opaczewska}'),
    ('warsaw-zoliborz', '{ul. Krasińskiego,ul. Rydygiera,ul. Broniewskiego}'), ('warsaw-bielany', '{ul. Marymoncka,ul. Arkuszowa,ul. Wólczyńska}'),
    ('warsaw-bemowo', '{ul. Lazurowa,ul. Powstańców Śląskich,ul. Szeligowska}'), ('warsaw-ursus', '{ul. Posag 7 Panien,ul. Regulska,ul. Dzieci Warszawy}'),
    ('warsaw-wlochy', '{ul. Popularna,ul. Krakowiaków,ul. Bakalarska}'), ('warsaw-ursynow', '{ul. Farbiarska,ul. Baletowa,ul. Karczunkowska}'),
    ('warsaw-wilanow', '{ul. Wiertnicza,ul. Vogla,ul. Łucznicza}'), ('warsaw-praga-poludnie', '{ul. Chłopickiego,ul. Żupnicza,ul. Mińska}'),
    ('warsaw-praga-polnoc', '{ul. Jagiellońska,ul. Szwedzka,ul. Stalowa}'), ('warsaw-targowek', '{ul. Odrowąża,ul. Rolanda,ul. Bukowiecka}'),
    ('warsaw-bialoleka', '{ul. Głębocka,ul. Kąty Grodziskie,ul. Klasyków}'), ('warsaw-rembertow', '{ul. Chełmżyńska,ul. Cyrulików,ul. Strażacka}'),
    ('warsaw-wawer', '{ul. Patriotów,ul. Płowiecka,ul. Trakt Lubelski}'), ('warsaw-wesola', '{ul. Niemcewicza,ul. Jana Pawła II,ul. Okuniewska}')
) AS s(slug, streets) USING (slug);

-- What a service does. Every work of the dictionary is offered by at least one profile.
CREATE TEMP TABLE big_profile (profile int, category text, prefix text, tags text[], makes boolean, description text) ON COMMIT DROP;
INSERT INTO big_profile VALUES
    ( 0, 'car_repair', 'Auto Serwis', '{oil-change,oil-filter-replacement,brake-pad-replacement,brake-disc-replacement,general-maintenance}', true, 'Плановое обслуживание и тормоза. Запчасти наши или ваши.'),
    ( 1, 'tyres', 'Opony', '{tyre-fitting,wheel-balancing,tyre-storage,puncture-repair}', false, 'Сезонная смена шин, балансировка и хранение комплекта до следующего сезона.'),
    ( 2, 'car_repair', 'Szybki Serwis', '{oil-change,oil-filter-replacement,air-filter-replacement,cabin-filter-replacement,fuel-filter-replacement,spark-plug-replacement}', true, 'Расходники без очереди: масло, фильтры, свечи.'),
    ( 3, 'car_wash', 'Myjnia', '{car-washing}', false, 'Ручная мойка кузова и дисков.'),
    ( 4, 'car_repair', 'Hamulce', '{brake-pad-replacement,brake-disc-replacement,brake-caliper-repair,brake-fluid-replacement,brake-system-diagnostics}', true, 'Только тормозные системы: диагностика, диски, колодки, суппорты.'),
    ( 5, 'car_repair', 'Zawieszenie', '{suspension-diagnostics,suspension-repair,shock-absorber-replacement,wheel-bearing-replacement,steering-rack-repair,wheel-alignment}', true, 'Подвеска и рулевое. После ремонта сразу делаем развал-схождение.'),
    ( 6, 'vehicle_inspection', 'Stacja Kontroli', '{technical-inspection}', false, 'Обязательный техосмотр легковых автомобилей.'),
    ( 7, 'car_repair', 'Silniki', '{engine-diagnostics,engine-repair,timing-belt-replacement,timing-chain-replacement,cooling-system-repair,coolant-replacement}', true, 'Ремонт двигателей, привод ГРМ, перегрев и утечки.'),
    ( 8, 'car_repair', 'Skrzynie Biegów', '{automatic-transmission-repair,manual-transmission-repair,clutch-replacement,transmission-fluid-replacement}', true, 'Механические и автоматические коробки, сцепление.'),
    ( 9, 'car_detailing', 'Detailing', '{body-polishing,ceramic-coating,protective-film}', false, 'Полировка, керамика и плёнка.'),
    (10, 'car_repair', 'Elektryk', '{auto-electric,computer-diagnostics,starter-alternator-repair,battery-replacement,bulb-replacement}', true, 'Электрика, аккумуляторы, стартеры и генераторы.'),
    (11, 'tyres', 'Wulkanizacja', '{tyre-fitting,wheel-balancing,wheel-alignment,rim-repair}', false, 'Шины, балансировка и правка дисков.'),
    (12, 'car_repair', 'Klimatyzacja', '{car-air-conditioning,ac-recharge,autonomous-heaters}', false, 'Кондиционеры и автономные отопители.'),
    (13, 'car_wash', 'Czyste Auto', '{car-washing,interior-cleaning}', false, 'Мойка и химчистка салона.'),
    (14, 'car_repair', 'Diesel Serwis', '{injector-repair,turbocharger-repair,dpf-cleaning,engine-diagnostics}', true, 'Дизельные двигатели: форсунки, турбины, сажевые фильтры.'),
    (15, 'car_repair', 'Tłumiki', '{exhaust-repair,drive-shaft-repair,accessory-belt-replacement}', false, 'Глушители, приводы и ремни навесного оборудования.'),
    (16, 'car_repair', 'Hybryda', '{hybrid-ev-service,computer-diagnostics,battery-replacement}', true, 'Гибриды и электромобили, допуск к высокому напряжению.'),
    (17, 'vehicle_inspection', 'Okręgowa Stacja', '{technical-inspection,pre-purchase-inspection,brake-system-diagnostics}', false, 'Техосмотр и осмотр машины перед покупкой.'),
    (18, 'car_repair', 'Blacharstwo', '{body-repair,car-painting,paintless-dent-repair,rust-protection}', false, 'Кузов, покраска, вмятины без покраски, антикор.'),
    (19, 'car_repair', 'Kluczyki', '{car-key-programming,auto-electric}', false, 'Ключи и иммобилайзеры, вскрытие без повреждений.'),
    (20, 'tyres', 'Mobilna Guma', '{puncture-repair,tyre-fitting}', false, 'Выездной шиномонтаж по городу.'),
    (21, 'car_repair', 'Auto Gaz', '{lpg-installation}', false, 'Установка, настройка и проверка ГБО.'),
    (22, 'car_repair', 'Haki', '{towbar-installation}', false, 'Фаркопы с подключением электрики.'),
    (23, 'car_repair', 'Szyby', '{windscreen-replacement}', false, 'Лобовые и боковые стёкла, ремонт сколов.'),
    (24, 'car_detailing', 'Studio', '{interior-cleaning,headlight-polishing}', false, 'Химчистка, кожа, прозрачные фары.'),
    (25, 'car_repair', 'Pneumatyka', '{air-suspension-repair,suspension-diagnostics}', true, 'Пневмоподвеска: баллоны, компрессоры, блоки клапанов.'),
    (26, 'car_repair', 'Diagnostyka', '{computer-diagnostics,general-maintenance,oil-change,pre-purchase-inspection}', true, 'Сначала находим причину, потом чиним. Проверка перед покупкой.');

CREATE TEMP TABLE big_make (k int, makes text[]) ON COMMIT DROP;
INSERT INTO big_make VALUES
    (0, '{volkswagen,audi,skoda,seat,cupra}'), (1, '{bmw,mini}'), (2, '{toyota,lexus}'), (3, '{mercedes-benz,smart}'),
    (4, '{renault,dacia,nissan,infiniti}'), (5, '{peugeot,citroen,ds,opel}'), (6, '{ford,volvo,mazda}'), (7, '{hyundai,kia}'),
    (8, '{fiat,alfa-romeo,lancia,polski-fiat,fso}'), (9, '{jeep,chrysler,dodge,chevrolet}'), (10, '{honda,subaru,suzuki,mitsubishi}'),
    (11, '{jaguar,land-rover}'), (12, '{tesla,byd,mg}'), (13, '{omoda,jaecoo,byd}'), (14, '{porsche,audi}'),
    (15, '{iveco,fiat,ford}'), (16, '{daewoo,lada,saab}');

CREATE TEMP TABLE big ON COMMIT DROP AS
WITH base AS (
    SELECT 1001 + a.area * 12 + j AS n, a.*, p.*, j
    FROM big_area a CROSS JOIN generate_series(0, 11) j JOIN big_profile p ON p.profile = (a.area * 12 + j) % 27
), dice AS (
    SELECT b.*, r.* FROM base b CROSS JOIN LATERAL (
        SELECT max(v) FILTER (WHERE i = 1) AS r1, max(v) FILTER (WHERE i = 2) AS r2, max(v) FILTER (WHERE i = 3) AS r3,
            max(v) FILTER (WHERE i = 4) AS r4, max(v) FILTER (WHERE i = 5) AS r5, max(v) FILTER (WHERE i = 6) AS r6
        FROM (SELECT i, ('x' || substr(md5(b.n || ':' || i), 1, 6))::bit(24)::int / 16777216.0 AS v FROM generate_series(1, 6) i) d
    ) r
)
SELECT n, category, streets[1 + (r1 * 3)::int % 3] AS street, n::text AS house, 'Warszawa' AS city,
    prefix || ' ' || (ARRAY['Kowalik','Nowicki','Zając','Wrona','Lis','Sikora','Dudek','Mazurek','Gajda','Kruk','Wilk','Baran','Jeż','Sowa','Żuraw',
        'Bielik','Orzeł','Bóbr','Łoś','Szpak','Gołąb','Czapla','Tur','Ryś','Borsuk','Puszcza','Dąb','Klon','Jesion'])[1 + (n * 7) % 29] AS name,
    lat + radius * 0.8 * sqrt(r2) * sin(r3 * 2 * pi()) / 111320 AS lat,
    lon + radius * 0.8 * sqrt(r2) * cos(r3 * 2 * pi()) / (111320 * cos(radians(lat))) AS lon,
    CASE WHEN r4 < 0.34 THEN 'week' WHEN r4 < 0.62 THEN 'sat' WHEN r4 < 0.78 THEN 'late' WHEN r4 < 0.84 THEN 'always'
        WHEN r4 < 0.89 THEN 'night' WHEN r4 < 0.94 THEN 'sunday' ELSE 'none' END AS hours,
    CASE WHEN r5 < 0.25 THEN 'slots' WHEN r5 < 0.5 THEN 'both' WHEN r5 < 0.7 THEN 'request' ELSE 'none' END AS booking,
    CASE WHEN r6 < 0.35 THEN 'economy' WHEN r6 < 0.75 THEN 'medium' WHEN r6 < 0.93 THEN 'premium' END AS price,
    r1 < 0.6 AS verified, true AS is_active,
    tags || CASE WHEN makes AND r2 < 0.85 THEN (
        -- One group of makes, and for every second service also a popular one.
        SELECT array_agg(DISTINCT make) FROM big_make m CROSS JOIN unnest(m.makes) make
        WHERE m.k = (n * 5) % 17 OR n % 2 = 0 AND m.k = n / 2 % 8
    ) ELSE '{}' END AS tags,
    CASE WHEN r3 < 0.85 THEN description END AS description,
    CASE WHEN r6 < 0.95 THEN '+48220' || lpad(n::text, 6, '0') END AS phone,
    CASE WHEN r5 < 0.4 THEN 'https://garage.example/' END AS website, '{}'::text[] AS flags,
    -- Working calendars start today, later this week or next week.
    CASE WHEN r4 * 100 % 1 < 0.6 THEN 0 ELSE 1 + (r2 * 9)::int END AS free_after
FROM dice;

-- Cards on which search is easy to get wrong.
INSERT INTO big (n, category, street, house, city, name, lat, lon, hours, booking, price, verified, is_active, tags, description, phone, website, flags, free_after) VALUES
    (1901,'car_wash','ul. Targowa','1901','Warszawa','Myjnia Toyota Corner',52.2500,21.0400,'late','none','economy',true,true,'{car-washing}','Мойка рядом с бывшим салоном. Ремонтом не занимаемся.','+48220001901',NULL,'{}',0),
    (1902,'car_repair','ul. Wolska','1902','Warszawa','Auto Olej',52.2330,20.9550,'week','none','medium',false,true,'{engine-repair}','Название историческое: масло не меняем, только капитальный ремонт.','+48220001902',NULL,'{}',0),
    (1903,'car_repair','ul. Puławska','1903','Warszawa','Garaż Bez Tagów',52.1800,21.0240,'week','request','medium',false,true,'{}','Услуги записаны своими словами.','+48220001903',NULL,'{}',0),
    (1904,'car_repair','ul. Grochowska','1904','Warszawa','Гараж у Сашки',52.2430,21.0950,'late','both','economy',false,true,'{oil-change,brake-pad-replacement,lada}','Говорим по-русски, по-украински и по-польски.','+48220001904',NULL,'{}',0),
    (1905,'car_repair','ul. Górczewska','1905','Warszawa','Auto Plus',52.2390,20.9300,'sat','slots','medium',true,true,'{oil-change,tyre-fitting}','Сеть мастерских Auto Plus, Воля.','+48220001905',NULL,'{}',0),
    (1906,'car_repair','ul. Modlińska','1906','Warszawa','Auto Plus',52.3300,20.9750,'sat','slots','medium',true,true,'{oil-change,tyre-fitting}','Сеть мастерских Auto Plus, Бялоленка.','+48220001906',NULL,'{}',2),
    (1907,'car_repair','ul. Puławska','1907','Warszawa','Auto Plus',52.1600,21.0180,'sat','slots','medium',true,true,'{oil-change,tyre-fitting}','Сеть мастерских Auto Plus, Урсынув.','+48220001907',NULL,'{}',5),
    (1908,'car_repair','ul. Radzymińska','1908','Warszawa','Mechanika Pojazdowa Żółw, Gęś i Wspólnicy — Naprawa Samochodów Osobowych i Dostawczych',52.2750,21.0700,'week','request','medium',true,true,'{general-maintenance,iveco}','Очень длинное название, чтобы проверить карточку и карту.','+48220001908',NULL,'{}',0),
    (1909,'car_repair','ul. Bartycka','1909','Warszawa','Pusta Karta',52.2100,21.0600,'none','none',NULL,false,true,'{}',NULL,NULL,NULL,'{}',0),
    (1910,'tyres','ul. Nieznana','1910','Warszawa','Opony Gdzieś w Mieście',52.2297,21.0122,'none','none','economy',false,true,'{tyre-fitting}','Точное место не указано.','+48220001910',NULL,'{approximate_location}',0),
    (1911,'car_repair','ul. Puławska','1911','Piaseczno','Serwis Piaseczno',52.0800,21.0230,'sat','both','economy',true,true,'{oil-change,brake-pad-replacement,suspension-repair,volkswagen}','За городом: дешевле, но дальше.','+48220001911',NULL,'{}',0),
    (1912,'car_repair','al. Wojska Polskiego','1912','Pruszków','Serwis Pruszków',52.1700,20.8000,'sat','both','economy',true,true,'{oil-change,automatic-transmission-repair}','За городом, коробки и обслуживание.','+48220001912',NULL,'{}',1),
    (1913,'car_repair','ul. Hoża','1913','Warszawa','Zamknięty Na Zawsze',52.2260,21.0160,'week','none','economy',true,false,'{oil-change,brake-pad-replacement}','Скрытая карточка: её не должно быть в поиске.','+48220001913',NULL,'{}',0),
    (1914,'car_detailing','ul. Wiertnicza','1914','Warszawa','Garaż Kolekcjonera',52.1650,21.0850,'week','request','premium',true,true,'{ceramic-coating,porsche,jaguar}','Редкие и коллекционные автомобили, самые высокие цены.','+48220001914','https://garage.example/','{}',0);

DELETE FROM big WHERE EXISTS (
    SELECT 1 FROM auto_service_point_sources s WHERE s.source = 'dev-mock-catalog' AND s.external_id = big.n::text
);
ALTER TABLE big ADD COLUMN id uuid;
UPDATE big SET id = format('ca7a1000-0000-4000-8000-%s', lpad(n::text, 12, '0'))::uuid;

-- One owner for all services that take bookings, and customers who fill the calendars.
CREATE TEMP TABLE big_user (key int, phone text, name text, id uuid) ON COMMIT DROP;
INSERT INTO big_user (key, phone, name)
SELECT k, '+4850100203' || k, (ARRAY['Карина Каталог','Адам','Беата','Виктор','Галина','Даниэль','Ева','Филипп','Ханна','Игорь'])[k + 1]
FROM generate_series(0, 9) k;
INSERT INTO users (phone, display_name) SELECT phone, name FROM big_user ON CONFLICT (phone) DO NOTHING;
UPDATE big_user b SET id = u.id FROM users u WHERE u.phone = b.phone;
INSERT INTO user_roles (user_id, role)
SELECT id, 'client' FROM big_user UNION ALL SELECT id, 'service_staff' FROM big_user WHERE key = 0
ON CONFLICT DO NOTHING;
-- No SMS: these numbers may belong to real people.
INSERT INTO notification_preferences (user_id, sms_changes, sms_reminders) SELECT id, false, false FROM big_user
ON CONFLICT DO NOTHING;

INSERT INTO auto_service_points (
    id, name, category, phone, phone_normalized, address, street, housenumber, city, location, description, website,
    verification_status, claim_status, time_zone, price_category, booking_mode, quality_flags, opening_hours_origin, is_active, created_by
)
SELECT b.id, b.name, b.category, b.phone, b.phone, b.street || ' ' || b.house, b.street, b.house, b.city,
    ST_SetSRID(ST_MakePoint(b.lon, b.lat), 4326)::geography, b.description, b.website,
    CASE WHEN b.verified THEN 'verified' ELSE 'unverified' END, CASE WHEN b.booking = 'none' THEN 'unclaimed' ELSE 'claimed' END,
    'Europe/Warsaw', b.price, b.booking, b.flags || CASE WHEN b.booking = 'both' THEN '{}'::text[] ELSE '{booking_mode_manual}' END,
    'import', b.is_active, CASE WHEN b.booking <> 'none' THEN u.id END
FROM big b JOIN big_user u ON u.key = 0;

INSERT INTO service_point_phones (auto_service_point_id, phone, is_primary) SELECT id, phone, true FROM big WHERE phone IS NOT NULL;
INSERT INTO auto_service_point_sources (
    auto_service_point_id, source, external_id, source_url, source_attribution, source_license, source_license_url, retrieved_at
)
SELECT id, 'dev-mock-catalog', n::text, 'https://garage.example/', 'Вымышленные данные для разработки', 'none', 'https://garage.example/', now()
FROM big;
INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role)
SELECT b.id, u.id, 'owner' FROM big b JOIN big_user u ON u.key = 0 WHERE b.booking <> 'none';
INSERT INTO service_notification_settings (auto_service_point_id, user_id, new_bookings, changes, morning_list, sms)
SELECT b.id, u.id, true, true, false, false FROM big b JOIN big_user u ON u.key = 0 WHERE b.booking <> 'none';

INSERT INTO auto_service_point_opening_hours (point_id, weekday, is_closed, opens_at, closes_at)
SELECT b.id, d, h.opens IS NULL, h.opens, h.closes
FROM big b CROSS JOIN generate_series(0, 6) d
LEFT JOIN (VALUES
    ('week', 0, 4, time '08:00', time '18:00'), ('sat', 0, 4, time '07:30', time '17:30'), ('sat', 5, 5, time '09:00', time '14:00'),
    ('late', 0, 6, time '09:00', time '21:00'), ('always', 0, 6, time '00:00', time '00:00'),
    ('night', 0, 6, time '00:00', time '02:00'), ('night', 0, 6, time '18:00', time '00:00'),
    ('sunday', 2, 6, time '10:00', time '19:00')
) AS h(hours, first_day, last_day, opens, closes) ON h.hours = b.hours AND d BETWEEN h.first_day AND h.last_day
WHERE b.hours <> 'none';

INSERT INTO auto_service_point_tags (auto_service_point_id, tag_id, status, evidence, verified_at)
SELECT b.id, t.id, 'verified', '{"curation": "manual_source_review"}', now() FROM big b JOIN tags t ON t.slug = ANY (b.tags);

CREATE TEMP TABLE big_price (slug text, minutes int, kind text, price numeric, price_to numeric, includes text, conditions text) ON COMMIT DROP;
INSERT INTO big_price VALUES
    ('oil-change',60,'from',150,NULL,'labor','Масло и фильтр оплачиваются отдельно.'), ('oil-filter-replacement',30,'exact',60,NULL,'labor',''),
    ('air-filter-replacement',30,'exact',50,NULL,'labor',''), ('cabin-filter-replacement',30,'exact',60,NULL,'labor',''),
    ('fuel-filter-replacement',30,'from',90,NULL,'labor',''), ('spark-plug-replacement',60,'range',120,300,'labor','Зависит от двигателя.'),
    ('brake-pad-replacement',60,'from',180,NULL,'labor','Цена за одну ось.'), ('brake-disc-replacement',90,'from',260,NULL,'labor','Цена за одну ось.'),
    ('brake-caliper-repair',120,'from',220,NULL,'labor','Цена за один суппорт.'), ('brake-fluid-replacement',60,'exact',140,NULL,'labor_and_parts',''),
    ('brake-system-diagnostics',30,'exact',100,NULL,'labor',''), ('general-maintenance',90,'from',300,NULL,'labor',''),
    ('suspension-diagnostics',30,'exact',100,NULL,'labor',''), ('suspension-repair',120,'range',250,900,'labor','Зависит от модели и состояния.'),
    ('shock-absorber-replacement',120,'from',300,NULL,'labor','Цена за одну ось.'), ('wheel-bearing-replacement',90,'from',220,NULL,'labor','Цена за одно колесо.'),
    ('steering-rack-repair',240,'from',900,NULL,'labor_and_parts',''), ('wheel-alignment',60,'exact',200,NULL,'labor',''),
    ('air-suspension-repair',240,'from',1200,NULL,'labor_and_parts','Точная цена после диагностики.'), ('drive-shaft-repair',120,'from',350,NULL,'labor',''),
    ('engine-diagnostics',60,'exact',200,NULL,'labor',''), ('engine-repair',480,'unknown',NULL,NULL,'labor','Цену называем после разборки.'),
    ('timing-belt-replacement',240,'range',700,1800,'labor_and_parts','Комплект с помпой.'), ('timing-chain-replacement',480,'from',2200,NULL,'labor',''),
    ('cooling-system-repair',120,'from',300,NULL,'labor',''), ('coolant-replacement',60,'exact',180,NULL,'labor_and_parts',''),
    ('automatic-transmission-repair',480,'from',2500,NULL,'labor_and_parts','Точная цена после дефектовки.'), ('manual-transmission-repair',480,'from',1300,NULL,'labor',''),
    ('clutch-replacement',300,'range',900,1900,'labor',''), ('transmission-fluid-replacement',90,'from',350,NULL,'labor',''),
    ('computer-diagnostics',60,'exact',180,NULL,'labor',''), ('auto-electric',60,'from',200,NULL,'labor','За час поиска неисправности.'),
    ('starter-alternator-repair',180,'from',350,NULL,'labor_and_parts',''), ('battery-replacement',30,'exact',50,NULL,'labor','Аккумулятор отдельно.'),
    ('bulb-replacement',30,'from',30,NULL,'labor',''), ('car-key-programming',60,'range',250,900,'labor_and_parts','Зависит от марки.'),
    ('car-air-conditioning',120,'from',250,NULL,'labor',''), ('ac-recharge',60,'range',200,350,'labor_and_parts','Зависит от типа хладагента.'),
    ('autonomous-heaters',300,'from',600,NULL,'labor',''), ('accessory-belt-replacement',60,'from',150,NULL,'labor',''),
    ('injector-repair',240,'from',400,NULL,'labor_and_parts','Цена за одну форсунку.'), ('turbocharger-repair',480,'from',1500,NULL,'labor_and_parts',''),
    ('dpf-cleaning',240,'exact',700,NULL,'labor',''), ('exhaust-repair',90,'from',200,NULL,'labor',''),
    ('hybrid-ev-service',120,'from',400,NULL,'labor',''), ('lpg-installation',480,'range',2800,5200,'labor_and_parts','Зависит от числа цилиндров.'),
    ('towbar-installation',180,'from',900,NULL,'labor_and_parts',''), ('windscreen-replacement',180,'range',600,2400,'labor_and_parts','Зависит от датчиков и камеры.'),
    ('body-repair',480,'from',500,NULL,'labor','Цена за один элемент.'), ('car-painting',480,'from',800,NULL,'labor_and_parts','Цена за один элемент.'),
    ('paintless-dent-repair',120,'from',200,NULL,'labor','Цена за одну вмятину.'), ('rust-protection',480,'from',900,NULL,'labor_and_parts',''),
    ('tyre-fitting',60,'range',140,260,'labor','Комплект из четырёх колёс, зависит от диаметра.'), ('wheel-balancing',30,'exact',80,NULL,'labor',''),
    ('puncture-repair',30,'exact',50,NULL,'labor_and_parts',''), ('tyre-storage',30,'exact',160,NULL,'labor','За сезон.'),
    ('rim-repair',120,'from',150,NULL,'labor','Цена за один диск.'), ('car-washing',30,'from',50,NULL,'labor',''),
    ('interior-cleaning',240,'from',400,NULL,'labor_and_parts',''), ('body-polishing',480,'from',900,NULL,'labor_and_parts',''),
    ('ceramic-coating',960,'from',2500,NULL,'labor_and_parts',''), ('protective-film',960,'range',3000,12000,'labor_and_parts',''),
    ('headlight-polishing',60,'exact',180,NULL,'labor',''), ('technical-inspection',30,'exact',149,NULL,'labor',''),
    ('pre-purchase-inspection',90,'from',300,NULL,'labor','');

-- The price depends on the segment and differs between services by up to 15 percent.
INSERT INTO services (
    auto_service_point_id, work_tag_id, name, duration_minutes, currency,
    price_kind, price_minor, price_to_minor, price_includes, price_conditions, price_updated_at
)
SELECT b.id, t.id, t.name_ru, o.minutes, 'PLN', o.kind, ceil(o.price * f / 10) * 1000,
    CASE WHEN o.kind = 'range' THEN ceil(o.price_to * f / 10) * 1000 END, o.includes, o.conditions, now()
FROM big b JOIN big_price o ON o.slug = ANY (b.tags) JOIN tags t ON t.kind = 'specialization' AND t.slug = o.slug
CROSS JOIN LATERAL (SELECT CASE b.price WHEN 'economy' THEN 0.8 WHEN 'premium' THEN 1.5 ELSE 1 END * (0.85 + (b.n * 13 % 31) / 100.0) AS f) x;

-- Offers in the words of the owner, without a work of the dictionary.
INSERT INTO services (auto_service_point_id, name, duration_minutes, currency, price_kind, price_minor, price_updated_at)
SELECT b.id, o.name, 60, 'PLN', 'from', o.price, now()
FROM big b JOIN (VALUES ('Замена масла и фильтра', 14000), ('Прокачка тормозов', 12000), ('Переобувка R16', 13000)) AS o(name, price) ON b.n = 1903;

-- Booking hours follow the opening hours. A calendar may open only in a few days.
INSERT INTO booking_resources (auto_service_point_id, name, kind)
SELECT id, 'Основной пост', 'post' FROM big WHERE booking IN ('slots', 'both') AND hours <> 'none';
CREATE TEMP TABLE big_post ON COMMIT DROP AS
SELECT b.*, r.id AS resource_id, (now() AT TIME ZONE 'Europe/Warsaw')::date + b.free_after AS first_day
FROM big b JOIN booking_resources r ON r.auto_service_point_id = b.id;
INSERT INTO schedules (booking_resource_id, weekday, opens_at, closes_at, time_zone, slot_duration_minutes, valid_from)
SELECT p.resource_id, h.weekday, h.opens_at, h.closes_at, 'Europe/Warsaw', 60, p.first_day
FROM big_post p JOIN auto_service_point_opening_hours h ON h.point_id = p.id AND NOT h.is_closed;
INSERT INTO local_booking_schedule_settings (booking_resource_id, time_zone, slot_duration_minutes)
SELECT resource_id, 'Europe/Warsaw', 60 FROM big_post;
INSERT INTO day_booking_settings (auto_service_point_id, is_enabled, places, drop_off_from, drop_off_until)
SELECT id, true, '{2,2,2,2,2,0,0}', '08:00', '10:00' FROM big_post WHERE category = 'car_repair' AND n % 3 = 0;

-- Future bookings of one hour take from a fifth to four fifths of the next week.
CREATE TEMP TABLE big_visit ON COMMIT DROP AS
SELECT gen_random_uuid() AS booking_id, p.id AS point_id, p.resource_id, u.id AS client_id, u.name, u.phone, o.id AS service_id,
    tstzrange(s.starts_at, s.starts_at + interval '1 hour', '[)') AS time_range
FROM big_post p
CROSS JOIN LATERAL generate_series(0, 7) d
JOIN schedules h ON h.booking_resource_id = p.resource_id AND h.weekday = EXTRACT(isodow FROM p.first_day + d) - 1
CROSS JOIN LATERAL generate_series(0, (CASE WHEN h.closes_at = '00:00' THEN 24 ELSE EXTRACT(hour FROM h.closes_at) END - EXTRACT(hour FROM h.opens_at))::int - 1) k
CROSS JOIN LATERAL (SELECT (p.first_day + d + h.opens_at + make_interval(hours => k)) AT TIME ZONE 'Europe/Warsaw' AS starts_at) s
CROSS JOIN LATERAL (SELECT ('x' || substr(md5(p.n || '/' || d || '/' || h.opens_at || '/' || k), 1, 6))::bit(24)::int / 16777216.0 AS v) dice
JOIN big_user u ON u.key = 1 + (p.n + d * 3 + k) % 9
JOIN LATERAL (SELECT id FROM services WHERE auto_service_point_id = p.id AND duration_minutes <= 60 ORDER BY name LIMIT 1) o ON true
WHERE s.starts_at > now() + interval '1 hour' AND dice.v < 0.2 + (p.n % 5) * 0.15;

INSERT INTO bookings (
    id, auto_service_point_id, booking_resource_id, service_id, client_id, customer_name, customer_phone, vehicle_description, time_range, created_at
)
SELECT booking_id, point_id, resource_id, service_id, client_id, name, phone,
    (ARRAY['Volkswagen Golf, 2015','Opel Astra, 2011','Toyota Corolla, 2019','Skoda Octavia, 2017','Ford Focus, 2013'])[1 + length(name) % 5],
    time_range, now() - interval '1 day'
FROM big_visit;
INSERT INTO booking_resource_intervals (booking_resource_id, booking_id, time_range) SELECT resource_id, booking_id, time_range FROM big_visit;
INSERT INTO booking_status_history (booking_id, version, actor_side, actor_id, to_status, to_time_range, created_at)
SELECT booking_id, 1, 'client', client_id, 'confirmed', time_range, now() - interval '1 day' FROM big_visit;

DO $$
DECLARE missing text;
BEGIN
    SELECT string_agg(t.slug, ', ') INTO missing FROM tags t
    WHERE NOT EXISTS (
        SELECT 1 FROM auto_service_point_tags p JOIN auto_service_points s ON s.id = p.auto_service_point_id
        WHERE p.tag_id = t.id AND s.is_active
    );
    IF missing IS NOT NULL THEN
        RAISE EXCEPTION 'No service has these works or makes: %', missing;
    END IF;
END $$;
