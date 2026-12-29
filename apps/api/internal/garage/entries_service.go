package garage

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type entryService struct {
	pool     *pgxpool.Pool
	currency string
	location *time.Location
}

func (s entryService) create(ctx context.Context, userID, vehicleID string, input maintenanceEntryInput) (MaintenanceEntry, error) {
	return s.save(ctx, userID, vehicleID, nil, input)
}

func (s entryService) update(ctx context.Context, userID, entryID string, input maintenanceEntryInput) (MaintenanceEntry, error) {
	stored, err := loadEntry(ctx, s.pool, userID, entryID)
	if err != nil {
		return MaintenanceEntry{}, err
	}
	return s.save(ctx, userID, stored.VehicleID, &stored, input)
}

func (s entryService) save(ctx context.Context, userID, vehicleID string, stored *MaintenanceEntry, input maintenanceEntryInput) (MaintenanceEntry, error) {
	work := CompletedWork{
		UserID: userID, VehicleID: vehicleID, Title: input.Title, PerformedOn: input.PerformedOn,
		OdometerKm: input.OdometerKm, CostMinor: input.CostMinor, Currency: s.currency, Notes: input.Notes,
	}
	var entryID string
	err := withTx(ctx, s.pool, "maintenance entry", func(tx pgx.Tx) error {
		if err := lockOwnedVehicle(ctx, tx, userID, vehicleID); err != nil {
			return err
		}
		var text *taggedText
		var linked []string
		if stored != nil {
			work.EntryID = stored.ID
			text = &taggedText{text: stored.Title, tagID: stored.WorkTagID}
			linked = stored.ReminderIDs
		}
		var err error
		if work.WorkTagID, err = resolveTag(ctx, tx, workTag, input.WorkTagID, input.Title, text); err != nil {
			return err
		}
		if work.Works, err = completedReminders(ctx, tx, vehicleID, input, work.WorkTagID, stored != nil, linked); err != nil {
			return err
		}
		recorded, err := RecordWork(ctx, tx, work)
		entryID = recorded.EntryID
		return err
	})
	if err != nil {
		return MaintenanceEntry{}, err
	}
	return loadEntry(ctx, s.pool, userID, entryID)
}

// completedReminders turns the driver's choice in the form into reminders. An
// interval in the form is the driver's own and replaces the stored one.
func completedReminders(ctx context.Context, tx pgx.Tx, vehicleID string, input maintenanceEntryInput, tagID *string, exists bool, linked []string) ([]WorkItem, error) {
	hasInterval := input.RepeatEveryKm != nil || input.RepeatEveryMonths != nil
	chosen := input.ReminderID.Value
	if chosen == nil && hasInterval {
		id, err := insertReminder(ctx, tx, vehicleID, tagID, input)
		if err != nil {
			return nil, err
		}
		return []WorkItem{{ReminderID: &id}}, nil
	}
	if chosen == nil && !input.ReminderID.Set {
		if !exists {
			return []WorkItem{{WorkTagID: tagID}}, nil
		}
		return reminderItems(linked), nil
	}
	if chosen == nil {
		return nil, nil
	}
	if hasInterval {
		if err := updateReminderRecurrence(ctx, tx, *chosen, vehicleID, input.RepeatEveryKm, input.RepeatEveryMonths); err != nil {
			return nil, err
		}
	}
	// The form knows one reminder of the record; a report may have moved more.
	if slices.Contains(linked, *chosen) {
		return reminderItems(linked), nil
	}
	return reminderItems([]string{*chosen}), nil
}

func reminderItems(ids []string) []WorkItem {
	items := make([]WorkItem, 0, len(ids))
	for _, id := range ids {
		items = append(items, WorkItem{ReminderID: &id})
	}
	return items
}
