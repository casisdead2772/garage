BEGIN;

UPDATE tags SET kind = 'specialization'
WHERE kind = 'vehicle_make';

ALTER TABLE tags DROP CONSTRAINT tags_kind_check;
ALTER TABLE tags ADD CONSTRAINT tags_kind_check
	CHECK (kind IN ('specialization', 'feature', 'amenity'));

COMMIT;
