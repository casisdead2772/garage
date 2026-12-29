package bookings

import (
	"context"
	"fmt"
)

// BookedRecord is a kind of record that occupies time of a resource.
type BookedRecord string

const (
	BookedByBooking BookedRecord = "booking"
	BookedByRequest BookedRecord = "request"
)

// SyncBookedInterval makes booking_resource_intervals and booking_day_places
// match one booking or request: a confirmed one occupies its time or its days,
// any other status releases them. Call it in the transaction of every change of
// the status, resource or time. The constraints of the tables refuse time and
// places that are already taken.
func SyncBookedInterval(ctx context.Context, db dbQuerier, record BookedRecord, id string) error {
	reference, table, timeRange := "booking_id", "bookings", "time_range"
	if record == BookedByRequest {
		reference, table, timeRange = "booking_request_id", "booking_requests", "agreed_time_range"
	}
	if _, err := db.Exec(ctx, `DELETE FROM booking_resource_intervals WHERE `+reference+` = $1::uuid`, id); err != nil {
		return fmt.Errorf("release booked interval: %w", err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO booking_resource_intervals (booking_resource_id, `+reference+`, time_range)
		SELECT booking_resource_id, id, `+timeRange+` FROM `+table+`
		WHERE id = $1::uuid AND status = 'confirmed' AND booking_resource_id IS NOT NULL
	`, id); err != nil {
		return fmt.Errorf("occupy booked interval: %w", err)
	}
	if record == BookedByBooking {
		return syncDayPlaces(ctx, db, id)
	}
	return nil
}
