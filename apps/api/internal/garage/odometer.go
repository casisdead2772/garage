package garage

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

const (
	minEstimateDays   = 14
	maxEstimateDays   = 365
	maxDailyKm        = 1500
	estimateRoundedTo = 10
)

// OdometerEstimate is a guess from the average, never a known mileage.
type OdometerEstimate struct {
	OdometerKm int `json:"odometer_km"`
	DailyKm    int `json:"daily_km"`
	// BasedOnDays is the length of the history behind the average.
	BasedOnDays int `json:"based_on_days"`
}

type odometerReading struct {
	on time.Time
	km int
}

type odometerInput struct {
	OdometerKm int `json:"odometer_km"`
	// AllowDecrease confirms that a mileage lower than the known one is not a mistake.
	AllowDecrease bool `json:"allow_decrease"`
}

func (h *Handler) UpdateOdometer(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle id")
	}
	var input odometerInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if !validOdometer(input.OdometerKm) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid odometer")
	}
	principal := auth.PrincipalFromContext(c)
	vehicle, err := h.vehicles.updateOdometer(c.Request().Context(), principal.UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, vehicle)
}

func (s vehicleService) updateOdometer(ctx context.Context, userID, vehicleID string, input odometerInput) (Vehicle, error) {
	err := withTx(ctx, s.pool, "odometer update", func(tx pgx.Tx) error {
		if err := lockOwnedVehicle(ctx, tx, userID, vehicleID); err != nil {
			return err
		}
		var current *int
		if err := tx.QueryRow(ctx, `SELECT current_odometer_km FROM garage_vehicles WHERE id = $1::uuid`, vehicleID).Scan(&current); err != nil {
			return fmt.Errorf("load vehicle odometer: %w", err)
		}
		if current != nil && input.OdometerKm < *current && !input.AllowDecrease {
			return echo.NewHTTPError(http.StatusConflict, "The new mileage is lower than the current one")
		}
		if _, err := tx.Exec(ctx, `
			UPDATE garage_vehicles SET current_odometer_km = $2, updated_at = now() WHERE id = $1::uuid
		`, vehicleID, input.OdometerKm); err != nil {
			return fmt.Errorf("update vehicle odometer: %w", err)
		}
		// The same mileage is recorded too: it says that the car has not moved.
		return insertOdometerReading(ctx, tx, vehicleID, calendarDay(time.Now().In(s.location)), input.OdometerKm)
	})
	if err != nil {
		return Vehicle{}, err
	}
	return loadVehicle(ctx, s.pool, userID, vehicleID, s.currency)
}

func insertOdometerReading(ctx context.Context, tx pgx.Tx, vehicleID string, on time.Time, km int) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO garage_odometer_readings (vehicle_id, recorded_on, odometer_km) VALUES ($1::uuid, $2::date, $3)
	`, vehicleID, on, km); err != nil {
		return fmt.Errorf("record odometer: %w", err)
	}
	return nil
}

// loadOdometerReadings returns the highest reading of each day from every
// source. Values above the current mileage are mistakes corrected since then.
func loadOdometerReadings(ctx context.Context, db querier, vehicleID string) ([]odometerReading, error) {
	rows, err := db.Query(ctx, `
		SELECT day, max(km) FROM (
			SELECT recorded_on AS day, odometer_km AS km FROM garage_odometer_readings WHERE vehicle_id = $1::uuid
			UNION ALL
			SELECT performed_on, odometer_km FROM garage_maintenance_entries
			WHERE vehicle_id = $1::uuid AND deleted_at IS NULL AND odometer_km IS NOT NULL
			UNION ALL
			SELECT fueled_on, odometer_km FROM garage_fuel_entries WHERE vehicle_id = $1::uuid AND deleted_at IS NULL
		) readings
		WHERE km <= (SELECT COALESCE(current_odometer_km, 2000000) FROM garage_vehicles WHERE id = $1::uuid)
		GROUP BY day ORDER BY day
	`, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("list odometer readings: %w", err)
	}
	readings, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (odometerReading, error) {
		var reading odometerReading
		err := row.Scan(&reading.on, &reading.km)
		return reading, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan odometer readings: %w", err)
	}
	return readings, nil
}

// believableReadings drops values that contradict later ones: the mileage only grows.
func believableReadings(readings []odometerReading, today time.Time) []odometerReading {
	limit := math.MaxInt
	kept := make([]odometerReading, 0, len(readings))
	for _, reading := range slices.Backward(readings) {
		if reading.on.After(today) || reading.km > limit {
			continue
		}
		limit = reading.km
		kept = append(kept, reading)
	}
	slices.Reverse(kept)
	return kept
}

// estimateOdometer continues the average of the last year up to today. It
// returns nil when the history is too short or the mileage was just updated.
func estimateOdometer(readings []odometerReading, current *int, today time.Time) *OdometerEstimate {
	if len(readings) < 2 || current == nil {
		return nil
	}
	last := readings[len(readings)-1]
	if last.km != *current {
		return nil
	}
	yearBefore := last.on.AddDate(0, 0, -maxEstimateDays)
	first := readings[slices.IndexFunc(readings, func(reading odometerReading) bool { return !reading.on.Before(yearBefore) })]
	days := daysBetween(first.on, last.on)
	passed := daysBetween(last.on, today)
	if days < minEstimateDays || passed < 1 || passed > maxEstimateDays {
		return nil
	}
	daily := float64(last.km-first.km) / float64(days)
	added := int(math.Round(daily*float64(passed)/estimateRoundedTo)) * estimateRoundedTo
	if daily > maxDailyKm || added < estimateRoundedTo {
		return nil
	}
	return &OdometerEstimate{OdometerKm: last.km + added, DailyKm: int(math.Round(daily)), BasedOnDays: days}
}

// calendarDay drops the time and zone, as dates come from the database.
func calendarDay(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func daysBetween(from, to time.Time) int {
	return int(to.Sub(from).Hours() / 24)
}
