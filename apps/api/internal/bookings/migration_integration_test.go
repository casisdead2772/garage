package bookings_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLocalBookingSkeletonMigrationRepeatAndRollback(t *testing.T) {
	pool := localBookingTestPool(t)
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	newPoint := func(mode string, active bool) string {
		t.Helper()
		var id string
		if err := tx.QueryRow(ctx, `
			INSERT INTO auto_service_points (name, category, location, booking_mode, is_active)
			VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography, $2, $3)
			RETURNING id::text
		`, fmt.Sprintf("local-booking-migration-%d-%d", time.Now().UnixNano(), time.Now().UnixNano()%1000), mode, active).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	plainID := newPoint("none", true)
	customID := newPoint("request", true)
	inactiveID := newPoint("slots", false)

	var customServiceID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO services (auto_service_point_id, name, description, duration_minutes)
		VALUES ($1::uuid, 'Обслуживание автомобиля', 'Пользовательское описание', 90)
		RETURNING id::text
	`, customID).Scan(&customServiceID); err != nil {
		t.Fatal(err)
	}
	var customResourceID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO booking_resources (auto_service_point_id, name, kind)
		VALUES ($1::uuid, 'Основной пост', 'post') RETURNING id::text
	`, customID).Scan(&customResourceID); err != nil {
		t.Fatal(err)
	}
	var customScheduleID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO schedules (
			booking_resource_id, weekday, opens_at, closes_at, time_zone, slot_duration_minutes
		) VALUES ($1::uuid, 0, '10:00', '17:00', 'UTC', 30)
		RETURNING id::text
	`, customResourceID).Scan(&customScheduleID); err != nil {
		t.Fatal(err)
	}

	upSQL := readLocalMigration(t, "000011_local_booking_skeleton.up.sql")
	for attempt := 1; attempt <= 2; attempt++ {
		if _, err := tx.Exec(ctx, upSQL); err != nil {
			t.Fatalf("apply local booking up migration, attempt %d: %v", attempt, err)
		}
	}

	assertMode := func(pointID, expected string) {
		t.Helper()
		var actual string
		if err := tx.QueryRow(ctx, `SELECT booking_mode FROM auto_service_points WHERE id = $1::uuid`, pointID).Scan(&actual); err != nil {
			t.Fatal(err)
		}
		if actual != expected {
			t.Fatalf("point %s mode = %s, want %s", pointID, actual, expected)
		}
	}
	assertMode(plainID, "both")
	assertMode(customID, "both")
	assertMode(inactiveID, "slots")

	var serviceCount, resourceCount, scheduleCount, slotCount int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM services WHERE auto_service_point_id = $1::uuid`, plainID).Scan(&serviceCount); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM booking_resources WHERE auto_service_point_id = $1::uuid`, plainID).Scan(&resourceCount); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `
		SELECT count(*) FROM schedules s JOIN booking_resources r ON r.id = s.booking_resource_id
		WHERE r.auto_service_point_id = $1::uuid
	`, plainID).Scan(&scheduleCount); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `
		SELECT count(*) FROM slots s JOIN booking_resources r ON r.id = s.booking_resource_id
		WHERE r.auto_service_point_id = $1::uuid
	`, plainID).Scan(&slotCount); err != nil {
		t.Fatal(err)
	}
	if serviceCount != 1 || resourceCount != 1 || scheduleCount != 5 || slotCount == 0 {
		t.Fatalf("unexpected seeded counts: services=%d resources=%d schedules=%d slots=%d", serviceCount, resourceCount, scheduleCount, slotCount)
	}

	var duration int
	var description string
	if err := tx.QueryRow(ctx, `SELECT duration_minutes, description FROM services WHERE id = $1::uuid`, customServiceID).Scan(&duration, &description); err != nil {
		t.Fatal(err)
	}
	if duration != 90 || description != "Пользовательское описание" {
		t.Fatalf("user service was overwritten: duration=%d description=%q", duration, description)
	}
	var opensAt string
	if err := tx.QueryRow(ctx, `SELECT opens_at::text FROM schedules WHERE id = $1::uuid`, customScheduleID).Scan(&opensAt); err != nil {
		t.Fatal(err)
	}
	if opensAt != "10:00:00" {
		t.Fatalf("user schedule was overwritten: opens_at=%s", opensAt)
	}
	var inactiveServices int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM services WHERE auto_service_point_id = $1::uuid`, inactiveID).Scan(&inactiveServices); err != nil {
		t.Fatal(err)
	}
	if inactiveServices != 0 {
		t.Fatal("inactive point must not be seeded")
	}

	if _, err := tx.Exec(ctx, readLocalMigration(t, "000011_local_booking_skeleton.down.sql")); err != nil {
		t.Fatalf("apply local booking down migration: %v", err)
	}
	assertMode(plainID, "none")
	assertMode(customID, "request")
	assertMode(inactiveID, "slots")
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM services WHERE auto_service_point_id = $1::uuid`, plainID).Scan(&serviceCount); err != nil {
		t.Fatal(err)
	}
	if serviceCount != 1 {
		t.Fatal("safe down migration must not delete seeded service data")
	}
	var stateTable *string
	if err := tx.QueryRow(ctx, `SELECT to_regclass('public.local_booking_skeleton_modes')::text`).Scan(&stateTable); err != nil {
		t.Fatal(err)
	}
	if stateTable != nil {
		t.Fatal("down migration must remove its bookkeeping table")
	}
}

func readLocalMigration(t *testing.T, name string) string {
	t.Helper()
	contents, err := os.ReadFile("../../migrations/" + name)
	if err != nil {
		t.Fatal(err)
	}
	statement := strings.ReplaceAll(string(contents), "BEGIN;", "")
	statement = strings.ReplaceAll(statement, "COMMIT;", "")
	return statement
}
