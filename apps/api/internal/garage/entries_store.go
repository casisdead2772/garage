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

func insertEntry(ctx context.Context, db querier, vehicleID string, reminderID *string, input maintenanceEntryInput, currency string) (string, error) {
	var entryID string
	if err := db.QueryRow(ctx, `
		INSERT INTO garage_maintenance_entries (
			vehicle_id, reminder_id, title, performed_on, odometer_km, cost_minor, currency, notes
		) VALUES ($1::uuid, $2::uuid, $3, $4::date, $5, $6, $7, $8)
		RETURNING id::text
	`, vehicleID, reminderID, input.Title, input.PerformedOn, input.OdometerKm, input.CostMinor, currency, input.Notes).Scan(&entryID); err != nil {
		return "", fmt.Errorf("create maintenance entry: %w", err)
	}
	return entryID, nil
}

func lockEntryForUpdate(ctx context.Context, db querier, userID, entryID string) (string, error) {
	var vehicleID string
	err := db.QueryRow(ctx, `
		SELECT e.vehicle_id::text
		FROM garage_maintenance_entries e
		JOIN garage_vehicles v ON v.id = e.vehicle_id
		WHERE e.id = $1::uuid AND v.user_id = $2::uuid
		FOR UPDATE OF e, v
	`, entryID, userID).Scan(&vehicleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", echo.NewHTTPError(http.StatusNotFound, "Maintenance entry not found")
	}
	if err != nil {
		return "", fmt.Errorf("lock maintenance entry: %w", err)
	}
	return vehicleID, nil
}

func updateEntry(ctx context.Context, tx pgx.Tx, entryID string, reminderID *string, input maintenanceEntryInput) error {
	if _, err := tx.Exec(ctx, `
		UPDATE garage_maintenance_entries
		SET reminder_id = $2::uuid, title = $3, performed_on = $4::date,
			odometer_km = $5, cost_minor = $6, notes = $7, updated_at = now()
		WHERE id = $1::uuid
	`, entryID, reminderID, input.Title, input.PerformedOn, input.OdometerKm, input.CostMinor, input.Notes); err != nil {
		return fmt.Errorf("update maintenance entry: %w", err)
	}
	return nil
}

func loadEntry(ctx context.Context, db querier, userID, entryID string) (MaintenanceEntry, error) {
	var item MaintenanceEntry
	var performedOn time.Time
	err := db.QueryRow(ctx, `
		SELECT e.id::text, e.vehicle_id::text, e.reminder_id::text, e.title, e.performed_on,
			e.odometer_km, e.cost_minor, COALESCE(e.currency, ''), e.notes, e.created_at, e.updated_at
		FROM garage_maintenance_entries e
		JOIN garage_vehicles v ON v.id = e.vehicle_id
		WHERE e.id = $1::uuid AND v.user_id = $2::uuid
	`, entryID, userID).Scan(&item.ID, &item.VehicleID, &item.ReminderID, &item.Title, &performedOn,
		&item.OdometerKm, &item.CostMinor, &item.Currency, &item.Notes, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return MaintenanceEntry{}, echo.NewHTTPError(http.StatusNotFound, "Maintenance entry not found")
	}
	if err != nil {
		return MaintenanceEntry{}, fmt.Errorf("load maintenance entry: %w", err)
	}
	item.PerformedOn = performedOn.Format("2006-01-02")
	return item, nil
}

func loadEntries(ctx context.Context, db querier, vehicleID string) ([]MaintenanceEntry, error) {
	rows, err := db.Query(ctx, `
		SELECT id::text, vehicle_id::text, reminder_id::text, title, performed_on,
			odometer_km, cost_minor, COALESCE(currency, ''), notes, created_at, updated_at
		FROM garage_maintenance_entries
		WHERE vehicle_id = $1::uuid
		ORDER BY performed_on DESC, created_at DESC, id
	`, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("list maintenance entries: %w", err)
	}
	defer rows.Close()

	items := make([]MaintenanceEntry, 0)
	for rows.Next() {
		var item MaintenanceEntry
		var performedOn time.Time
		if err := rows.Scan(&item.ID, &item.VehicleID, &item.ReminderID, &item.Title, &performedOn,
			&item.OdometerKm, &item.CostMinor, &item.Currency, &item.Notes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan maintenance entry: %w", err)
		}
		item.PerformedOn = performedOn.Format("2006-01-02")
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate maintenance entries: %w", err)
	}
	return items, nil
}
