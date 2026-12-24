package bookings_test

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestLocalBookingScheduleMigrationPreservesCustomAndOccupiedData(t *testing.T) {
	pool := localBookingTestPool(t)
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	newPoint := func(suffix, timeZone string) string {
		t.Helper()
		var id string
		if err := tx.QueryRow(ctx, `
			INSERT INTO auto_service_points (name, category, location, booking_mode, time_zone)
			VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography,
				'both', $2) RETURNING id::text
		`, fmt.Sprintf("local-schedule-migration-%s-%d", suffix, time.Now().UnixNano()), timeZone).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	newResource := func(pointID string) string {
		t.Helper()
		var id string
		if err := tx.QueryRow(ctx, `
			INSERT INTO booking_resources (auto_service_point_id, name, kind)
			VALUES ($1::uuid, 'Основной пост', 'post') RETURNING id::text
		`, pointID).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}

	pointID := newPoint("base", "Europe/Vilnius")
	resourceID := newResource(pointID)
	for weekday := range 5 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO schedules (
				booking_resource_id, weekday, opens_at, closes_at, time_zone,
				slot_duration_minutes, valid_from
			) VALUES ($1::uuid, $2, '09:00', '18:00', 'UTC', 60, current_date)
		`, resourceID, weekday); err != nil {
			t.Fatal(err)
		}
	}
	for _, rule := range []struct {
		weekday int
		opens   string
		closes  string
	}{{0, "08:00", "12:00"}, {0, "13:00", "17:00"}, {5, "10:00", "14:00"}} {
		if _, err := tx.Exec(ctx, `
			INSERT INTO auto_service_point_opening_hours (point_id, weekday, opens_at, closes_at)
			VALUES ($1::uuid, $2, $3::time, $4::time)
		`, pointID, rule.weekday, rule.opens, rule.closes); err != nil {
			t.Fatal(err)
		}
	}

	customPointID := newPoint("custom", "UTC")
	customResourceID := newResource(customPointID)
	if _, err := tx.Exec(ctx, `
		INSERT INTO schedules (
			booking_resource_id, weekday, opens_at, closes_at, time_zone, slot_duration_minutes
		) VALUES ($1::uuid, 0, '10:00', '17:00', 'UTC', 30)
	`, customResourceID); err != nil {
		t.Fatal(err)
	}

	var clientID, serviceID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (phone, display_name) VALUES ($1, 'Миграция') RETURNING id::text
	`, fmt.Sprintf("+48%09d", time.Now().UnixNano()%1000000000)).Scan(&clientID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO services (auto_service_point_id, name, duration_minutes)
		VALUES ($1::uuid, 'Миграционная услуга', 60) RETURNING id::text
	`, pointID).Scan(&serviceID); err != nil {
		t.Fatal(err)
	}
	addSlot := func(startsAt time.Time, blocked bool) string {
		t.Helper()
		var id string
		if err := tx.QueryRow(ctx, `
			INSERT INTO slots (booking_resource_id, time_range, is_blocked)
			VALUES ($1::uuid, tstzrange($2, $3, '[)'), $4) RETURNING id::text
		`, resourceID, startsAt, startsAt.Add(time.Hour), blocked).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	nextMonday := time.Now().UTC().Truncate(24 * time.Hour).Add(72 * time.Hour)
	for nextMonday.Weekday() != time.Monday {
		nextMonday = nextMonday.Add(24 * time.Hour)
	}
	occupiedSlotID := addSlot(nextMonday.Add(12*time.Hour), false)
	freeSlotID := addSlot(nextMonday.Add(26*time.Hour), false)
	blockedSlotID := addSlot(nextMonday.Add(27*time.Hour), true)
	requestSlotID := addSlot(nextMonday.Add(50*time.Hour), false)
	pastSlotID := addSlot(nextMonday.Add(-14*24*time.Hour), false)
	if _, err := tx.Exec(ctx, `
		INSERT INTO bookings (
			auto_service_point_id, booking_resource_id, slot_id, service_id, client_id,
			customer_name, customer_phone, vehicle_description, time_range
		)
		SELECT $1::uuid, $2::uuid, id, $3::uuid, $4::uuid,
			'Бронь', '+48500000001', '', time_range
		FROM slots WHERE id = $5::uuid
	`, pointID, resourceID, serviceID, clientID, occupiedSlotID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO booking_requests (
			auto_service_point_id, booking_resource_id, service_id, client_id,
			customer_name, customer_phone, vehicle_description, desired_time_range,
			agreed_time_range, status, decided_by, decided_at
		)
		SELECT $1::uuid, $2::uuid, $3::uuid, $4::uuid,
			'Заявка', '+48500000001', '', time_range, time_range,
			'confirmed', $4::uuid, now()
		FROM slots WHERE id = $5::uuid
	`, pointID, resourceID, serviceID, clientID, requestSlotID); err != nil {
		t.Fatal(err)
	}

	upSQL := readLocalMigration(t, "000012_local_booking_schedules.up.sql")
	for attempt := 1; attempt <= 2; attempt++ {
		if _, err := tx.Exec(ctx, upSQL); err != nil {
			t.Fatalf("apply booking schedule migration, attempt %d: %v", attempt, err)
		}
	}

	var scheduleCount, customScheduleCount, bookingCount, requestCount int
	if err := tx.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM schedules WHERE booking_resource_id = $1::uuid),
			(SELECT count(*) FROM schedules WHERE booking_resource_id = $2::uuid),
			(SELECT count(*) FROM bookings WHERE auto_service_point_id = $3::uuid),
			(SELECT count(*) FROM booking_requests WHERE auto_service_point_id = $3::uuid)
	`, resourceID, customResourceID, pointID).Scan(
		&scheduleCount, &customScheduleCount, &bookingCount, &requestCount,
	); err != nil {
		t.Fatal(err)
	}
	if scheduleCount != 2 || customScheduleCount != 1 || bookingCount != 1 || requestCount != 1 {
		t.Fatalf("migration counts: schedules=%d custom=%d bookings=%d requests=%d",
			scheduleCount, customScheduleCount, bookingCount, requestCount)
	}
	var mondayHours, saturdayHours, customHours, scheduleTimeZone string
	if err := tx.QueryRow(ctx, `
		SELECT
			(SELECT opens_at::text || '-' || closes_at::text FROM schedules
				WHERE booking_resource_id = $1::uuid AND weekday = 0),
			(SELECT opens_at::text || '-' || closes_at::text FROM schedules
				WHERE booking_resource_id = $1::uuid AND weekday = 5),
			(SELECT opens_at::text || '-' || closes_at::text FROM schedules
				WHERE booking_resource_id = $2::uuid AND weekday = 0),
			(SELECT time_zone FROM schedules WHERE booking_resource_id = $1::uuid AND weekday = 0)
	`, resourceID, customResourceID).Scan(&mondayHours, &saturdayHours, &customHours, &scheduleTimeZone); err != nil {
		t.Fatal(err)
	}
	if mondayHours != "08:00:00-17:00:00" || saturdayHours != "10:00:00-14:00:00" ||
		customHours != "10:00:00-17:00:00" || scheduleTimeZone != "Europe/Vilnius" {
		t.Fatalf("unexpected migrated hours: monday=%s saturday=%s custom=%s zone=%s",
			mondayHours, saturdayHours, customHours, scheduleTimeZone)
	}

	var occupied, free, blocked, requestSlot, past bool
	if err := tx.QueryRow(ctx, `
		SELECT
			EXISTS(SELECT 1 FROM slots WHERE id = $1::uuid),
			EXISTS(SELECT 1 FROM slots WHERE id = $2::uuid),
			EXISTS(SELECT 1 FROM slots WHERE id = $3::uuid AND is_blocked),
			EXISTS(SELECT 1 FROM slots WHERE id = $4::uuid),
			EXISTS(SELECT 1 FROM slots WHERE id = $5::uuid)
	`, occupiedSlotID, freeSlotID, blockedSlotID, requestSlotID, pastSlotID).Scan(
		&occupied, &free, &blocked, &requestSlot, &past,
	); err != nil {
		t.Fatal(err)
	}
	if !occupied || free || !blocked || !requestSlot || !past {
		t.Fatalf("migration slot preservation: occupied=%v free=%v blocked=%v request=%v past=%v",
			occupied, free, blocked, requestSlot, past)
	}
	var baseCustom, explicitCustom bool
	if err := tx.QueryRow(ctx, `
		SELECT
			(SELECT is_custom FROM local_booking_schedule_settings WHERE booking_resource_id = $1::uuid),
			(SELECT is_custom FROM local_booking_schedule_settings WHERE booking_resource_id = $2::uuid)
	`, resourceID, customResourceID).Scan(&baseCustom, &explicitCustom); err != nil {
		t.Fatal(err)
	}
	if baseCustom || !explicitCustom {
		t.Fatalf("migration custom flags: base=%v custom=%v", baseCustom, explicitCustom)
	}
	var slotCount, distinctStarts int
	if err := tx.QueryRow(ctx, `
		SELECT count(*), count(DISTINCT starts_at) FROM slots WHERE booking_resource_id = $1::uuid
	`, resourceID).Scan(&slotCount, &distinctStarts); err != nil {
		t.Fatal(err)
	}
	if slotCount != distinctStarts {
		t.Fatalf("repeated migration created duplicate starts: slots=%d distinct=%d", slotCount, distinctStarts)
	}

	if _, err := tx.Exec(ctx, readLocalMigration(t, "000012_local_booking_schedules.down.sql")); err != nil {
		t.Fatalf("apply booking schedule down migration: %v", err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM bookings WHERE auto_service_point_id = $1::uuid`, pointID).Scan(&bookingCount); err != nil {
		t.Fatal(err)
	}
	if bookingCount != 1 {
		t.Fatal("down migration removed a booking")
	}
}
