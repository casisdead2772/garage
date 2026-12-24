package bookings

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type idempotencyKey struct {
	operation   string
	requestHash []byte
	status      *int
	body        []byte
	completedAt *time.Time
}

func reserveIdempotencyKey(ctx context.Context, db dbQuerier, userID, key, operation string, requestHash []byte, ttl time.Duration) (bool, error) {
	var id string
	err := db.QueryRow(ctx, `
		INSERT INTO idempotency_keys (owner_user_id, key, operation, request_hash, expires_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, now() + $5::interval)
		ON CONFLICT (owner_user_id, key) DO NOTHING
		RETURNING id::text
	`, userID, key, operation, requestHash, ttl).Scan(&id)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return false, err
}

func loadIdempotencyKey(ctx context.Context, db dbQuerier, userID, key string) (idempotencyKey, error) {
	var stored idempotencyKey
	err := db.QueryRow(ctx, `
		SELECT operation, request_hash, response_status, response_body, completed_at
		FROM idempotency_keys
		WHERE owner_user_id = $1::uuid AND key = $2::uuid
		FOR UPDATE
	`, userID, key).Scan(&stored.operation, &stored.requestHash, &stored.status, &stored.body, &stored.completedAt)
	return stored, err
}

func storeIdempotentResponse(ctx context.Context, db dbQuerier, userID, key string, status int, body []byte) error {
	_, err := db.Exec(ctx, `
		UPDATE idempotency_keys
		SET response_status = $3, response_body = $4, completed_at = now()
		WHERE owner_user_id = $1::uuid AND key = $2::uuid AND completed_at IS NULL
	`, userID, key, status, body)
	return err
}
