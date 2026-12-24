BEGIN;

CREATE TABLE claim_request_status_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    claim_request_id uuid NOT NULL REFERENCES claim_requests(id) ON DELETE CASCADE,
    actor_id uuid REFERENCES users(id),
    from_status text,
    to_status text NOT NULL,
    reason text NOT NULL DEFAULT '',
    version integer NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (claim_request_id, version)
);

CREATE INDEX claim_request_status_history_claim_idx
    ON claim_request_status_history (claim_request_id, version);

COMMIT;
