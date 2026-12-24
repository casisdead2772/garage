package bookings

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

const clientBookingColumns = `
	b.id::text, b.auto_service_point_id::text, b.booking_resource_id::text,
	COALESCE(b.slot_id::text, ''), COALESCE(b.service_id::text, ''), b.client_id::text,
	b.customer_name, b.customer_phone, b.vehicle_description, b.comment,
	lower(b.time_range), upper(b.time_range), b.status, b.cancellation_reason,
	b.cancelled_at, b.version, b.created_at, b.updated_at,
	COALESCE(s.name, ''), p.name, p.time_zone
`

const clientBookingRequestColumns = `
	r.id::text, r.auto_service_point_id::text, COALESCE(r.booking_resource_id::text, ''),
	COALESCE(r.service_id::text, ''), r.client_id::text, r.customer_name, r.customer_phone,
	r.vehicle_description, r.comment, lower(r.desired_time_range), upper(r.desired_time_range),
	CASE WHEN r.proposed_time_range IS NULL THEN NULL ELSE lower(r.proposed_time_range) END,
	CASE WHEN r.proposed_time_range IS NULL THEN NULL ELSE upper(r.proposed_time_range) END,
	CASE WHEN r.agreed_time_range IS NULL THEN NULL ELSE lower(r.agreed_time_range) END,
	CASE WHEN r.agreed_time_range IS NULL THEN NULL ELSE upper(r.agreed_time_range) END,
	r.status, r.decision_comment, r.version, r.created_at, r.updated_at,
	COALESCE(s.name, ''), p.name, p.time_zone
`

func listClientBookings(ctx context.Context, db dbQuerier, clientID string) ([]Booking, error) {
	rows, err := db.Query(ctx, `
		SELECT `+clientBookingColumns+`
		FROM bookings b
		JOIN auto_service_points p ON p.id = b.auto_service_point_id
		LEFT JOIN services s ON s.id = b.service_id
		WHERE b.client_id = $1::uuid
		ORDER BY b.created_at DESC, b.id DESC
	`, clientID)
	if err != nil {
		return nil, fmt.Errorf("list client bookings: %w", err)
	}
	defer rows.Close()

	items := make([]Booking, 0)
	for rows.Next() {
		item, err := scanClientBooking(rows)
		if err != nil {
			return nil, fmt.Errorf("scan client booking: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate client bookings: %w", err)
	}
	return items, nil
}

func listClientBookingRequests(ctx context.Context, db dbQuerier, clientID string) ([]BookingRequest, error) {
	rows, err := db.Query(ctx, `
		SELECT `+clientBookingRequestColumns+`
		FROM booking_requests r
		JOIN auto_service_points p ON p.id = r.auto_service_point_id
		LEFT JOIN services s ON s.id = r.service_id
		WHERE r.client_id = $1::uuid
		ORDER BY r.created_at DESC, r.id DESC
	`, clientID)
	if err != nil {
		return nil, fmt.Errorf("list client booking requests: %w", err)
	}
	defer rows.Close()

	items := make([]BookingRequest, 0)
	for rows.Next() {
		item, err := scanClientBookingRequest(rows)
		if err != nil {
			return nil, fmt.Errorf("scan client booking request: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate client booking requests: %w", err)
	}
	return items, nil
}

func scanClientBooking(row pgx.Row) (Booking, error) {
	var item Booking
	err := row.Scan(
		&item.ID, &item.AutoServicePointID, &item.BookingResourceID, &item.SlotID,
		&item.ServiceID, &item.ClientID, &item.CustomerName, &item.CustomerPhone,
		&item.VehicleDescription, &item.Comment, &item.StartsAt, &item.EndsAt,
		&item.Status, &item.CancellationReason, &item.CancelledAt, &item.Version,
		&item.CreatedAt, &item.UpdatedAt, &item.ServiceName, &item.ServicePointName, &item.TimeZone,
	)
	return item, err
}

func scanClientBookingRequest(row pgx.Row) (BookingRequest, error) {
	var item BookingRequest
	err := row.Scan(
		&item.ID, &item.AutoServicePointID, &item.BookingResourceID, &item.ServiceID,
		&item.ClientID, &item.CustomerName, &item.CustomerPhone, &item.VehicleDescription,
		&item.Comment, &item.DesiredStartsAt, &item.DesiredEndsAt,
		&item.ProposedStartsAt, &item.ProposedEndsAt, &item.AgreedStartsAt, &item.AgreedEndsAt,
		&item.Status, &item.DecisionComment, &item.Version, &item.CreatedAt, &item.UpdatedAt,
		&item.ServiceName, &item.ServicePointName, &item.TimeZone,
	)
	return item, err
}
