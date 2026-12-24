package bookings_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"os"

	"pasat/apps/api/internal/bookings"
)

// BenchmarkNearestSlots asks for 50 services, each busy for its first week.
func BenchmarkNearestSlots(b *testing.B) {
	url := os.Getenv("PASAT_TEST_DATABASE_URL")
	if url == "" {
		b.Skip("set PASAT_TEST_DATABASE_URL")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		b.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `
		INSERT INTO auto_service_points (name, category, location, booking_mode, time_zone)
		SELECT 'nearest-benchmark-' || n, 'car_repair', ST_SetSRID(ST_MakePoint(21, 52), 4326)::geography, 'both', 'Europe/Warsaw'
		FROM generate_series(1, 50) n RETURNING id::text
	`)
	if err != nil {
		b.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		b.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		WITH client AS (
			INSERT INTO users (phone) VALUES ('+48999999999') RETURNING id
		), resource AS (
			INSERT INTO booking_resources (auto_service_point_id, name, kind)
			SELECT unnest($1::uuid[]), 'Основной пост', 'post' RETURNING id, auto_service_point_id
		), booking AS (
			INSERT INTO bookings (auto_service_point_id, booking_resource_id, client_id, customer_name, customer_phone, time_range)
			SELECT r.auto_service_point_id, r.id, client.id, 'Клиент', '+48999999999', tstzrange(hour, hour + interval '1 hour', '[)')
			FROM resource r, client, generate_series(date_trunc('hour', now()), now() + interval '7 days', interval '1 hour') hour
			RETURNING id, booking_resource_id, time_range
		), hours AS (
			INSERT INTO schedules (booking_resource_id, weekday, opens_at, closes_at, time_zone, slot_duration_minutes)
			SELECT id, day, '09:00', '18:00', 'Europe/Warsaw', 60 FROM resource, generate_series(0, 6) day
		), member AS (
			INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role)
			SELECT r.auto_service_point_id, client.id, 'owner' FROM resource r, client
		)
		INSERT INTO booking_resource_intervals (booking_resource_id, booking_id, time_range)
		SELECT booking_resource_id, id, time_range FROM booking
	`, ids); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for b.Loop() {
		items, err := bookings.NearestSlots(ctx, tx, ids, 90)
		if err != nil || len(items) != len(ids) {
			b.Fatalf("%d items, %v", len(items), err)
		}
	}
}
