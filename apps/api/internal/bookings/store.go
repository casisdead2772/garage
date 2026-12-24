package bookings

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type dbQuerier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

const bookingColumns = `
	id::text, auto_service_point_id::text, booking_resource_id::text,
	COALESCE(slot_id::text, ''), COALESCE(service_id::text, ''), client_id::text,
	customer_name, customer_phone, vehicle_description, comment,
	lower(time_range), upper(time_range), status, cancellation_reason,
	cancelled_at, version, created_at, updated_at
`

const bookingRequestColumns = `
	id::text, auto_service_point_id::text, COALESCE(booking_resource_id::text, ''),
	COALESCE(service_id::text, ''), client_id::text, customer_name, customer_phone,
	vehicle_description, comment, lower(desired_time_range), upper(desired_time_range),
	CASE WHEN proposed_time_range IS NULL THEN NULL ELSE lower(proposed_time_range) END,
	CASE WHEN proposed_time_range IS NULL THEN NULL ELSE upper(proposed_time_range) END,
	CASE WHEN agreed_time_range IS NULL THEN NULL ELSE lower(agreed_time_range) END,
	CASE WHEN agreed_time_range IS NULL THEN NULL ELSE upper(agreed_time_range) END,
	status, decision_comment, version, created_at, updated_at
`

func scanBooking(row pgx.Row) (Booking, error) {
	var item Booking
	err := row.Scan(
		&item.ID, &item.AutoServicePointID, &item.BookingResourceID, &item.SlotID,
		&item.ServiceID, &item.ClientID, &item.CustomerName, &item.CustomerPhone,
		&item.VehicleDescription, &item.Comment, &item.StartsAt, &item.EndsAt,
		&item.Status, &item.CancellationReason, &item.CancelledAt, &item.Version,
		&item.CreatedAt, &item.UpdatedAt,
	)
	return item, err
}

func scanBookingRequest(row pgx.Row) (BookingRequest, error) {
	var item BookingRequest
	err := row.Scan(
		&item.ID, &item.AutoServicePointID, &item.BookingResourceID, &item.ServiceID,
		&item.ClientID, &item.CustomerName, &item.CustomerPhone, &item.VehicleDescription,
		&item.Comment, &item.DesiredStartsAt, &item.DesiredEndsAt,
		&item.ProposedStartsAt, &item.ProposedEndsAt, &item.AgreedStartsAt, &item.AgreedEndsAt,
		&item.Status, &item.DecisionComment, &item.Version, &item.CreatedAt, &item.UpdatedAt,
	)
	return item, err
}
