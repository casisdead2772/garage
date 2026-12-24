package favorites

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var errServicePointNotFound = errors.New("active auto service point not found")

type postgresStore struct {
	pool *pgxpool.Pool
}

func newPostgresStore(pool *pgxpool.Pool) *postgresStore {
	return &postgresStore{pool: pool}
}

func (s *postgresStore) List(ctx context.Context, userID string) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT f.service_point_id::text
		FROM service_favorites f
		JOIN auto_service_points s ON s.id = f.service_point_id AND s.is_active
		WHERE f.user_id = $1::uuid
		ORDER BY f.created_at DESC, f.service_point_id
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list service favorites: %w", err)
	}
	defer rows.Close()

	items := make([]string, 0)
	for rows.Next() {
		var pointID string
		if err := rows.Scan(&pointID); err != nil {
			return nil, fmt.Errorf("scan service favorite: %w", err)
		}
		items = append(items, pointID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate service favorites: %w", err)
	}
	return items, nil
}

func (s *postgresStore) Add(ctx context.Context, userID, pointID string) error {
	var active bool
	err := s.pool.QueryRow(ctx, `
		WITH active_point AS (
			SELECT id
			FROM auto_service_points
			WHERE id = $2::uuid AND is_active
		), inserted AS (
			INSERT INTO service_favorites (user_id, service_point_id)
			SELECT $1::uuid, id
			FROM active_point
			ON CONFLICT (user_id, service_point_id) DO NOTHING
			RETURNING service_point_id
		)
		SELECT EXISTS (SELECT 1 FROM active_point)
	`, userID, pointID).Scan(&active)
	if err != nil {
		return fmt.Errorf("add service favorite: %w", err)
	}
	if !active {
		return errServicePointNotFound
	}
	return nil
}

func (s *postgresStore) Remove(ctx context.Context, userID, pointID string) error {
	if _, err := s.pool.Exec(ctx, `
		DELETE FROM service_favorites
		WHERE user_id = $1::uuid AND service_point_id = $2::uuid
	`, userID, pointID); err != nil {
		return fmt.Errorf("remove service favorite: %w", err)
	}
	return nil
}
