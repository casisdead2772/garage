BEGIN;

CREATE TABLE service_favorites (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, service_point_id)
);

CREATE INDEX service_favorites_user_created_idx
    ON service_favorites (user_id, created_at DESC, service_point_id);

COMMIT;
