// Package outbox is a queue in the database. An event is written in the same
// transaction as the change it describes, and a worker handles it later, so a
// failing channel can neither lose a message nor break the change itself.
//
// Handling is at-least-once: a worker that dies between sending and marking the
// event is followed by another attempt.
package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Querier is a pool, a connection or, for a change with an event, its transaction.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// NewEvent describes one event. Payload must hold identifiers and times rather
// than names or phones: finished events are kept for a while.
type NewEvent struct {
	Type          string
	AggregateType string
	AggregateID   string
	// Key makes the event unique: adding it again changes nothing.
	Key     string
	Payload any
}

// Add reports false when an event with this key already exists.
func Add(ctx context.Context, db Querier, event NewEvent) (bool, error) {
	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return false, fmt.Errorf("encode %s event: %w", event.Type, err)
	}
	result, err := db.Exec(ctx, `
		INSERT INTO outbox_events (event_type, aggregate_type, aggregate_id, deduplication_key, payload)
		VALUES ($1, $2, $3::uuid, $4, $5::jsonb)
		ON CONFLICT (deduplication_key) DO NOTHING
	`, event.Type, event.AggregateType, event.AggregateID, event.Key, string(payload))
	if err != nil {
		return false, fmt.Errorf("add %s event: %w", event.Type, err)
	}
	return result.RowsAffected() == 1, nil
}

// Event is a claimed event.
type Event struct {
	ID      string
	Type    string
	Key     string
	Payload json.RawMessage
	// Attempt counts from 1 and also identifies the claim: a worker that lost
	// the event to recovery cannot overwrite the result of its successor.
	Attempt int
}

// Visit is the payload of every booking and booking request event.
type Visit struct {
	// Record is AggregateBooking or AggregateRequest.
	Record   string `json:"record"`
	RecordID string `json:"record_id"`
	PointID  string `json:"point_id"`
	ClientID string `json:"client_id"`
	Version  int    `json:"version"`
	// ByClient tells which side made the change; the other side is notified.
	ByClient bool      `json:"by_client"`
	StartsAt time.Time `json:"starts_at"`
	// PreviousStartsAt is set when the visit was moved.
	PreviousStartsAt *time.Time `json:"previous_starts_at,omitempty"`
}

const (
	AggregateBooking = "booking"
	AggregateRequest = "booking_request"
)

const (
	BookingCreated   = "booking.created"
	BookingMoved     = "booking.moved"
	BookingCancelled = "booking.cancelled"
	// BookingExtended: the service changed the day when the car should be ready.
	BookingExtended  = "booking.extended"
	RequestCreated   = "request.created"
	RequestConfirmed = "request.confirmed"
	RequestRejected  = "request.rejected"
	RequestProposed  = "request.proposed"
	RequestAccepted  = "request.accepted"
	RequestMoved     = "request.moved"
	RequestCancelled = "request.cancelled"
	// MaintenanceDue is kept forever: it is the memory of a state already reported.
	MaintenanceDue = "maintenance.due"
)

// AddVisit records one change. Every change raises the version, so the pair of
// record and version is the natural key.
func AddVisit(ctx context.Context, db Querier, eventType string, visit Visit) error {
	_, err := Add(ctx, db, NewEvent{
		Type: eventType, AggregateType: visit.Record, AggregateID: visit.RecordID,
		Key:     fmt.Sprintf("%s:%s:v%d", visit.Record, visit.RecordID, visit.Version),
		Payload: visit,
	})
	return err
}
