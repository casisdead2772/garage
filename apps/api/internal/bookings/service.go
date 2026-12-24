package bookings

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type service struct {
	pool *pgxpool.Pool
}

func newService(pool *pgxpool.Pool) *service {
	return &service{pool: pool}
}

// inTx commits only when change succeeds and reports overlaps as conflicts.
func inTx[T any](ctx context.Context, pool *pgxpool.Pool, operation string, change func(pgx.Tx) (T, error)) (T, error) {
	var none T
	tx, err := pool.Begin(ctx)
	if err != nil {
		return none, fmt.Errorf("%s: begin: %w", operation, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := change(tx)
	if err != nil {
		return none, mapBookingWriteError(operation, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return none, mapBookingWriteError(operation+": commit", err)
	}
	return result, nil
}
