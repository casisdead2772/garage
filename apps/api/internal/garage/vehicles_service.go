package garage

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type vehicleService struct {
	pool     *pgxpool.Pool
	currency string
	location *time.Location
}

func (s vehicleService) list(ctx context.Context, userID string) ([]Vehicle, int64, error) {
	items, err := listVehicles(ctx, s.pool, userID, s.currency)
	if err != nil {
		return nil, 0, err
	}
	var totalCost int64
	for _, vehicle := range items {
		totalCost += vehicle.TotalCostMinor
	}
	return items, totalCost, nil
}

func (s vehicleService) create(ctx context.Context, userID string, input vehicleInput) (Vehicle, error) {
	var id string
	err := withTx(ctx, s.pool, "vehicle creation", func(tx pgx.Tx) error {
		tagID, err := resolveTag(ctx, tx, makeTag, input.MakeTagID, input.Make, nil)
		if err != nil {
			return err
		}
		if id, err = insertVehicle(ctx, tx, userID, tagID, input); err != nil {
			return err
		}
		return s.recordOdometer(ctx, tx, id, nil, input.CurrentOdometerKm)
	})
	if err != nil {
		return Vehicle{}, err
	}
	return loadVehicle(ctx, s.pool, userID, id, s.currency)
}

func (s vehicleService) get(ctx context.Context, userID, vehicleID string) (VehicleDetail, error) {
	vehicle, err := loadVehicle(ctx, s.pool, userID, vehicleID, s.currency)
	if err != nil {
		return VehicleDetail{}, err
	}
	entries, err := loadEntries(ctx, s.pool, vehicle.ID)
	if err != nil {
		return VehicleDetail{}, err
	}
	reminders, err := loadReminders(ctx, s.pool, vehicle.ID, vehicle.CurrentOdometerKm, s.location)
	if err != nil {
		return VehicleDetail{}, err
	}
	fuelEntries, fuelStats, err := loadFuelData(ctx, s.pool, vehicle.ID, s.currency)
	if err != nil {
		return VehicleDetail{}, err
	}
	documents, err := loadDocuments(ctx, s.pool, vehicle.ID)
	if err != nil {
		return VehicleDetail{}, err
	}
	files, err := loadFiles(ctx, s.pool, vehicle.ID)
	if err != nil {
		return VehicleDetail{}, err
	}
	for index := range entries {
		entries[index].Files = files.of(entries[index].ID)
	}
	for index := range fuelEntries {
		fuelEntries[index].Files = files.of(fuelEntries[index].ID)
	}
	for index := range documents {
		documents[index].Files = files.of(documents[index].ID)
	}
	readings, err := loadOdometerReadings(ctx, s.pool, vehicle.ID)
	if err != nil {
		return VehicleDetail{}, err
	}
	today := calendarDay(time.Now().In(s.location))
	readings = believableReadings(readings, today)
	detail := VehicleDetail{
		Vehicle: vehicle, Entries: entries, Reminders: reminders, FuelEntries: fuelEntries, FuelStats: fuelStats,
		Documents:        documents,
		OdometerEstimate: estimateOdometer(readings, vehicle.CurrentOdometerKm, today),
		Costs:            summarizeCosts(entries, fuelEntries, readings, today, s.currency),
	}
	if len(readings) > 0 {
		detail.OdometerUpdatedOn = formatDate(&readings[len(readings)-1].on)
	}
	return detail, nil
}

func (s vehicleService) update(ctx context.Context, userID, vehicleID string, input vehicleInput) (Vehicle, error) {
	err := withTx(ctx, s.pool, "vehicle update", func(tx pgx.Tx) error {
		if err := lockOwnedVehicle(ctx, tx, userID, vehicleID); err != nil {
			return err
		}
		stored, err := loadVehicle(ctx, tx, userID, vehicleID, s.currency)
		if err != nil {
			return err
		}
		tagID, err := resolveTag(ctx, tx, makeTag, input.MakeTagID, input.Make, &taggedText{text: stored.Make, tagID: stored.MakeTagID})
		if err != nil {
			return err
		}
		if err := updateVehicle(ctx, tx, vehicleID, tagID, input); err != nil {
			return err
		}
		return s.recordOdometer(ctx, tx, vehicleID, stored.CurrentOdometerKm, input.CurrentOdometerKm)
	})
	if err != nil {
		return Vehicle{}, err
	}
	return loadVehicle(ctx, s.pool, userID, vehicleID, s.currency)
}

// recordOdometer keeps a mileage typed by the driver in the history.
func (s vehicleService) recordOdometer(ctx context.Context, tx pgx.Tx, vehicleID string, previous, current *int) error {
	if current == nil || equal(previous, current) {
		return nil
	}
	return insertOdometerReading(ctx, tx, vehicleID, calendarDay(time.Now().In(s.location)), *current)
}
