package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"pasat/apps/api/internal/garage"
	"pasat/apps/api/internal/outbox"
)

const (
	visitScan       = time.Minute
	maintenanceScan = time.Hour

	// The list is made at 7:00 in the zone of the service and waits for the
	// quiet hours of each person, 8:00 by default. After noon it is useless.
	morningFromHour  = 7
	morningUntilHour = 12

	// The garage page calls a reminder "soon" at the same distance.
	soonDays = 30
	soonKm   = 1000

	keepNotifications = 180 * 24 * time.Hour
)

// Reminders are found by a scan instead of being written ahead of time, so a
// cancelled or moved visit has nothing to clean up. Every replica may scan: the
// key of the event lets only one of them add it.
func (d *Dispatcher) runSchedule(ctx context.Context) {
	lastMaintenance := time.Time{}
	for ctx.Err() == nil {
		d.logFailure(ctx, "visit reminders", d.scheduleVisitReminders(ctx))
		d.logFailure(ctx, "morning lists", d.scheduleMorningLists(ctx))
		d.logFailure(ctx, "appeal reminders", d.scheduleAppealReminders(ctx))
		if time.Since(lastMaintenance) >= maintenanceScan {
			lastMaintenance = time.Now()
			d.logFailure(ctx, "maintenance reminders", d.scheduleMaintenance(ctx))
			d.logFailure(ctx, "notification cleanup", d.cleanUp(ctx))
		}
		timer := time.NewTimer(visitScan)
		select {
		case <-ctx.Done():
		case <-timer.C:
		}
		timer.Stop()
	}
}

func (d *Dispatcher) logFailure(ctx context.Context, task string, err error) {
	if err != nil && ctx.Err() == nil {
		d.logger.Error("notification schedule failed", slog.String("task", task), slog.String("error", err.Error()))
	}
}

// reminderStage returns the reminder that is due now: "day" at the same
// wall-clock time on the day before, "hours" two hours before.
func reminderStage(startsAt, agreedAt, now time.Time, zone *time.Location) string {
	local := startsAt.In(zone)
	dayBefore := time.Date(local.Year(), local.Month(), local.Day()-1, local.Hour(), local.Minute(), 0, 0, zone)
	hoursBefore := startsAt.Add(-2 * time.Hour)
	due := func(at time.Time) bool { return !now.Before(at) && now.Before(startsAt) && agreedAt.Before(at) }
	switch {
	// A visit agreed after that moment needs no reminder of it.
	case due(hoursBefore):
		return "hours"
	// After an outage a late "tomorrow" must not come together with the second one.
	case due(dayBefore) && now.Before(hoursBefore.Add(-time.Hour)):
		return "day"
	default:
		return ""
	}
}

func (d *Dispatcher) scheduleVisitReminders(ctx context.Context) error {
	now := d.now()
	// 26 hours cover a day before on both sides of a clock change.
	items, err := d.store.visits(ctx, `
		WHERE v.status = 'confirmed' AND v.client_id IS NOT NULL AND v.starts_at > $1 AND v.starts_at < $1 + interval '26 hours'
		ORDER BY v.starts_at
	`, now)
	if err != nil {
		return err
	}
	for _, item := range items {
		stage := reminderStage(item.StartsAt, item.ChangedAt, now, item.Zone)
		if stage == "" {
			continue
		}
		if err := d.store.add(ctx, outbox.NewEvent{
			Type: visitReminder, AggregateType: item.Record, AggregateID: item.ID,
			Key: fmt.Sprintf("reminder:%s:%s:%s:%d", stage, item.Record, item.ID, item.StartsAt.Unix()),
			Payload: outbox.Visit{
				Record: item.Record, RecordID: item.ID, PointID: item.PointID, ClientID: item.ClientID,
				Version: item.Version, StartsAt: item.StartsAt,
			},
		}); err != nil {
			return err
		}
	}
	return nil
}

