package garage

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type reminderService struct {
	pool     *pgxpool.Pool
	currency string
	location *time.Location
}

func (s reminderService) create(ctx context.Context, userID, vehicleID string, inputs []maintenanceReminderInput) ([]MaintenanceReminder, error) {
	ids := make([]string, 0, len(inputs))
	err := withTx(ctx, s.pool, "reminder creation", func(tx pgx.Tx) error {
		if err := lockOwnedVehicle(ctx, tx, userID, vehicleID); err != nil {
			return err
		}
		for _, input := range inputs {
			tagID, err := resolveTag(ctx, tx, workTag, input.WorkTagID, input.Title, nil)
			if err != nil {
				return err
			}
			id, err := insertStandaloneReminder(ctx, tx, vehicleID, tagID, input)
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.load(ctx, userID, vehicleID, ids)
}

func (s reminderService) update(ctx context.Context, userID, reminderID string, input maintenanceReminderInput) (MaintenanceReminder, error) {
	var vehicleID string
	err := withTx(ctx, s.pool, "reminder update", func(tx pgx.Tx) error {
		var err error
		vehicleID, err = updateOwnedReminder(ctx, tx, userID, reminderID, input)
		return err
	})
	if err != nil {
		return MaintenanceReminder{}, err
	}
	reminders, err := s.load(ctx, userID, vehicleID, []string{reminderID})
	if err != nil {
		return MaintenanceReminder{}, err
	}
	return reminders[0], nil
}

func (s reminderService) load(ctx context.Context, userID, vehicleID string, reminderIDs []string) ([]MaintenanceReminder, error) {
	vehicle, err := loadVehicle(ctx, s.pool, userID, vehicleID, s.currency)
	if err != nil {
		return nil, err
	}
	reminders, err := loadReminders(ctx, s.pool, vehicleID, vehicle.CurrentOdometerKm, s.location)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]MaintenanceReminder, len(reminders))
	for _, reminder := range reminders {
		byID[reminder.ID] = reminder
	}
	items := make([]MaintenanceReminder, 0, len(reminderIDs))
	for _, id := range reminderIDs {
		reminder, ok := byID[id]
		if !ok {
			return nil, echo.NewHTTPError(http.StatusNotFound, "Reminder not found")
		}
		items = append(items, reminder)
	}
	return items, nil
}

func loadReminders(ctx context.Context, db querier, vehicleID string, currentOdometer *int, location *time.Location) ([]MaintenanceReminder, error) {
	items, err := selectReminders(ctx, db, vehicleID)
	if err != nil {
		return nil, err
	}
	today := time.Now().In(location).Format(time.DateOnly)
	for index := range items {
		setDueStatus(&items[index], currentOdometer, today)
	}
	return items, nil
}

// setDueStatus compares the due values with today and the mileage: whichever comes first counts.
func setDueStatus(item *MaintenanceReminder, currentOdometer *int, today string) {
	if item.NextDueOdometerKm != nil && currentOdometer != nil {
		remaining := *item.NextDueOdometerKm - *currentOdometer
		item.RemainingKm = &remaining
	}
	if !item.IsActive {
		return
	}
	item.IsOverdue = item.NextDueDate != nil && *item.NextDueDate < today || item.RemainingKm != nil && *item.RemainingKm < 0
}
