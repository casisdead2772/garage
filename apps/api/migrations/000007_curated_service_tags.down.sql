BEGIN;

DELETE FROM auto_service_point_tags
WHERE requested_by IS NULL
  AND evidence->>'curation' = 'manual_source_review';

ALTER TABLE auto_service_point_tags
    DROP CONSTRAINT auto_service_point_tags_check;

ALTER TABLE auto_service_point_tags
    ADD CONSTRAINT auto_service_point_tags_check CHECK (
        (status = 'pending' AND verified_by IS NULL AND verified_at IS NULL)
        OR (status = 'verified' AND verified_by IS NOT NULL AND verified_at IS NOT NULL)
        OR (status = 'rejected' AND verified_by IS NOT NULL AND verified_at IS NOT NULL)
    );

ALTER TABLE auto_service_point_tags
    ALTER COLUMN requested_by SET NOT NULL;

COMMIT;
