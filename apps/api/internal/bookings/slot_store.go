package bookings

import (
	"context"
	"fmt"
	"time"

	"pasat/apps/api/internal/serviceoffers"
)

func listBookingServices(ctx context.Context, db dbQuerier, pointID string) ([]Service, error) {
	rows, err := db.Query(ctx, `
		SELECT s.id::text, w.id::text, w.slug, w.name_ru, w.work_level,
			s.name, s.description, s.duration_minutes,
			s.price_kind, s.price_minor, s.price_to_minor, COALESCE(s.currency, ''), s.price_includes, s.price_conditions
		FROM services s
		LEFT JOIN tags w ON w.id = s.work_tag_id
		WHERE s.auto_service_point_id = $1::uuid AND s.is_active
		ORDER BY s.name, s.id
	`, pointID)
	if err != nil {
		return nil, fmt.Errorf("list booking services: %w", err)
	}
	defer rows.Close()
	items := make([]Service, 0)
	for rows.Next() {
		var item Service
		var workID, workSlug, workName, workLevel *string
		if err := rows.Scan(
			&item.ID, &workID, &workSlug, &workName, &workLevel,
			&item.Name, &item.Description, &item.DurationMinutes,
			&item.PriceKind, &item.PriceMinor, &item.PriceToMinor, &item.Currency,
			&item.PriceIncludes, &item.PriceConditions,
		); err != nil {
			return nil, fmt.Errorf("scan booking service: %w", err)
		}
		if workID != nil {
			item.Work = &serviceoffers.Work{ID: *workID, Slug: *workSlug, NameRU: *workName, Level: *workLevel}
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate booking services: %w", err)
	}
	return items, nil
}

func listAvailableSlots(ctx context.Context, db dbQuerier, pointID string, from time.Time, to any, limit int) ([]Slot, error) {
	rows, err := db.Query(ctx, `
		SELECT s.id::text, s.booking_resource_id::text, r.name, s.starts_at, s.ends_at
		FROM slots s
		JOIN booking_resources r ON r.id = s.booking_resource_id AND r.is_active
		JOIN auto_service_points p ON p.id = r.auto_service_point_id
			AND p.is_active AND p.booking_mode IN ('slots', 'both')
		WHERE r.auto_service_point_id = $1::uuid
			AND NOT s.is_blocked
			AND s.starts_at >= GREATEST($2::timestamptz, now())
			AND ($3::timestamptz IS NULL OR s.starts_at < $3::timestamptz)
			AND NOT EXISTS (
				SELECT 1 FROM booking_resource_intervals occupied
				WHERE occupied.booking_resource_id = s.booking_resource_id
					AND occupied.time_range && s.time_range
			)
		ORDER BY s.starts_at, s.id
		LIMIT $4
	`, pointID, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("list available booking slots: %w", err)
	}
	defer rows.Close()
	items := make([]Slot, 0)
	for rows.Next() {
		var item Slot
		if err := rows.Scan(&item.ID, &item.BookingResourceID, &item.ResourceName, &item.StartsAt, &item.EndsAt); err != nil {
			return nil, fmt.Errorf("scan available booking slot: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate available booking slots: %w", err)
	}
	return items, nil
}
