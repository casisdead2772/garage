package bookings

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"pasat/apps/api/internal/onlinebooking"
	"pasat/apps/api/internal/outbox"
)

func (s *service) CreateRequest(ctx context.Context, clientID string, input createRequestInput) (BookingRequest, error) {
	return inTx(ctx, s.pool, "create booking request", func(tx pgx.Tx) (BookingRequest, error) {
		if err := requireOwnVehicle(ctx, tx, clientID, input.GarageVehicleID); err != nil {
			return BookingRequest{}, err
		}
		online, err := loadOnlineBooking(ctx, tx, input.AutoServicePointID)
		if err != nil {
			return BookingRequest{}, err
		}
		if !onlinebooking.AcceptsRequests(online) {
			return BookingRequest{}, conflict("The service does not accept booking requests")
		}
		minutes, err := requestedMinutes(ctx, tx, input.AutoServicePointID, input.ServiceID)
		if err != nil {
			return BookingRequest{}, err
		}
		if err := requireLength(input.DesiredStartsAt, input.DesiredEndsAt, minutes); err != nil {
			return BookingRequest{}, err
		}
		id, err := insertBookingRequest(ctx, tx, input, clientID)
		if err != nil {
			return BookingRequest{}, err
		}
		if err := rememberClientName(ctx, tx, clientID, input.CustomerName); err != nil {
			return BookingRequest{}, err
		}
		item, err := loadBookingRequest(ctx, tx, id, clientScope(clientID), false)
		if err != nil {
			return BookingRequest{}, err
		}
		return item, recordRequest(ctx, tx, outbox.RequestCreated, byClient(clientID), nil, item)
	})
}

func (s *service) ListClientRequests(ctx context.Context, clientID string) ([]BookingRequest, error) {
	return listBookingRequests(ctx, s.pool, clientScope(clientID))
}

func (s *service) ListPointRequests(ctx context.Context, userID, pointID string) ([]BookingRequest, error) {
	if err := requirePointRole(ctx, s.pool, pointID, userID, bookingRoles); err != nil {
		return nil, err
	}
	return listBookingRequests(ctx, s.pool, pointScope(pointID))
}

// AcceptProposal is the driver's answer to the time offered by the service.
func (s *service) AcceptProposal(ctx context.Context, clientID, id string, version int) (BookingRequest, error) {
	return s.changeRequest(ctx, "accept proposed time", id, clientScope(clientID), byClient(clientID), version, func(tx pgx.Tx, item BookingRequest) error {
		if item.Status != "proposed" {
			return conflict("There is no proposed time to accept")
		}
		return confirmRequestAt(ctx, tx, item, clientID, *item.ProposedStartsAt, *item.ProposedEndsAt)
	})
}

// MoveRequest asks for another time. The service has to confirm it, so a
// confirmed request becomes pending again and its time is released.
func (s *service) MoveRequest(ctx context.Context, clientID, id string, input moveRequestInput) (BookingRequest, error) {
	return s.changeRequest(ctx, "move booking request", id, clientScope(clientID), byClient(clientID), input.Version, func(tx pgx.Tx, item BookingRequest) error {
		if !item.isOpen() && item.Status != "confirmed" {
			return conflict("Booking request cannot be changed from its current status")
		}
		if err := item.requireAgreedNotStarted(); err != nil {
			return err
		}
		if err := requireActiveMember(ctx, tx, item.AutoServicePointID); err != nil {
			return err
		}
		if item.ServiceID != "" {
			minutes, err := loadServiceDuration(ctx, tx, item.AutoServicePointID, item.ServiceID)
			// A service hidden since then does not stop its client from moving.
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("load requested service: %w", err)
			}
			if err := requireLength(input.DesiredStartsAt, input.DesiredEndsAt, minutes); err != nil {
				return err
			}
		}
		return reopenBookingRequest(ctx, tx, id, input.DesiredStartsAt, input.DesiredEndsAt)
	})
}

func (s *service) CancelClientRequest(ctx context.Context, clientID, id string, input requestDecisionInput) (BookingRequest, error) {
	return s.changeRequest(ctx, "cancel client booking request", id, clientScope(clientID), byClient(clientID), input.Version, func(tx pgx.Tx, item BookingRequest) error {
		if !item.isOpen() && item.Status != "confirmed" {
			return conflict("Booking request cannot be changed from its current status")
		}
		if err := item.requireAgreedNotStarted(); err != nil {
			return err
		}
		return updateBookingRequestDecision(ctx, tx, id, clientID, "cancelled", input.DecisionComment)
	})
}

