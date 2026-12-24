package bookings

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

const idempotencyTTL = 24 * time.Hour

type storedIdempotentResponse struct {
	status int
	body   []byte
}

func beginIdempotency(ctx context.Context, tx pgx.Tx, userID, key, operation string, input any) (*storedIdempotentResponse, error) {
	if !uuidPattern.MatchString(key) {
		return nil, badRequest("Idempotency-Key must be a UUID")
	}
	canonical, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode idempotent request: %w", err)
	}
	requestHash := sha256.Sum256(canonical)

	reserved, err := reserveIdempotencyKey(ctx, tx, userID, key, operation, requestHash[:], idempotencyTTL)
	if err != nil {
		return nil, fmt.Errorf("reserve idempotency key: %w", err)
	}
	if reserved {
		return nil, nil
	}

	existing, err := loadIdempotencyKey(ctx, tx, userID, key)
	if err != nil {
		return nil, fmt.Errorf("load idempotency key: %w", err)
	}
	if existing.operation != operation || !bytes.Equal(existing.requestHash, requestHash[:]) {
		return nil, conflict("Idempotency-Key was already used for a different request")
	}
	if existing.completedAt == nil || existing.status == nil {
		return nil, conflict("The previous request is still being processed")
	}
	return &storedIdempotentResponse{status: *existing.status, body: existing.body}, nil
}

func completeIdempotency(ctx context.Context, tx pgx.Tx, userID, key string, status int, response any) error {
	body, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("encode idempotent response: %w", err)
	}
	if err := storeIdempotentResponse(ctx, tx, userID, key, status, body); err != nil {
		return fmt.Errorf("complete idempotency key: %w", err)
	}
	return nil
}

func replayIdempotency(ctx context.Context, tx pgx.Tx, stored *storedIdempotentResponse) error {
	if stored == nil {
		return nil
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit idempotent replay: %w", err)
	}
	return nil
}
