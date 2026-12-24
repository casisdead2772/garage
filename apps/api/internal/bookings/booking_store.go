package bookings

import (
	"context"
	"fmt"
	"time"
)

type bookableSlot struct {
	PointID    string
	ResourceID string
	StartsAt   time.Time
	EndsAt     time.Time
}

func upsertLocalClient(ctx context.Context, db dbQuerier, name, phone string) (string, error) {
	var clientID string
	if err := db.QueryRow(ctx, `
		INSERT INTO users (phone, display_name)
		VALUES ($1, $2)
		ON CONFLICT (phone) DO UPDATE
		SET display_name = EXCLUDED.display_name, updated_at = now()
		RETURNING id::text
	`, phone, name).Scan(&clientID); err != nil {
		return "", fmt.Errorf("upsert local client: %w", err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO user_roles (user_id, role) VALUES ($1::uuid, 'client')
		ON CONFLICT (user_id, role) DO NOTHING
	`, clientID); err != nil {
		return "", fmt.Errorf("assign local client role: %w", err)
	}
	return clientID, nil
}

func loadBookableSlot(ctx context.Context, db dbQuerier, slotID, serviceID string) (bookableSlot, error) {
	var slot bookableSlot
	err := db.QueryRow(ctx, `
		SELECT r.auto_service_point_id::text, s.booking_resource_id::text,
			lower(s.time_range), upper(s.time_range)
		FROM slots s
		JOIN booking_resources r ON r.id = s.booking_resource_id AND r.is_active
		JOIN auto_service_points p ON p.id = r.auto_service_point_id
			AND p.is_active AND p.booking_mode IN ('slots', 'both')
		JOIN services service ON service.auto_service_point_id = p.id
			AND service.id = $2::uuid AND service.is_active
		WHERE s.id = $1::uuid AND NOT s.is_blocked AND s.starts_at > now()
		FOR UPDATE OF s
	`, slotID, serviceID).Scan(&slot.PointID, &slot.ResourceID, &slot.StartsAt, &slot.EndsAt)
	return slot, err
}

func insertBooking(ctx context.Context, db dbQuerier, input createBookingInput, clientID string, slot bookableSlot) (Booking, error) {
	return scanBooking(db.QueryRow(ctx, `
		INSERT INTO bookings (
			auto_service_point_id, booking_resource_id, slot_id, service_id, client_id,
			customer_name, customer_phone, vehicle_description, comment, time_range
		) VALUES (
			$1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid,
			$6, $7, $8, $9, tstzrange($10, $11, '[)')
		) RETURNING `+bookingColumns,
		slot.PointID, slot.ResourceID, input.SlotID, input.ServiceID, clientID,
		input.CustomerName, input.CustomerPhone, input.VehicleDescription, input.Comment,
		slot.StartsAt, slot.EndsAt,
	))
}

func listBookings(ctx context.Context, db dbQuerier, pointID string) ([]Booking, error) {
	query := "SELECT " + bookingColumns + " FROM bookings"
	args := make([]any, 0, 1)
	if pointID != "" {
		query += " WHERE auto_service_point_id = $1::uuid"
		args = append(args, pointID)
	}
	query += " ORDER BY created_at DESC, id DESC"
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list local bookings: %w", err)
	}
	defer rows.Close()
	items := make([]Booking, 0)
	for rows.Next() {
		item, err := scanBooking(rows)
		if err != nil {
			return nil, fmt.Errorf("scan local booking: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate local bookings: %w", err)
	}
	return items, nil
}

func cancelBooking(ctx context.Context, db dbQuerier, id, reason string) (Booking, error) {
	return scanBooking(db.QueryRow(ctx, `
		UPDATE bookings
		SET status = 'cancelled', cancellation_reason = $2, cancelled_at = now(),
			version = version + 1, updated_at = now()
		WHERE id = $1::uuid AND status = 'confirmed'
		RETURNING `+bookingColumns, id, reason))
}

func loadBookingStatus(ctx context.Context, db dbQuerier, id string) (string, error) {
	var status string
	err := db.QueryRow(ctx, `SELECT status FROM bookings WHERE id = $1::uuid`, id).Scan(&status)
	return status, err
}
