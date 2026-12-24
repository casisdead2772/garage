BEGIN;

CREATE TABLE auto_service_point_memberships (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('owner', 'manager', 'staff')),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (auto_service_point_id, user_id)
);

CREATE INDEX auto_service_point_memberships_user_idx
    ON auto_service_point_memberships (user_id, auto_service_point_id)
    WHERE status = 'active';

CREATE TABLE claim_requests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    requester_id uuid NOT NULL REFERENCES users(id),
    verification_method text NOT NULL
        CHECK (verification_method IN ('company_phone', 'document', 'manual', 'phone_code')),
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected', 'cancelled')),
    requester_comment text NOT NULL DEFAULT '',
    decision_comment text NOT NULL DEFAULT '',
    reviewer_id uuid REFERENCES users(id),
    decided_at timestamptz,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    -- Only the automatic phone method may be approved without a reviewer.
    CONSTRAINT claim_requests_decision_check CHECK (
        (status = 'pending' AND reviewer_id IS NULL AND decided_at IS NULL)
        OR (status IN ('approved', 'rejected') AND reviewer_id IS NOT NULL AND decided_at IS NOT NULL)
        OR (status = 'approved' AND verification_method = 'phone_code' AND reviewer_id IS NULL AND decided_at IS NOT NULL)
        OR status = 'cancelled'
    )
);

CREATE UNIQUE INDEX claim_requests_one_pending_per_requester_idx
    ON claim_requests (auto_service_point_id, requester_id)
    WHERE status = 'pending';

-- The first claim by phone wins, also under concurrency.
CREATE UNIQUE INDEX claim_requests_one_phone_claim_idx
    ON claim_requests (auto_service_point_id) WHERE verification_method = 'phone_code' AND status = 'approved';

CREATE INDEX claim_requests_moderation_idx
    ON claim_requests (status, created_at, id);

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

-- Codes sent to the numbers of a card. A code is valid only for the same card, account and number.
-- Rows also serve as counters for the sending limits.
CREATE TABLE service_point_claim_codes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    phone text NOT NULL CHECK (phone ~ '^\+[1-9][0-9]{7,14}$'),
    ip_hash bytea NOT NULL CHECK (octet_length(ip_hash) = 32),
    code_hash bytea NOT NULL CHECK (octet_length(code_hash) = 32),
    attempts smallint NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    max_attempts smallint NOT NULL DEFAULT 5 CHECK (max_attempts > 0),
    expires_at timestamptz NOT NULL,
    consumed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (attempts <= max_attempts),
    CHECK (expires_at > created_at)
);

CREATE INDEX service_point_claim_codes_point_idx ON service_point_claim_codes (auto_service_point_id, created_at);
CREATE INDEX service_point_claim_codes_user_idx ON service_point_claim_codes (user_id, created_at);
CREATE INDEX service_point_claim_codes_phone_idx ON service_point_claim_codes (phone, created_at);
CREATE INDEX service_point_claim_codes_ip_idx ON service_point_claim_codes (ip_hash, created_at);

CREATE TABLE service_point_invitations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    phone text NOT NULL CHECK (phone ~ '^\+[1-9][0-9]{7,14}$'),
    role text NOT NULL CHECK (role IN ('manager', 'staff')),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'revoked')),
    invited_by uuid REFERENCES users(id) ON DELETE SET NULL,
    accepted_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    resolved_at timestamptz,
    CHECK ((status = 'pending') = (resolved_at IS NULL))
);

CREATE UNIQUE INDEX service_point_invitations_pending_idx
    ON service_point_invitations (auto_service_point_id, phone) WHERE status = 'pending';
CREATE INDEX service_point_invitations_phone_idx
    ON service_point_invitations (phone) WHERE status = 'pending';

-- Every change of access to a card, for disputes.
CREATE TABLE service_point_access_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    event text NOT NULL CHECK (event IN (
        'created', 'claimed_by_phone', 'claim_approved', 'invited', 'invitation_revoked',
        'joined', 'role_changed', 'removed', 'left', 'ownership_received', 'ownership_lost'
    )),
    user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    actor_id uuid REFERENCES users(id) ON DELETE SET NULL,
    role text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX service_point_access_history_point_idx
    ON service_point_access_history (auto_service_point_id, id);

CREATE TABLE ownership_appeals (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    applicant_id uuid NOT NULL REFERENCES users(id),
    status text NOT NULL DEFAULT 'sent' CHECK (status IN ('sent', 'under_review', 'approved', 'declined')),
    applicant_position text NOT NULL CHECK (char_length(applicant_position) BETWEEN 2 AND 200),
    comment text NOT NULL CHECK (char_length(comment) BETWEEN 10 AND 2000),
    -- Set when the card has an owner: until then only the owner's answer allows a transfer.
    owner_deadline timestamptz,
    owner_response text NOT NULL DEFAULT '',
    owner_responded_by uuid REFERENCES users(id),
    owner_responded_at timestamptz,
    decision_comment text NOT NULL DEFAULT '',
    reviewer_id uuid REFERENCES users(id),
    decided_at timestamptz,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((owner_responded_at IS NULL) = (owner_response = '')),
    CHECK ((status IN ('approved', 'declined')) = (decided_at IS NOT NULL)),
    CHECK (status = 'sent' OR reviewer_id IS NOT NULL),
    CHECK (status <> 'declined' OR decision_comment <> '')
);

CREATE UNIQUE INDEX ownership_appeals_one_open_idx
    ON ownership_appeals (auto_service_point_id, applicant_id) WHERE status IN ('sent', 'under_review');
CREATE INDEX ownership_appeals_queue_idx ON ownership_appeals (status, created_at, id);
CREATE INDEX ownership_appeals_applicant_idx ON ownership_appeals (applicant_id, created_at DESC);

-- Files live in the private directory, never in the public uploads.
CREATE TABLE ownership_appeal_documents (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    appeal_id uuid NOT NULL REFERENCES ownership_appeals(id) ON DELETE CASCADE,
    storage_key text NOT NULL UNIQUE,
    original_filename text NOT NULL,
    content_type text NOT NULL CHECK (content_type IN ('image/jpeg', 'image/png', 'application/pdf')),
    size_bytes integer NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 10485760),
    sha256 bytea NOT NULL CHECK (octet_length(sha256) = 32),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX ownership_appeal_documents_appeal_idx ON ownership_appeal_documents (appeal_id);

CREATE TABLE ownership_appeal_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    appeal_id uuid NOT NULL REFERENCES ownership_appeals(id) ON DELETE CASCADE,
    actor_id uuid REFERENCES users(id),
    event text NOT NULL CHECK (event IN (
        'sent', 'owner_asked', 'owner_responded', 'under_review', 'approved', 'declined'
    )),
    comment text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX ownership_appeal_history_appeal_idx ON ownership_appeal_history (appeal_id, id);

COMMIT;
