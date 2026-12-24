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

func updateOwnedReminder(ctx context.Context, db querier, userID, reminderID string, input maintenanceReminderInput) (string, error) {
	var vehicleID string
	err := db.QueryRow(ctx, `
		UPDATE garage_maintenance_reminders r
		SET title = $3, repeat_every_km = $4, repeat_every_months = $5, is_active = $6,
			next_due_date = CASE WHEN $7::date IS NULL AND $8 IS NULL AND ($4 IS NOT NULL OR $5 IS NOT NULL)
				THEN r.next_due_date ELSE $7::date END,
			next_due_odometer_km = CASE WHEN $7::date IS NULL AND $8 IS NULL AND ($4 IS NOT NULL OR $5 IS NOT NULL)
				THEN r.next_due_odometer_km ELSE $8 END,
			updated_at = now()
		FROM garage_vehicles v
		WHERE r.id = $1::uuid AND r.vehicle_id = v.id AND v.user_id = $2::uuid
		RETURNING r.vehicle_id::text
	`, reminderID, userID, input.Title, input.RepeatEveryKm, input.RepeatEveryMonths, input.IsActive, input.NextDueDate, input.NextDueOdometerKm).Scan(&vehicleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", echo.NewHTTPError(http.StatusNotFound, "Reminder not found")
	}
	if err != nil {
		return "", fmt.Errorf("update maintenance reminder: %w", err)
	}
	return vehicleID, nil
}

func lockReminderForUpdate(ctx context.Context, db querier, reminderID, vehicleID string) (string, error) {
	var id string
	err := db.QueryRow(ctx, `
		SELECT id::text FROM garage_maintenance_reminders
		WHERE id = $1::uuid AND vehicle_id = $2::uuid FOR UPDATE
	`, reminderID, vehicleID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", echo.NewHTTPError(http.StatusNotFound, "Reminder not found")
	}
	if err != nil {
		return "", fmt.Errorf("lock maintenance reminder: %w", err)
	}
	return id, nil
}

func updateReminderRecurrence(ctx context.Context, tx pgx.Tx, reminderID string, repeatEveryKm, repeatEveryMonths *int) error {
	if _, err := tx.Exec(ctx, `
		UPDATE garage_maintenance_reminders
		SET repeat_every_km = $2, repeat_every_months = $3, is_active = true, updated_at = now()
		WHERE id = $1::uuid
	`, reminderID, repeatEveryKm, repeatEveryMonths); err != nil {
		return fmt.Errorf("update repeat interval: %w", err)
	}
	return nil
}

func insertReminder(ctx context.Context, db querier, vehicleID string, input maintenanceEntryInput) (string, error) {
	var id string
	if err := db.QueryRow(ctx, `
		INSERT INTO garage_maintenance_reminders (vehicle_id, title, repeat_every_km, repeat_every_months)
		VALUES ($1::uuid, $2, $3, $4)
		RETURNING id::text
	`, vehicleID, input.Title, input.RepeatEveryKm, input.RepeatEveryMonths).Scan(&id); err != nil {
		return "", fmt.Errorf("create maintenance reminder: %w", err)
	}
	return id, nil
}

func insertOwnedReminder(ctx context.Context, db querier, userID, vehicleID string, input maintenanceReminderInput) (string, error) {
	var id string
	err := db.QueryRow(ctx, `
		INSERT INTO garage_maintenance_reminders (
			vehicle_id, title, repeat_every_km, repeat_every_months, next_due_date, next_due_odometer_km, is_active
		)
		SELECT v.id, $3, $4, $5, $6::date, $7, $8
		FROM garage_vehicles v
		WHERE v.id = $2::uuid AND v.user_id = $1::uuid
		RETURNING id::text
	`, userID, vehicleID, input.Title, input.RepeatEveryKm, input.RepeatEveryMonths, input.NextDueDate, input.NextDueOdometerKm, input.IsActive).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", echo.NewHTTPError(http.StatusNotFound, "Vehicle not found")
	}
	if err != nil {
		return "", fmt.Errorf("create standalone maintenance reminder: %w", err)
	}
	return id, nil
}

func selectReminders(ctx context.Context, db querier, vehicleID string) ([]maintenanceReminderRecord, error) {
	rows, err := db.Query(ctx, `
		SELECT r.id::text, r.vehicle_id::text, r.title, r.repeat_every_km, r.repeat_every_months,
			r.next_due_date, r.next_due_odometer_km, r.is_active, last.performed_on, last.odometer_km, r.created_at, r.updated_at
		FROM garage_maintenance_reminders r
		LEFT JOIN LATERAL (
			SELECT e.performed_on, e.odometer_km
			FROM garage_maintenance_entries e
			WHERE e.reminder_id = r.id AND e.vehicle_id = r.vehicle_id
			ORDER BY e.performed_on DESC, e.odometer_km DESC, e.created_at DESC, e.id DESC
			LIMIT 1
		) last ON true
		WHERE r.vehicle_id = $1::uuid
		ORDER BY r.is_active DESC, r.created_at, r.id
	`, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("list maintenance reminders: %w", err)
	}
	defer rows.Close()

	items := make([]maintenanceReminderRecord, 0)
	for rows.Next() {
		var record maintenanceReminderRecord
		item := &record.reminder
		var lastPerformedOn, nextDueDate *time.Time
		if err := rows.Scan(&item.ID, &item.VehicleID, &item.Title, &item.RepeatEveryKm, &item.RepeatEveryMonths,
			&nextDueDate, &item.NextDueOdometerKm, &item.IsActive, &lastPerformedOn, &item.LastOdometerKm, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan maintenance reminder: %w", err)
		}
		if nextDueDate != nil {
			value := nextDueDate.Format("2006-01-02")
			item.NextDueDate = &value
		}
		record.lastPerformedOn = lastPerformedOn
		items = append(items, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate maintenance reminders: %w", err)
	}
	return items, nil
}
