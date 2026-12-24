package bookings

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// slotQuery is the public part of a slot search.
type slotQuery struct {
	from      time.Time
	to        *time.Time
	limit     int
	serviceID string
}

// ListSlots returns free start times. With a service only the times at which
// the whole job fits are returned, and ends_at is the end of the job. Without
// one the job takes a single slot.
func (s *service) ListSlots(ctx context.Context, pointID string, query slotQuery) (SlotsResponse, error) {
	minutes, err := requestedMinutes(ctx, s.pool, pointID, query.serviceID)
	if err != nil {
		return SlotsResponse{}, err
	}
	return s.slotsResponse(ctx, pointID, slotSearch{
		from: query.from, to: query.to, limit: query.limit, minutes: minutes,
	})
}

// ListMoveSlots returns start times for an existing booking of this client.
func (s *service) ListMoveSlots(ctx context.Context, userID, bookingID string, query slotQuery) (SlotsResponse, error) {
	booking, err := loadBooking(ctx, s.pool, bookingID, clientScope(userID), false)
	if err != nil {
		return SlotsResponse{}, err
	}
	return s.slotsResponse(ctx, booking.AutoServicePointID, slotSearch{
		from: query.from, to: query.to, limit: query.limit,
		minutes: booking.durationMinutes(), ignoreBookingID: booking.ID,
	})
}

func (s *service) slotsResponse(ctx context.Context, pointID string, search slotSearch) (SlotsResponse, error) {
	point, err := loadPointAvailability(ctx, s.pool, pointID)
	if err != nil {
		return SlotsResponse{}, err
	}
	services, err := listBookingServices(ctx, s.pool, pointID)
	if err != nil {
		return SlotsResponse{}, err
	}
	search.now = time.Now()
	return SlotsResponse{
		Items: point.freeSlots(search), Services: services,
		TimeZone: point.timeZone, SlotDurationMinutes: point.slotMinutes,
	}, nil
}

func loadPointAvailability(ctx context.Context, db dbQuerier, pointID string) (pointAvailability, error) {
	points, err := loadAvailability(ctx, db, []string{pointID})
	if err != nil {
		return pointAvailability{}, err
	}
	for _, point := range points {
		return *point, nil
	}
	return pointAvailability{}, notFound("Auto service point not found")
}

// requestedMinutes is the length of an offer, or zero without an offer.
func requestedMinutes(ctx context.Context, db dbQuerier, pointID, serviceID string) (int, error) {
	if serviceID == "" {
		return 0, nil
	}
	minutes, err := loadServiceDuration(ctx, db, pointID, serviceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, notFound("Service not found")
	}
	if err != nil {
		return 0, fmt.Errorf("load service duration: %w", err)
	}
	return minutes, nil
}

// placeBooking finds a resource for the job. The lock serializes bookings of one service, so a
// second resource is used when the first has just been taken.
func placeBooking(ctx context.Context, tx pgx.Tx, pointID string, startsAt time.Time, minutes int, ignoreBookingID string) (string, interval, error) {
	if err := lockBookingPoint(ctx, tx, pointID); err != nil {
		return "", interval{}, err
	}
	point, err := loadPointAvailability(ctx, tx, pointID)
	if err != nil {
		return "", interval{}, err
	}
	resource, occupied, err := point.place(time.Now(), startsAt, minutes, ignoreBookingID)
	if err != nil {
		return "", interval{}, err
	}
	return resource.id, occupied, nil
}
