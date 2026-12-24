package bookings

import (
	"context"
	"fmt"
	"time"
)

func bookingRequestPointAndServiceExists(ctx context.Context, db dbQuerier, pointID, serviceID string) (bool, error) {
	var exists bool
	if err := db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM auto_service_points p
			JOIN services s ON s.auto_service_point_id = p.id AND s.is_active
			WHERE p.id = $1::uuid AND p.is_active AND p.booking_mode IN ('request', 'both')
				AND s.id = $2::uuid
		)
	`, pointID, serviceID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check booking request point and service: %w", err)
	}
	return exists, nil
}

func insertBookingRequest(ctx context.Context, db dbQuerier, input createRequestInput, clientID string) (BookingRequest, error) {
	return scanBookingRequest(db.QueryRow(ctx, `
		INSERT INTO booking_requests (
			auto_service_point_id, service_id, client_id, customer_name, customer_phone,
			vehicle_description, comment, desired_time_range
		) VALUES (
			$1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, tstzrange($8, $9, '[)')
		) RETURNING `+bookingRequestColumns,
		input.AutoServicePointID, input.ServiceID, clientID, input.CustomerName,
		input.CustomerPhone, input.VehicleDescription, input.Comment,
		input.DesiredStartsAt, input.DesiredEndsAt,
	))
}

func listBookingRequests(ctx context.Context, db dbQuerier, pointID string) ([]BookingRequest, error) {
	query := "SELECT " + bookingRequestColumns + " FROM booking_requests"
	args := make([]any, 0, 1)
	if pointID != "" {
		query += " WHERE auto_service_point_id = $1::uuid"
		args = append(args, pointID)
	}
	query += " ORDER BY created_at DESC, id DESC"
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list local booking requests: %w", err)
	}
	defer rows.Close()
	items := make([]BookingRequest, 0)
	for rows.Next() {
		item, err := scanBookingRequest(rows)
		if err != nil {
			return nil, fmt.Errorf("scan local booking request: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate local booking requests: %w", err)
	}
	return items, nil
}

func loadBookingRequest(ctx context.Context, db dbQuerier, id string, forUpdate bool) (BookingRequest, error) {
	query := "SELECT " + bookingRequestColumns + " FROM booking_requests WHERE id = $1::uuid"
	if forUpdate {
		query += " FOR UPDATE"
	}
	item, err := scanBookingRequest(db.QueryRow(ctx, query, id))
	if err != nil {
		return BookingRequest{}, err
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

func confirmBookingRequest(ctx context.Context, db dbQuerier, id, resourceID string, startsAt, endsAt time.Time) (BookingRequest, error) {
	return scanBookingRequest(db.QueryRow(ctx, `
		UPDATE booking_requests
		SET status = 'confirmed', booking_resource_id = $2::uuid,
			agreed_time_range = tstzrange($3, $4, '[)'),
			decided_by = client_id, decided_at = now(), version = version + 1, updated_at = now()
		WHERE id = $1::uuid
		RETURNING `+bookingRequestColumns, id, resourceID, startsAt, endsAt))
}

func updateBookingRequestDecision(ctx context.Context, db dbQuerier, id, targetStatus, comment string) (BookingRequest, error) {
	return scanBookingRequest(db.QueryRow(ctx, `
		UPDATE booking_requests
		SET status = $2, decision_comment = $3, decided_by = client_id,
			decided_at = now(), version = version + 1, updated_at = now()
		WHERE id = $1::uuid
		RETURNING `+bookingRequestColumns, id, targetStatus, comment))
}

func proposeBookingRequestTime(ctx context.Context, db dbQuerier, id string, startsAt, endsAt time.Time, comment string) (BookingRequest, error) {
	return scanBookingRequest(db.QueryRow(ctx, `
		UPDATE booking_requests
		SET status = 'proposed', proposed_time_range = tstzrange($2, $3, '[)'),
			decision_comment = $4, decided_by = client_id, decided_at = now(),
			version = version + 1, updated_at = now()
		WHERE id = $1::uuid
		RETURNING `+bookingRequestColumns, id, startsAt, endsAt, comment))
}
