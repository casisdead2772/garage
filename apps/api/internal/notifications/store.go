package notifications

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/outbox"
)

type store struct {
	pool *pgxpool.Pool
}

// visit is the current state of a booking or a booking request.
type visit struct {
	Record      string
	ID          string
	PointID     string
	ClientID    string
	Status      string
	Version     int
	StartsAt    time.Time
	ChangedAt   time.Time
	ServiceName string
	PointName   string
	Vehicle     string
	Reason      string
	Zone        *time.Location
	// A booking by day has a drop-off window, and EndsAt is the midnight after
	// the day when the car should be ready.
	DropOffUntil *time.Time
	EndsAt       time.Time
}

// visitSelect joins both kinds of visits. For a request the start is the time
// the two sides are talking about: agreed, proposed or wished.
const visitSelect = `
	SELECT v.record, v.id::text, v.point_id::text, COALESCE(v.client_id::text, ''), v.status, v.version,
		v.starts_at, v.updated_at, COALESCE(s.name, ''), COALESCE(NULLIF(p.name_ru, ''), p.name),
		v.vehicle, v.reason, p.time_zone, v.drop_off_until, v.ends_at
	FROM (
		SELECT 'booking' AS record, id, auto_service_point_id AS point_id, client_id, status, version,
			lower(time_range) AS starts_at, updated_at, service_id, vehicle_description AS vehicle,
			cancellation_reason AS reason, drop_off_until, upper(time_range) AS ends_at
		FROM bookings WHERE customer_name <> '' -- time that the service keeps for itself is not a visit
		UNION ALL
		SELECT 'booking_request', id, auto_service_point_id, client_id, status, version,
			lower(CASE status WHEN 'confirmed' THEN agreed_time_range WHEN 'proposed' THEN proposed_time_range
				ELSE desired_time_range END),
			updated_at, service_id, vehicle_description, decision_comment, NULL,
			upper(CASE status WHEN 'confirmed' THEN agreed_time_range WHEN 'proposed' THEN proposed_time_range
				ELSE desired_time_range END)
		FROM booking_requests
	) v
	JOIN auto_service_points p ON p.id = v.point_id
	LEFT JOIN services s ON s.id = v.service_id
`

func scanVisit(row pgx.CollectableRow) (visit, error) {
	var item visit
	var zone string
	err := row.Scan(&item.Record, &item.ID, &item.PointID, &item.ClientID, &item.Status, &item.Version,
		&item.StartsAt, &item.ChangedAt, &item.ServiceName, &item.PointName, &item.Vehicle, &item.Reason, &zone,
		&item.DropOffUntil, &item.EndsAt)
	if err != nil {
		return visit{}, err
	}
	item.Zone, err = time.LoadLocation(zone)
	if err != nil {
		return visit{}, fmt.Errorf("unknown service time zone: %w", err)
	}
	return item, nil
}

func (s store) visits(ctx context.Context, where string, args ...any) ([]visit, error) {
	rows, err := s.pool.Query(ctx, visitSelect+where, args...)
	if err != nil {
		return nil, fmt.Errorf("load visits: %w", err)
	}
	items, err := pgx.CollectRows(rows, scanVisit)
	if err != nil {
		return nil, fmt.Errorf("scan visits: %w", err)
	}
	return items, nil
}

// visit reports false when the record does not exist any more.
func (s store) visit(ctx context.Context, record, id string) (visit, bool, error) {
	items, err := s.visits(ctx, ` WHERE v.record = $1 AND v.id = $2::uuid`, record, id)
	if err != nil || len(items) == 0 {
		return visit{}, false, err
	}
	return items[0], true, nil
}

// visitsOfDay are the confirmed visits of a service on one local date.
func (s store) visitsOfDay(ctx context.Context, pointID, date string) ([]visit, error) {
	return s.visits(ctx, `
		WHERE v.point_id = $1::uuid AND v.status = 'confirmed'
			AND v.starts_at >= $2::date::timestamp AT TIME ZONE p.time_zone
			AND v.starts_at < ($2::date + 1)::timestamp AT TIME ZONE p.time_zone
		ORDER BY v.starts_at, v.id
	`, pointID, date)
}

// ServiceSettings is what one member receives about one service.
type ServiceSettings struct {
	NewBookings bool `json:"new_bookings"`
	Changes     bool `json:"changes"`
	MorningList bool `json:"morning_list"`
	SMS         bool `json:"sms"`
}

type member struct {
	UserID      string
	Name        string
	Phone       string
	Role        string
	ChatID      *int64
	ConnectedAt *time.Time
	Settings    ServiceSettings
	Quiet       quietHours
}

