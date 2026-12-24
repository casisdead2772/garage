package bookings

import (
	"context"
	"fmt"

	"pasat/apps/api/internal/openinghours"
)

func loadLocalBookingScheduleResource(ctx context.Context, db dbQuerier, pointID string) (string, error) {
	var resourceID string
	err := db.QueryRow(ctx, `
		SELECT id::text FROM booking_resources
		WHERE auto_service_point_id = $1::uuid AND name = $2 AND is_active
	`, pointID, mainLocalBookingResourceName).Scan(&resourceID)
	return resourceID, err
}

func deleteReplacedFreeLocalBookingSlots(ctx context.Context, db dbQuerier, resourceID string) error {
	// Past, blocked, occupied and booking-referenced slots are deliberately
	// retained even when they no longer fit the new weekly schedule.
	if _, err := db.Exec(ctx, `
		DELETE FROM slots s
		WHERE s.booking_resource_id = $1::uuid
			AND s.starts_at > now()
			AND NOT s.is_blocked
			AND NOT EXISTS (
				SELECT 1 FROM booking_resource_intervals occupied
				WHERE occupied.booking_resource_id = s.booking_resource_id
					AND occupied.time_range && s.time_range
			)
			AND NOT EXISTS (SELECT 1 FROM bookings b WHERE b.slot_id = s.id)
	`, resourceID); err != nil {
		return fmt.Errorf("delete replaced free local booking slots: %w", err)
	}
	return nil
}

func deleteLocalBookingWeeklySchedules(ctx context.Context, db dbQuerier, resourceID string) error {
	if _, err := db.Exec(ctx, `DELETE FROM schedules WHERE booking_resource_id = $1::uuid`, resourceID); err != nil {
		return fmt.Errorf("replace local booking weekly schedules: %w", err)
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
			booking_resource_id, time_zone, slot_duration_minutes, is_custom, updated_at
		) VALUES ($1::uuid, $2, $3, true, now())
		ON CONFLICT (booking_resource_id) DO UPDATE
		SET time_zone = EXCLUDED.time_zone,
			slot_duration_minutes = EXCLUDED.slot_duration_minutes,
			is_custom = true,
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

func loadLocalBookingSchedule(ctx context.Context, db dbQuerier, pointID string) (LocalBookingSchedule, error) {
	var response LocalBookingSchedule
	if err := db.QueryRow(ctx, `
		SELECT r.id::text, r.name, settings.time_zone, settings.slot_duration_minutes
		FROM booking_resources r
		JOIN local_booking_schedule_settings settings ON settings.booking_resource_id = r.id
		WHERE r.auto_service_point_id = $1::uuid AND r.name = $2 AND r.is_active
	`, pointID, mainLocalBookingResourceName).Scan(
		&response.BookingResourceID, &response.ResourceName,
		&response.TimeZone, &response.SlotDurationMinutes,
	); err != nil {
		return LocalBookingSchedule{}, err
	}

	response.Rules = make([]openinghours.Rule, 7)
	for weekday := range 7 {
		response.Rules[weekday] = openinghours.Rule{Weekday: weekday, IsClosed: true}
	}
	rows, err := db.Query(ctx, `
		SELECT weekday, to_char(min(opens_at), 'HH24:MI'),
			to_char(CASE WHEN bool_or(closes_at = time '00:00')
				THEN time '00:00' ELSE max(closes_at) END, 'HH24:MI')
		FROM schedules
		WHERE booking_resource_id = $1::uuid
		GROUP BY weekday
		ORDER BY weekday
	`, response.BookingResourceID)
	if err != nil {
		return LocalBookingSchedule{}, fmt.Errorf("list local booking schedule rules: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var weekday int
		var opensAt, closesAt string
		if err := rows.Scan(&weekday, &opensAt, &closesAt); err != nil {
			return LocalBookingSchedule{}, fmt.Errorf("scan local booking schedule rule: %w", err)
		}
		response.Rules[weekday] = openinghours.Rule{
			Weekday: weekday, OpensAt: &opensAt, ClosesAt: &closesAt,
		}
	}
	if err := rows.Err(); err != nil {
		return LocalBookingSchedule{}, fmt.Errorf("iterate local booking schedule rules: %w", err)
	}
	return response, nil
}
