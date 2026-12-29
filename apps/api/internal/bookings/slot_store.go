package bookings

import (
	"context"
	"fmt"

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

func loadServiceDuration(ctx context.Context, db dbQuerier, pointID, serviceID string) (int, error) {
	var minutes int
	err := db.QueryRow(ctx, `
		SELECT duration_minutes FROM services
		WHERE id = $1::uuid AND auto_service_point_id = $2::uuid AND is_active
	`, serviceID, pointID).Scan(&minutes)
	return minutes, err
}
