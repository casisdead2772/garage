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
			(SELECT count(*) FROM garage_maintenance_entries e WHERE e.vehicle_id = v.id AND e.deleted_at IS NULL) +
			(SELECT count(*) FROM garage_fuel_entries f WHERE f.vehicle_id = v.id AND f.deleted_at IS NULL)
		)::int,
		(
			COALESCE((SELECT sum(e.cost_minor) FROM garage_maintenance_entries e WHERE e.vehicle_id = v.id AND e.deleted_at IS NULL), 0) +
			COALESCE((SELECT sum(f.cost_minor) FROM garage_fuel_entries f WHERE f.vehicle_id = v.id AND f.deleted_at IS NULL), 0)
		)::bigint,
		v.created_at, v.updated_at, v.make_tag_id::text, v.vin,
		(
			(SELECT count(*) FROM garage_maintenance_reminders r JOIN ` + ReminderSchedule + ` s ON s.reminder_id = r.id
				WHERE r.vehicle_id = v.id AND r.is_active AND r.deleted_at IS NULL
					AND (s.next_due_date < current_date OR s.next_due_odometer_km < v.current_odometer_km)) +
			(SELECT count(*) FROM garage_documents doc
				WHERE doc.vehicle_id = v.id AND doc.deleted_at IS NULL AND doc.expires_on < current_date)
		)::int
	FROM garage_vehicles v
`

func listVehicles(ctx context.Context, db querier, userID, currency string) ([]Vehicle, error) {
	rows, err := db.Query(ctx, vehicleSelect+`
		WHERE v.user_id = $1::uuid AND v.deleted_at IS NULL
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

func insertVehicle(ctx context.Context, db querier, userID string, makeTagID *string, input vehicleInput) (string, error) {
	var id string
	if err := db.QueryRow(ctx, `
		INSERT INTO garage_vehicles (user_id, make, model, model_year, license_plate, current_odometer_km, notes, vin, make_tag_id)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, COALESCE($8, ''), $9::uuid)
		RETURNING id::text
	`, userID, input.Make, input.Model, input.ModelYear, input.LicensePlate, input.CurrentOdometerKm, input.Notes, input.VIN, makeTagID).Scan(&id); err != nil {
		return "", fmt.Errorf("create garage vehicle: %w", err)
	}
	return id, nil
}

func updateVehicle(ctx context.Context, tx pgx.Tx, vehicleID string, makeTagID *string, input vehicleInput) error {
	if _, err := tx.Exec(ctx, `
		UPDATE garage_vehicles
		SET make = $2, model = $3, model_year = $4, license_plate = $5, current_odometer_km = $6,
			notes = $7, vin = COALESCE($8, vin), make_tag_id = $9::uuid, updated_at = now()
		WHERE id = $1::uuid
	`, vehicleID, input.Make, input.Model, input.ModelYear, input.LicensePlate, input.CurrentOdometerKm, input.Notes, input.VIN, makeTagID); err != nil {
		return fmt.Errorf("update garage vehicle: %w", err)
	}
	return nil
}

func loadVehicle(ctx context.Context, db querier, userID, vehicleID, currency string) (Vehicle, error) {
	vehicle, err := scanVehicle(db.QueryRow(ctx, vehicleSelect+`
		WHERE v.user_id = $1::uuid AND v.id = $2::uuid AND v.deleted_at IS NULL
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
		&vehicle.CreatedAt, &vehicle.UpdatedAt, &vehicle.MakeTagID, &vehicle.VIN, &vehicle.OverdueCount,
	)
	vehicle.Currency = currency
	return vehicle, err
}

func lockOwnedVehicle(ctx context.Context, db querier, userID, vehicleID string) error {
	var id string
	err := db.QueryRow(ctx, `
		SELECT id::text FROM garage_vehicles
		WHERE id = $1::uuid AND user_id = $2::uuid AND deleted_at IS NULL FOR UPDATE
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
