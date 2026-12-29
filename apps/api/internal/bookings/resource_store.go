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

// setPosts brings the number of active posts to count and returns them, the main
// one first. A post that is switched off keeps its bookings. Zero changes nothing.
func setPosts(ctx context.Context, db dbQuerier, pointID, mainID string, count int) ([]string, error) {
	list := func(active bool) ([]string, error) {
		rows, err := db.Query(ctx, `
			SELECT id::text FROM booking_resources
			WHERE auto_service_point_id = $1::uuid AND is_active = $2 AND id <> $3::uuid
			ORDER BY created_at, id
		`, pointID, active, mainID)
		if err != nil {
			return nil, fmt.Errorf("list posts: %w", err)
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, fmt.Errorf("scan posts: %w", err)
		}
		return ids, nil
	}
	setActive := func(id string, active bool) error {
		if _, err := db.Exec(ctx, `UPDATE booking_resources SET is_active = $2, updated_at = now() WHERE id = $1::uuid`, id, active); err != nil {
			return fmt.Errorf("switch post: %w", err)
		}
		return nil
	}
	others, err := list(true)
	if err != nil || count == 0 {
		return append([]string{mainID}, others...), err
	}
	for len(others) > count-1 {
		last := len(others) - 1
		if err := setActive(others[last], false); err != nil {
			return nil, err
		}
		others = others[:last]
	}
	if len(others) < count-1 {
		spare, err := list(false)
		if err != nil {
			return nil, err
		}
		for _, id := range spare[:min(len(spare), count-1-len(others))] {
			if err := setActive(id, true); err != nil {
				return nil, err
			}
			others = append(others, id)
		}
	}
	for number := 2; len(others) < count-1; number++ {
		var id string
		err := db.QueryRow(ctx, `
			INSERT INTO booking_resources (auto_service_point_id, name, kind) VALUES ($1::uuid, $2, 'post')
			ON CONFLICT (auto_service_point_id, name) DO NOTHING RETURNING id::text
		`, pointID, fmt.Sprintf("Пост %d", number)).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("add post: %w", err)
		}
		others = append(others, id)
	}
	return append([]string{mainID}, others...), nil
}
