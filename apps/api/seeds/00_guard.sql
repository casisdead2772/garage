-- Demo data for local development. `make seed` runs all files of this directory in order of their
-- names, in one transaction. It is safe to run again: rows that exist are never changed, so dates
-- stay relative to the first run. For fresh dates recreate the database.
--
-- Two independent guards against a production database.
DO $$
BEGIN
    -- make seed passes the environment of apps/api/config.yaml.
    IF current_setting('garage.environment', true) IS DISTINCT FROM 'development' THEN
        RAISE EXCEPTION 'Demo data is only for environment: development. Run it with make seed.';
    END IF;
    -- A database with real cards has never had demo ones.
    IF EXISTS (SELECT 1 FROM auto_service_points)
        AND NOT EXISTS (SELECT 1 FROM auto_service_point_sources WHERE source = 'dev-mock') THEN
        RAISE EXCEPTION 'This database already has service cards that are not demo data. Nothing was changed.';
    END IF;
END $$;
