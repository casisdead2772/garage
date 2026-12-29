BEGIN;

-- A skipped event was not sent on purpose: the visit has changed, the person left the service or
-- turned the channel off.
CREATE TABLE outbox_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type text NOT NULL,
    aggregate_type text NOT NULL,
    aggregate_id uuid NOT NULL,
    deduplication_key text NOT NULL UNIQUE,
    payload jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'processing', 'delivered', 'skipped', 'dead_letter')),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    available_at timestamptz NOT NULL DEFAULT now(),
    locked_at timestamptz,
    delivered_at timestamptz,
    last_error text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX outbox_events_delivery_idx
    ON outbox_events (available_at, created_at)
    WHERE status = 'pending';
CREATE INDEX outbox_events_processing_idx
    ON outbox_events (locked_at) WHERE status = 'processing';
CREATE INDEX outbox_events_finished_idx
    ON outbox_events (created_at) WHERE status IN ('delivered', 'skipped');

-- In-app notifications. The text is stored as it was sent.
CREATE TABLE notifications (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    -- Set for notifications of a service: they are visible only to its active members.
    auto_service_point_id uuid REFERENCES auto_service_points(id) ON DELETE CASCADE,
    kind text NOT NULL,
    title text NOT NULL,
    body text NOT NULL DEFAULT '',
    link text NOT NULL DEFAULT '',
    deduplication_key text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    read_at timestamptz,
    UNIQUE (user_id, deduplication_key)
);

CREATE INDEX notifications_user_idx ON notifications (user_id, created_at DESC, id DESC);
CREATE INDEX notifications_unread_idx ON notifications (user_id) WHERE read_at IS NULL;

-- No row means the defaults, so nobody has to configure anything.
CREATE TABLE notification_preferences (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    sms_changes boolean NOT NULL DEFAULT true,
    sms_reminders boolean NOT NULL DEFAULT false,
    quiet_enabled boolean NOT NULL DEFAULT true,
    quiet_from time NOT NULL DEFAULT '22:00',
    quiet_to time NOT NULL DEFAULT '08:00',
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (quiet_from <> quiet_to)
);

-- What one member receives about one service. No row means the defaults of the role.
CREATE TABLE service_notification_settings (
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    new_bookings boolean NOT NULL,
    changes boolean NOT NULL,
    morning_list boolean NOT NULL,
    sms boolean NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (auto_service_point_id, user_id)
);

-- A chat of one member that receives messages about one service.
CREATE TABLE telegram_connections (
    auto_service_point_id uuid NOT NULL REFERENCES auto_service_points(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    -- Only private chats are linked, where the chat id is the id of the Telegram user.
    chat_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (auto_service_point_id, user_id),
    -- One Telegram account cannot act for two members of the same service.
    UNIQUE (auto_service_point_id, chat_id)
);

-- The chat where a driver gets messages about their own visits and cars.
CREATE TABLE personal_telegram_connections (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    chat_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX personal_telegram_connections_chat_idx ON personal_telegram_connections (chat_id);
CREATE INDEX telegram_connections_chat_idx ON telegram_connections (chat_id);

CREATE TABLE telegram_link_tokens (
    token_hash bytea PRIMARY KEY,
    -- Empty for the personal chat of a driver.
    auto_service_point_id uuid REFERENCES auto_service_points(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    -- A new link replaces the previous one.
    UNIQUE NULLS NOT DISTINCT (auto_service_point_id, user_id)
);

COMMIT;
