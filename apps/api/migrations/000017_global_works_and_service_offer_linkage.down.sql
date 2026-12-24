BEGIN;

DROP TRIGGER IF EXISTS tags_prevent_referenced_work_kind_change_trigger ON tags;
DROP TRIGGER IF EXISTS services_validate_work_tag_trigger ON services;
DROP FUNCTION IF EXISTS prevent_referenced_work_kind_change();
DROP FUNCTION IF EXISTS validate_service_work_tag();

DROP INDEX IF EXISTS services_import_identity_idx;
DROP INDEX IF EXISTS services_work_tag_idx;
ALTER TABLE services DROP CONSTRAINT IF EXISTS services_import_identity_check;
ALTER TABLE services DROP CONSTRAINT IF EXISTS services_price_source_check;
ALTER TABLE services DROP CONSTRAINT IF EXISTS services_work_tag_id_fkey;

UPDATE services
SET price_source_retrieved_at = NULL
WHERE price_source_url = '';

ALTER TABLE services ADD CONSTRAINT services_price_source_check CHECK (
    (price_source_url = '' AND price_source_retrieved_at IS NULL)
    OR (price_source_url ~ '^https?://' AND price_source_retrieved_at IS NOT NULL)
);

ALTER TABLE services DROP COLUMN IF EXISTS price_source_sha256;
ALTER TABLE services DROP COLUMN IF EXISTS price_source_attribution;
ALTER TABLE services DROP COLUMN IF EXISTS price_source_type;
ALTER TABLE services DROP COLUMN IF EXISTS import_managed;
ALTER TABLE services DROP COLUMN IF EXISTS import_external_id;
ALTER TABLE services DROP COLUMN IF EXISTS import_source;
ALTER TABLE services DROP COLUMN IF EXISTS work_tag_id;

ALTER TABLE tags DROP CONSTRAINT IF EXISTS tags_work_level_check;
ALTER TABLE tags DROP COLUMN IF EXISTS work_level;

-- Keep every reference tag: there is no reliable provenance to distinguish
-- rows inserted by up from pre-existing works. Preserving tags also preserves
-- their UUIDs, point-tag links and evidence. Reapplying up uses ON CONFLICT.

COMMIT;
