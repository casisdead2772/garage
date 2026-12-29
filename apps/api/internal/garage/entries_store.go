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

// entryReminderIDs are the visible reminders of the entry e, the first linked one first.
const entryReminderIDs = `ARRAY(
	SELECT l.reminder_id::text
	FROM garage_entry_reminders l JOIN garage_maintenance_reminders r ON r.id = l.reminder_id
	WHERE l.entry_id = e.id AND r.deleted_at IS NULL
	ORDER BY l.linked_at, l.reminder_id
)`

const entrySelect = `
	SELECT e.id::text, e.vehicle_id::text, e.title, e.performed_on, e.odometer_km, e.cost_minor,
		COALESCE(e.currency, ''), e.notes, e.created_at, e.updated_at,
		e.work_tag_id::text, COALESCE(t.work_group, ''), ` + entryReminderIDs + `,
		e.work_order_id::text, e.work_order_id IS NOT NULL AND e.work_order_version IS NOT NULL
	FROM garage_maintenance_entries e
	JOIN garage_vehicles v ON v.id = e.vehicle_id AND v.deleted_at IS NULL
	LEFT JOIN tags t ON t.id = e.work_tag_id
	WHERE e.deleted_at IS NULL
`

func insertEntry(ctx context.Context, db querier, work CompletedWork) (string, error) {
	var entryID string
	if err := db.QueryRow(ctx, `
		INSERT INTO garage_maintenance_entries (
			vehicle_id, title, performed_on, odometer_km, cost_minor, currency, notes, work_tag_id,
			work_order_id, work_order_version
		) VALUES ($1::uuid, $2, $3::date, $4, $5, $6, $7, $8::uuid, $9::uuid, $10)
		RETURNING id::text
	`, work.VehicleID, work.Title, work.PerformedOn, work.OdometerKm, work.CostMinor, work.Currency, work.Notes, work.WorkTagID,
		work.WorkOrderID, work.WorkOrderVersion).Scan(&entryID); err != nil {
		return "", fmt.Errorf("create maintenance entry: %w", err)
	}
	return entryID, nil
}

// updateEntry keeps the confirmation of the service while the facts are the same.
func updateEntry(ctx context.Context, tx pgx.Tx, work CompletedWork) error {
	if _, err := tx.Exec(ctx, `
		UPDATE garage_maintenance_entries
		SET title = $2, performed_on = $3::date, odometer_km = $4, cost_minor = $5,
			notes = $6, work_tag_id = $7::uuid, updated_at = now(),
			work_order_id = COALESCE($8::uuid, work_order_id),
			work_order_version = CASE
				WHEN $8::uuid IS NOT NULL THEN $9
				WHEN (title, performed_on) = ($2, $3::date)
					AND odometer_km IS NOT DISTINCT FROM $4 AND cost_minor IS NOT DISTINCT FROM $5 THEN work_order_version
			END
		WHERE id = $1::uuid
	`, work.EntryID, work.Title, work.PerformedOn, work.OdometerKm, work.CostMinor, work.Notes, work.WorkTagID,
		work.WorkOrderID, work.WorkOrderVersion); err != nil {
		return fmt.Errorf("update maintenance entry: %w", err)
	}
	return nil
}

func scanEntry(row pgx.Row) (MaintenanceEntry, error) {
	var item MaintenanceEntry
	var performedOn time.Time
	if err := row.Scan(&item.ID, &item.VehicleID, &item.Title, &performedOn, &item.OdometerKm, &item.CostMinor,
		&item.Currency, &item.Notes, &item.CreatedAt, &item.UpdatedAt, &item.WorkTagID, &item.workGroup, &item.ReminderIDs,
		&item.WorkOrderID, &item.ServiceConfirmed); err != nil {
		return MaintenanceEntry{}, err
	}
	item.PerformedOn = performedOn.Format(time.DateOnly)
	if len(item.ReminderIDs) > 0 {
		item.ReminderID = &item.ReminderIDs[0]
	}
	item.Files = []StoredFile{}
	return item, nil
}

func loadEntry(ctx context.Context, db querier, userID, entryID string) (MaintenanceEntry, error) {
	item, err := scanEntry(db.QueryRow(ctx, entrySelect+`AND e.id = $1::uuid AND v.user_id = $2::uuid`, entryID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return MaintenanceEntry{}, echo.NewHTTPError(http.StatusNotFound, "Maintenance entry not found")
	}
	if err != nil {
		return MaintenanceEntry{}, fmt.Errorf("load maintenance entry: %w", err)
	}
	files, err := loadFiles(ctx, db, item.VehicleID)
	if err != nil {
		return MaintenanceEntry{}, err
	}
	item.Files = files.of(item.ID)
	return item, nil
}

func loadEntries(ctx context.Context, db querier, vehicleID string) ([]MaintenanceEntry, error) {
	rows, err := db.Query(ctx, entrySelect+`
		AND e.vehicle_id = $1::uuid
		ORDER BY e.performed_on DESC, e.created_at DESC, e.id
	`, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("list maintenance entries: %w", err)
	}
	defer rows.Close()

	items := make([]MaintenanceEntry, 0)
	for rows.Next() {
		item, err := scanEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("scan maintenance entry: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate maintenance entries: %w", err)
	}
	return items, nil
}
