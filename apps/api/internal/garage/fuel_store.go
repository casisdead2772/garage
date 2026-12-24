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

func insertFuelEntry(ctx context.Context, db querier, vehicleID string, input fuelEntryInput, currency string) (string, error) {
	var entryID string
	if err := db.QueryRow(ctx, `
		INSERT INTO garage_fuel_entries (
			vehicle_id, fueled_on, odometer_km, liters, cost_minor, currency, full_tank, station, notes, missed_previous
		) VALUES ($1::uuid, $2::date, $3, $4, $5, $6, $7, $8, $9, COALESCE($10, false))
		RETURNING id::text
	`, vehicleID, input.FueledOn, input.OdometerKm, input.Liters, input.CostMinor, currency, input.FullTank, input.Station, input.Notes, input.MissedPrevious).Scan(&entryID); err != nil {
		return "", fmt.Errorf("create fuel entry: %w", err)
	}
	return entryID, nil
}

func lockFuelEntryForUpdate(ctx context.Context, db querier, userID, entryID string) (string, error) {
	var vehicleID string
	err := db.QueryRow(ctx, `
		SELECT f.vehicle_id::text
		FROM garage_fuel_entries f
		JOIN garage_vehicles v ON v.id = f.vehicle_id
		WHERE f.id = $1::uuid AND v.user_id = $2::uuid
			AND f.deleted_at IS NULL AND v.deleted_at IS NULL
		FOR UPDATE OF f, v
	`, entryID, userID).Scan(&vehicleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", echo.NewHTTPError(http.StatusNotFound, "Fuel entry not found")
	}
	if err != nil {
		return "", fmt.Errorf("lock fuel entry: %w", err)
	}
	return vehicleID, nil
}

func updateFuelEntry(ctx context.Context, tx pgx.Tx, entryID string, input fuelEntryInput) error {
	if _, err := tx.Exec(ctx, `
		UPDATE garage_fuel_entries
		SET fueled_on = $2::date, odometer_km = $3, liters = $4, cost_minor = $5,
			full_tank = $6, station = $7, notes = $8,
			missed_previous = COALESCE($9, missed_previous), updated_at = now()
		WHERE id = $1::uuid
	`, entryID, input.FueledOn, input.OdometerKm, input.Liters, input.CostMinor, input.FullTank, input.Station, input.Notes, input.MissedPrevious); err != nil {
		return fmt.Errorf("update fuel entry: %w", err)
	}
	return nil
}

func findFuelEntryVehicleID(ctx context.Context, db querier, userID, entryID string) (string, error) {
	var vehicleID string
	err := db.QueryRow(ctx, `
		SELECT f.vehicle_id::text
		FROM garage_fuel_entries f
		JOIN garage_vehicles v ON v.id = f.vehicle_id
		WHERE f.id = $1::uuid AND v.user_id = $2::uuid
			AND f.deleted_at IS NULL AND v.deleted_at IS NULL
	`, entryID, userID).Scan(&vehicleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", echo.NewHTTPError(http.StatusNotFound, "Fuel entry not found")
	}
	if err != nil {
		return "", fmt.Errorf("load fuel entry ownership: %w", err)
	}
	return vehicleID, nil
}

func listFuelEntries(ctx context.Context, db querier, vehicleID string) ([]FuelEntry, error) {
	rows, err := db.Query(ctx, `
		SELECT id::text, vehicle_id::text, fueled_on, odometer_km, liters,
			cost_minor, COALESCE(currency, ''), full_tank, station, notes, created_at, updated_at, missed_previous
		FROM garage_fuel_entries
		WHERE vehicle_id = $1::uuid AND deleted_at IS NULL
		ORDER BY fueled_on, odometer_km, created_at, id
	`, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("list fuel entries: %w", err)
	}
	defer rows.Close()

	entries := make([]FuelEntry, 0)
	for rows.Next() {
		var entry FuelEntry
		var fueledOn time.Time
		if err := rows.Scan(&entry.ID, &entry.VehicleID, &fueledOn, &entry.OdometerKm, &entry.Liters,
			&entry.CostMinor, &entry.Currency, &entry.FullTank, &entry.Station, &entry.Notes, &entry.CreatedAt, &entry.UpdatedAt, &entry.MissedPrevious); err != nil {
			return nil, fmt.Errorf("scan fuel entry: %w", err)
		}
		entry.Files = []StoredFile{}
		entry.FueledOn = fueledOn.Format("2006-01-02")
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate fuel entries: %w", err)
	}
	return entries, nil
}
