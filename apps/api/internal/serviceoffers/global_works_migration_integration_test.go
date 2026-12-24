package serviceoffers_test

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestGlobalWorksAndServiceOfferLinkageMigration(t *testing.T) {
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

	var pointID string
	if err := tx.QueryRow(ctx, `INSERT INTO auto_service_points (name, category, location) VALUES ('global works migration', 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography) RETURNING id::text`).Scan(&pointID); err != nil {
		t.Fatal(err)
	}
	var steeringID, steeringEvidence string
	if err := tx.QueryRow(ctx, `
		INSERT INTO tags (kind, slug, name_ru, work_level)
		VALUES ('specialization', 'steering-rack-repair', 'Ремонт рулевых реек', 'specialized')
		ON CONFLICT (kind, slug) DO UPDATE
		SET name_ru = EXCLUDED.name_ru, work_level = EXCLUDED.work_level
		RETURNING id::text
	`).Scan(&steeringID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO auto_service_point_tags (auto_service_point_id, tag_id, status, evidence, verified_at)
		VALUES ($1::uuid, $2::uuid, 'verified', '{"curation":"manual_source_review","source_url":"https://example.com/work","retrieved_at":"2026-12-20T10:00:00Z"}', now())
	`, pointID, steeringID); err != nil {
		t.Fatal(err)
	}

	var generalServiceID, arbitraryServiceID, makeID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO services (auto_service_point_id, name, duration_minutes, price_source_type, price_source_url, price_source_retrieved_at)
		VALUES ($1::uuid, 'Обслуживание автомобиля', 60, 'external_url', 'https://example.com/price', now())
		RETURNING id::text
	`, pointID).Scan(&generalServiceID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO services (auto_service_point_id, name, duration_minutes)
		VALUES ($1::uuid, 'Обслуживание автомобиля дополнительное', 60)
		RETURNING id::text
	`, pointID).Scan(&arbitraryServiceID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO tags (kind, slug, name_ru, work_level)
		VALUES ('vehicle_make', 'bmw', 'BMW', NULL)
		ON CONFLICT (kind, slug) DO UPDATE
		SET name_ru = EXCLUDED.name_ru, work_level = EXCLUDED.work_level
		RETURNING id::text
	`).Scan(&makeID); err != nil {
		t.Fatal(err)
	}

	migration := readOfferMigration(t, "000017_global_works_and_service_offer_linkage.up.sql")
	for range 2 {
		if _, err := tx.Exec(ctx, migration); err != nil {
			t.Fatalf("apply global works migration: %v", err)
		}
	}

	var workID, workSlug, sourceType string
	if err := tx.QueryRow(ctx, `
		SELECT t.id::text, t.slug, s.price_source_type
		FROM services s JOIN tags t ON t.id = s.work_tag_id
		WHERE s.id = $1::uuid
	`, generalServiceID).Scan(&workID, &workSlug, &sourceType); err != nil {
		t.Fatal(err)
	}
	if workSlug != "general-maintenance" || sourceType != "external_url" {
		t.Fatalf("exact backfill/provenance mismatch: %s %s", workSlug, sourceType)
	}
	var arbitraryWork *string
	if err := tx.QueryRow(ctx, `SELECT work_tag_id::text FROM services WHERE id = $1::uuid`, arbitraryServiceID).Scan(&arbitraryWork); err != nil {
		t.Fatal(err)
	}
	if arbitraryWork != nil {
		t.Fatalf("fuzzy backfill linked arbitrary offer to %v", *arbitraryWork)
	}
	var preservedID, level string
	if err := tx.QueryRow(ctx, `SELECT id::text, work_level FROM tags WHERE id = $1::uuid`, steeringID).Scan(&preservedID, &level); err != nil {
		t.Fatal(err)
	}
	if preservedID != steeringID || level != "specialized" {
		t.Fatalf("existing work identity/classification changed: %s %s", preservedID, level)
	}
	if err := tx.QueryRow(ctx, `SELECT evidence->>'source_url' FROM auto_service_point_tags WHERE auto_service_point_id = $1::uuid AND tag_id = $2::uuid`, pointID, steeringID).Scan(&steeringEvidence); err != nil {
		t.Fatal(err)
	}
	if steeringEvidence != "https://example.com/work" {
		t.Fatalf("evidence was not preserved: %s", steeringEvidence)
	}
	var linkCount int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM auto_service_point_tags WHERE auto_service_point_id = $1::uuid`, pointID).Scan(&linkCount); err != nil {
		t.Fatal(err)
	}
	if linkCount != 1 {
		t.Fatalf("offer backfill created point-tag links: %d", linkCount)
	}

	requireGlobalWorksError(t, tx, "missing_work_level", `
		INSERT INTO tags (kind, slug, name_ru) VALUES ('specialization', 'missing-work-level', 'Missing level')
	`)
	requireGlobalWorksError(t, tx, "non_work_level", `
		INSERT INTO tags (kind, slug, name_ru, work_level) VALUES ('vehicle_make', 'non-work-level', 'Invalid level', 'basic')
	`)
	requireGlobalWorksError(t, tx, "non_specialization_work", `
		INSERT INTO services (auto_service_point_id, work_tag_id, name, duration_minutes)
		VALUES ($1::uuid, $2::uuid, 'invalid make work', 60)
	`, pointID, makeID)
	requireGlobalWorksError(t, tx, "referenced_kind_change", `
		UPDATE tags SET kind = 'vehicle_make' WHERE id = $1::uuid
	`, workID)
	requireGlobalWorksError(t, tx, "referenced_work_delete", `DELETE FROM tags WHERE id = $1::uuid`, workID)
	requireGlobalWorksError(t, tx, "incomplete_import_identity", `
		INSERT INTO services (auto_service_point_id, name, duration_minutes, import_source)
		VALUES ($1::uuid, 'incomplete import identity', 60, 'local_card')
	`, pointID)
	if _, err := tx.Exec(ctx, `
		INSERT INTO services (auto_service_point_id, name, duration_minutes, import_source, import_external_id)
		VALUES ($1::uuid, 'first imported offer', 60, 'local_card', 'row-1')
	`, pointID); err != nil {
		t.Fatal(err)
	}
	requireGlobalWorksError(t, tx, "duplicate_import_identity", `
		INSERT INTO services (auto_service_point_id, name, duration_minutes, import_source, import_external_id)
		VALUES ($1::uuid, 'duplicate imported offer', 60, 'local_card', 'row-1')
	`, pointID)
	if _, err := tx.Exec(ctx, `
		UPDATE services SET price_source_type = 'local_document', price_source_retrieved_at = now(),
			price_source_attribution = 'Diagnostic card',
			price_source_sha256 = decode('000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f', 'hex')
		WHERE id = $1::uuid
	`, arbitraryServiceID); err != nil {
		t.Fatalf("valid local document rejected: %v", err)
	}
	requireGlobalWorksError(t, tx, "invalid_local_hash", `
		UPDATE services SET price_source_sha256 = decode('00', 'hex') WHERE id = $1::uuid
	`, arbitraryServiceID)

	if _, err := tx.Exec(ctx, readOfferMigration(t, "000017_global_works_and_service_offer_linkage.down.sql")); err != nil {
		t.Fatalf("roll back global works migration: %v", err)
	}
	var workLevelExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'tags' AND column_name = 'work_level')`).Scan(&workLevelExists); err != nil {
		t.Fatal(err)
	}
	if workLevelExists {
		t.Fatal("down migration retained tags.work_level")
	}
	for range 2 {
		if _, err := tx.Exec(ctx, migration); err != nil {
			t.Fatalf("reapply global works migration: %v", err)
		}
	}
	var starterWorks int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM tags WHERE kind = 'specialization' AND slug IN ('general-maintenance', 'suspension-diagnostics', 'brake-system-diagnostics', 'oil-change', 'oil-filter-replacement', 'fuel-filter-replacement', 'air-filter-replacement', 'cabin-filter-replacement', 'brake-pad-replacement')`).Scan(&starterWorks); err != nil {
		t.Fatal(err)
	}
	if starterWorks != 9 {
		t.Fatalf("starter works count = %d, want 9", starterWorks)
	}
}

func TestGlobalWorksRollbackPreservesPreexistingStarterWork(t *testing.T) {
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
	var pointID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO auto_service_points (name, category, location)
		VALUES ('pre-existing starter work', 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography)
		RETURNING id::text
	`).Scan(&pointID); err != nil {
		t.Fatal(err)
	}
	var starterID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO tags (kind, slug, name_ru)
		VALUES ('specialization', 'brake-pad-replacement', 'Замена тормозных колодок')
		ON CONFLICT (kind, slug) DO UPDATE SET name_ru = EXCLUDED.name_ru
		RETURNING id::text
	`).Scan(&starterID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO auto_service_point_tags (auto_service_point_id, tag_id, status, evidence, verified_at)
		VALUES (
			$1::uuid,
			$2::uuid,
			'verified',
			'{"curation":"manual_source_review","source_url":"https://example.com/preexisting-starter","retrieved_at":"2026-12-19T09:30:00Z"}',
			now()
		)
	`, pointID, starterID); err != nil {
		t.Fatal(err)
	}

	assertPreserved := func(stage string) {
		t.Helper()
		var actualID, sourceURL, retrievedAt, status string
		if err := tx.QueryRow(ctx, `
			SELECT t.id::text, pt.evidence->>'source_url', pt.evidence->>'retrieved_at', pt.status
			FROM auto_service_point_tags pt
			JOIN tags t ON t.id = pt.tag_id
			WHERE pt.auto_service_point_id = $1::uuid AND pt.tag_id = $2::uuid
		`, pointID, starterID).Scan(&actualID, &sourceURL, &retrievedAt, &status); err != nil {
			t.Fatalf("%s: pre-existing starter work or link was lost: %v", stage, err)
		}
		if actualID != starterID || sourceURL != "https://example.com/preexisting-starter" ||
			retrievedAt != "2026-12-19T09:30:00Z" || status != "verified" {
			t.Fatalf("%s: starter identity/evidence changed: id=%s source=%s retrieved=%s status=%s", stage, actualID, sourceURL, retrievedAt, status)
		}
	}

	up := readOfferMigration(t, "000017_global_works_and_service_offer_linkage.up.sql")
	down := readOfferMigration(t, "000017_global_works_and_service_offer_linkage.down.sql")
	if _, err := tx.Exec(ctx, up); err != nil {
		t.Fatalf("apply migration over pre-existing starter: %v", err)
	}
	assertPreserved("after up")
	if _, err := tx.Exec(ctx, down); err != nil {
		t.Fatalf("roll back migration with pre-existing starter: %v", err)
	}
	assertPreserved("after down")
	if _, err := tx.Exec(ctx, up); err != nil {
		t.Fatalf("reapply migration with pre-existing starter: %v", err)
	}
	assertPreserved("after second up")
	var level string
	if err := tx.QueryRow(ctx, `SELECT work_level FROM tags WHERE id = $1::uuid`, starterID).Scan(&level); err != nil {
		t.Fatal(err)
	}
	if level != "basic" {
		t.Fatalf("pre-existing starter level = %q, want basic", level)
	}
}

func requireGlobalWorksError(t *testing.T, tx pgx.Tx, name, query string, args ...any) {
	t.Helper()
	ctx := context.Background()
	if _, err := tx.Exec(ctx, `SAVEPOINT `+name); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, query, args...); err == nil {
		t.Errorf("%s: invalid write accepted", name)
	}
	if _, err := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT `+name); err != nil {
		t.Fatal(err)
	}
}
