package bookings

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ManualModeFlag in quality_flags means that an administrator chose the booking
// mode, so saving a booking schedule must not switch online booking on.
const ManualModeFlag = "booking_mode_manual"

// RebuildSchedule moves the booking hours saved by a service to the new time
// zone of its card. Call it in the transaction that changed the zone.
func RebuildSchedule(ctx context.Context, tx pgx.Tx, pointID string, timeZoneChanged bool) error {
	if !timeZoneChanged {
		return nil
	}
	for _, table := range []string{"local_booking_schedule_settings", "schedules"} {
		if _, err := tx.Exec(ctx, `
			UPDATE `+table+` saved SET time_zone = p.time_zone, updated_at = now()
			FROM booking_resources r
			JOIN auto_service_points p ON p.id = r.auto_service_point_id
			WHERE p.id = $1::uuid AND r.name = $2 AND saved.booking_resource_id = r.id
		`, pointID, mainLocalBookingResourceName); err != nil {
			return fmt.Errorf("move %s to the new time zone: %w", table, err)
		}
	}
	return nil
}