func (s *service) ConfirmRequest(ctx context.Context, userID, pointID, id string, input confirmRequestInput) (BookingRequest, error) {
	return s.changePointRequest(ctx, "confirm booking request", userID, pointID, id, input.Version, func(tx pgx.Tx, item BookingRequest) error {
		if !item.isOpen() {
			return conflict("Only a pending or proposed request can be confirmed")
		}
		startsAt, endsAt := item.DesiredStartsAt, item.DesiredEndsAt
		switch {
		case input.StartsAt != nil:
			startsAt, endsAt = *input.StartsAt, *input.EndsAt
		case item.ProposedStartsAt != nil && item.ProposedEndsAt != nil:
			startsAt, endsAt = *item.ProposedStartsAt, *item.ProposedEndsAt
		}
		return confirmRequestAt(ctx, tx, item, userID, startsAt, endsAt)
	})
}

// DecideRequest rejects or cancels a request on behalf of the service.
func (s *service) DecideRequest(ctx context.Context, userID, pointID, id, targetStatus string, input requestDecisionInput) (BookingRequest, error) {
	return s.changePointRequest(ctx, "decide booking request", userID, pointID, id, input.Version, func(tx pgx.Tx, item BookingRequest) error {
		if !item.isOpen() && !(targetStatus == "cancelled" && item.Status == "confirmed") {
			return conflict("Booking request cannot be changed from its current status")
		}
		if err := item.requireAgreedNotStarted(); err != nil {
			return err
		}
		return updateBookingRequestDecision(ctx, tx, id, userID, targetStatus, input.DecisionComment)
	})
}

func (s *service) ProposeRequestTime(ctx context.Context, userID, pointID, id string, input proposeRequestTimeInput) (BookingRequest, error) {
	return s.changePointRequest(ctx, "propose booking request time", userID, pointID, id, input.Version, func(tx pgx.Tx, item BookingRequest) error {
		if !item.isOpen() {
			return conflict("Only a pending or proposed request can receive a new time")
		}
		return proposeBookingRequestTime(ctx, tx, id, userID, input.StartsAt, input.EndsAt, input.DecisionComment)
	})
}

func (s *service) changePointRequest(
	ctx context.Context, operation, userID, pointID, id string, version int,
	change func(pgx.Tx, BookingRequest) error,
) (BookingRequest, error) {
	return s.changeRequest(ctx, operation, id, pointScope(pointID), byService(userID), version, change, func(tx pgx.Tx) error {
		return requirePointRole(ctx, tx, pointID, userID, bookingRoles)
	})
}

// changeRequest runs the access checks, locks the request within its scope,
// compares the version, applies one change and records it.
func (s *service) changeRequest(
	ctx context.Context, operation, id string, scope recordScope, author Author, version int,
	change func(pgx.Tx, BookingRequest) error, checks ...func(pgx.Tx) error,
) (BookingRequest, error) {
	return inTx(ctx, s.pool, operation, func(tx pgx.Tx) (BookingRequest, error) {
		for _, check := range checks {
			if err := check(tx); err != nil {
				return BookingRequest{}, err
			}
		}
		item, err := loadBookingRequest(ctx, tx, id, scope, true)
		if err != nil {
			return BookingRequest{}, err
		}
		if err := checkVersion(item.Version, version); err != nil {
			return BookingRequest{}, err
		}
		if err := change(tx, item); err != nil {
			return BookingRequest{}, err
		}
		changed, err := loadBookingRequest(ctx, tx, id, scope, false)
		if err != nil {
			return BookingRequest{}, err
		}
		return changed, recordRequestChange(ctx, tx, author, item, changed)
	})
}

func confirmRequestAt(ctx context.Context, tx pgx.Tx, item BookingRequest, actorID string, startsAt, endsAt time.Time) error {
	if err := validateFutureInterval(startsAt, endsAt); err != nil {
		return err
	}
	if _, err := ensureMainResource(ctx, tx, item.AutoServicePointID); err != nil {
		return err
	}
	resourceID, err := findFreeBookingRequestResource(ctx, tx, item.AutoServicePointID, startsAt, endsAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return conflict("No booking resource is available for the requested time")
	}
	if err != nil {
		return fmt.Errorf("find free booking request resource: %w", err)
	}
	return confirmBookingRequest(ctx, tx, item.ID, actorID, resourceID, startsAt, endsAt)
}

func requireLength(startsAt, endsAt time.Time, minutes int) error {
	if endsAt.Sub(startsAt) < time.Duration(minutes)*time.Minute {
		return badRequest("The requested time is shorter than the service duration")
	}
	return nil
}

func (r BookingRequest) isOpen() bool {
	return r.Status == "pending" || r.Status == "proposed"
}

func (r BookingRequest) requireAgreedNotStarted() error {
	if r.Status != "confirmed" || r.AgreedStartsAt == nil {
		return nil
	}
	return requireNotStarted(*r.AgreedStartsAt)
}
