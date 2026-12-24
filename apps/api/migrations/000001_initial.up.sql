-- 000001_initial: базовые расширения PostgreSQL, необходимые доменным миграциям.
-- Доменные таблицы на этом этапе не создаются.
-- Применяется отдельным контейнером migrate/migrate; приложение не выполняет auto-migrate.

BEGIN;

CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS btree_gist;

COMMIT;
