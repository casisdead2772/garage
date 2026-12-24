package outbox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"runtime/debug"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	pollInterval    = time.Second
	recoverInterval = time.Minute
	// handleTimeout bounds one attempt. It must stay far below stuckAfter.
	handleTimeout = 15 * time.Second
	stuckAfter    = 3 * time.Minute
	keepFinished  = 30 * 24 * time.Hour
)

// retryDelays grow from seconds to hours; after the last one the event becomes a dead letter.
var retryDelays = []time.Duration{
	10 * time.Second, 30 * time.Second, 2 * time.Minute, 10 * time.Minute,
	30 * time.Minute, time.Hour, 3 * time.Hour,
}

// MaxAttempts is the number of attempts before an event becomes a dead letter.
var MaxAttempts = len(retryDelays) + 1

// The errors below tell the queue what to do. Any other error is retried.
type (
	skipError      struct{ reason string }
	postponeError  struct{ until time.Time }
	permanentError struct{ err error }
	retryError     struct {
		err   error
		after time.Duration
	}
)

func (e skipError) Error() string      { return "skipped: " + e.reason }
func (e postponeError) Error() string  { return "postponed" }
func (e permanentError) Error() string { return e.err.Error() }
func (e permanentError) Unwrap() error { return e.err }
func (e retryError) Error() string     { return e.err.Error() }
func (e retryError) Unwrap() error     { return e.err }

// Skip finishes the event without doing anything: it is no longer relevant.
func Skip(reason string) error { return skipError{reason} }

// Postpone returns the event to the queue without counting an attempt.
func Postpone(until time.Time) error { return postponeError{until} }

// Permanent makes the event a dead letter at once: a retry cannot help.
func Permanent(err error) error { return permanentError{err} }

// RetryAfter retries not earlier than the channel asked for.
func RetryAfter(err error, after time.Duration) error { return retryError{err, after} }

// Handler runs outside a transaction and may be called again for the same event.
// The text of its error is stored and logged, so it must not contain personal data.
type Handler func(ctx context.Context, event Event) error

// Lane handles a part of the event types one after another, independently of
// other lanes: a slow SMS gateway does not delay Telegram.
type Lane struct {
	Name    string
	Types   []string
	Workers int
	Handle  Handler
}

type Queue struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
	lanes  []Lane
}

func NewQueue(pool *pgxpool.Pool, logger *slog.Logger, lanes ...Lane) *Queue {
	return &Queue{pool: pool, logger: logger, lanes: lanes}
}

// Run works until ctx is cancelled, then finishes the events in progress.
func (q *Queue) Run(ctx context.Context) {
	var group sync.WaitGroup
	for _, lane := range q.lanes {
		for range max(1, lane.Workers) {
			group.Go(func() { q.runLane(ctx, lane) })
		}
	}
	group.Go(func() { q.maintain(ctx) })
	group.Wait()
}

func (q *Queue) runLane(ctx context.Context, lane Lane) {
	for ctx.Err() == nil {
		worked, err := q.Work(ctx, lane)
		if err != nil && ctx.Err() == nil {
			q.logger.Error("outbox queue failed", slog.String("lane", lane.Name), slog.String("error", err.Error()))
		}
		if !worked || err != nil {
			sleep(ctx, pollInterval)
		}
	}
}

func (q *Queue) maintain(ctx context.Context) {
	for ctx.Err() == nil {
		if err := q.Recover(ctx); err != nil && ctx.Err() == nil {
			q.logger.Error("outbox recovery failed", slog.String("error", err.Error()))
		}
		sleep(ctx, recoverInterval)
	}
}

// Work handles one event of the lane and reports false when none is due.
func (q *Queue) Work(ctx context.Context, lane Lane) (bool, error) {
	event, err := q.claim(ctx, lane.Types)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("claim event: %w", err)
	}
	// Shutdown lets a started event finish: a sent message must be marked as sent.
	handleCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), handleTimeout)
	defer cancel()
	result := q.handle(handleCtx, lane, event)
	finishCtx, cancelFinish := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancelFinish()
	return true, q.finish(finishCtx, event, result)
}

func (q *Queue) handle(ctx context.Context, lane Lane, event Event) (err error) {
	defer func() {
		if value := recover(); value != nil {
			q.logger.Error("outbox handler panicked", slog.String("event_type", event.Type), slog.String("stack", string(debug.Stack())))
			err = errors.New("handler panicked")
		}
	}()
	return lane.Handle(ctx, event)
}

