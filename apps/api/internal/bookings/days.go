package bookings

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"pasat/apps/api/internal/onlinebooking"
	"pasat/apps/api/internal/outbox"
)

const (
	maxDayPlaces = 50
	// maxBookingDays limits how long one car can keep its place.
	maxBookingDays = 180
)

// dayBooking is what a service offers to clients who leave the car for a day.
type dayBooking struct {
	places      []int32 // per weekday, Monday first
	from, until int     // the drop-off window in local minutes
	location    *time.Location
	taken       map[string][]string // booking IDs by date
}

func (d *dayBooking) at(date time.Time, minute int) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, minute, 0, 0, d.location)
}

// freeDays lists the days on which a place is left. Today counts only until the
// drop-off window opens.
func (p pointAvailability) freeDays(now time.Time, ignoreBookingID string) []Day {
	items := make([]Day, 0)
	if p.days == nil {
		return items
	}
	today := now.In(p.days.location)
	for offset := range bookingDays {
		date := p.days.at(today, 0).AddDate(0, 0, offset)
		key := date.Format(time.DateOnly)
		taken := 0
		for _, id := range p.days.taken[key] {
			if id != ignoreBookingID {
				taken++
			}
		}
		left := int(p.days.places[(int(date.Weekday())+6)%7]) - taken
		start := p.days.at(date, p.days.from)
		if left > 0 && start.After(now) {
			items = append(items, Day{
				Date: key, StartsAt: start.UTC(), DropOffUntil: p.days.at(date, p.days.until).UTC(), PlacesLeft: left,
			})
		}
	}
	return items
}

// placeDay needs a free place only on the first day: how long the car stays is
// decided by the service.
func (p pointAvailability) placeDay(now time.Time, date string, days int, ignoreBookingID string) (placement, error) {
	if p.days == nil {
		return placement{}, conflict("The service does not take cars for a day online")
	}
	free := p.freeDays(now, ignoreBookingID)
	index := slices.IndexFunc(free, func(day Day) bool { return day.Date == date })
	if index < 0 {
		return placement{}, conflict("The requested day is no longer available")
	}
	first := free[index].StartsAt.In(p.days.location)
	return placement{
		interval:     interval{start: free[index].StartsAt, end: p.days.at(first.AddDate(0, 0, days), 0)},
		dropOffUntil: &free[index].DropOffUntil,
	}, nil
}

func (p pointAvailability) nearest(now time.Time, minutes int) (NearestSlot, bool) {
	slots := p.freeSlots(slotSearch{now: now, from: now, limit: 1, minutes: minutes})
	days := p.freeDays(now, "")
	if len(slots) > 0 && (len(days) == 0 || slots[0].StartsAt.In(p.days.location).Format(time.DateOnly) <= days[0].Date) {
		return NearestSlot{StartsAt: slots[0].StartsAt, EndsAt: slots[0].EndsAt, Kind: KindTime}, true
	}
	if len(days) == 0 {
		return NearestSlot{}, false
	}
	day := days[0]
	return NearestSlot{
		StartsAt: day.StartsAt, EndsAt: p.days.at(day.StartsAt.In(p.days.location).AddDate(0, 0, 1), 0).UTC(),
		Kind: KindDay, DropOffUntil: &day.DropOffUntil,
	}, true
}

// dates are the first and the last day of a booking by day at the service.
func (b Booking) dates() (first, last time.Time, err error) {
	location, err := time.LoadLocation(b.TimeZone)
	if err != nil {
		return first, last, fmt.Errorf("load service time zone: %w", err)
	}
	return b.StartsAt.In(location), b.EndsAt.Add(-time.Nanosecond).In(location), nil
}

func daysBetween(first, last time.Time) int {
	date := func(value time.Time) time.Time {
		return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
	}
	return int(date(last).Sub(date(first)) / (24 * time.Hour))
}

