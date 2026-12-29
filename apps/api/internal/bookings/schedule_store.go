package bookings

import (
	"context"
	"fmt"

	"pasat/apps/api/internal/openinghours"
)

// enableOnlineBooking switches booking on for a service that saves its booking
// hours for the first time, unless the mode was chosen by hand.
func enableOnlineBooking(ctx context.Context, db dbQuerier, pointID string) error {
	if _, err := db.Exec(ctx, `
		UPDATE auto_service_points
		SET booking_mode = 'both', updated_at = now()
		WHERE id = $1::uuid AND booking_mode = 'none' AND NOT ($2 = ANY(quality_flags))
	`, pointID, ManualModeFlag); err != nil {
		return fmt.Errorf("enable online booking: %w", err)
	}
	return nil
}

func setTimeBooking(ctx context.Context, db dbQuerier, pointID string, enabled bool) error {
	if _, err := db.Exec(ctx, `
		UPDATE auto_service_points SET time_booking_enabled = $2, updated_at = now()
		WHERE id = $1::uuid AND time_booking_enabled <> $2
	`, pointID, enabled); err != nil {
		return fmt.Errorf("switch booking by time: %w", err)
	}
	return nil
}

// deleteBookingHours closes one resource of the service.
func deleteBookingHours(ctx context.Context, db dbQuerier, pointID, resourceID string) error {
	if _, err := db.Exec(ctx, `
		DELETE FROM schedules hours USING booking_resources r
		WHERE r.id = hours.booking_resource_id AND r.auto_service_point_id = $1::uuid
			AND r.id = $2::uuid
	`, pointID, resourceID); err != nil {
		return fmt.Errorf("delete booking hours: %w", err)
	}
	return nil
}

func insertLocalBookingWeeklySchedule(ctx context.Context, db dbQuerier, resourceID string, rule openinghours.Rule, timeZone string, slotDurationMinutes int) error {
	if _, err := db.Exec(ctx, `
		INSERT INTO schedules (
			booking_resource_id, weekday, opens_at, closes_at, time_zone,
			slot_duration_minutes, valid_from
		) VALUES ($1::uuid, $2, $3::time, $4::time, $5, $6, (now() AT TIME ZONE $5)::date)
	`, resourceID, rule.Weekday, *rule.OpensAt, *rule.ClosesAt, timeZone, slotDurationMinutes); err != nil {
		return err
	}
	return nil
}

func saveLocalBookingScheduleSettings(ctx context.Context, db dbQuerier, resourceID, timeZone string, slotDurationMinutes int) error {
	if _, err := db.Exec(ctx, `
		INSERT INTO local_booking_schedule_settings (
			booking_resource_id, time_zone, slot_duration_minutes, updated_at
		) VALUES ($1::uuid, $2, $3, now())
		ON CONFLICT (booking_resource_id) DO UPDATE
		SET time_zone = EXCLUDED.time_zone,
			slot_duration_minutes = EXCLUDED.slot_duration_minutes,
			updated_at = now()
	`, resourceID, timeZone, slotDurationMinutes); err != nil {
		return err
	}
	return nil
}

func touchLocalBookingScheduleResource(ctx context.Context, db dbQuerier, resourceID string) error {
	if _, err := db.Exec(ctx, `
		UPDATE booking_resources SET updated_at = now() WHERE id = $1::uuid
	`, resourceID); err != nil {
		return fmt.Errorf("touch local booking schedule resource: %w", err)
	}
	return nil
}
