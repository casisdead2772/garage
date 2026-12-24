package bookings

import (
	"context"
	"fmt"
)

const mainLocalBookingResourceName = "Основной пост"

func lockLocalBookingPoint(ctx context.Context, db dbQuerier, pointID string) (string, error) {
	var timeZone string
	err := db.QueryRow(ctx, `
		SELECT time_zone FROM auto_service_points
		WHERE id = $1::uuid AND is_active
		FOR UPDATE
	`, pointID).Scan(&timeZone)
	return timeZone, err
}

func enableLocalBookingModes(ctx context.Context, db dbQuerier, pointID string) error {
	if _, err := db.Exec(ctx, `
		UPDATE auto_service_points
		SET booking_mode = 'both', updated_at = now()
		WHERE id = $1::uuid AND booking_mode <> 'both'
	`, pointID); err != nil {
		return fmt.Errorf("enable local booking modes: %w", err)
	}
	return nil
}

func ensureLocalBookingService(ctx context.Context, db dbQuerier, pointID, currency string) error {
	if _, err := db.Exec(ctx, `
		INSERT INTO services (
			auto_service_point_id, work_tag_id, name, description, duration_minutes, currency
		) VALUES (
			$1::uuid,
			(SELECT id FROM tags WHERE kind = 'specialization' AND slug = 'general-maintenance'),
			'Обслуживание автомобиля',
			'Базовое обслуживание автомобиля. Объём работ и стоимость согласуются с сервисом.',
			60,
			$2
		)
		ON CONFLICT (auto_service_point_id, name) DO NOTHING
	`, pointID, currency); err != nil {
		return fmt.Errorf("ensure local booking service: %w", err)
	}
	return nil
}

func ensureLocalBookingResource(ctx context.Context, db dbQuerier, pointID string) error {
	if _, err := db.Exec(ctx, `
		INSERT INTO booking_resources (auto_service_point_id, name, kind)
		VALUES ($1::uuid, $2, 'post')
		ON CONFLICT (auto_service_point_id, name) DO NOTHING
	`, pointID, mainLocalBookingResourceName); err != nil {
		return fmt.Errorf("ensure local booking resource: %w", err)
	}
	return nil
}

func loadMainLocalBookingResource(ctx context.Context, db dbQuerier, pointID string) (string, error) {
	var resourceID string
	err := db.QueryRow(ctx, `
		SELECT id::text FROM booking_resources
		WHERE auto_service_point_id = $1::uuid AND name = $2 AND is_active
	`, pointID, mainLocalBookingResourceName).Scan(&resourceID)
	return resourceID, err
}

func ensureLocalBookingScheduleSettings(ctx context.Context, db dbQuerier, resourceID string) error {
	// Existing non-empty schedules are custom unless migration 000012 already
	// classified them. They are never completed with fallback weekdays here.
	if _, err := db.Exec(ctx, `
		INSERT INTO local_booking_schedule_settings (
			booking_resource_id, time_zone, slot_duration_minutes, is_custom
		)
		SELECT r.id,
			COALESCE((
				SELECT s.time_zone FROM schedules s
				WHERE s.booking_resource_id = r.id
				ORDER BY s.weekday, s.valid_from, s.id LIMIT 1
			), p.time_zone),
			COALESCE((
				SELECT s.slot_duration_minutes FROM schedules s
				WHERE s.booking_resource_id = r.id
				ORDER BY s.weekday, s.valid_from, s.id LIMIT 1
			), 60),
			EXISTS (SELECT 1 FROM schedules s WHERE s.booking_resource_id = r.id)
		FROM booking_resources r
		JOIN auto_service_points p ON p.id = r.auto_service_point_id
		WHERE r.id = $1::uuid
		ON CONFLICT (booking_resource_id) DO NOTHING
	`, resourceID); err != nil {
		return fmt.Errorf("ensure local booking schedule settings: %w", err)
	}
	return nil
}

