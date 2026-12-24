BEGIN;

DROP INDEX IF EXISTS services_public_offers_idx;
ALTER TABLE services DROP CONSTRAINT IF EXISTS services_price_updated_by_fkey;
ALTER TABLE services DROP CONSTRAINT IF EXISTS services_price_source_check;
ALTER TABLE services DROP CONSTRAINT IF EXISTS services_price_includes_check;
ALTER TABLE services DROP CONSTRAINT IF EXISTS services_price_range_check;
ALTER TABLE services DROP CONSTRAINT IF EXISTS services_price_kind_check;

ALTER TABLE services DROP COLUMN IF EXISTS price_source_retrieved_at;
ALTER TABLE services DROP COLUMN IF EXISTS price_source_url;
ALTER TABLE services DROP COLUMN IF EXISTS price_updated_by;
ALTER TABLE services DROP COLUMN IF EXISTS price_updated_at;
ALTER TABLE services DROP COLUMN IF EXISTS price_conditions;
ALTER TABLE services DROP COLUMN IF EXISTS price_includes;
ALTER TABLE services DROP COLUMN IF EXISTS price_to_minor;
ALTER TABLE services DROP COLUMN IF EXISTS price_kind;

COMMIT;
