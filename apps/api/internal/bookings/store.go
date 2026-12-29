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

const servicePointColumns = `
	COALESCE(s.name, ''), COALESCE(NULLIF(p.name_ru, ''), p.name), p.time_zone,
	COALESCE(p.phone, ''), COALESCE(p.address, ''),
	ST_Y(p.location::geometry), ST_X(p.location::geometry)
`

const bookingSelect = `
	SELECT b.id::text, b.kind, b.drop_off_until, b.auto_service_point_id::text, COALESCE(b.booking_resource_id::text, ''),
		COALESCE(b.service_id::text, ''), COALESCE(b.client_id::text, ''),
		b.customer_name, b.customer_phone, b.garage_vehicle_id::text, b.vehicle_description,
		b.vehicle_plate, b.comment,
		lower(b.time_range), upper(b.time_range), b.status, b.cancellation_reason,
		b.cancelled_at, b.version, b.created_at, b.updated_at,
		` + servicePointColumns + `
	FROM bookings b
	JOIN auto_service_points p ON p.id = b.auto_service_point_id
	LEFT JOIN services s ON s.id = b.service_id
`

const bookingRequestSelect = `
	SELECT b.id::text, b.auto_service_point_id::text, COALESCE(b.booking_resource_id::text, ''),
		COALESCE(b.service_id::text, ''), b.client_id::text,
		b.customer_name, b.customer_phone, b.garage_vehicle_id::text, b.vehicle_description,
		b.vehicle_plate, b.comment,
		lower(b.desired_time_range), upper(b.desired_time_range),
		lower(b.proposed_time_range), upper(b.proposed_time_range),
		lower(b.agreed_time_range), upper(b.agreed_time_range),
		b.status, b.decision_comment, b.version, b.created_at, b.updated_at,
		` + servicePointColumns + `
	FROM booking_requests b
	JOIN auto_service_points p ON p.id = b.auto_service_point_id
	LEFT JOIN services s ON s.id = b.service_id
`

func scanBooking(row pgx.Row) (Booking, error) {
	var item Booking
	err := row.Scan(
		&item.ID, &item.Kind, &item.DropOffUntil, &item.AutoServicePointID, &item.BookingResourceID,
		&item.ServiceID, &item.ClientID, &item.CustomerName, &item.CustomerPhone,
		&item.GarageVehicleID, &item.VehicleDescription, &item.VehiclePlate, &item.Comment,
		&item.StartsAt, &item.EndsAt, &item.Status, &item.CancellationReason,
		&item.CancelledAt, &item.Version, &item.CreatedAt, &item.UpdatedAt,
		&item.ServiceName, &item.ServicePointName, &item.TimeZone,
		&item.ServicePointPhone, &item.ServicePointAddress,
		&item.ServicePointLatitude, &item.ServicePointLongitude,
	)
	return item, err
}

func scanBookingRequest(row pgx.Row) (BookingRequest, error) {
	var item BookingRequest
	err := row.Scan(
		&item.ID, &item.AutoServicePointID, &item.BookingResourceID, &item.ServiceID,
		&item.ClientID, &item.CustomerName, &item.CustomerPhone,
		&item.GarageVehicleID, &item.VehicleDescription, &item.VehiclePlate, &item.Comment,
		&item.DesiredStartsAt, &item.DesiredEndsAt,
		&item.ProposedStartsAt, &item.ProposedEndsAt, &item.AgreedStartsAt, &item.AgreedEndsAt,
		&item.Status, &item.DecisionComment, &item.Version, &item.CreatedAt, &item.UpdatedAt,
		&item.ServiceName, &item.ServicePointName, &item.TimeZone,
		&item.ServicePointPhone, &item.ServicePointAddress,
		&item.ServicePointLatitude, &item.ServicePointLongitude,
	)
	return item, err
}
