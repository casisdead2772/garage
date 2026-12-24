BEGIN;

UPDATE auto_service_points s
SET verification_status = 'verified',
    updated_at = now()
WHERE s.claim_status = 'claimed'
    AND s.verification_status = 'unverified'
    AND EXISTS (
        SELECT 1
        FROM claim_requests c
        JOIN auto_service_point_memberships m
            ON m.auto_service_point_id = c.auto_service_point_id
            AND m.user_id = c.requester_id
        WHERE c.auto_service_point_id = s.id
            AND c.status = 'approved'
            AND m.role = 'owner'
            AND m.status = 'active'
    );

COMMIT;
