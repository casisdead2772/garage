-- Work reports of finished visits: request 15 of 40_bookings.sql waits for the driver, visit 19 is
-- already the garage record 7 of 30_garage.sql. No photos: a row without its file would be a
-- broken picture. Totals are added up from the lines.
CREATE TEMP TABLE demo_report_item (
    k int, position int, kind text, slug text, title text, quantity numeric, unit text, price_minor bigint, every_km int, every_months int
) ON COMMIT DROP;
INSERT INTO demo_report_item VALUES
    (15, 1, 'labor', 'engine-repair',        'Замена прокладки клапанной крышки', 1, 'шт', 45000, NULL, NULL),
    (15, 2, 'labor', 'oil-change',           'Замена масла',              1, 'шт', 12000, 10000, 12),
    (15, 3, 'part',  NULL,                   'Масло моторное 5W-30',    5.5, 'л',   5400, NULL, NULL),
    (15, 4, 'part',  NULL,                   'Фильтр масляный',           1, 'шт',  5500, NULL, NULL),
    (19, 1, 'labor', 'tyre-fitting',         'Сезонная замена шин',       1, 'шт', 16000, NULL, 6),
    (19, 2, 'part',  NULL,                   'Грузики и вентили',         4, 'шт',   750, NULL, NULL);

INSERT INTO work_orders (
    id, auto_service_point_id, document_number, booking_id, booking_request_id, client_id, customer_name, customer_phone, garage_vehicle_id,
    vehicle_description, vehicle_plate, odometer_km, performed_on, recommendations, status,
    labor_total_minor, parts_total_minor, total_minor, currency, version, completed_at, created_by, created_at, updated_at
)
SELECT format('e5000000-0000-4000-8000-%s', lpad(r.k::text, 12, '0'))::uuid, b.auto_service_point_id, '1', b.booking_id, b.booking_request_id, b.client_id,
    b.customer_name, b.customer_phone, b.garage_vehicle_id, b.vehicle_description, b.vehicle_plate,
    round(c.odometer - (current_date - l.day) * c.km_per_day), l.day, r.recommendations, 'completed',
    t.labor, t.parts, t.labor + t.parts, 'PLN', 2, upper(b.time_range), m.user_id, lower(b.time_range), upper(b.time_range)
FROM (VALUES
    (15, 'Через 1000 км проверить, нет ли следов масла на двигателе.'),
    (19, 'Остаток протектора задних шин 4 мм.')
) AS r(k, recommendations)
JOIN (
    SELECT id AS booking_id, NULL::uuid AS booking_request_id, time_range, auto_service_point_id, client_id,
        customer_name, customer_phone, garage_vehicle_id, vehicle_description, vehicle_plate
    FROM bookings WHERE id::text LIKE 'b0000000-%' AND status = 'completed'
    UNION ALL
    SELECT NULL, id, agreed_time_range, auto_service_point_id, client_id,
        customer_name, customer_phone, garage_vehicle_id, vehicle_description, vehicle_plate
    FROM booking_requests WHERE id::text LIKE 'b1000000-%' AND status = 'completed'
) b ON right(COALESCE(b.booking_id, b.booking_request_id)::text, 12) = lpad(r.k::text, 12, '0')
JOIN auto_service_points p ON p.id = b.auto_service_point_id
JOIN demo_car c ON c.id = b.garage_vehicle_id
JOIN auto_service_point_memberships m ON m.auto_service_point_id = p.id AND m.role = 'owner' AND m.status = 'active'
CROSS JOIN LATERAL (SELECT (lower(b.time_range) AT TIME ZONE p.time_zone)::date AS day) l
CROSS JOIN LATERAL (
    SELECT COALESCE(sum(round(quantity * price_minor)) FILTER (WHERE kind = 'labor'), 0)::bigint AS labor,
        COALESCE(sum(round(quantity * price_minor)) FILTER (WHERE kind = 'part'), 0)::bigint AS parts
    FROM demo_report_item i WHERE i.k = r.k
) t
-- A report made in the application is stronger than the demo one.
WHERE NOT EXISTS (SELECT 1 FROM work_orders o WHERE o.booking_id = b.booking_id OR o.booking_request_id = b.booking_request_id
    OR o.auto_service_point_id = p.id AND o.document_number = '1')
ON CONFLICT DO NOTHING;

INSERT INTO work_order_items (
    work_order_id, position, kind, title, work_tag_id, quantity, unit, unit_price_minor, total_minor, repeat_every_km, repeat_every_months
)
SELECT o.id, i.position, i.kind, i.title, t.id, i.quantity, i.unit, i.price_minor, round(i.quantity * i.price_minor), i.every_km, i.every_months
FROM demo_report_item i
JOIN work_orders o ON o.id = format('e5000000-0000-4000-8000-%s', lpad(i.k::text, 12, '0'))::uuid
LEFT JOIN tags t ON t.kind = 'specialization' AND t.slug = i.slug
WHERE NOT EXISTS (SELECT 1 FROM work_order_items x WHERE x.work_order_id = o.id)
ON CONFLICT DO NOTHING;

INSERT INTO visits (auto_service_point_id, booking_id, booking_request_id, work_order_id, client_id, completed_at)
SELECT auto_service_point_id, booking_id, booking_request_id, id, client_id, completed_at FROM work_orders WHERE id::text LIKE 'e5000000-%'
ON CONFLICT DO NOTHING;

-- Only a record with the same facts is still the one of the report.
UPDATE garage_maintenance_entries e SET work_order_id = o.id, work_order_version = o.version
FROM work_orders o
WHERE o.id = 'e5000000-0000-4000-8000-000000000019' AND e.id = 'e4700000-0000-4000-8000-000000000007'
    AND e.work_order_id IS NULL AND e.vehicle_id = o.garage_vehicle_id AND e.deleted_at IS NULL
    AND (e.performed_on, e.odometer_km, e.cost_minor) = (o.performed_on, o.odometer_km, o.total_minor)
    AND NOT EXISTS (SELECT 1 FROM garage_maintenance_entries x WHERE x.work_order_id = o.id);
