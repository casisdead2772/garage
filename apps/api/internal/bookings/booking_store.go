package bookings

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// rememberClientName fills an empty profile name, so that the next booking
// form is already complete. A name the client has is never replaced.
func rememberClientName(ctx context.Context, db dbQuerier, userID, name string) error {
	if _, err := db.Exec(ctx, `
		UPDATE users SET display_name = $2, updated_at = now()
		WHERE id = $1::uuid AND display_name = ''
	`, userID, name); err != nil {
		return fmt.Errorf("remember client name: %w", err)
	}
	return nil
}

func requireOwnVehicle(ctx context.Context, db dbQuerier, userID string, vehicleID *string) error {
	if vehicleID == nil {
		return nil
	}
	var id string
	err := db.QueryRow(ctx, `
		SELECT id::text FROM garage_vehicles
		WHERE id = $1::uuid AND user_id = $2::uuid AND deleted_at IS NULL
		FOR KEY SHARE
	`, *vehicleID, userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return badRequest("garage_vehicle_id must identify a vehicle from your garage")
	}
	if err != nil {
		return fmt.Errorf("check booking vehicle: %w", err)
	}
	return nil
}

func insertBooking(ctx context.Context, db dbQuerier, input createBookingInput, clientID string, place placement) (string, error) {
	var id string
	err := db.QueryRow(ctx, `
		INSERT INTO bookings (
			auto_service_point_id, booking_resource_id, service_id, client_id,
			customer_name, customer_phone, garage_vehicle_id, vehicle_description, vehicle_plate,
			comment, time_range, kind, drop_off_until
		) VALUES (
			$1::uuid, NULLIF($2, '')::uuid, NULLIF($3, '')::uuid, NULLIF($4, '')::uuid,
			$5, $6, $7::uuid, $8, $9, $10, tstzrange($11, $12, '[)'), $13, $14
		) RETURNING id::text
	`,
		input.AutoServicePointID, place.resourceID, input.ServiceID, clientID,
		input.CustomerName, input.CustomerPhone, input.GarageVehicleID, input.VehicleDescription,
		input.VehiclePlate, input.Comment, place.start, place.end, place.kind(), place.dropOffUntil,
	).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, SyncBookedInterval(ctx, db, BookedByBooking, id)
}

func listBookings(ctx context.Context, db dbQuerier, scope recordScope) ([]Booking, error) {
	rows, err := db.Query(ctx, bookingSelect+`
		WHERE b.`+scope.column+` = $1::uuid
		ORDER BY b.created_at DESC, b.id DESC
	`, scope.id)
	if err != nil {
		return nil, fmt.Errorf("list bookings: %w", err)
	}
	defer rows.Close()
	items := make([]Booking, 0)
	for rows.Next() {
		item, err := scanBooking(rows)
		if err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bookings: %w", err)
	}
	return items, nil
}

func loadBooking(ctx context.Context, db dbQuerier, id string, scope recordScope, forUpdate bool) (Booking, error) {
	query := bookingSelect + ` WHERE b.id = $1::uuid AND b.` + scope.column + ` = $2::uuid`
	if forUpdate {
		query += ` FOR UPDATE OF b`
	}
	item, err := scanBooking(db.QueryRow(ctx, query, id, scope.id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Booking{}, notFound("Booking not found")
	}
	if err != nil {
		return Booking{}, fmt.Errorf("load booking: %w", err)
	}
	return item, nil
}

func cancelBooking(ctx context.Context, db dbQuerier, id, reason string) error {
	if _, err := db.Exec(ctx, `
		UPDATE bookings
		SET status = 'cancelled', cancellation_reason = $2, cancelled_at = now(),
			version = version + 1, updated_at = now()
		WHERE id = $1::uuid
	`, id, reason); err != nil {
		return err
	}
	return SyncBookedInterval(ctx, db, BookedByBooking, id)
}

func moveBooking(ctx context.Context, db dbQuerier, id string, place placement) error {
	if _, err := db.Exec(ctx, `
		UPDATE bookings
		SET booking_resource_id = NULLIF($2, '')::uuid, time_range = tstzrange($3, $4, '[)'), drop_off_until = $5,
			version = version + 1, updated_at = now()
		WHERE id = $1::uuid
	`, id, place.resourceID, place.start, place.end, place.dropOffUntil); err != nil {
		return err
	}
	return SyncBookedInterval(ctx, db, BookedByBooking, id)
}
