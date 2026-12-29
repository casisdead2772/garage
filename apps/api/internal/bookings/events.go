package bookings

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"pasat/apps/api/internal/outbox"
)

// recordBooking writes the history and the event of a change in its
// transaction, so that a rollback leaves nothing to show or to send. A new
// booking has no earlier state.
func recordBooking(ctx context.Context, tx pgx.Tx, eventType string, author Author, before *Booking, after Booking) error {
	entry := HistoryEntry{ToStatus: after.Status, StartsAt: after.StartsAt, EndsAt: after.EndsAt, Reason: after.CancellationReason}
	var movedFrom *time.Time
	if before != nil {
		entry.FromStatus, entry.FromStartsAt, entry.FromEndsAt = before.Status, &before.StartsAt, &before.EndsAt
		if eventType == outbox.BookingMoved {
			movedFrom = &before.StartsAt
		}
	}
	if err := AddHistory(ctx, tx, BookedByBooking, after.ID, after.Version, author, entry); err != nil {
		return err
	}
	// Nobody waits for a message about a visit that the service added itself.
	if after.ClientID == "" {
		return nil
	}
	return outbox.AddVisit(ctx, tx, eventType, outbox.Visit{
		Record: outbox.AggregateBooking, RecordID: after.ID, PointID: after.AutoServicePointID,
		ClientID: after.ClientID, Version: after.Version, ByClient: author.Side == SideClient,
		StartsAt: after.StartsAt, PreviousStartsAt: movedFrom,
	})
}

func recordRequest(ctx context.Context, tx pgx.Tx, eventType string, author Author, before *BookingRequest, after BookingRequest) error {
	current := after.currentTime()
	entry := HistoryEntry{ToStatus: after.Status, StartsAt: current.start, EndsAt: current.end}
	// A confirmed request still holds the comment of an earlier proposal.
	if after.Status != "confirmed" {
		entry.Reason = after.DecisionComment
	}
	var movedFrom *time.Time
	if before != nil {
		earlier := before.currentTime()
		entry.FromStatus, entry.FromStartsAt, entry.FromEndsAt = before.Status, &earlier.start, &earlier.end
		if eventType == outbox.RequestMoved {
			movedFrom = &earlier.start
		}
	}
	if err := AddHistory(ctx, tx, BookedByRequest, after.ID, after.Version, author, entry); err != nil {
		return err
	}
	return outbox.AddVisit(ctx, tx, eventType, outbox.Visit{
		Record: outbox.AggregateRequest, RecordID: after.ID, PointID: after.AutoServicePointID,
		ClientID: after.ClientID, Version: after.Version, ByClient: author.Side == SideClient,
		StartsAt: current.start, PreviousStartsAt: movedFrom,
	})
}

// recordRequestChange names the event by the new status: every status of an
// existing request is reached by one kind of change on each side.
func recordRequestChange(ctx context.Context, tx pgx.Tx, author Author, before, after BookingRequest) error {
	eventType := ""
	switch after.Status {
	case "confirmed":
		eventType = outbox.RequestConfirmed
		if author.Side == SideClient {
			eventType = outbox.RequestAccepted
		}
	case "proposed":
		eventType = outbox.RequestProposed
	case "rejected":
		eventType = outbox.RequestRejected
	case "cancelled":
		eventType = outbox.RequestCancelled
	case "pending":
		eventType = outbox.RequestMoved
	default:
		return fmt.Errorf("no event for a booking request with status %q", after.Status)
	}
	return recordRequest(ctx, tx, eventType, author, &before, after)
}

// currentTime is the time that the two sides are talking about now. A closed
// request keeps the last time that was agreed or offered.
func (r BookingRequest) currentTime() interval {
	switch {
	case r.Status != "pending" && r.Status != "proposed" && r.AgreedStartsAt != nil && r.AgreedEndsAt != nil:
		return interval{start: *r.AgreedStartsAt, end: *r.AgreedEndsAt}
	case r.Status != "pending" && r.ProposedStartsAt != nil && r.ProposedEndsAt != nil:
		return interval{start: *r.ProposedStartsAt, end: *r.ProposedEndsAt}
	default:
		return interval{start: r.DesiredStartsAt, end: r.DesiredEndsAt}
	}
}
