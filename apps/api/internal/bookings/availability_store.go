package bookings

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"pasat/apps/api/internal/onlinebooking"
)

// resourceIndex finds a loaded resource by its ID.
type resourceIndex map[string]*bookingResource

func (index resourceIndex) ids() []string {
	ids := make([]string, 0, len(index))
	for id := range index {
		ids = append(ids, id)
	}
	return ids
}

// loadAvailability reads the timetables of active services with a fixed number
// of queries. A missing or inactive service is absent from the result.
func loadAvailability(ctx context.Context, db dbQuerier, pointIDs []string) (map[string]*pointAvailability, error) {
	points := make(map[string]*pointAvailability, len(pointIDs))
	resources := resourceIndex{}
	rows, err := db.Query(ctx, `
		SELECT s.id::text, s.time_zone, `+onlinebooking.Column+`,
			COALESCE(main.id::text, ''), COALESCE(main.is_active, true),
			COALESCE(settings.slot_duration_minutes, $3), COALESCE(settings.time_zone, s.time_zone),
			ARRAY(
				SELECT r.id::text FROM booking_resources r
				WHERE r.auto_service_point_id = s.id AND r.is_active AND r.name <> $2
				ORDER BY r.created_at, r.id
			),
			s.time_booking_enabled, `+onlinebooking.DayColumn+`, COALESCE(days.places, '{}')::int[],
			COALESCE(EXTRACT(EPOCH FROM days.drop_off_from)::integer / 60, 0),
			COALESCE(EXTRACT(EPOCH FROM days.drop_off_until)::integer / 60, 0)
		FROM auto_service_points s
		LEFT JOIN day_booking_settings days ON days.auto_service_point_id = s.id
		LEFT JOIN booking_resources main ON main.auto_service_point_id = s.id AND main.name = $2
		LEFT JOIN local_booking_schedule_settings settings ON settings.booking_resource_id = main.id
		WHERE s.id = ANY($1::uuid[]) AND s.is_active
	`, pointIDs, mainLocalBookingResourceName, defaultSlotMinutes)
	if err != nil {
		return nil, fmt.Errorf("load booking resources: %w", err)
	}
	var pointID, mainID string
	var mainActive bool
	var row pointAvailability
	var otherIDs []string
	var acceptsDays bool
	var days dayBooking
	if _, err := pgx.ForEachRow(rows, []any{
		&pointID, &row.timeZone, &row.onlineBooking, &mainID, &mainActive, &row.slotMinutes, &row.scheduleZone, &otherIDs,
		&row.timeEnabled, &acceptsDays, &days.places, &days.from, &days.until,
	}, func() error {
		point := row
		point.hasMain = mainActive
		if acceptsDays {
			var err error
			own := days
			if own.location, err = time.LoadLocation(point.timeZone); err != nil {
				return err
			}
			own.taken = map[string][]string{}
			point.days = &own
		}
		if mainActive {
			point.resources = append(point.resources, bookingResource{id: mainID})
		}
		for _, id := range otherIDs {
			point.resources = append(point.resources, bookingResource{id: id})
		}
		// The slice is complete, so pointers to its items stay valid.
		for index := range point.resources {
			if resource := &point.resources[index]; resource.id != "" {
				resources[resource.id] = resource
			}
		}
		points[pointID] = &point
		return nil
	}); err != nil {
		return nil, fmt.Errorf("scan booking resources: %w", err)
	}

	if err := loadStoredWindows(ctx, db, resources); err != nil {
		return nil, err
	}
	if err := loadBusyIntervals(ctx, db, resources); err != nil {
		return nil, err
	}
	return points, loadTakenDays(ctx, db, points)
}

func loadStoredWindows(ctx context.Context, db dbQuerier, resources resourceIndex) error {
	if len(resources) == 0 {
		return nil
	}
	rows, err := db.Query(ctx, `
		SELECT booking_resource_id::text, weekday, EXTRACT(EPOCH FROM opens_at)::integer / 60,
			CASE WHEN closes_at = time '00:00' THEN 1440 ELSE EXTRACT(EPOCH FROM closes_at)::integer / 60 END,
			slot_duration_minutes, time_zone, valid_from::text, COALESCE(valid_until::text, '')
		FROM schedules
		WHERE booking_resource_id = ANY($1::uuid[])
		ORDER BY booking_resource_id, weekday, opens_at, id
	`, resources.ids())
	if err != nil {
		return fmt.Errorf("load booking schedules: %w", err)
	}
	var id, timeZone string
	var window weeklyWindow
	if _, err := pgx.ForEachRow(rows, []any{
		&id, &window.weekday, &window.opens, &window.closes, &window.slotMinutes, &timeZone, &window.validFrom, &window.validUntil,
	}, func() (err error) {
		if window.location, err = time.LoadLocation(timeZone); err != nil {
			return err
		}
		resources[id].windows = append(resources[id].windows, window)
		return nil
	}); err != nil {
		return fmt.Errorf("scan booking schedules: %w", err)
	}
	return nil
}

func loadBusyIntervals(ctx context.Context, db dbQuerier, resources resourceIndex) error {
	if len(resources) == 0 {
		return nil
	}
	rows, err := db.Query(ctx, `
		SELECT booking_resource_id::text, lower(time_range), upper(time_range), COALESCE(booking_id::text, '')
		FROM booking_resource_intervals
		WHERE booking_resource_id = ANY($1::uuid[]) AND time_range && tstzrange(now(), NULL)
	`, resources.ids())
	if err != nil {
		return fmt.Errorf("load busy booking intervals: %w", err)
	}
	var id string
	var busy busyInterval
	if _, err := pgx.ForEachRow(rows, []any{&id, &busy.start, &busy.end, &busy.bookingID}, func() error {
		resources[id].busy = append(resources[id].busy, busy)
		return nil
	}); err != nil {
		return fmt.Errorf("scan busy booking intervals: %w", err)
	}
	return nil
}
