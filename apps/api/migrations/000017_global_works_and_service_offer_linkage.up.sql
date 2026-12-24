BEGIN;

ALTER TABLE tags ADD COLUMN IF NOT EXISTS work_level text;

UPDATE tags SET work_level = 'basic'
WHERE kind = 'specialization' AND slug IN (
    'suspension-repair',
    'tyre-fitting',
    'wheel-alignment'
);

UPDATE tags SET work_level = 'specialized'
WHERE kind = 'specialization' AND slug IN (
    'alternator-repair',
    'auto-electric',
    'automatic-transmission-repair',
    'autonomous-heaters',
    'body-repair',
    'brake-caliper-repair',
    'car-air-conditioning',
    'car-painting',
    'computer-diagnostics',
    'diesel-fuel-equipment-repair',
    'engine-repair',
    'starter-repair',
    'steering-rack-repair',
    'turbocharger-repair'
);

-- Any locally added work not present in the curated list remains specialized
-- rather than making the NOT NULL-by-kind invariant fail during deployment.
UPDATE tags SET work_level = 'specialized'
WHERE kind = 'specialization' AND work_level IS NULL;

INSERT INTO tags (kind, slug, name_ru, work_level) VALUES
    ('specialization', 'general-maintenance', 'Обслуживание автомобиля', 'basic'),
    ('specialization', 'suspension-diagnostics', 'Диагностика подвески', 'specialized'),
    ('specialization', 'brake-system-diagnostics', 'Диагностика тормозной системы', 'specialized'),
    ('specialization', 'oil-change', 'Замена масла', 'basic'),
    ('specialization', 'oil-filter-replacement', 'Замена масляного фильтра', 'basic'),
    ('specialization', 'fuel-filter-replacement', 'Замена топливного фильтра', 'basic'),
    ('specialization', 'air-filter-replacement', 'Замена воздушного фильтра', 'basic'),
    ('specialization', 'cabin-filter-replacement', 'Замена салонного фильтра', 'basic'),
    ('specialization', 'brake-pad-replacement', 'Замена тормозных колодок', 'basic')
ON CONFLICT (kind, slug) DO UPDATE
SET name_ru = EXCLUDED.name_ru, work_level = EXCLUDED.work_level;

ALTER TABLE tags DROP CONSTRAINT IF EXISTS tags_work_level_check;
ALTER TABLE tags ADD CONSTRAINT tags_work_level_check CHECK (
    (
        kind = 'specialization'
        AND work_level IS NOT NULL
        AND work_level IN ('basic', 'specialized')
    )
    OR (kind <> 'specialization' AND work_level IS NULL)
);

ALTER TABLE services ADD COLUMN IF NOT EXISTS work_tag_id uuid;
ALTER TABLE services ADD COLUMN IF NOT EXISTS import_source text NOT NULL DEFAULT '';
ALTER TABLE services ADD COLUMN IF NOT EXISTS import_external_id text NOT NULL DEFAULT '';
ALTER TABLE services ADD COLUMN IF NOT EXISTS import_managed boolean NOT NULL DEFAULT false;
ALTER TABLE services ADD COLUMN IF NOT EXISTS price_source_type text NOT NULL DEFAULT 'owner';
ALTER TABLE services ADD COLUMN IF NOT EXISTS price_source_attribution text NOT NULL DEFAULT '';
ALTER TABLE services ADD COLUMN IF NOT EXISTS price_source_sha256 bytea;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'services_work_tag_id_fkey') THEN
        ALTER TABLE services ADD CONSTRAINT services_work_tag_id_fkey
            FOREIGN KEY (work_tag_id) REFERENCES tags(id) ON DELETE RESTRICT;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS services_work_tag_idx ON services (work_tag_id);

UPDATE services s
SET work_tag_id = t.id
FROM tags t
WHERE s.name = 'Обслуживание автомобиля'
    AND t.kind = 'specialization'
    AND t.slug = 'general-maintenance'
    AND s.work_tag_id IS NULL;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'services_import_identity_check') THEN
        ALTER TABLE services ADD CONSTRAINT services_import_identity_check CHECK (
            (import_source = '' AND import_external_id = '')
            OR (import_source <> '' AND import_external_id <> '')
        );
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS services_import_identity_idx
    ON services (import_source, import_external_id)
    WHERE import_source <> '';

UPDATE services
SET price_source_type = CASE WHEN price_source_url = '' THEN 'owner' ELSE 'external_url' END,
    price_source_attribution = '',
    price_source_sha256 = NULL
WHERE price_source_type <> 'local_document';

ALTER TABLE services DROP CONSTRAINT IF EXISTS services_price_source_check;
ALTER TABLE services ADD CONSTRAINT services_price_source_check CHECK (
    (
        price_source_type = 'owner'
        AND price_source_url = ''
        AND price_source_retrieved_at IS NULL
        AND price_source_attribution = ''
        AND price_source_sha256 IS NULL
    )
    OR (
        price_source_type = 'external_url'
        AND price_source_url ~ '^https?://'
        AND price_source_retrieved_at IS NOT NULL
        AND price_source_attribution = ''
        AND price_source_sha256 IS NULL
    )
    OR (
        price_source_type = 'local_document'
        AND price_source_url = ''
        AND price_source_retrieved_at IS NOT NULL
        AND price_source_attribution <> ''
        AND price_source_sha256 IS NOT NULL
        AND octet_length(price_source_sha256) = 32
    )
);

CREATE OR REPLACE FUNCTION validate_service_work_tag() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.work_tag_id IS NOT NULL AND NOT EXISTS (
        SELECT 1 FROM tags
        WHERE id = NEW.work_tag_id AND kind = 'specialization'
    ) THEN
        RAISE EXCEPTION 'Service offer work must reference a specialization tag'
            USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION prevent_referenced_work_kind_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.kind IS DISTINCT FROM NEW.kind AND EXISTS (
        SELECT 1 FROM services WHERE work_tag_id = OLD.id
    ) THEN
        RAISE EXCEPTION 'Cannot change kind of a tag referenced by service offers'
            USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$$;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'services_validate_work_tag_trigger') THEN
        CREATE TRIGGER services_validate_work_tag_trigger
            BEFORE INSERT OR UPDATE OF work_tag_id ON services
            FOR EACH ROW EXECUTE FUNCTION validate_service_work_tag();
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'tags_prevent_referenced_work_kind_change_trigger') THEN
        CREATE TRIGGER tags_prevent_referenced_work_kind_change_trigger
            BEFORE UPDATE OF kind ON tags
            FOR EACH ROW EXECUTE FUNCTION prevent_referenced_work_kind_change();
    END IF;
END $$;

COMMIT;
