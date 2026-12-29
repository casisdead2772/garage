-- Runs after rebuild-search: fails when the search columns are empty, then lists the accounts.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM auto_service_points WHERE search_name = '' OR search_document = ''::tsvector)
        OR EXISTS (SELECT 1 FROM services WHERE search_document = ''::tsvector) THEN
        RAISE EXCEPTION 'Search finds nothing yet: run rebuild-search, then this file again.';
    END IF;
END $$;

SELECT u.phone AS "Телефон", u.display_name AS "Имя",
    concat_ws('; ',
        CASE WHEN EXISTS (SELECT 1 FROM user_roles r WHERE r.user_id = u.id AND r.role = 'admin') THEN 'администратор' END,
        (SELECT string_agg(p.name || ' (' || CASE m.role WHEN 'owner' THEN 'владелец' WHEN 'manager' THEN 'менеджер' ELSE 'сотрудник' END || ')', ', ' ORDER BY p.name)
            FROM auto_service_point_memberships m JOIN auto_service_points p ON p.id = m.auto_service_point_id
            WHERE m.user_id = u.id AND m.status = 'active'),
        (SELECT 'заявок на сервис ждут решения: ' || count(*) FROM claim_requests c WHERE c.requester_id = u.id AND c.status = 'pending' HAVING count(*) > 0),
        (SELECT 'машин: ' || count(*) FROM garage_vehicles v WHERE v.user_id = u.id HAVING count(*) > 0),
        (SELECT 'записей и заявок: ' || count(*) FROM (
            SELECT 1 FROM bookings b WHERE b.client_id = u.id UNION ALL SELECT 1 FROM booking_requests b WHERE b.client_id = u.id
        ) v HAVING count(*) > 0)
    ) AS "Что внутри"
FROM users u
WHERE u.phone LIKE '+4850100200_' OR u.phone LIKE '+4850100201_'
ORDER BY u.phone;