func (q *Queue) claim(ctx context.Context, types []string) (Event, error) {
	var event Event
	err := q.pool.QueryRow(ctx, `
		UPDATE outbox_events SET status = 'processing', attempts = attempts + 1, locked_at = now()
		WHERE id = (
			SELECT id FROM outbox_events
			WHERE status = 'pending' AND available_at <= now() AND event_type = ANY($1)
			ORDER BY available_at, created_at
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		RETURNING id::text, event_type, deduplication_key, payload, attempts
	`, types).Scan(&event.ID, &event.Type, &event.Key, &event.Payload, &event.Attempt)
	return event, err
}

func (q *Queue) finish(ctx context.Context, event Event, result error) error {
	var (
		skip      skipError
		postpone  postponeError
		permanent permanentError
	)
	switch {
	case result == nil:
		return q.update(ctx, event, `status = 'delivered', delivered_at = now(), last_error = ''`)
	case errors.As(result, &skip):
		return q.update(ctx, event, `status = 'skipped', last_error = $3`, skip.reason)
	case errors.As(result, &postpone):
		return q.update(ctx, event, `status = 'pending', attempts = attempts - 1, available_at = $3`, postpone.until)
	case errors.As(result, &permanent) || event.Attempt >= MaxAttempts:
		q.logger.Error("outbox event is a dead letter",
			slog.String("event_id", event.ID), slog.String("event_type", event.Type),
			slog.Int("attempts", event.Attempt), slog.String("error", result.Error()))
		return q.update(ctx, event, `status = 'dead_letter', last_error = $3`, result.Error())
	}
	delay := RetryDelay(event.Attempt)
	var retry retryError
	if errors.As(result, &retry) {
		delay = max(delay, retry.after)
	}
	q.logger.Warn("outbox event will be retried",
		slog.String("event_id", event.ID), slog.String("event_type", event.Type),
		slog.Int("attempt", event.Attempt), slog.Duration("delay", delay), slog.String("error", result.Error()))
	return q.update(ctx, event, `status = 'pending', available_at = now() + $3::interval, last_error = $4`, delay, result.Error())
}

// update writes the result only while this worker still owns the event.
func (q *Queue) update(ctx context.Context, event Event, set string, args ...any) error {
	_, err := q.pool.Exec(ctx, `
		UPDATE outbox_events SET locked_at = NULL, `+set+`
		WHERE id = $1::uuid AND status = 'processing' AND attempts = $2
	`, append([]any{event.ID, event.Attempt}, args...)...)
	if err != nil {
		return fmt.Errorf("save event result: %w", err)
	}
	return nil
}

// RetryDelay is the pause after the given attempt, with up to 20% added so that
// events that failed together do not come back together.
func RetryDelay(attempt int) time.Duration {
	delay := retryDelays[min(max(attempt, 1), len(retryDelays))-1]
	return delay + rand.N(delay/5)
}

// Recover returns events of dead workers to the queue and forgets old finished ones.
// An event that keeps killing its worker ends as a dead letter too.
func (q *Queue) Recover(ctx context.Context) error {
	recovered, err := q.pool.Exec(ctx, `
		UPDATE outbox_events
		SET status = CASE WHEN attempts >= $2 THEN 'dead_letter' ELSE 'pending' END,
			available_at = now(), locked_at = NULL, last_error = 'the worker stopped before it finished'
		WHERE status = 'processing' AND locked_at < now() - $1::interval
	`, stuckAfter, MaxAttempts)
	if err != nil {
		return fmt.Errorf("recover stuck events: %w", err)
	}
	if count := recovered.RowsAffected(); count > 0 {
		q.logger.Warn("recovered stuck outbox events", slog.Int64("count", count))
	}
	// A maintenance state may last for months, and its event is what prevents a repeat.
	if _, err := q.pool.Exec(ctx, `
		DELETE FROM outbox_events
		WHERE status IN ('delivered', 'skipped') AND event_type <> $2 AND created_at < now() - $1::interval
	`, keepFinished, MaintenanceDue); err != nil {
		return fmt.Errorf("delete old events: %w", err)
	}
	return nil
}

func sleep(ctx context.Context, duration time.Duration) {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}
