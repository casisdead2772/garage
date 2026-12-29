package bookings

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *service) GetBookingSchedule(ctx context.Context, userID, pointID string) (LocalBookingSchedule, error) {
	if err := requirePointRole(ctx, s.pool, pointID, userID, bookingRoles); err != nil {
		return LocalBookingSchedule{}, err
	}
	point, err := loadPointAvailability(ctx, s.pool, pointID)
	if err != nil {
		return LocalBookingSchedule{}, err
	}
	return point.schedule()
}

// PutBookingSchedule saves the hours in which clients can book and so opens
// online booking. Nothing else opens it.
func (s *service) PutBookingSchedule(ctx context.Context, userID, pointID string, input localBookingScheduleInput) (LocalBookingSchedule, error) {
	return s.changeSchedule(ctx, userID, pointID, func(tx pgx.Tx) error {
		if err := enableOnlineBooking(ctx, tx, pointID); err != nil {
			return err
		}
		if err := setTimeBooking(ctx, tx, pointID, true); err != nil {
			return err
		}
		resourceID, err := ensureMainResource(ctx, tx, pointID)
		if err != nil {
			return err
		}
		if input.BookingResourceID != "" && !strings.EqualFold(input.BookingResourceID, resourceID) {
			return notFound("Main booking resource not found")
		}
		posts, err := setPosts(ctx, tx, pointID, resourceID, input.Posts)
		if err != nil {
			return err
		}
		// Every post works the same hours.
		for _, post := range posts {
			if err := deleteBookingHours(ctx, tx, pointID, post); err != nil {
				return err
			}
			for _, rule := range input.Rules {
				if rule.IsClosed {
					continue
				}
				if err := insertLocalBookingWeeklySchedule(ctx, tx, post, rule, input.TimeZone, input.SlotDurationMinutes); err != nil {
					return mapLocalScheduleWriteError("insert local booking weekly schedule", err)
				}
			}
		}
		if err := saveLocalBookingScheduleSettings(ctx, tx, resourceID, input.TimeZone, input.SlotDurationMinutes); err != nil {
			return mapLocalScheduleWriteError("save local booking schedule settings", err)
		}
		return touchLocalBookingScheduleResource(ctx, tx, resourceID)
	})
}

// DeleteBookingSchedule closes the time of every resource. Existing bookings
// keep their time, and the hours are remembered to be switched on again.
func (s *service) DeleteBookingSchedule(ctx context.Context, userID, pointID string) (LocalBookingSchedule, error) {
	return s.changeSchedule(ctx, userID, pointID, func(tx pgx.Tx) error {
		return setTimeBooking(ctx, tx, pointID, false)
	})
}

// changeSchedule is for owners and managers. It returns the saved state.
func (s *service) changeSchedule(ctx context.Context, userID, pointID string, change func(pgx.Tx) error) (LocalBookingSchedule, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return LocalBookingSchedule{}, fmt.Errorf("begin booking schedule change: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := requirePointRole(ctx, tx, pointID, userID, scheduleRoles); err != nil {
		return LocalBookingSchedule{}, err
	}
	if err := lockBookingPoint(ctx, tx, pointID); err != nil {
		return LocalBookingSchedule{}, err
	}
	if err := change(tx); err != nil {
		return LocalBookingSchedule{}, err
	}
	point, err := loadPointAvailability(ctx, tx, pointID)
	if err != nil {
		return LocalBookingSchedule{}, err
	}
	schedule, err := point.schedule()
	if err != nil {
		return LocalBookingSchedule{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return LocalBookingSchedule{}, mapLocalScheduleWriteError("commit booking schedule change", err)
	}
	return schedule, nil
}

func mapLocalScheduleWriteError(operation string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23P01", "23505":
			return conflict("Booking schedule conflicts with existing data")
		case "22023", "23514":
			return badRequest("Invalid booking schedule")
		}
	}
	return fmt.Errorf("%s: %w", operation, err)
}
