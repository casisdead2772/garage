package bookings

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *service) CreateBooking(ctx context.Context, input createBookingInput) (Booking, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Booking{}, fmt.Errorf("begin booking creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	clientID, err := upsertLocalClient(ctx, tx, input.CustomerName, input.CustomerPhone)
	if err != nil {
		return Booking{}, err
	}

	slot, err := loadBookableSlot(ctx, tx, input.SlotID, input.ServiceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Booking{}, notFound("Available slot or service not found")
	}
	if err != nil {
		return Booking{}, fmt.Errorf("load slot for booking: %w", err)
	}

	booking, err := insertBooking(ctx, tx, input, clientID, slot)
	if err != nil {
		return Booking{}, mapBookingWriteError("create booking", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Booking{}, mapBookingWriteError("commit booking creation", err)
	}
	return booking, nil
}

func (s *service) ListBookings(ctx context.Context, pointID string) ([]Booking, error) {
	return listBookings(ctx, s.pool, pointID)
}

func (s *service) CancelBooking(ctx context.Context, id, reason string) (Booking, error) {
	booking, err := cancelBooking(ctx, s.pool, id, reason)
	if errors.Is(err, pgx.ErrNoRows) {
		if _, loadErr := loadBookingStatus(ctx, s.pool, id); errors.Is(loadErr, pgx.ErrNoRows) {
			return Booking{}, notFound("Booking not found")
		} else if loadErr != nil {
			return Booking{}, fmt.Errorf("load booking cancellation state: %w", loadErr)
		}
		return Booking{}, conflict("Only a confirmed booking can be cancelled")
	}
	if err != nil {
		return Booking{}, fmt.Errorf("cancel booking: %w", err)
	}
	return booking, nil
}

func mapBookingWriteError(operation string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23P01" || pgErr.Code == "23505") {
		return conflict("The requested time is no longer available")
	}
	return fmt.Errorf("%s: %w", operation, err)
}
