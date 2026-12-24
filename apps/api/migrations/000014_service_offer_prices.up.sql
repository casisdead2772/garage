BEGIN;

ALTER TABLE services ADD COLUMN IF NOT EXISTS price_kind text;
ALTER TABLE services ADD COLUMN IF NOT EXISTS price_to_minor bigint;
ALTER TABLE services ADD COLUMN IF NOT EXISTS price_includes text NOT NULL DEFAULT 'labor';
ALTER TABLE services ADD COLUMN IF NOT EXISTS price_conditions text NOT NULL DEFAULT '';
ALTER TABLE services ADD COLUMN IF NOT EXISTS price_updated_at timestamptz;
ALTER TABLE services ADD COLUMN IF NOT EXISTS price_updated_by uuid;
ALTER TABLE services ADD COLUMN IF NOT EXISTS price_source_url text NOT NULL DEFAULT '';
ALTER TABLE services ADD COLUMN IF NOT EXISTS price_source_retrieved_at timestamptz;

UPDATE services
SET price_kind = CASE WHEN price_minor IS NULL THEN 'unknown' ELSE 'exact' END
WHERE price_kind IS NULL;

UPDATE services
SET price_updated_at = updated_at
WHERE price_minor IS NOT NULL AND price_updated_at IS NULL;

UPDATE services
SET description = 'Базовое обслуживание автомобиля. Объём работ и стоимость согласуются с сервисом.'
WHERE name = 'Обслуживание автомобиля'
    AND description = 'Базовая услуга локального этапа записи';

ALTER TABLE services ALTER COLUMN price_kind SET DEFAULT 'unknown';
ALTER TABLE services ALTER COLUMN price_kind SET NOT NULL;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'services_price_kind_check') THEN
        ALTER TABLE services ADD CONSTRAINT services_price_kind_check
            CHECK (price_kind IN ('unknown', 'exact', 'from', 'range'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'services_price_range_check') THEN
        ALTER TABLE services ADD CONSTRAINT services_price_range_check CHECK (
            (price_kind = 'unknown' AND price_minor IS NULL AND price_to_minor IS NULL)
            OR (price_kind IN ('exact', 'from') AND price_minor >= 0 AND price_to_minor IS NULL)
            OR (price_kind = 'range' AND price_minor >= 0 AND price_to_minor >= price_minor)
        );
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'services_price_includes_check') THEN
        ALTER TABLE services ADD CONSTRAINT services_price_includes_check
            CHECK (price_includes IN ('labor', 'labor_and_parts'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'services_price_source_check') THEN
        ALTER TABLE services ADD CONSTRAINT services_price_source_check CHECK (
            (price_source_url = '' AND price_source_retrieved_at IS NULL)
            OR (price_source_url ~ '^https?://' AND price_source_retrieved_at IS NOT NULL)
        );
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'services_price_updated_by_fkey') THEN
        ALTER TABLE services ADD CONSTRAINT services_price_updated_by_fkey
            FOREIGN KEY (price_updated_by) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS services_public_offers_idx
    ON services (auto_service_point_id, name, id)
    WHERE is_active;

COMMIT;
