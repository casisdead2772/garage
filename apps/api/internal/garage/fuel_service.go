package garage

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type fuelService struct {
	pool     *pgxpool.Pool
	currency string
	location *time.Location
}

func (s fuelService) create(ctx context.Context, userID, vehicleID string, input fuelEntryInput) (FuelEntry, error) {
	var entryID string
	err := withTx(ctx, s.pool, "fuel entry creation", func(tx pgx.Tx) error {
		if err := lockOwnedVehicle(ctx, tx, userID, vehicleID); err != nil {
			return err
		}
		var err error
		entryID, err = insertFuelEntry(ctx, tx, vehicleID, input, s.currency)
		if err != nil {
			return err
		}
		return raiseVehicleOdometer(ctx, tx, vehicleID, input.OdometerKm)
	})
	if err != nil {
		return FuelEntry{}, err
	}
	return loadFuelEntry(ctx, s.pool, userID, entryID, s.currency)
}

func (s fuelService) update(ctx context.Context, userID, entryID string, input fuelEntryInput) (FuelEntry, error) {
	err := withTx(ctx, s.pool, "fuel entry update", func(tx pgx.Tx) error {
		vehicleID, err := lockFuelEntryForUpdate(ctx, tx, userID, entryID)
		if err != nil {
			return err
		}
		if err := updateFuelEntry(ctx, tx, entryID, input); err != nil {
			return err
		}
		return raiseVehicleOdometer(ctx, tx, vehicleID, input.OdometerKm)
	})
	if err != nil {
		return FuelEntry{}, err
	}
	return loadFuelEntry(ctx, s.pool, userID, entryID, s.currency)
}

func loadFuelEntry(ctx context.Context, db querier, userID, entryID, currency string) (FuelEntry, error) {
	vehicleID, err := findFuelEntryVehicleID(ctx, db, userID, entryID)
	if err != nil {
		return FuelEntry{}, err
	}
	entries, _, err := loadFuelData(ctx, db, vehicleID, currency)
	if err != nil {
		return FuelEntry{}, err
	}
	for _, entry := range entries {
		if entry.ID == entryID {
			files, err := loadFiles(ctx, db, vehicleID)
			if err != nil {
				return FuelEntry{}, err
			}
			entry.Files = files.of(entry.ID)
			return entry, nil
		}
	}
	return FuelEntry{}, echo.NewHTTPError(http.StatusNotFound, "Fuel entry not found")
}

func loadFuelData(ctx context.Context, db querier, vehicleID, currency string) ([]FuelEntry, FuelStats, error) {
	entries, err := listFuelEntries(ctx, db, vehicleID)
	if err != nil {
		return nil, FuelStats{}, err
	}
	entries, stats := calculateFuelStats(entries, currency)
	return entries, stats, nil
}
