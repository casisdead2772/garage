BEGIN;

ALTER TABLE tags DROP CONSTRAINT tags_kind_check;
ALTER TABLE tags ADD CONSTRAINT tags_kind_check
	CHECK (kind IN ('specialization', 'vehicle_make', 'feature', 'amenity'));

UPDATE tags SET kind = 'vehicle_make'
WHERE kind = 'specialization' AND slug IN (
		'aito',
		'audi',
		'avatr',
		'bentley',
		'bmw',
		'byd',
		'changan',
		'citroen',
		'geely',
		'hyundai',
		'kia',
		'lixiang',
		'mercedes-benz',
		'mini',
		'peugeot',
		'porsche',
		'renault',
		'seat',
		'skoda',
		'volkswagen',
		'voyah'
);

COMMIT;
