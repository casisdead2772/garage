package bookings

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// CompleteVisit closes a confirmed visit on behalf of the service and releases
// its time. The caller checks access, sends the message about the result and
// runs it in the transaction of the work report.
func CompleteVisit(ctx context.Context, tx pgx.Tx, record BookedRecord, id, userID string) error {
	return closeVisit(ctx, tx, record, id, userID, "completed")
}

// closeVisit sets the final status of a confirmed visit: completed or no_show.
func closeVisit(ctx context.Context, tx pgx.Tx, record BookedRecord, id, userID, target string) error {
	table, timeRange := "bookings", "time_range"
	if record == BookedByRequest {
		table, timeRange = "booking_requests", "agreed_time_range"
	}
	entry := HistoryEntry{FromStatus: "confirmed", ToStatus: target}
	var status string
	var version int
	if err := tx.QueryRow(ctx, `SELECT status, version FROM `+table+` WHERE id = $1::uuid FOR UPDATE`, id).Scan(&status, &version); err != nil {
		return fmt.Errorf("lock %s to close: %w", record, err)
	}
	if status != "confirmed" {
		return asHTTPError(conflict("Only a confirmed visit can be completed"))
	}
	if err := tx.QueryRow(ctx, `
		UPDATE `+table+` SET status = $2, version = version + 1, updated_at = now()
		WHERE id = $1::uuid
		RETURNING version, lower(`+timeRange+`), upper(`+timeRange+`)
	`, id, target).Scan(&version, &entry.StartsAt, &entry.EndsAt); err != nil {
		return fmt.Errorf("close %s: %w", record, err)
	}
	entry.FromStartsAt, entry.FromEndsAt = &entry.StartsAt, &entry.EndsAt
	if err := AddHistory(ctx, tx, record, id, version, byService(userID), entry); err != nil {
		return err
	}
	return SyncBookedInterval(ctx, tx, record, id)
}