func (d *Dispatcher) scheduleMorningLists(ctx context.Context) error {
	rows, err := d.pool.Query(ctx, `
		SELECT DISTINCT v.point_id::text, to_char($1::timestamptz AT TIME ZONE p.time_zone, 'YYYY-MM-DD')
		FROM (
			SELECT auto_service_point_id AS point_id, lower(time_range) AS starts_at
			FROM bookings WHERE status = 'confirmed'
				AND lower(time_range) BETWEEN $1::timestamptz - interval '1 day' AND $1::timestamptz + interval '1 day'
			UNION ALL
			SELECT auto_service_point_id, lower(agreed_time_range)
			FROM booking_requests WHERE status = 'confirmed'
				AND lower(agreed_time_range) BETWEEN $1::timestamptz - interval '1 day' AND $1::timestamptz + interval '1 day'
		) v
		JOIN auto_service_points p ON p.id = v.point_id
		WHERE (v.starts_at AT TIME ZONE p.time_zone)::date = ($1::timestamptz AT TIME ZONE p.time_zone)::date
			AND extract(hour FROM $1::timestamptz AT TIME ZONE p.time_zone) >= $2
			AND extract(hour FROM $1::timestamptz AT TIME ZONE p.time_zone) < $3
	`, d.now(), morningFromHour, morningUntilHour)
	if err != nil {
		return fmt.Errorf("find services with visits today: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (morningPayload, error) {
		var item morningPayload
		err := row.Scan(&item.PointID, &item.Date)
		return item, err
	})
	if err != nil {
		return fmt.Errorf("scan services with visits today: %w", err)
	}
	for _, item := range items {
		if err := d.store.add(ctx, outbox.NewEvent{
			Type: serviceMorning, AggregateType: "auto_service_point", AggregateID: item.PointID,
			Key: "morning:" + item.PointID + ":" + item.Date, Payload: item,
		}); err != nil {
			return err
		}
	}
	return nil
}

const (
	stageSoon = "soon"
	stageDue  = "due"
)

// dueReminder is a garage reminder that needs attention. Stage and the two
// limits together are the "due state" that is reported once.
type dueReminder struct {
	ID      string `json:"reminder_id"`
	Stage   string `json:"stage"`
	DueDate string `json:"due_date,omitempty"`
	DueKm   *int   `json:"due_km,omitempty"`

	UserID    string `json:"-"`
	Title     string `json:"-"`
	Vehicle   string `json:"-"`
	VehicleID string `json:"-"`
	// Work is the dictionary name of the work, for a search. Empty for own titles.
	Work string `json:"-"`
	// Document is an expiring document instead of a work.
	Document bool `json:"-"`
}

func (r dueReminder) key(stage string) string {
	odometer := "-"
	if r.DueKm != nil {
		odometer = fmt.Sprint(*r.DueKm)
	}
	return fmt.Sprintf("maintenance:%s:%s:%s:%s", r.ID, r.DueDate, odometer, stage)
}

