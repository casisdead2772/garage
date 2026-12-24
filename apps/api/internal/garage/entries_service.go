package garage

import (
	"context"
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
	var entryID string
	err := withTx(ctx, s.pool, "maintenance entry creation", func(tx pgx.Tx) error {
		if err := lockOwnedVehicle(ctx, tx, userID, vehicleID); err != nil {
			return err
		}
		reminderID, err := syncReminder(ctx, tx, vehicleID, input)
		if err != nil {
			return err
		}
		entryID, err = insertEntry(ctx, tx, vehicleID, reminderID, input, s.currency)
		if err != nil {
			return err
		}
		return raiseVehicleOdometer(ctx, tx, vehicleID, input.OdometerKm)
	})
	if err != nil {
		return MaintenanceEntry{}, err
	}
	return loadEntry(ctx, s.pool, userID, entryID)
}

func (s entryService) update(ctx context.Context, userID, entryID string, input maintenanceEntryInput) (MaintenanceEntry, error) {
	err := withTx(ctx, s.pool, "maintenance entry update", func(tx pgx.Tx) error {
		vehicleID, err := lockEntryForUpdate(ctx, tx, userID, entryID)
		if err != nil {
			return err
		}
		reminderID, err := syncReminder(ctx, tx, vehicleID, input)
		if err != nil {
			return err
		}
		if err := updateEntry(ctx, tx, entryID, reminderID, input); err != nil {
			return err
		}
		return raiseVehicleOdometer(ctx, tx, vehicleID, input.OdometerKm)
	})
	if err != nil {
		return MaintenanceEntry{}, err
	}
	return loadEntry(ctx, s.pool, userID, entryID)
}

func syncReminder(ctx context.Context, tx pgx.Tx, vehicleID string, input maintenanceEntryInput) (*string, error) {
	reminderID := input.ReminderID
	if reminderID != nil {
		id, err := lockReminderForUpdate(ctx, tx, *reminderID, vehicleID)
		if err != nil {
			return nil, err
		}
		if input.RepeatEveryKm != nil || input.RepeatEveryMonths != nil {
			if err := updateReminderRecurrence(ctx, tx, id, input.RepeatEveryKm, input.RepeatEveryMonths); err != nil {
				return nil, err
			}
		}
		return reminderID, nil
	}
	if input.RepeatEveryKm == nil && input.RepeatEveryMonths == nil {
		return nil, nil
	}
	id, err := insertReminder(ctx, tx, vehicleID, input)
	if err != nil {
		return nil, err
	}
	return &id, nil
}
