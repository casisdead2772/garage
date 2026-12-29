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

// ListMoveSlots returns start times or, for a booking by day, days for an
// existing booking of this client.
func (s *service) ListMoveSlots(ctx context.Context, userID, bookingID string, query slotQuery) (SlotsResponse, error) {
	booking, err := loadBooking(ctx, s.pool, bookingID, clientScope(userID), false)
	if err != nil {
		return SlotsResponse{}, err
	}
	response, err := s.slotsResponse(ctx, booking.AutoServicePointID, slotSearch{
		from: query.from, to: query.to, limit: query.limit,
		minutes: booking.durationMinutes(), ignoreBookingID: booking.ID,
	})
	if booking.Kind == KindDay {
		response.Items = []Slot{}
	} else {
		response.Days = []Day{}
	}
	return response, err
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
		Items: point.freeSlots(search), Days: point.freeDays(search.now, search.ignoreBookingID), Services: services,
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

// visitPlan is the wish of a client: a start time, or a date when it is set.
type visitPlan struct {
	startsAt        time.Time
	minutes         int
	date            string
	days            int
	ignoreBookingID string // the booking that is being moved
}

// placement is what a booking occupies. A booking by day has a drop-off window
// and no resource.
type placement struct {
	interval
	resourceID   string
	dropOffUntil *time.Time
}

func (p placement) kind() string {
	if p.dropOffUntil != nil {
		return KindDay
	}
	return KindTime
}

// placeBooking finds a resource or a day for the job. The lock serializes bookings of one service, so
// a second resource is used when the first has just been taken.
func placeBooking(ctx context.Context, tx pgx.Tx, pointID string, plan visitPlan) (placement, error) {
	if err := lockBookingPoint(ctx, tx, pointID); err != nil {
		return placement{}, err
	}
	point, err := loadPointAvailability(ctx, tx, pointID)
	if err != nil {
		return placement{}, err
	}
	if plan.date != "" {
		return point.placeDay(time.Now(), plan.date, plan.days, plan.ignoreBookingID)
	}
	resource, occupied, err := point.place(time.Now(), plan.startsAt, plan.minutes, plan.ignoreBookingID)
	if err != nil {
		return placement{}, err
	}
	return placement{interval: occupied, resourceID: resource.id}, nil
}
