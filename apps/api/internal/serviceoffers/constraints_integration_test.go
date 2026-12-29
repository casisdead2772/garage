package serviceoffers_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Offers are also written by imports and seeds, which skip the API checks, so
// the database has to refuse contradictory rows itself.
func TestOfferConstraints(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run PostgreSQL constraint scenarios")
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

	var pointID, workID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO auto_service_points (name, category, location)
		VALUES ('offer constraints', 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography)
		RETURNING id::text
	`).Scan(&pointID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO tags (kind, slug, name_ru, work_level)
		VALUES ('specialization', 'offer-constraints', 'Проверка ограничений', 'basic')
		RETURNING id::text
	`).Scan(&workID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO services (auto_service_point_id, work_tag_id, name, duration_minutes, import_source, import_external_id)
		VALUES ($1::uuid, $2::uuid, 'imported', 60, 'local_card', 'row-1')
	`, pointID, workID); err != nil {
		t.Fatal(err)
	}

	const price = `
		INSERT INTO services (auto_service_point_id, name, duration_minutes, price_kind, price_minor, price_to_minor)
		VALUES ($1::uuid, 'price', 60, $2, $3, $4)`
	const document = `
		INSERT INTO services (auto_service_point_id, name, duration_minutes, price_source_type,
			price_source_attribution, price_source_retrieved_at, price_source_sha256)
		VALUES ($1::uuid, 'document', 60, 'local_document', 'Diagnostic card', now(), $2)`
	const imported = `
		INSERT INTO services (auto_service_point_id, name, duration_minutes, import_source, import_external_id)
		VALUES ($1::uuid, 'second import', 60, 'local_card', $2)`

	for _, test := range []struct {
		name  string
		query string
		args  []any
		code  string // empty when the row is valid
	}{
		{"unknown price", price, []any{pointID, "unknown", nil, nil}, ""},
		{"free of charge", price, []any{pointID, "exact", 0, nil}, ""},
		{"price from", price, []any{pointID, "from", 1, nil}, ""},
		{"range of one value", price, []any{pointID, "range", 1, 1}, ""},
		{"exact price without an amount", price, []any{pointID, "exact", nil, nil}, "23514"},
		{"price from without an amount", price, []any{pointID, "from", nil, nil}, "23514"},
		{"range without amounts", price, []any{pointID, "range", nil, nil}, "23514"},
		{"range without an end", price, []any{pointID, "range", 100, nil}, "23514"},
		{"reversed range", price, []any{pointID, "range", 200, 100}, "23514"},
		{"document with a hash", document, []any{pointID, make([]byte, 32)}, ""},
		{"document with a short hash", document, []any{pointID, []byte{0}}, "23514"},
		{"another imported row", imported, []any{pointID, "row-2"}, ""},
		{"the same imported row", imported, []any{pointID, "row-1"}, "23505"},
		{"import without a row", imported, []any{pointID, ""}, "23514"},
		{"work without a level", `INSERT INTO tags (kind, slug, name_ru) VALUES ('specialization', 'no-level', 'x')`, nil, "23514"},
		{"make with a level", `INSERT INTO tags (kind, slug, name_ru, work_level) VALUES ('vehicle_make', 'level', 'x', 'basic')`, nil, "23514"},
		{"deleting a used work", `DELETE FROM tags WHERE id = $1::uuid`, []any{workID}, "23001"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := errorCode(t, tx, test.query, test.args...); got != test.code {
				t.Errorf("PostgreSQL code = %q, want %q", got, test.code)
			}
		})
	}
}

// errorCode runs the statement in a savepoint and always rolls it back.
func errorCode(t *testing.T, tx pgx.Tx, query string, args ...any) string {
	t.Helper()
	ctx := context.Background()
	savepoint, err := tx.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := savepoint.Rollback(ctx); err != nil {
			t.Fatal(err)
		}
	}()
	_, err = savepoint.Exec(ctx, query, args...)
	var pgErr *pgconn.PgError
	if err != nil && !errors.As(err, &pgErr) {
		t.Fatal(err)
	}
	if pgErr == nil {
		return ""
	}
	return pgErr.Code
}