// dueReminders is the only query of this package on garage tables. When a work
// is due is decided by the garage itself.
func (d *Dispatcher) dueReminders(ctx context.Context, reminderID string) ([]dueReminder, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT r.id::text, v.user_id::text, r.title, btrim(v.make || ' ' || v.model), v.current_odometer_km,
			COALESCE(s.next_due_date::text, ''), s.next_due_odometer_km, v.id::text, COALESCE(work.name_ru, ''), false
		FROM garage_maintenance_reminders r
		JOIN `+garage.ReminderSchedule+` s ON s.reminder_id = r.id
		JOIN garage_vehicles v ON v.id = r.vehicle_id AND v.deleted_at IS NULL
		JOIN users u ON u.id = v.user_id AND u.status = 'active'
		LEFT JOIN tags work ON work.id = r.work_tag_id AND work.is_active
		WHERE r.is_active AND r.deleted_at IS NULL AND ($1 = '' OR r.id = NULLIF($1, '')::uuid)
		UNION ALL
		SELECT doc.id::text, v.user_id::text, COALESCE(NULLIF(btrim(doc.title), ''), CASE doc.kind
				WHEN 'insurance' THEN 'Страховка' WHEN 'inspection' THEN 'Техосмотр' ELSE 'Регистрация' END),
			btrim(v.make || ' ' || v.model), NULL, doc.expires_on::text, NULL, v.id::text,
			CASE doc.kind WHEN 'inspection' THEN 'Техосмотр' ELSE '' END, true
		FROM garage_documents doc
		JOIN garage_vehicles v ON v.id = doc.vehicle_id AND v.deleted_at IS NULL
		JOIN users u ON u.id = v.user_id AND u.status = 'active'
		WHERE doc.deleted_at IS NULL AND doc.expires_on IS NOT NULL AND ($1 = '' OR doc.id = NULLIF($1, '')::uuid)
			-- A newer document of the same kind replaces this one.
			AND NOT EXISTS (
				SELECT 1 FROM garage_documents newer
				WHERE newer.vehicle_id = doc.vehicle_id AND newer.kind = doc.kind AND newer.title = doc.title
					AND newer.deleted_at IS NULL AND newer.expires_on > doc.expires_on
			)
			-- The driver already follows the inspection as a work.
			AND NOT (doc.kind = 'inspection' AND EXISTS (
				SELECT 1 FROM garage_maintenance_reminders own JOIN tags t ON t.id = own.work_tag_id
				WHERE own.vehicle_id = doc.vehicle_id AND own.is_active AND own.deleted_at IS NULL AND t.slug = 'technical-inspection'
			))
	`, reminderID)
	if err != nil {
		return nil, fmt.Errorf("load maintenance reminders: %w", err)
	}
	defer rows.Close()
	today := d.now().In(d.options.Location).Format(time.DateOnly)
	result := make([]dueReminder, 0)
	for rows.Next() {
		var item dueReminder
		var odometer *int
		if err := rows.Scan(&item.ID, &item.UserID, &item.Title, &item.Vehicle, &odometer, &item.DueDate, &item.DueKm,
			&item.VehicleID, &item.Work, &item.Document); err != nil {
			return nil, fmt.Errorf("scan maintenance reminder: %w", err)
		}
		if item.Stage = maintenanceStage(item.DueDate, item.DueKm, odometer, today); item.Stage != "" {
			result = append(result, item)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate maintenance reminders: %w", err)
	}
	return result, nil
}

func maintenanceStage(dueDate string, dueKm, odometer *int, today string) string {
	soonDate := ""
	if day, err := time.Parse(time.DateOnly, today); err == nil {
		soonDate = day.AddDate(0, 0, soonDays).Format(time.DateOnly)
	}
	known := dueKm != nil && odometer != nil
	switch {
	case dueDate != "" && dueDate <= today || known && *odometer >= *dueKm:
		return stageDue
	case dueDate != "" && dueDate <= soonDate || known && *odometer >= *dueKm-soonKm:
		return stageSoon
	default:
		return ""
	}
}

func (d *Dispatcher) scheduleMaintenance(ctx context.Context) error {
	items, err := d.dueReminders(ctx, "")
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.Stage == stageSoon {
			// A corrected odometer may bring "due" back to "soon"; that is no news.
			var reported bool
			if err := d.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM outbox_events WHERE deduplication_key = $1)`,
				item.key(stageDue)).Scan(&reported); err != nil {
				return fmt.Errorf("check reported maintenance: %w", err)
			}
			if reported {
				continue
			}
		}
		if err := d.store.add(ctx, outbox.NewEvent{
			Type: outbox.MaintenanceDue, AggregateType: "garage_reminder", AggregateID: item.ID,
			Key: item.key(item.Stage), Payload: item,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (d *Dispatcher) expandMaintenance(ctx context.Context, event outbox.Event) error {
	var payload dueReminder
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return outbox.Permanent(errors.New("unreadable maintenance payload"))
	}
	items, err := d.dueReminders(ctx, payload.ID)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.key(item.Stage) == event.Key {
			if err := d.store.addNotification(ctx, item.UserID, "", outbox.MaintenanceDue, event.Key, maintenanceText(item)); err != nil {
				return err
			}
			delivery := delivery{Kind: event.Type, Audience: audienceClient, UserID: item.UserID, Maintenance: event.Key, ReminderID: item.ID}
			person, _, err := d.maintenanceNotice(ctx, delivery)
			if err != nil {
				return err
			}
			return d.enqueueNotice(ctx, event, person, delivery)
		}
	}
	return outbox.Skip("the reminder has changed")
}

// maintenanceNotice is for Telegram only: a reminder months ahead is not worth an SMS.
func (d *Dispatcher) maintenanceNotice(ctx context.Context, item delivery) (recipient, message, error) {
	items, err := d.dueReminders(ctx, item.ReminderID)
	if err != nil {
		return recipient{}, message{}, err
	}
	for _, due := range items {
		if due.key(due.Stage) != item.Maintenance {
			continue
		}
		person, found, err := d.store.client(ctx, due.UserID)
		if err != nil {
			return recipient{}, message{}, err
		}
		if !found {
			break
		}
		return recipient{Phone: person.Phone, ChatID: person.ChatID, Quiet: person.Quiet, Zone: d.options.Location}, maintenanceText(due), nil
	}
	return recipient{}, message{}, outbox.Skip("the reminder has changed")
}

func (d *Dispatcher) cleanUp(ctx context.Context) error {
	if _, err := d.pool.Exec(ctx, `DELETE FROM notifications WHERE created_at < now() - $1::interval`, keepNotifications); err != nil {
		return fmt.Errorf("delete old notifications: %w", err)
	}
	if _, err := d.pool.Exec(ctx, `DELETE FROM telegram_link_tokens WHERE expires_at < now()`); err != nil {
		return fmt.Errorf("delete expired telegram links: %w", err)
	}
	return nil
}
