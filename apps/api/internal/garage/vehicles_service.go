package garage

import (
	"context"
	"time"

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
	id, err := insertVehicle(ctx, s.pool, userID, input)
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
	return VehicleDetail{Vehicle: vehicle, Entries: entries, Reminders: reminders, FuelEntries: fuelEntries, FuelStats: fuelStats}, nil
}

func (s vehicleService) update(ctx context.Context, userID, vehicleID string, input vehicleInput) (Vehicle, error) {
	id, err := updateVehicle(ctx, s.pool, userID, vehicleID, input)
	if err != nil {
		return Vehicle{}, err
	}
	return loadVehicle(ctx, s.pool, userID, id, s.currency)
}
