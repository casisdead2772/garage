package bookings

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"pasat/apps/api/internal/outbox"
)

func (s *service) CreateBooking(ctx context.Context, clientID string, input createBookingInput) (Booking, error) {
	return inTx(ctx, s.pool, "create booking", func(tx pgx.Tx) (Booking, error) {
		if err := requireOwnVehicle(ctx, tx, clientID, input.GarageVehicleID); err != nil {
			return Booking{}, err
		}
		minutes, err := requestedMinutes(ctx, tx, input.AutoServicePointID, input.ServiceID)
		if err != nil {
			return Booking{}, err
		}
		place, err := placeBooking(ctx, tx, input.AutoServicePointID, visitPlan{startsAt: input.StartsAt, minutes: minutes, date: input.Date, days: 1})
		if err != nil {
			return Booking{}, err
		}
		id, err := insertBooking(ctx, tx, input, clientID, place)
		if err != nil {
			return Booking{}, err
		}
		if err := rememberClientName(ctx, tx, clientID, input.CustomerName); err != nil {
			return Booking{}, err
		}
		booking, err := loadBooking(ctx, tx, id, clientScope(clientID), false)
		if err != nil {
			return Booking{}, err
		}
		return booking, recordBooking(ctx, tx, outbox.BookingCreated, byClient(clientID), nil, booking)
	})
}

func (s *service) ListClientBookings(ctx context.Context, clientID string) ([]Booking, error) {
	return listBookings(ctx, s.pool, clientScope(clientID))
}

func (s *service) ListPointBookings(ctx context.Context, userID, pointID string) ([]Booking, error) {
	if err := requirePointRole(ctx, s.pool, pointID, userID, bookingRoles); err != nil {
		return nil, err
	}
	return listBookings(ctx, s.pool, pointScope(pointID))
}

func (s *service) CancelClientBooking(ctx context.Context, clientID, id string, input cancelBookingInput) (Booking, error) {
	return inTx(ctx, s.pool, "cancel client booking", func(tx pgx.Tx) (Booking, error) {
		booking, err := lockConfirmedBooking(ctx, tx, id, clientScope(clientID), input.Version)
		if err != nil {
			return Booking{}, err
		}
		if err := requireNotStarted(booking.StartsAt); err != nil {
			return Booking{}, err
		}
		if err := cancelBooking(ctx, tx, id, input.Reason); err != nil {
			return Booking{}, err
		}
		changed, err := loadBooking(ctx, tx, id, clientScope(clientID), false)
		if err != nil {
			return Booking{}, err
		}
		return changed, recordBooking(ctx, tx, outbox.BookingCancelled, byClient(clientID), &booking, changed)
	})
}

// CancelPointBooking, like the cancellation by the client, leaves a visit that
// has begun as it is.
func (s *service) CancelPointBooking(ctx context.Context, userID, pointID, id string, input cancelBookingInput) (Booking, error) {
	return inTx(ctx, s.pool, "cancel service booking", func(tx pgx.Tx) (Booking, error) {
		if err := requirePointRole(ctx, tx, pointID, userID, bookingRoles); err != nil {
			return Booking{}, err
		}
		booking, err := lockConfirmedBooking(ctx, tx, id, pointScope(pointID), input.Version)
		if err != nil {
			return Booking{}, err
		}
		if err := requireNotStarted(booking.StartsAt); err != nil {
			return Booking{}, err
		}
		if err := cancelBooking(ctx, tx, id, input.Reason); err != nil {
			return Booking{}, err
		}
		changed, err := loadBooking(ctx, tx, id, pointScope(pointID), false)
		if err != nil {
			return Booking{}, err
		}
		return changed, recordBooking(ctx, tx, outbox.BookingCancelled, byService(userID), &booking, changed)
	})
}

// MoveClientBooking keeps the booked length and the number of days: the client
// agreed to that job.
func (s *service) MoveClientBooking(ctx context.Context, clientID, id string, input moveBookingInput) (Booking, error) {
	return inTx(ctx, s.pool, "move client booking", func(tx pgx.Tx) (Booking, error) {
		booking, err := lockConfirmedBooking(ctx, tx, id, clientScope(clientID), input.Version)
		if err != nil {
			return Booking{}, err
		}
		if err := requireNotStarted(booking.StartsAt); err != nil {
			return Booking{}, err
		}
		if (input.Date != "") != (booking.Kind == KindDay) {
			return Booking{}, badRequest("A booking can be moved only within its kind: by time or by day")
		}
		plan := visitPlan{startsAt: input.StartsAt, minutes: booking.durationMinutes(), date: input.Date, ignoreBookingID: booking.ID}
		if booking.Kind == KindDay {
			first, last, err := booking.dates()
			if err != nil {
				return Booking{}, err
			}
			plan.days = daysBetween(first, last) + 1
		}
		place, err := placeBooking(ctx, tx, booking.AutoServicePointID, plan)
		if err != nil {
			return Booking{}, err
		}
		if err := moveBooking(ctx, tx, id, place); err != nil {
			return Booking{}, err
		}
		changed, err := loadBooking(ctx, tx, id, clientScope(clientID), false)
		if err != nil {
			return Booking{}, err
		}
		return changed, recordBooking(ctx, tx, outbox.BookingMoved, byClient(clientID), &booking, changed)
	})
}

func lockConfirmedBooking(ctx context.Context, tx pgx.Tx, id string, scope recordScope, version int) (Booking, error) {
	booking, err := loadBooking(ctx, tx, id, scope, true)
	if err != nil {
		return Booking{}, err
	}
	if err := checkVersion(booking.Version, version); err != nil {
		return Booking{}, err
	}
	if booking.Status != "confirmed" {
		return Booking{}, conflict("Only a confirmed booking can be changed")
	}
	return booking, nil
}

func requireNotStarted(startsAt time.Time) error {
	if !startsAt.After(time.Now()) {
		return conflict("The visit has already started")
	}
	return nil
}

func (b Booking) durationMinutes() int {
	return int(b.EndsAt.Sub(b.StartsAt) / time.Minute)
}
