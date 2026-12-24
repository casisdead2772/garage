package bookings

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Sides that can change a booking or a request. A Telegram button counts as
// the member of the service who pressed it.
const (
	SideClient        = "client"
	SideService       = "service"
	SideAdministrator = "administrator"
	SideSystem        = "system"
)

// Author is who made a change. UserID is empty for the system.
type Author struct {
	Side   string
	UserID string
}

func byClient(userID string) Author { return Author{Side: SideClient, UserID: userID} }

func byService(userID string) Author { return Author{Side: SideService, UserID: userID} }

// HistoryEntry is one change of the status or the time.
type HistoryEntry struct {
	Side string `json:"side"`
	// ActorName is a member of the service and is shown only to the service.
	ActorName string `json:"actor_name,omitempty"`
	// FromStatus and the earlier time are empty when the record was created.
	FromStatus   string     `json:"from_status"`
	ToStatus     string     `json:"to_status"`
	FromStartsAt *time.Time `json:"from_starts_at"`
	FromEndsAt   *time.Time `json:"from_ends_at"`
	StartsAt     time.Time  `json:"starts_at"`
	EndsAt       time.Time  `json:"ends_at"`
	Reason       string     `json:"reason"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (record BookedRecord) historyTable() (table, reference string) {
	if record == BookedByRequest {
		return "booking_request_status_history", "booking_request_id"
	}
	return "booking_status_history", "booking_id"
}

// AddHistory saves one change. Call it in the transaction of every change of
// the status or the time, with the version that the record has after it. The
// side, name and creation time of the entry are not read.
func AddHistory(ctx context.Context, db dbQuerier, record BookedRecord, id string, version int, author Author, entry HistoryEntry) error {
	table, reference := record.historyTable()
	if _, err := db.Exec(ctx, `
		INSERT INTO `+table+` (
			`+reference+`, version, actor_side, actor_id, from_status, to_status,
			from_time_range, to_time_range, reason
		) VALUES (
			$1::uuid, $2, $3, NULLIF($4, '')::uuid, NULLIF($5, ''), $6,
			CASE WHEN $7::timestamptz IS NOT NULL THEN tstzrange($7, $8, '[)') END, tstzrange($9, $10, '[)'), $11
		)
	`, id, version, author.Side, author.UserID, entry.FromStatus, entry.ToStatus,
		entry.FromStartsAt, entry.FromEndsAt, entry.StartsAt, entry.EndsAt, entry.Reason); err != nil {
		return fmt.Errorf("add %s history: %w", record, err)
	}
	return nil
}

func listHistory(ctx context.Context, db dbQuerier, record BookedRecord, id string, withNames bool) ([]HistoryEntry, error) {
	table, reference := record.historyTable()
	rows, err := db.Query(ctx, `
		SELECT h.actor_side, CASE WHEN $2 AND h.actor_side = 'service' THEN COALESCE(u.display_name, '') ELSE '' END,
			COALESCE(h.from_status, ''), h.to_status,
			lower(h.from_time_range), upper(h.from_time_range), lower(h.to_time_range), upper(h.to_time_range),
			h.reason, h.created_at
		FROM `+table+` h
		LEFT JOIN users u ON u.id = h.actor_id
		WHERE h.`+reference+` = $1::uuid
		ORDER BY h.version
	`, id, withNames)
	if err != nil {
		return nil, fmt.Errorf("list %s history: %w", record, err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (HistoryEntry, error) {
		var item HistoryEntry
		err := row.Scan(&item.Side, &item.ActorName, &item.FromStatus, &item.ToStatus,
			&item.FromStartsAt, &item.FromEndsAt, &item.StartsAt, &item.EndsAt, &item.Reason, &item.CreatedAt)
		return item, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan %s history: %w", record, err)
	}
	return items, nil
}

// ListClientHistory shows the changes of the client's own record without the
// names of the staff.
func (s *service) ListClientHistory(ctx context.Context, clientID string, record BookedRecord, id string) ([]HistoryEntry, error) {
	if err := s.requireRecord(ctx, record, id, clientScope(clientID)); err != nil {
		return nil, err
	}
	return listHistory(ctx, s.pool, record, id, false)
}

func (s *service) ListPointHistory(ctx context.Context, userID, pointID string, record BookedRecord, id string) ([]HistoryEntry, error) {
	if err := requirePointRole(ctx, s.pool, pointID, userID, bookingRoles); err != nil {
		return nil, err
	}
	if err := s.requireRecord(ctx, record, id, pointScope(pointID)); err != nil {
		return nil, err
	}
	return listHistory(ctx, s.pool, record, id, true)
}

func (s *service) requireRecord(ctx context.Context, record BookedRecord, id string, scope recordScope) error {
	var err error
	if record == BookedByRequest {
		_, err = loadBookingRequest(ctx, s.pool, id, scope, false)
	} else {
		_, err = loadBooking(ctx, s.pool, id, scope, false)
	}
	return err
}
