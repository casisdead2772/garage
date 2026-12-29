package garage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

// CompletedWork is one garage record of work that has been done. The caller
// validates texts and ranges as the HTTP input does.
type CompletedWork struct {
	UserID    string // owner of the vehicle
	VehicleID string
	EntryID   string // empty for a new record; otherwise the record is replaced
	Title     string
	WorkTagID *string
	// PerformedOn is a calendar date, YYYY-MM-DD.
	PerformedOn string
	// OdometerKm is nil when unknown; then only the dates of reminders move.
	OdometerKm *int
	CostMinor  *int64
	Currency   string
	Notes      string
	// WorkOrderID and WorkOrderVersion name the service report behind the record;
	// both are nil for a record of the driver.
	WorkOrderID      *string
	WorkOrderVersion *int
	// Works are all works of the record; each may move a reminder.
	Works []WorkItem
}

// WorkItem finds a reminder by the driver's choice or, without one, by the tag.
type WorkItem struct {
	ReminderID *string
	WorkTagID  *string
	// Suggested intervals are used only for a reminder without any interval of its own.
	SuggestedEveryKm     *int
	SuggestedEveryMonths *int
}

type RecordedWork struct {
	EntryID   string
	Moved     []MovedReminder
	Unmatched []UnmatchedWork
}

// MovedReminder is a completed reminder with its new due values. Both are nil
// when the reminder does not repeat.
type MovedReminder struct {
	ID                string
	Title             string
	NextDueDate       *string
	NextDueOdometerKm *int
	// NeedsOdometer: the due mileage did not move because the work has none.
	NeedsOdometer bool
}

// UnmatchedWork is an item of Works that moved nothing: no reminder has its
// tag, or several have and the driver must choose.
type UnmatchedWork struct {
	Index        int
	CandidateIDs []string
}

// RecordWork saves completed work and moves the reminders it completes. It
// runs inside the caller's transaction and locks the vehicle first.
//
// The next due mileage is the mileage of the work plus the driver's interval;
// the old due mileage is never a base. Saving the same EntryID again replaces
// the record and its reminders, so a corrected report creates no duplicates.
// The vehicle mileage only grows. The due values come from ReminderSchedule, so
// deleting the record later moves them back.
//
// A vehicle, record or reminder that is missing, deleted or belongs to someone
// else gives an echo.HTTPError with status 404.
func RecordWork(ctx context.Context, tx pgx.Tx, work CompletedWork) (RecordedWork, error) {
	if err := lockOwnedVehicle(ctx, tx, work.UserID, work.VehicleID); err != nil {
		return RecordedWork{}, err
	}
	var linked []string
	if work.EntryID != "" {
		var err error
		if linked, err = loadEntryReminderIDs(ctx, tx, work.VehicleID, work.EntryID); err != nil {
			return RecordedWork{}, err
		}
	}

	result := RecordedWork{EntryID: work.EntryID}
	reminderIDs := make([]string, 0, len(work.Works))
	for index, item := range work.Works {
		reminderID, candidates, err := matchReminder(ctx, tx, work.VehicleID, item, linked)
		if err != nil {
			return RecordedWork{}, err
		}
		if reminderID == "" {
			result.Unmatched = append(result.Unmatched, UnmatchedWork{Index: index, CandidateIDs: candidates})
			continue
		}
		if item.SuggestedEveryKm != nil || item.SuggestedEveryMonths != nil {
			if _, err := tx.Exec(ctx, `
				UPDATE garage_maintenance_reminders
				SET repeat_every_km = $2, repeat_every_months = $3, updated_at = now()
				WHERE id = $1::uuid AND repeat_every_km IS NULL AND repeat_every_months IS NULL
			`, reminderID, item.SuggestedEveryKm, item.SuggestedEveryMonths); err != nil {
				return RecordedWork{}, fmt.Errorf("apply suggested interval: %w", err)
			}
		}
		if !slices.Contains(reminderIDs, reminderID) {
			reminderIDs = append(reminderIDs, reminderID)
		}
	}

	if work.EntryID == "" {
		entryID, err := insertEntry(ctx, tx, work)
		if err != nil {
			return RecordedWork{}, err
		}
		result.EntryID = entryID
	} else if err := updateEntry(ctx, tx, work); err != nil {
		return RecordedWork{}, err
	}
	if err := linkReminders(ctx, tx, work.VehicleID, result.EntryID, reminderIDs); err != nil {
		return RecordedWork{}, err
	}
	if work.OdometerKm != nil {
		if err := raiseVehicleOdometer(ctx, tx, work.VehicleID, *work.OdometerKm); err != nil {
			return RecordedWork{}, err
		}
	}
	moved, err := loadMovedReminders(ctx, tx, reminderIDs)
	if err != nil {
		return RecordedWork{}, err
	}
	result.Moved = moved
	return result, nil
}