// members returns active members only: whoever left receives nothing from that
// moment on. userID may be empty.
func (s store) members(ctx context.Context, pointID, userID string) ([]member, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT m.user_id::text, u.display_name, u.phone, m.role, t.chat_id, t.created_at,
			COALESCE(n.new_bookings, true), COALESCE(n.changes, true), COALESCE(n.morning_list, true),
			COALESCE(n.sms, m.role = 'owner'),
			`+quietColumns+`
		FROM auto_service_point_memberships m
		JOIN users u ON u.id = m.user_id AND u.status = 'active'
		LEFT JOIN telegram_connections t
			ON t.auto_service_point_id = m.auto_service_point_id AND t.user_id = m.user_id
		LEFT JOIN service_notification_settings n
			ON n.auto_service_point_id = m.auto_service_point_id AND n.user_id = m.user_id
		LEFT JOIN notification_preferences q ON q.user_id = m.user_id
		WHERE m.auto_service_point_id = $1::uuid AND m.status = 'active'
			AND ($2 = '' OR m.user_id = NULLIF($2, '')::uuid)
		ORDER BY CASE m.role WHEN 'owner' THEN 0 WHEN 'manager' THEN 1 ELSE 2 END, m.created_at, m.id
	`, pointID, userID)
	if err != nil {
		return nil, fmt.Errorf("load service members: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (member, error) {
		var item member
		err := row.Scan(&item.UserID, &item.Name, &item.Phone, &item.Role, &item.ChatID, &item.ConnectedAt,
			&item.Settings.NewBookings, &item.Settings.Changes, &item.Settings.MorningList, &item.Settings.SMS,
			&item.Quiet.enabled, &item.Quiet.from, &item.Quiet.to)
		return item, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan service members: %w", err)
	}
	return items, nil
}

func (s store) member(ctx context.Context, pointID, userID string) (member, bool, error) {
	items, err := s.members(ctx, pointID, userID)
	if err != nil || len(items) == 0 {
		return member{}, false, err
	}
	return items[0], true, nil
}

// Quiet hours are read in minutes; without a row the defaults of the table apply.
const quietColumns = `
	COALESCE(q.quiet_enabled, true),
	COALESCE(extract(epoch FROM q.quiet_from) / 60, 1320)::int,
	COALESCE(extract(epoch FROM q.quiet_to) / 60, 480)::int
`

type client struct {
	Phone        string
	SMSChanges   bool
	SMSReminders bool
	ChatID       *int64
	Quiet        quietHours
}

// client reports false for a blocked or deleted account.
func (s store) client(ctx context.Context, userID string) (client, bool, error) {
	var item client
	err := s.pool.QueryRow(ctx, `
		SELECT u.phone, COALESCE(q.sms_changes, true), COALESCE(q.sms_reminders, false), t.chat_id, `+quietColumns+`
		FROM users u LEFT JOIN notification_preferences q ON q.user_id = u.id
		LEFT JOIN personal_telegram_connections t ON t.user_id = u.id
		WHERE u.id = $1::uuid AND u.status = 'active'
	`, userID).Scan(&item.Phone, &item.SMSChanges, &item.SMSReminders, &item.ChatID, &item.Quiet.enabled, &item.Quiet.from, &item.Quiet.to)
	if errors.Is(err, pgx.ErrNoRows) {
		return client{}, false, nil
	}
	if err != nil {
		return client{}, false, fmt.Errorf("load notification preferences: %w", err)
	}
	return item, true, nil
}

// addNotification stores the in-app message once, however often the event is handled.
func (s store) addNotification(ctx context.Context, userID, pointID, kind, key string, text message) error {
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO notifications (user_id, auto_service_point_id, kind, title, body, link, deduplication_key)
		VALUES ($1::uuid, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, deduplication_key) DO NOTHING
	`, userID, pointID, kind, text.Title, text.Body, text.Path, key); err != nil {
		return fmt.Errorf("store notification: %w", err)
	}
	return nil
}

func (s store) add(ctx context.Context, event outbox.NewEvent) error {
	_, err := outbox.Add(ctx, s.pool, event)
	return err
}

// disconnectChat removes a chat that does not accept messages any more.
func (s store) disconnectChat(ctx context.Context, chatID int64) (int64, error) {
	var count int64
	if err := s.pool.QueryRow(ctx, `
		WITH service AS (DELETE FROM telegram_connections WHERE chat_id = $1 RETURNING 1),
			personal AS (DELETE FROM personal_telegram_connections WHERE chat_id = $1 RETURNING 1)
		SELECT (SELECT count(*) FROM service) + (SELECT count(*) FROM personal)
	`, chatID).Scan(&count); err != nil {
		return 0, fmt.Errorf("disconnect telegram chat: %w", err)
	}
	return count, nil
}
