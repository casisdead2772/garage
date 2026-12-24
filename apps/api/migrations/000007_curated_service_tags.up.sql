BEGIN;

ALTER TABLE auto_service_point_tags
    ALTER COLUMN requested_by DROP NOT NULL;

ALTER TABLE auto_service_point_tags
    DROP CONSTRAINT auto_service_point_tags_check;

ALTER TABLE auto_service_point_tags
    ADD CONSTRAINT auto_service_point_tags_check CHECK (
        (
            requested_by IS NOT NULL
            OR evidence->>'curation' = 'manual_source_review'
        )
        AND (
            (status = 'pending' AND verified_by IS NULL AND verified_at IS NULL)
            OR (
                status = 'verified'
                AND verified_at IS NOT NULL
                AND (
                    verified_by IS NOT NULL
                    OR (
                        requested_by IS NULL
                        AND evidence->>'curation' = 'manual_source_review'
                    )
                )
            )
            OR (status = 'rejected' AND verified_by IS NOT NULL AND verified_at IS NOT NULL)
        )
    );

COMMIT;
