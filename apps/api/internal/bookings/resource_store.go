package bookings

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

const mainLocalBookingResourceName = "Основной пост"

// lockBookingPoint serializes bookings and schedule changes of one service.
func lockBookingPoint(ctx context.Context, db dbQuerier, pointID string) error {
	var id string
	err := db.QueryRow(ctx, `
		SELECT id::text FROM auto_service_points
		WHERE id = $1::uuid AND is_active
		FOR NO KEY UPDATE
	`, pointID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("Auto service point not found")
	}
	if err != nil {
		return fmt.Errorf("lock booking point: %w", err)
	}
	return nil
}

// ensureMainResource creates the default resource when a booking or a saved
// schedule first needs it.
func ensureMainResource(ctx context.Context, db dbQuerier, pointID string) (string, error) {
	if _, err := db.Exec(ctx, `
		INSERT INTO booking_resources (auto_service_point_id, name, kind)
		VALUES ($1::uuid, $2, 'post')
		ON CONFLICT (auto_service_point_id, name) DO NOTHING
	`, pointID, mainLocalBookingResourceName); err != nil {
		return "", fmt.Errorf("ensure main booking resource: %w", err)
	}
	var resourceID string
	err := db.QueryRow(ctx, `
		SELECT id::text FROM booking_resources
		WHERE auto_service_point_id = $1::uuid AND name = $2 AND is_active
	`, pointID, mainLocalBookingResourceName).Scan(&resourceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", notFound("Main booking resource not found")
	}
	if err != nil {
		return "", fmt.Errorf("load main booking resource: %w", err)
	}
	return resourceID, nil
}
