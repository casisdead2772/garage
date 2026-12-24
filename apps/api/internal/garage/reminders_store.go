package garage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

// updateOwnedReminder stores a due value as the driver's own only when it
// differs from the shown one. Otherwise an edit of the title would freeze a
// value that follows the last work.
func updateOwnedReminder(ctx context.Context, tx pgx.Tx, userID, reminderID string, input maintenanceReminderInput) (string, error) {
	var vehicleID string
	err := tx.QueryRow(ctx, `
		SELECT r.vehicle_id::text
		FROM garage_maintenance_reminders r JOIN garage_vehicles v ON v.id = r.vehicle_id
		WHERE r.id = $1::uuid AND v.user_id = $2::uuid AND r.deleted_at IS NULL AND v.deleted_at IS NULL
		FOR UPDATE OF r, v
	`, reminderID, userID).Scan(&vehicleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", echo.NewHTTPError(http.StatusNotFound, "Reminder not found")
	}
	if err != nil {
		return "", fmt.Errorf("lock maintenance reminder: %w", err)
	}
	var stored taggedText
	var hadKm, hadMonths bool
	var shownDate *time.Time
	var shownOdometer *int
	if err := tx.QueryRow(ctx, `
		SELECT r.title, r.work_tag_id::text, r.repeat_every_km IS NOT NULL, r.repeat_every_months IS NOT NULL,
			s.next_due_date, s.next_due_odometer_km
		FROM garage_maintenance_reminders r JOIN `+ReminderSchedule+` s ON s.reminder_id = r.id
		WHERE r.id = $1::uuid
	`, reminderID).Scan(&stored.text, &stored.tagID, &hadKm, &hadMonths, &shownDate, &shownOdometer); err != nil {
		return "", fmt.Errorf("load maintenance reminder: %w", err)
	}
	tagID, err := resolveTag(ctx, tx, workTag, input.WorkTagID, input.Title, &stored)
	if err != nil {
		return "", err
	}

	// Clients that send only intervals do not touch the due values.
	onlyIntervals := input.NextDueDate == nil && input.NextDueOdometerKm == nil &&
		(input.RepeatEveryKm != nil || input.RepeatEveryMonths != nil)
	// Without its interval a value that followed the work would disappear.
	keepsDate := hadMonths && input.RepeatEveryMonths == nil && input.NextDueDate != nil
	keepsOdometer := hadKm && input.RepeatEveryKm == nil && input.NextDueOdometerKm != nil
	setDate := !onlyIntervals && (keepsDate || !equal(input.NextDueDate, formatDate(shownDate)))
	setOdometer := !onlyIntervals && (keepsOdometer || !equal(input.NextDueOdometerKm, shownOdometer))
	if _, err := tx.Exec(ctx, `
		UPDATE garage_maintenance_reminders
		SET title = $2, work_tag_id = $3::uuid, repeat_every_km = $4, repeat_every_months = $5, is_active = $6,
			next_due_date = CASE WHEN $7 THEN $8::date ELSE next_due_date END,
			due_date_set_at = CASE WHEN $7 THEN clock_timestamp() ELSE due_date_set_at END,
			next_due_odometer_km = CASE WHEN $9 THEN $10::int ELSE next_due_odometer_km END,
			due_odometer_set_at = CASE WHEN $9 THEN clock_timestamp() ELSE due_odometer_set_at END,
			updated_at = now()
		WHERE id = $1::uuid
	`, reminderID, input.Title, tagID, input.RepeatEveryKm, input.RepeatEveryMonths, input.IsActive,
		setDate, input.NextDueDate, setOdometer, input.NextDueOdometerKm); err != nil {
		return "", fmt.Errorf("update maintenance reminder: %w", err)
	}
	return vehicleID, nil
}

func equal[T comparable](a, b *T) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

func updateReminderRecurrence(ctx context.Context, tx pgx.Tx, reminderID, vehicleID string, repeatEveryKm, repeatEveryMonths *int) error {
	tag, err := tx.Exec(ctx, `
		UPDATE garage_maintenance_reminders
		SET repeat_every_km = $3, repeat_every_months = $4, is_active = true, updated_at = now()
		WHERE id = $1::uuid AND vehicle_id = $2::uuid AND deleted_at IS NULL
	`, reminderID, vehicleID, repeatEveryKm, repeatEveryMonths)
	if err != nil {
		return fmt.Errorf("update repeat interval: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return echo.NewHTTPError(http.StatusNotFound, "Reminder not found")
	}
	return nil
}

// insertReminder creates the reminder that follows a new record.
func insertReminder(ctx context.Context, db querier, vehicleID string, tagID *string, input maintenanceEntryInput) (string, error) {
	return insertStandaloneReminder(ctx, db, vehicleID, tagID, maintenanceReminderInput{
		Title: input.Title, RepeatEveryKm: input.RepeatEveryKm, RepeatEveryMonths: input.RepeatEveryMonths, IsActive: true,
	})
}

func insertStandaloneReminder(ctx context.Context, db querier, vehicleID string, tagID *string, input maintenanceReminderInput) (string, error) {
	var id string
	if err := db.QueryRow(ctx, `
		INSERT INTO garage_maintenance_reminders (
			vehicle_id, title, work_tag_id, repeat_every_km, repeat_every_months, next_due_date, next_due_odometer_km, is_active
		) VALUES ($1::uuid, $2, $3::uuid, $4, $5, $6::date, $7, $8)
		RETURNING id::text
	`, vehicleID, input.Title, tagID, input.RepeatEveryKm, input.RepeatEveryMonths, input.NextDueDate, input.NextDueOdometerKm, input.IsActive).Scan(&id); err != nil {
		return "", fmt.Errorf("create maintenance reminder: %w", err)
	}
	return id, nil
}

func selectReminders(ctx context.Context, db querier, vehicleID string) ([]MaintenanceReminder, error) {
	rows, err := db.Query(ctx, `
		SELECT r.id::text, r.vehicle_id::text, r.title, r.repeat_every_km, r.repeat_every_months, r.is_active,
			s.last_performed_on, s.last_odometer_km, s.next_due_date, s.next_due_odometer_km,
			s.last_entry_id::text, s.needs_odometer, r.work_tag_id::text, r.created_at, r.updated_at
		FROM garage_maintenance_reminders r
		JOIN `+ReminderSchedule+` s ON s.reminder_id = r.id
		WHERE r.vehicle_id = $1::uuid AND r.deleted_at IS NULL
		ORDER BY r.is_active DESC, r.created_at, r.id
	`, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("list maintenance reminders: %w", err)
	}
	defer rows.Close()

	items := make([]MaintenanceReminder, 0)
	for rows.Next() {
		var item MaintenanceReminder
		var lastPerformedOn, nextDueDate *time.Time
		if err := rows.Scan(&item.ID, &item.VehicleID, &item.Title, &item.RepeatEveryKm, &item.RepeatEveryMonths, &item.IsActive,
			&lastPerformedOn, &item.LastOdometerKm, &nextDueDate, &item.NextDueOdometerKm,
			&item.LastEntryID, &item.NeedsOdometer, &item.WorkTagID, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan maintenance reminder: %w", err)
		}
		item.LastPerformedOn = formatDate(lastPerformedOn)
		item.NextDueDate = formatDate(nextDueDate)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate maintenance reminders: %w", err)
	}
	return items, nil
}
