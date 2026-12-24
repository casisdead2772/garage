-- 000001_initial (откат)
--
-- Расширения postgis, pgcrypto и btree_gist намеренно НЕ удаляются:
-- это объекты уровня базы данных, от которых зависят последующие миграции
-- и, возможно, другие схемы. DROP EXTENSION здесь делает откат разрушительным
-- и небезопасным на общей БД.
--
-- При необходимости удалить расширения вручную на выделенной базе:
--   DROP EXTENSION IF EXISTS btree_gist;
--   DROP EXTENSION IF EXISTS pgcrypto;
--   DROP EXTENSION IF EXISTS postgis;

SELECT 1;
