package garage

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type reminderService struct {
	pool     *pgxpool.Pool
	currency string
	location *time.Location
}

type maintenanceReminderRecord struct {
	reminder        MaintenanceReminder
	lastPerformedOn *time.Time
}

func (s reminderService) create(ctx context.Context, userID, vehicleID string, input maintenanceReminderInput) (MaintenanceReminder, error) {
	reminderID, err := insertOwnedReminder(ctx, s.pool, userID, vehicleID, input)
	if err != nil {
		return MaintenanceReminder{}, err
	}
	return s.load(ctx, userID, vehicleID, reminderID)
}

func (s reminderService) update(ctx context.Context, userID, reminderID string, input maintenanceReminderInput) (MaintenanceReminder, error) {
	vehicleID, err := updateOwnedReminder(ctx, s.pool, userID, reminderID, input)
	if err != nil {
		return MaintenanceReminder{}, err
	}
	return s.load(ctx, userID, vehicleID, reminderID)
}

func (s reminderService) load(ctx context.Context, userID, vehicleID, reminderID string) (MaintenanceReminder, error) {
	vehicle, err := loadVehicle(ctx, s.pool, userID, vehicleID, s.currency)
	if err != nil {
		return MaintenanceReminder{}, err
	}
	reminders, err := loadReminders(ctx, s.pool, vehicleID, vehicle.CurrentOdometerKm, s.location)
	if err != nil {
		return MaintenanceReminder{}, err
	}
	for _, reminder := range reminders {
		if reminder.ID == reminderID {
			return reminder, nil
		}
	}
	return MaintenanceReminder{}, echo.NewHTTPError(http.StatusNotFound, "Reminder not found")
}

func loadReminders(ctx context.Context, db querier, vehicleID string, currentOdometer *int, location *time.Location) ([]MaintenanceReminder, error) {
	records, err := selectReminders(ctx, db, vehicleID)
	if err != nil {
		return nil, err
	}
	items := make([]MaintenanceReminder, 0, len(records))
	for _, record := range records {
		item := record.reminder
		calculateDue(&item, record.lastPerformedOn, currentOdometer, location)
		items = append(items, item)
	}
	return items, nil
}

func calculateDue(item *MaintenanceReminder, lastPerformedOn *time.Time, currentOdometer *int, location *time.Location) {
	if lastPerformedOn != nil && item.LastOdometerKm != nil {
		lastDate := lastPerformedOn.Format("2006-01-02")
		item.LastPerformedOn = &lastDate
		if item.RepeatEveryMonths != nil {
			nextDate := lastPerformedOn.AddDate(0, *item.RepeatEveryMonths, 0).Format("2006-01-02")
			item.NextDueDate = &nextDate
		}
		if item.RepeatEveryKm != nil {
			nextOdometer := *item.LastOdometerKm + *item.RepeatEveryKm
			item.NextDueOdometerKm = &nextOdometer
		}
	}
	if item.NextDueOdometerKm != nil && currentOdometer != nil {
		remaining := *item.NextDueOdometerKm - *currentOdometer
		item.RemainingKm = &remaining
	}
	if !item.IsActive {
		return
	}
	today := time.Now().In(location).Format("2006-01-02")
	item.IsOverdue = item.NextDueDate != nil && *item.NextDueDate < today || item.RemainingKm != nil && *item.RemainingKm < 0
}
