package serviceoffers_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestServiceOfferPricesMigration(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run PostgreSQL migration scenarios")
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

	if _, err := tx.Exec(ctx, readOfferMigration(t, "000017_global_works_and_service_offer_linkage.down.sql")); err != nil {
		t.Fatalf("prepare pre-global-works schema: %v", err)
	}

	var pointID, serviceID string
	if err := tx.QueryRow(ctx, `INSERT INTO auto_service_points (name, category, location) VALUES ('price migration', 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography) RETURNING id::text`).Scan(&pointID); err != nil {
		t.Fatal(err)
	}
	originalUpdatedAt := time.Now().Add(-24 * time.Hour)
	if err := tx.QueryRow(ctx, `
		INSERT INTO services (auto_service_point_id, name, duration_minutes, price_kind, price_minor, updated_at)
		VALUES ($1::uuid, 'Existing exact price', 60, 'exact', 12345, $2)
		RETURNING id::text
	`, pointID, originalUpdatedAt).Scan(&serviceID); err != nil {
		t.Fatal(err)
	}

	migration := readOfferMigration(t, "000014_service_offer_prices.up.sql")
	for range 2 {
		if _, err := tx.Exec(ctx, migration); err != nil {
			t.Fatalf("apply service offer price migration: %v", err)
		}
	}
	var kind string
	var updatedAt *time.Time
	if err := tx.QueryRow(ctx, `SELECT price_kind, price_updated_at FROM services WHERE id = $1::uuid`, serviceID).Scan(&kind, &updatedAt); err != nil {
		t.Fatal(err)
	}
	if kind != "exact" || updatedAt == nil {
		t.Fatalf("legacy price was not preserved as exact with update time: %s %v", kind, updatedAt)
	}

	valid := []struct {
		kind string
		from *int64
		to   *int64
	}{
		{kind: "unknown"}, {kind: "exact", from: migrationAmount(0)},
		{kind: "from", from: migrationAmount(1)}, {kind: "range", from: migrationAmount(1), to: migrationAmount(1)},
	}
	for _, item := range valid {
		if _, err := tx.Exec(ctx, `
			INSERT INTO services (auto_service_point_id, name, duration_minutes, price_kind, price_minor, price_to_minor)
			VALUES ($1::uuid, $2, 60, $3, $4, $5)
		`, pointID, "valid "+item.kind+time.Now().String(), item.kind, item.from, item.to); err != nil {
			t.Errorf("valid %s price rejected: %v", item.kind, err)
		}
	}
	if _, err := tx.Exec(ctx, `SAVEPOINT invalid_price_range`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO services (auto_service_point_id, name, duration_minutes, price_kind, price_minor, price_to_minor)
		VALUES ($1::uuid, 'invalid range', 60, 'range', 200, 100)
	`, pointID); err == nil {
		t.Error("database accepted reversed price range")
	} else if _, rollbackErr := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT invalid_price_range`); rollbackErr != nil {
		t.Fatal(rollbackErr)
	}

	if _, err := tx.Exec(ctx, readOfferMigration(t, "000014_service_offer_prices.down.sql")); err != nil {
		t.Fatalf("roll back service offer price migration: %v", err)
	}
	var legacyPrice *int64
	if err := tx.QueryRow(ctx, `SELECT price_minor FROM services WHERE id = $1::uuid`, serviceID).Scan(&legacyPrice); err != nil {
		t.Fatal(err)
	}
	if legacyPrice == nil || *legacyPrice != 12345 {
		t.Fatalf("down migration changed legacy price: %v", legacyPrice)
	}
}

func migrationAmount(value int64) *int64 {
	return &value
}

func readOfferMigration(t *testing.T, name string) string {
	t.Helper()
	contents, err := os.ReadFile("../../migrations/" + name)
	if err != nil {
		t.Fatal(err)
	}
	statement := strings.ReplaceAll(string(contents), "BEGIN;", "")
	statement = strings.ReplaceAll(statement, "COMMIT;", "")
	return statement
}