func loadTakenDays(ctx context.Context, db dbQuerier, points map[string]*pointAvailability) error {
	ids := make([]string, 0, len(points))
	for id, point := range points {
		if point.days != nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	// One day of margin covers every time zone.
	rows, err := db.Query(ctx, `
		SELECT auto_service_point_id::text, day::text, booking_id::text FROM booking_day_places
		WHERE auto_service_point_id = ANY($1::uuid[]) AND day >= (now() AT TIME ZONE 'UTC')::date - 1
	`, ids)
	if err != nil {
		return fmt.Errorf("load taken days: %w", err)
	}
	var pointID, day, bookingID string
	if _, err := pgx.ForEachRow(rows, []any{&pointID, &day, &bookingID}, func() error {
		taken := points[pointID].days.taken
		taken[day] = append(taken[day], bookingID)
		return nil
	}); err != nil {
		return fmt.Errorf("scan taken days: %w", err)
	}
	return nil
}

// syncDayPlaces gives a confirmed booking by day the first free number on each
// of its days. The number may be above the places offered to clients: the
// service can keep a car longer than planned.
func syncDayPlaces(ctx context.Context, db dbQuerier, bookingID string) error {
	if _, err := db.Exec(ctx, `DELETE FROM booking_day_places WHERE booking_id = $1::uuid`, bookingID); err != nil {
		return fmt.Errorf("release booked days: %w", err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO booking_day_places (auto_service_point_id, day, place, booking_id)
		SELECT b.auto_service_point_id, d.day::date, (
			SELECT min(n) FROM generate_series(1, 1 + (
				SELECT count(*) FROM booking_day_places t
				WHERE t.auto_service_point_id = b.auto_service_point_id AND t.day = d.day::date
			)) n
			WHERE NOT EXISTS (
				SELECT 1 FROM booking_day_places t
				WHERE t.auto_service_point_id = b.auto_service_point_id AND t.day = d.day::date AND t.place = n
			)
		), b.id
		FROM bookings b
		JOIN auto_service_points p ON p.id = b.auto_service_point_id
		CROSS JOIN LATERAL generate_series(
			date_trunc('day', lower(b.time_range) AT TIME ZONE p.time_zone),
			date_trunc('day', (upper(b.time_range) - interval '1 microsecond') AT TIME ZONE p.time_zone),
			interval '1 day'
		) AS d(day)
		WHERE b.id = $1::uuid AND b.kind = 'day' AND b.status = 'confirmed'
	`, bookingID); err != nil {
		return fmt.Errorf("occupy booked days: %w", err)
	}
	return nil
}

// ExtendPointBooking sets the day when the car should be ready. The car may be
// at the service already, so neither the start nor the number of places limits
// it; the days it takes are closed for other clients.
func (s *service) ExtendPointBooking(ctx context.Context, userID, pointID, id string, input extendBookingInput) (Booking, error) {
	return inTx(ctx, s.pool, "extend service booking", func(tx pgx.Tx) (Booking, error) {
		if err := requirePointRole(ctx, tx, pointID, userID, bookingRoles); err != nil {
			return Booking{}, err
		}
		booking, err := lockConfirmedBooking(ctx, tx, id, pointScope(pointID), input.Version)
		if err != nil {
			return Booking{}, err
		}
		if booking.Kind != KindDay {
			return Booking{}, badRequest("Only a booking by day has a day of return")
		}
		first, last, err := booking.dates()
		if err != nil {
			return Booking{}, err
		}
		lastDay, err := time.ParseInLocation(time.DateOnly, input.LastDay, first.Location())
		if err != nil {
			return Booking{}, badRequest("last_day must be a date as YYYY-MM-DD")
		}
		switch days := daysBetween(first, lastDay); {
		case days < 0 || daysBetween(time.Now().In(first.Location()), lastDay) < 0:
			return Booking{}, badRequest("last_day must not be in the past or before the visit")
		case days >= maxBookingDays:
			return Booking{}, badRequest("last_day is too far")
		case daysBetween(last, lastDay) == 0:
			return booking, nil
		}
		if err := lockBookingPoint(ctx, tx, pointID); err != nil {
			return Booking{}, err
		}
		if err := moveBooking(ctx, tx, id, placement{
			interval:     interval{start: booking.StartsAt, end: lastDay.AddDate(0, 0, 1)},
			dropOffUntil: booking.DropOffUntil,
		}); err != nil {
			return Booking{}, err
		}
		changed, err := loadBooking(ctx, tx, id, pointScope(pointID), false)
		if err != nil {
			return Booking{}, err
		}
		return changed, recordBooking(ctx, tx, outbox.BookingExtended, byService(userID), &booking, changed)
	})
}

// DayBookingSettings are kept while booking by day is switched off.
type DayBookingSettings struct {
	IsEnabled    bool    `json:"is_enabled"`
	Places       []int32 `json:"places"` // cars per weekday, Monday first
	DropOffFrom  string  `json:"drop_off_from"`
	DropOffUntil string  `json:"drop_off_until"`
	// DayBooking tells whether clients can book by day now. The booking mode of
	// the card may forbid it.
	DayBooking bool `json:"day_booking"`
}

type dayBookingInput struct {
	IsEnabled    bool    `json:"is_enabled"`
	Places       []int32 `json:"places"`
	DropOffFrom  string  `json:"drop_off_from"`
	DropOffUntil string  `json:"drop_off_until"`
}

func (input *dayBookingInput) normalize() error {
	if len(input.Places) != 7 {
		return badRequest("places must have a number for each of the seven weekdays")
	}
	if slices.ContainsFunc(input.Places, func(places int32) bool { return places < 0 || places > maxDayPlaces }) {
		return badRequest("places must be between 0 and " + strconv.Itoa(maxDayPlaces))
	}
	if input.IsEnabled && slices.Max(input.Places) == 0 {
		return badRequest("At least one weekday must have a place")
	}
	const clock = "15:04"
	from, fromErr := time.Parse(clock, input.DropOffFrom)
	until, untilErr := time.Parse(clock, input.DropOffUntil)
	if fromErr != nil || untilErr != nil || !from.Before(until) {
		return badRequest("drop_off_from and drop_off_until must be HH:MM, the first one earlier")
	}
	input.DropOffFrom, input.DropOffUntil = from.Format(clock), until.Format(clock)
	return nil
}

func (s *service) GetDayBooking(ctx context.Context, userID, pointID string) (DayBookingSettings, error) {
	if err := requirePointRole(ctx, s.pool, pointID, userID, bookingRoles); err != nil {
		return DayBookingSettings{}, err
	}
	return loadDayBooking(ctx, s.pool, pointID)
}

func (s *service) PutDayBooking(ctx context.Context, userID, pointID string, input dayBookingInput) (DayBookingSettings, error) {
	return inTx(ctx, s.pool, "save day booking", func(tx pgx.Tx) (DayBookingSettings, error) {
		if err := requirePointRole(ctx, tx, pointID, userID, scheduleRoles); err != nil {
			return DayBookingSettings{}, err
		}
		if err := lockBookingPoint(ctx, tx, pointID); err != nil {
			return DayBookingSettings{}, err
		}
		if input.IsEnabled {
			if err := enableOnlineBooking(ctx, tx, pointID); err != nil {
				return DayBookingSettings{}, err
			}
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO day_booking_settings (auto_service_point_id, is_enabled, places, drop_off_from, drop_off_until)
			VALUES ($1::uuid, $2, $3::int[]::smallint[], $4::time, $5::time)
			ON CONFLICT (auto_service_point_id) DO UPDATE
			SET is_enabled = EXCLUDED.is_enabled, places = EXCLUDED.places, drop_off_from = EXCLUDED.drop_off_from,
				drop_off_until = EXCLUDED.drop_off_until, updated_at = now()
		`, pointID, input.IsEnabled, input.Places, input.DropOffFrom, input.DropOffUntil); err != nil {
			return DayBookingSettings{}, fmt.Errorf("save day booking settings: %w", err)
		}
		return loadDayBooking(ctx, tx, pointID)
	})
}

// loadDayBooking suggests a usual week until the service saves its own.
func loadDayBooking(ctx context.Context, db dbQuerier, pointID string) (DayBookingSettings, error) {
	var item DayBookingSettings
	err := db.QueryRow(ctx, `
		SELECT COALESCE(d.is_enabled, false), COALESCE(d.places, '{2,2,2,2,2,0,0}')::int[],
			COALESCE(to_char(d.drop_off_from, 'HH24:MI'), '08:00'), COALESCE(to_char(d.drop_off_until, 'HH24:MI'), '10:00'),
			`+onlinebooking.DayColumn+`
		FROM auto_service_points s
		LEFT JOIN day_booking_settings d ON d.auto_service_point_id = s.id
		WHERE s.id = $1::uuid AND s.is_active
	`, pointID).Scan(&item.IsEnabled, &item.Places, &item.DropOffFrom, &item.DropOffUntil, &item.DayBooking)
	if errors.Is(err, pgx.ErrNoRows) {
		return DayBookingSettings{}, notFound("Auto service point not found")
	}
	if err != nil {
		return DayBookingSettings{}, fmt.Errorf("load day booking settings: %w", err)
	}
	return item, nil
}
