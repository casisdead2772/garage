package bookings

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *service) CreateRequest(ctx context.Context, input createRequestInput) (BookingRequest, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return BookingRequest{}, fmt.Errorf("begin booking request creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := ensureLocalBookingPoint(ctx, tx, input.AutoServicePointID, s.currency); err != nil {
		return BookingRequest{}, err
	}
	clientID, err := upsertLocalClient(ctx, tx, input.CustomerName, input.CustomerPhone)
	if err != nil {
		return BookingRequest{}, err
	}

	exists, err := bookingRequestPointAndServiceExists(ctx, tx, input.AutoServicePointID, input.ServiceID)
	if err != nil {
		return BookingRequest{}, err
	}
	if !exists {
		return BookingRequest{}, notFound("Auto service point or service not found")
	}

	item, err := insertBookingRequest(ctx, tx, input, clientID)
	if err != nil {
		return BookingRequest{}, fmt.Errorf("create booking request: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return BookingRequest{}, fmt.Errorf("commit booking request creation: %w", err)
	}
	return item, nil
}

func (s *service) ListRequests(ctx context.Context, pointID string) ([]BookingRequest, error) {
	return listBookingRequests(ctx, s.pool, pointID)
}

func loadBookingRequestForUpdate(ctx context.Context, db dbQuerier, id string) (BookingRequest, error) {
	item, err := loadBookingRequest(ctx, db, id, true)
	if errors.Is(err, pgx.ErrNoRows) {
		return BookingRequest{}, notFound("Booking request not found")
	}
	if err != nil {
		return BookingRequest{}, fmt.Errorf("load booking request: %w", err)
	}
	return item, nil
}

func (s *service) ConfirmRequest(ctx context.Context, id string, input confirmRequestInput) (BookingRequest, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return BookingRequest{}, fmt.Errorf("begin booking request confirmation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	item, err := loadBookingRequestForUpdate(ctx, tx, id)
	if err != nil {
		return BookingRequest{}, err
	}
	if item.Status != "pending" && item.Status != "proposed" {
		return BookingRequest{}, conflict("Only a pending or proposed request can be confirmed")
	}

	var startsAt, endsAt time.Time
	switch {
	case input.StartsAt != nil:
		startsAt, endsAt = *input.StartsAt, *input.EndsAt
	case item.ProposedStartsAt != nil && item.ProposedEndsAt != nil:
		startsAt, endsAt = *item.ProposedStartsAt, *item.ProposedEndsAt
	default:
		startsAt, endsAt = item.DesiredStartsAt, item.DesiredEndsAt
	}
	if err := validateFutureInterval(startsAt, endsAt); err != nil {
		return BookingRequest{}, err
	}

	resourceID, err := findFreeBookingRequestResource(ctx, tx, item.AutoServicePointID, startsAt, endsAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return BookingRequest{}, conflict("No booking resource is available for the requested time")
	}
	if err != nil {
		return BookingRequest{}, fmt.Errorf("find free booking request resource: %w", err)
	}

	confirmed, err := confirmBookingRequest(ctx, tx, id, resourceID, startsAt, endsAt)
	if err != nil {
		return BookingRequest{}, mapBookingWriteError("confirm booking request", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return BookingRequest{}, mapBookingWriteError("commit booking request confirmation", err)
	}
	return confirmed, nil
}

func (s *service) DecideRequest(ctx context.Context, id, targetStatus, comment string) (BookingRequest, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return BookingRequest{}, fmt.Errorf("begin booking request decision: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	item, err := loadBookingRequestForUpdate(ctx, tx, id)
	if err != nil {
		return BookingRequest{}, err
	}
	allowed := item.Status == "pending" || item.Status == "proposed" || targetStatus == "cancelled" && item.Status == "confirmed"
	if !allowed {
		return BookingRequest{}, conflict("Booking request cannot be changed from its current status")
	}
	updated, err := updateBookingRequestDecision(ctx, tx, id, targetStatus, comment)
	if err != nil {
		return BookingRequest{}, fmt.Errorf("update booking request decision: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return BookingRequest{}, fmt.Errorf("commit booking request decision: %w", err)
	}
	return updated, nil
}

func (s *service) ProposeRequestTime(ctx context.Context, id string, startsAt, endsAt time.Time, comment string) (BookingRequest, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return BookingRequest{}, fmt.Errorf("begin booking request time proposal: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	item, err := loadBookingRequestForUpdate(ctx, tx, id)
	if err != nil {
		return BookingRequest{}, err
	}
	if item.Status != "pending" && item.Status != "proposed" {
		return BookingRequest{}, conflict("Only a pending or proposed request can receive a new time")
	}
	updated, err := proposeBookingRequestTime(ctx, tx, id, startsAt, endsAt, comment)
	if err != nil {
		return BookingRequest{}, fmt.Errorf("propose booking request time: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return BookingRequest{}, fmt.Errorf("commit booking request time proposal: %w", err)
	}
	return updated, nil
}
