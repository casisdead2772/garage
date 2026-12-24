package serviceprofile_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestStructuredOpeningHoursDatabaseConstraints(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run structured opening hours database scenarios")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var pointID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO auto_service_points (name, category, location)
		VALUES ('opening-hours-db-constraints', 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography)
		RETURNING id::text
	`).Scan(&pointID); err != nil {
		t.Fatal(err)
	}
	for _, times := range [][2]string{{"09:00", "12:00"}, {"12:00", "13:00"}} {
		if _, err := tx.Exec(ctx, `
			INSERT INTO auto_service_point_opening_hours (point_id, weekday, opens_at, closes_at)
			VALUES ($1::uuid, 0, $2::time, $3::time)
		`, pointID, times[0], times[1]); err != nil {
			t.Fatalf("touching intervals must be accepted: %v", err)
		}
	}

	assertConstraintError := func(code, opens, closes string, closed bool) {
		t.Helper()
		if _, err := tx.Exec(ctx, `SAVEPOINT opening_hours_constraint`); err != nil {
			t.Fatal(err)
		}
		var opensArg, closesArg any
		if opens != "" {
			opensArg = opens
		}
		if closes != "" {
			closesArg = closes
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO auto_service_point_opening_hours (point_id, weekday, is_closed, opens_at, closes_at)
			VALUES ($1::uuid, 0, $4, $2::time, $3::time)
		`, pointID, opensArg, closesArg, closed)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != code {
			t.Fatalf("constraint error = %v, want SQLSTATE %s", err, code)
		}
		if _, rollbackErr := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT opening_hours_constraint`); rollbackErr != nil {
			t.Fatal(rollbackErr)
		}
	}
	assertConstraintError("23P01", "12:30", "14:00", false)
	assertConstraintError("23P01", "", "", true)
	assertConstraintError("22000", "22:00", "02:00", false)
	assertConstraintError("23514", "09:00:30", "10:00", false)

	rows, err := tx.Query(ctx, `
		SELECT local_minutes::text FROM auto_service_point_opening_hours
		WHERE point_id = $1::uuid ORDER BY local_minutes
	`, pointID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var ranges []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			t.Fatal(err)
		}
		ranges = append(ranges, value)
	}
	if len(ranges) != 2 || ranges[0] != "[540,720)" || ranges[1] != "[720,780)" {
		t.Fatalf("generated local_minutes = %v", ranges)
	}
}