// matchReminder returns the reminder of the item, or the candidates when it is ambiguous.
func matchReminder(ctx context.Context, db querier, vehicleID string, item WorkItem, linked []string) (string, []string, error) {
	if item.ReminderID != nil {
		var id string
		err := db.QueryRow(ctx, `
			SELECT id::text FROM garage_maintenance_reminders
			WHERE id = $1::uuid AND vehicle_id = $2::uuid AND deleted_at IS NULL
		`, *item.ReminderID, vehicleID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil, echo.NewHTTPError(http.StatusNotFound, "Reminder not found")
		}
		if err != nil {
			return "", nil, fmt.Errorf("find chosen reminder: %w", err)
		}
		return id, nil, nil
	}
	if item.WorkTagID == nil {
		return "", nil, nil
	}
	rows, err := db.Query(ctx, `
		SELECT id::text FROM garage_maintenance_reminders
		WHERE vehicle_id = $1::uuid AND work_tag_id = $2::uuid AND deleted_at IS NULL
			AND (is_active OR id::text = ANY($3::text[]))
		ORDER BY created_at, id
	`, vehicleID, *item.WorkTagID, linked)
	if err != nil {
		return "", nil, fmt.Errorf("find reminders of the work: %w", err)
	}
	candidates, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return "", nil, fmt.Errorf("scan reminders of the work: %w", err)
	}
	if len(candidates) == 1 {
		return candidates[0], nil, nil
	}
	// A corrected record keeps the reminder it already completed.
	kept := slices.DeleteFunc(slices.Clone(candidates), func(id string) bool { return !slices.Contains(linked, id) })
	if len(kept) == 1 {
		return kept[0], nil, nil
	}
	return "", candidates, nil
}

func loadEntryReminderIDs(ctx context.Context, db querier, vehicleID, entryID string) ([]string, error) {
	var ids []string
	err := db.QueryRow(ctx, `
		SELECT `+entryReminderIDs+`
		FROM garage_maintenance_entries e
		WHERE e.id = $1::uuid AND e.vehicle_id = $2::uuid AND e.deleted_at IS NULL
	`, entryID, vehicleID).Scan(&ids)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, echo.NewHTTPError(http.StatusNotFound, "Maintenance entry not found")
	}
	if err != nil {
		return nil, fmt.Errorf("load entry reminders: %w", err)
	}
	return ids, nil
}

// linkReminders leaves links to deleted reminders alone: they are not visible
// to the driver and must be there if the reminder is restored.
func linkReminders(ctx context.Context, tx pgx.Tx, vehicleID, entryID string, reminderIDs []string) error {
	if _, err := tx.Exec(ctx, `
		DELETE FROM garage_entry_reminders l
		USING garage_maintenance_reminders r
		WHERE l.entry_id = $1::uuid AND r.id = l.reminder_id AND r.deleted_at IS NULL
			AND NOT (l.reminder_id = ANY($2::text[]::uuid[]))
	`, entryID, reminderIDs); err != nil {
		return fmt.Errorf("unlink reminders: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO garage_entry_reminders (entry_id, reminder_id, vehicle_id)
		SELECT $1::uuid, id, $3::uuid FROM unnest($2::text[]::uuid[]) AS id
		ON CONFLICT DO NOTHING
	`, entryID, reminderIDs, vehicleID); err != nil {
		return fmt.Errorf("link reminders: %w", err)
	}
	return nil
}

func loadMovedReminders(ctx context.Context, db querier, reminderIDs []string) ([]MovedReminder, error) {
	rows, err := db.Query(ctx, `
		SELECT r.id::text, r.title, s.next_due_date, s.next_due_odometer_km, s.needs_odometer
		FROM garage_maintenance_reminders r JOIN `+ReminderSchedule+` s ON s.reminder_id = r.id
		WHERE r.id = ANY($1::text[]::uuid[])
		ORDER BY array_position($1::text[], r.id::text)
	`, reminderIDs)
	if err != nil {
		return nil, fmt.Errorf("load moved reminders: %w", err)
	}
	moved, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (MovedReminder, error) {
		var item MovedReminder
		var dueDate *time.Time
		err := row.Scan(&item.ID, &item.Title, &dueDate, &item.NextDueOdometerKm, &item.NeedsOdometer)
		item.NextDueDate = formatDate(dueDate)
		return item, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan moved reminders: %w", err)
	}
	return moved, nil
}

func formatDate(value *time.Time) *string {
	if value == nil {
		return nil
	}
	text := value.Format(time.DateOnly)
	return &text
}
