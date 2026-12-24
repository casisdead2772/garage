package bookings

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"pasat/apps/api/internal/onlinebooking"
)

// loadOnlineBooking tells what clients can do at an active service now.
func loadOnlineBooking(ctx context.Context, db dbQuerier, pointID string) (string, error) {
	var value string
	err := db.QueryRow(ctx, `
		SELECT `+onlinebooking.Column+` FROM auto_service_points s
		WHERE s.id = $1::uuid AND s.is_active
	`, pointID).Scan(&value)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", notFound("Auto service point not found")
	}
	if err != nil {
		return "", fmt.Errorf("check online booking of the service: %w", err)
	}
	return value, nil
}

// requireActiveMember refuses a question that nobody would answer.
func requireActiveMember(ctx context.Context, db dbQuerier, pointID string) error {
	var exists bool
	if err := db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM auto_service_point_memberships
			WHERE auto_service_point_id = $1::uuid AND status = 'active'
		)
	`, pointID).Scan(&exists); err != nil {
		return fmt.Errorf("check members of the service: %w", err)
	}
	if !exists {
		return conflict("Nobody answers requests of this service online")
	}
	return nil
}

func insertBookingRequest(ctx context.Context, db dbQuerier, input createRequestInput, clientID string) (string, error) {
	var id string
	err := db.QueryRow(ctx, `
		INSERT INTO booking_requests (
			auto_service_point_id, service_id, client_id, customer_name, customer_phone,
			garage_vehicle_id, vehicle_description, vehicle_plate, comment, desired_time_range
		) VALUES (
			$1::uuid, NULLIF($2, '')::uuid, $3::uuid, $4, $5, $6::uuid, $7, $8, $9, tstzrange($10, $11, '[)')
		) RETURNING id::text
	`,
		input.AutoServicePointID, input.ServiceID, clientID, input.CustomerName, input.CustomerPhone,
		input.GarageVehicleID, input.VehicleDescription, input.VehiclePlate, input.Comment,
		input.DesiredStartsAt, input.DesiredEndsAt,
	).Scan(&id)
	return id, err
}

func listBookingRequests(ctx context.Context, db dbQuerier, scope recordScope) ([]BookingRequest, error) {
	rows, err := db.Query(ctx, bookingRequestSelect+`
		WHERE b.`+scope.column+` = $1::uuid
		ORDER BY b.created_at DESC, b.id DESC
	`, scope.id)
	if err != nil {
		return nil, fmt.Errorf("list booking requests: %w", err)
	}
	defer rows.Close()
	items := make([]BookingRequest, 0)
	for rows.Next() {
		item, err := scanBookingRequest(rows)
		if err != nil {
			return nil, fmt.Errorf("scan booking request: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate booking requests: %w", err)
	}
	return items, nil
}

func loadBookingRequest(ctx context.Context, db dbQuerier, id string, scope recordScope, forUpdate bool) (BookingRequest, error) {
	query := bookingRequestSelect + ` WHERE b.id = $1::uuid AND b.` + scope.column + ` = $2::uuid`
	if forUpdate {
		query += ` FOR UPDATE OF b`
	}
	item, err := scanBookingRequest(db.QueryRow(ctx, query, id, scope.id))
	if errors.Is(err, pgx.ErrNoRows) {
		return BookingRequest{}, notFound("Booking request not found")
	}
	if err != nil {
		return BookingRequest{}, fmt.Errorf("load booking request: %w", err)
	}
	return item, nil
}

func findFreeBookingRequestResource(ctx context.Context, db dbQuerier, pointID string, startsAt, endsAt time.Time) (string, error) {
	var resourceID string
	err := db.QueryRow(ctx, `
		SELECT r.id::text
		FROM booking_resources r
		WHERE r.auto_service_point_id = $1::uuid AND r.is_active
			AND NOT EXISTS (
				SELECT 1 FROM booking_resource_intervals occupied
				WHERE occupied.booking_resource_id = r.id
					AND occupied.time_range && tstzrange($2, $3, '[)')
			)
		ORDER BY CASE WHEN r.name = 'Основной пост' THEN 0 ELSE 1 END, r.created_at, r.id
		LIMIT 1
	`, pointID, startsAt, endsAt).Scan(&resourceID)
	return resourceID, err
}

func confirmBookingRequest(ctx context.Context, db dbQuerier, id, actorID, resourceID string, startsAt, endsAt time.Time) error {
	if _, err := db.Exec(ctx, `
		UPDATE booking_requests
		SET status = 'confirmed', booking_resource_id = $3::uuid,
			agreed_time_range = tstzrange($4, $5, '[)'),
			decided_by = $2::uuid, decided_at = now(), version = version + 1, updated_at = now()
		WHERE id = $1::uuid
	`, id, actorID, resourceID, startsAt, endsAt); err != nil {
		return err
	}
	return SyncBookedInterval(ctx, db, BookedByRequest, id)
}

func updateBookingRequestDecision(ctx context.Context, db dbQuerier, id, actorID, targetStatus, comment string) error {
	if _, err := db.Exec(ctx, `
		UPDATE booking_requests
		SET status = $3, decision_comment = $4, decided_by = $2::uuid,
			decided_at = now(), version = version + 1, updated_at = now()
		WHERE id = $1::uuid
	`, id, actorID, targetStatus, comment); err != nil {
		return err
	}
	return SyncBookedInterval(ctx, db, BookedByRequest, id)
}

func proposeBookingRequestTime(ctx context.Context, db dbQuerier, id, actorID string, startsAt, endsAt time.Time, comment string) error {
	_, err := db.Exec(ctx, `
		UPDATE booking_requests
		SET status = 'proposed', proposed_time_range = tstzrange($3, $4, '[)'),
			decision_comment = $5, decided_by = $2::uuid, decided_at = now(),
			version = version + 1, updated_at = now()
		WHERE id = $1::uuid
	`, id, actorID, startsAt, endsAt, comment)
	return err
}

// reopenBookingRequest asks the service again: earlier answers and the agreed
// time are dropped, and the resource is released.
func reopenBookingRequest(ctx context.Context, db dbQuerier, id string, startsAt, endsAt time.Time) error {
	if _, err := db.Exec(ctx, `
		UPDATE booking_requests
		SET status = 'pending', desired_time_range = tstzrange($2, $3, '[)'),
			proposed_time_range = NULL, agreed_time_range = NULL, booking_resource_id = NULL,
			decision_comment = '', decided_by = NULL, decided_at = NULL,
			version = version + 1, updated_at = now()
		WHERE id = $1::uuid
	`, id, startsAt, endsAt); err != nil {
		return err
	}
	return SyncBookedInterval(ctx, db, BookedByRequest, id)
}
