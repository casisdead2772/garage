package garage

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

const vehicleSelect = `
	SELECT v.id::text, v.make, v.model, v.model_year, v.license_plate,
		v.current_odometer_km, v.notes,
		(
			(SELECT count(*) FROM garage_maintenance_entries e WHERE e.vehicle_id = v.id) +
			(SELECT count(*) FROM garage_fuel_entries f WHERE f.vehicle_id = v.id)
		)::int,
		(
			COALESCE((SELECT sum(e.cost_minor) FROM garage_maintenance_entries e WHERE e.vehicle_id = v.id), 0) +
			COALESCE((SELECT sum(f.cost_minor) FROM garage_fuel_entries f WHERE f.vehicle_id = v.id), 0)
		)::bigint,
		v.created_at, v.updated_at
	FROM garage_vehicles v
`

func listVehicles(ctx context.Context, db querier, userID, currency string) ([]Vehicle, error) {
	rows, err := db.Query(ctx, vehicleSelect+`
		WHERE v.user_id = $1::uuid
		GROUP BY v.id
		ORDER BY v.created_at, v.id
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list garage vehicles: %w", err)
	}
	defer rows.Close()

	items := make([]Vehicle, 0)
	for rows.Next() {
		vehicle, err := scanVehicle(rows, currency)
		if err != nil {
			return nil, fmt.Errorf("scan garage vehicle: %w", err)
		}
		items = append(items, vehicle)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate garage vehicles: %w", err)
	}
	return items, nil
}

func insertVehicle(ctx context.Context, db querier, userID string, input vehicleInput) (string, error) {
	var id string
	if err := db.QueryRow(ctx, `
		INSERT INTO garage_vehicles (user_id, make, model, model_year, license_plate, current_odometer_km, notes)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
		RETURNING id::text
	`, userID, input.Make, input.Model, input.ModelYear, input.LicensePlate, input.CurrentOdometerKm, input.Notes).Scan(&id); err != nil {
		return "", fmt.Errorf("create garage vehicle: %w", err)
	}
	return id, nil
}

func updateVehicle(ctx context.Context, db querier, userID, vehicleID string, input vehicleInput) (string, error) {
	var id string
	err := db.QueryRow(ctx, `
		UPDATE garage_vehicles
		SET make = $3, model = $4, model_year = $5, license_plate = $6,
			current_odometer_km = $7, notes = $8, updated_at = now()
		WHERE id = $1::uuid AND user_id = $2::uuid
		RETURNING id::text
	`, vehicleID, userID, input.Make, input.Model, input.ModelYear, input.LicensePlate, input.CurrentOdometerKm, input.Notes).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", echo.NewHTTPError(http.StatusNotFound, "Vehicle not found")
	}
	if err != nil {
		return "", fmt.Errorf("update garage vehicle: %w", err)
	}
	return id, nil
}

func loadVehicle(ctx context.Context, db querier, userID, vehicleID, currency string) (Vehicle, error) {
	vehicle, err := scanVehicle(db.QueryRow(ctx, vehicleSelect+`
		WHERE v.user_id = $1::uuid AND v.id = $2::uuid
		GROUP BY v.id
	`, userID, vehicleID), currency)
	if errors.Is(err, pgx.ErrNoRows) {
		return Vehicle{}, echo.NewHTTPError(http.StatusNotFound, "Vehicle not found")
	}
	if err != nil {
		return Vehicle{}, fmt.Errorf("load garage vehicle: %w", err)
	}
	vehicle.Currency = currency
	return vehicle, nil
}

func scanVehicle(row pgx.Row, currency string) (Vehicle, error) {
	var vehicle Vehicle
	err := row.Scan(
		&vehicle.ID, &vehicle.Make, &vehicle.Model, &vehicle.ModelYear, &vehicle.LicensePlate,
		&vehicle.CurrentOdometerKm, &vehicle.Notes, &vehicle.EntriesCount, &vehicle.TotalCostMinor,
		&vehicle.CreatedAt, &vehicle.UpdatedAt,
	)
	vehicle.Currency = currency
	return vehicle, err
}

func lockOwnedVehicle(ctx context.Context, db querier, userID, vehicleID string) error {
	var id string
	err := db.QueryRow(ctx, `
		SELECT id::text FROM garage_vehicles
		WHERE id = $1::uuid AND user_id = $2::uuid FOR UPDATE
	`, vehicleID, userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, "Vehicle not found")
	}
	if err != nil {
		return fmt.Errorf("lock garage vehicle: %w", err)
	}
	return nil
}

func raiseVehicleOdometer(ctx context.Context, tx pgx.Tx, vehicleID string, odometer int) error {
	if _, err := tx.Exec(ctx, `
		UPDATE garage_vehicles
		SET current_odometer_km = GREATEST(COALESCE(current_odometer_km, 0), $2), updated_at = now()
		WHERE id = $1::uuid
	`, vehicleID, odometer); err != nil {
		return fmt.Errorf("update vehicle odometer: %w", err)
	}
	return nil
}