func initializeStructuredLocalBookingSchedule(ctx context.Context, db dbQuerier, resourceID string) error {
	// Collapse each structured weekday to its earliest opening and latest
	// closing. Full-day rules are skipped because schedules cannot store 24:00.
	if _, err := db.Exec(ctx, `
		INSERT INTO schedules (
			booking_resource_id, weekday, opens_at, closes_at, time_zone,
			slot_duration_minutes, valid_from
		)
		SELECT r.id, h.weekday, min(h.opens_at),
			CASE WHEN bool_or(h.closes_at = time '00:00')
				THEN time '00:00' ELSE max(h.closes_at) END,
			p.time_zone, 60, (now() AT TIME ZONE p.time_zone)::date
		FROM booking_resources r
		JOIN auto_service_points p ON p.id = r.auto_service_point_id
		JOIN local_booking_schedule_settings settings
			ON settings.booking_resource_id = r.id AND NOT settings.is_custom
		JOIN auto_service_point_opening_hours h ON h.point_id = p.id
		WHERE r.id = $1::uuid
			AND NOT h.is_closed
			AND NOT (h.opens_at = time '00:00' AND h.closes_at = time '00:00')
			AND NOT EXISTS (SELECT 1 FROM schedules s WHERE s.booking_resource_id = r.id)
		GROUP BY r.id, p.time_zone, h.weekday
		HAVING NOT (
			min(h.opens_at) = time '00:00'
			AND bool_or(h.closes_at = time '00:00')
		)
	`, resourceID); err != nil {
		return fmt.Errorf("initialize structured local booking schedule: %w", err)
	}
	return nil
}

func initializeFallbackLocalBookingSchedule(ctx context.Context, db dbQuerier, resourceID string) error {
	// Never parse raw opening_hours. Fallback applies only when no structured
	// rules exist and no administrator schedule has been saved.
	if _, err := db.Exec(ctx, `
		INSERT INTO schedules (
			booking_resource_id, weekday, opens_at, closes_at, time_zone,
			slot_duration_minutes, valid_from
		)
		SELECT r.id, weekdays.weekday, time '09:00', time '18:00',
			p.time_zone, 60, (now() AT TIME ZONE p.time_zone)::date
		FROM booking_resources r
		JOIN auto_service_points p ON p.id = r.auto_service_point_id
		JOIN local_booking_schedule_settings settings
			ON settings.booking_resource_id = r.id AND NOT settings.is_custom
		CROSS JOIN generate_series(0, 4) AS weekdays(weekday)
		WHERE r.id = $1::uuid
			AND NOT EXISTS (SELECT 1 FROM schedules s WHERE s.booking_resource_id = r.id)
			AND NOT EXISTS (
				SELECT 1 FROM auto_service_point_opening_hours h WHERE h.point_id = p.id
			)
	`, resourceID); err != nil {
		return fmt.Errorf("initialize fallback local booking schedule: %w", err)
	}
	return nil
}

// replenishLocalBookingSlots is shared by lazy initialization, GET slots and
// schedule replacement. It is additive: administrator changes, blocked slots,
// occupied intervals and other existing rows are never removed or reset.
func replenishLocalBookingSlots(ctx context.Context, db dbQuerier, resourceID string) error {
	if _, err := db.Exec(ctx, `
		INSERT INTO slots (booking_resource_id, time_range)
		SELECT r.id, tstzrange(
			generated.starts_at,
			generated.starts_at + make_interval(mins => s.slot_duration_minutes),
			'[)'
		)
		FROM schedules s
		JOIN booking_resources r ON r.id = s.booking_resource_id
		CROSS JOIN LATERAL generate_series(
			(now() AT TIME ZONE s.time_zone)::date,
			(now() AT TIME ZONE s.time_zone)::date + 13,
			interval '1 day'
		) AS days(day)
		CROSS JOIN LATERAL generate_series(
			(days.day + s.opens_at) AT TIME ZONE s.time_zone,
			(days.day + s.closes_at
				+ CASE WHEN s.closes_at = time '00:00' THEN interval '1 day' ELSE interval '0' END
				- make_interval(mins => s.slot_duration_minutes)) AT TIME ZONE s.time_zone,
			make_interval(mins => s.slot_duration_minutes)
		) AS generated(starts_at)
		WHERE r.id = $1::uuid
			AND s.weekday = (EXTRACT(ISODOW FROM days.day)::smallint - 1)
			AND s.valid_from <= days.day
			AND (s.valid_until IS NULL OR s.valid_until >= days.day)
		ON CONFLICT (booking_resource_id, starts_at) DO NOTHING
	`, resourceID); err != nil {
		return fmt.Errorf("replenish local booking slots: %w", err)
	}
	return nil
}
