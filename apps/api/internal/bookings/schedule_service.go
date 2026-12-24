package bookings

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *service) GetBookingSchedule(ctx context.Context, pointID string) (LocalBookingSchedule, error) {
	if _, err := s.initializeLocalPoint(ctx, pointID); err != nil {
		return LocalBookingSchedule{}, err
	}
	response, err := loadLocalBookingSchedule(ctx, s.pool, pointID)
	if errors.Is(err, pgx.ErrNoRows) {
		return LocalBookingSchedule{}, notFound("Main booking resource not found")
	}
	if err != nil {
		return LocalBookingSchedule{}, fmt.Errorf("load local booking schedule: %w", err)
	}
	return response, nil
}

func (s *service) PutBookingSchedule(ctx context.Context, pointID string, input localBookingScheduleInput) (LocalBookingSchedule, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return LocalBookingSchedule{}, fmt.Errorf("begin local booking schedule replacement: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := ensureLocalBookingPoint(ctx, tx, pointID, s.currency); err != nil {
		return LocalBookingSchedule{}, err
	}

	resourceID, err := loadLocalBookingScheduleResource(ctx, tx, pointID)
	if errors.Is(err, pgx.ErrNoRows) {
		return LocalBookingSchedule{}, notFound("Main booking resource not found")
	}
	if err != nil {
		return LocalBookingSchedule{}, fmt.Errorf("load local booking schedule resource: %w", err)
	}
	if input.BookingResourceID != resourceID {
		return LocalBookingSchedule{}, notFound("Main booking resource not found")
	}

	if err := deleteReplacedFreeLocalBookingSlots(ctx, tx, resourceID); err != nil {
		return LocalBookingSchedule{}, err
	}
	if err := deleteLocalBookingWeeklySchedules(ctx, tx, resourceID); err != nil {
		return LocalBookingSchedule{}, err
	}
	for _, rule := range input.Rules {
		if rule.IsClosed {
			continue
		}
		if err := insertLocalBookingWeeklySchedule(ctx, tx, resourceID, rule, input.TimeZone, input.SlotDurationMinutes); err != nil {
			return LocalBookingSchedule{}, mapLocalScheduleWriteError("insert local booking weekly schedule", err)
		}
	}
	if err := saveLocalBookingScheduleSettings(ctx, tx, resourceID, input.TimeZone, input.SlotDurationMinutes); err != nil {
		return LocalBookingSchedule{}, mapLocalScheduleWriteError("save local booking schedule settings", err)
	}
	if err := touchLocalBookingScheduleResource(ctx, tx, resourceID); err != nil {
		return LocalBookingSchedule{}, err
	}
	if err := replenishLocalBookingSlots(ctx, tx, resourceID); err != nil {
		return LocalBookingSchedule{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return LocalBookingSchedule{}, mapLocalScheduleWriteError("commit local booking schedule replacement", err)
	}

	return LocalBookingSchedule{
		BookingResourceID:   resourceID,
		ResourceName:        mainLocalBookingResourceName,
		TimeZone:            input.TimeZone,
		SlotDurationMinutes: input.SlotDurationMinutes,
		Rules:               input.Rules,
	}, nil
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
