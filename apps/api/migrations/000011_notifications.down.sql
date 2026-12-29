BEGIN;

DROP TABLE telegram_link_tokens;
DROP TABLE telegram_connections;
DROP TABLE service_notification_settings;
DROP TABLE notification_preferences;
DROP TABLE notifications;
DROP TABLE outbox_events;

COMMIT;
