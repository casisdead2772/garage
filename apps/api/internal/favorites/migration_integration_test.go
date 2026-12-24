package favorites_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestServiceFavoritesMigration(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run service favorites migration scenarios")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	schema := fmt.Sprintf("favorites_migration_%d", time.Now().UnixNano())
	quotedSchema := pgx.Identifier{schema}.Sanitize()
	if _, err := tx.Exec(ctx, "CREATE SCHEMA "+quotedSchema); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "SET LOCAL search_path TO "+quotedSchema+", public"); err != nil {
		t.Fatal(err)
	}

	up := readFavoriteMigration(t, "000015_service_favorites.up.sql")
	down := readFavoriteMigration(t, "000015_service_favorites.down.sql")
	assertFavoriteTable := func(want bool) {
		t.Helper()
		var tableName string
		if err := tx.QueryRow(ctx, `SELECT COALESCE(to_regclass($1)::text, '')`, schema+".service_favorites").Scan(&tableName); err != nil {
			t.Fatal(err)
		}
		if (tableName != "") != want {
			t.Fatalf("service_favorites table presence = %v, want %v", tableName != "", want)
		}
	}
	if _, err := tx.Exec(ctx, up); err != nil {
		t.Fatalf("apply service favorites up migration: %v", err)
	}
	assertFavoriteTable(true)

	var userID string
	phone := fmt.Sprintf("+48501%06d", (time.Now().UnixNano()/1000)%10000000)
	if err := tx.QueryRow(ctx, `INSERT INTO public.users (phone) VALUES ($1) RETURNING id::text`, phone).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	var pointID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.auto_service_points (name, category, location)
		VALUES ('favorites-migration', 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography)
		RETURNING id::text
	`).Scan(&pointID); err != nil {
		t.Fatal(err)
	}
	var createdAt time.Time
	if err := tx.QueryRow(ctx, `
		INSERT INTO service_favorites (user_id, service_point_id)
		VALUES ($1::uuid, $2::uuid) RETURNING created_at
	`, userID, pointID).Scan(&createdAt); err != nil {
		t.Fatalf("insert migrated favorite: %v", err)
	}
	if createdAt.IsZero() {
		t.Fatal("created_at default is zero")
	}

	duplicateTx, err := tx.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = duplicateTx.Exec(ctx, `
		INSERT INTO service_favorites (user_id, service_point_id) VALUES ($1::uuid, $2::uuid)
	`, userID, pointID)
	if rollbackErr := duplicateTx.Rollback(ctx); rollbackErr != nil {
		t.Fatal(rollbackErr)
	}
	assertPostgresCode(t, err, "23505")

	foreignKeyTx, err := tx.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = foreignKeyTx.Exec(ctx, `
		INSERT INTO service_favorites (user_id, service_point_id)
		VALUES ('00000000-0000-0000-0000-000000000002', $1::uuid)
	`, pointID)
	if rollbackErr := foreignKeyTx.Rollback(ctx); rollbackErr != nil {
		t.Fatal(rollbackErr)
	}
	assertPostgresCode(t, err, "23503")

	if _, err := tx.Exec(ctx, down); err != nil {
		t.Fatalf("apply service favorites down migration: %v", err)
	}
	assertFavoriteTable(false)
	if _, err := tx.Exec(ctx, up); err != nil {
		t.Fatalf("reapply service favorites up migration: %v", err)
	}
	assertFavoriteTable(true)
	if _, err := tx.Exec(ctx, down); err != nil {
		t.Fatalf("reapply service favorites down migration: %v", err)
	}
	assertFavoriteTable(false)
}

func readFavoriteMigration(t *testing.T, name string) string {
	t.Helper()
	contents, err := os.ReadFile("../../migrations/" + name)
	if err != nil {
		t.Fatal(err)
	}
	statement := strings.ReplaceAll(string(contents), "BEGIN;", "")
	return strings.ReplaceAll(statement, "COMMIT;", "")
}

func assertPostgresCode(t *testing.T, err error, expected string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != expected {
		t.Fatalf("PostgreSQL error = %v, want code %s", err, expected)
	}
}
