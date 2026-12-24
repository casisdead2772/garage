package bookings

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// initializeLocalPoint applies the additive local seed to one point. The row
// lock serializes lazy initialization of the same card.
func (s *service) initializeLocalPoint(ctx context.Context, pointID string) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("begin local booking point initialization: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	timeZone, err := ensureLocalBookingPoint(ctx, tx, pointID, s.currency)
	if err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("commit local booking point initialization: %w", err)
	}
	return timeZone, nil
}

func ensureLocalBookingPoint(ctx context.Context, db dbQuerier, pointID, currency string) (string, error) {
	timeZone, err := lockLocalBookingPoint(ctx, db, pointID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", notFound("Auto service point not found")
	}
	if err != nil {
		return "", fmt.Errorf("lock local booking point: %w", err)
	}
	if err := enableLocalBookingModes(ctx, db, pointID); err != nil {
		return "", err
	}
	if err := ensureLocalBookingService(ctx, db, pointID, currency); err != nil {
		return "", err
	}
	if err := ensureLocalBookingResource(ctx, db, pointID); err != nil {
		return "", err
	}

	resourceID, err := loadMainLocalBookingResource(ctx, db, pointID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", notFound("Main booking resource not found")
	}
	if err != nil {
		return "", fmt.Errorf("load main local booking resource: %w", err)
	}
	if err := ensureLocalBookingScheduleSettings(ctx, db, resourceID); err != nil {
		return "", err
	}
	if err := initializeStructuredLocalBookingSchedule(ctx, db, resourceID); err != nil {
		return "", err
	}
	if err := initializeFallbackLocalBookingSchedule(ctx, db, resourceID); err != nil {
		return "", err
	}
	if err := replenishLocalBookingSlots(ctx, db, resourceID); err != nil {
		return "", err
	}
	return timeZone, nil
}
