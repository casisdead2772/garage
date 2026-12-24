package serviceprofile_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestBackfillVerifiedClaimsMigration(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run PostgreSQL migration integration scenarios")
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

	newClaimedPoint := func(sequence int, verificationStatus string) (pointID, claimID string) {
		t.Helper()
		if err := tx.QueryRow(ctx, `
			INSERT INTO auto_service_points (name, category, location, verification_status)
			VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography, $2)
			RETURNING id::text
		`, fmt.Sprintf("backfill-migration-%d", sequence), verificationStatus).Scan(&pointID); err != nil {
			t.Fatal(err)
		}
		phone := fmt.Sprintf("+48501%06d", (time.Now().UnixNano()/1000+int64(sequence))%10000000)
		var userID string
		if err := tx.QueryRow(ctx, `INSERT INTO users (phone) VALUES ($1) RETURNING id::text`, phone).Scan(&userID); err != nil {
			t.Fatal(err)
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO claim_requests (
				auto_service_point_id, requester_id, verification_method, status, reviewer_id, decided_at
			) VALUES ($1::uuid, $2::uuid, 'manual', 'approved', $2::uuid, now())
			RETURNING id::text
		`, pointID, userID).Scan(&claimID); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role)
			VALUES ($1::uuid, $2::uuid, 'owner')
		`, pointID, userID); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `UPDATE auto_service_points SET claim_status = 'claimed' WHERE id = $1::uuid`, pointID); err != nil {
			t.Fatal(err)
		}
		return pointID, claimID
	}

	eligibleID, _ := newClaimedPoint(1, "unverified")
	suspendedOwnerID, _ := newClaimedPoint(2, "unverified")
	if _, err := tx.Exec(ctx, `
		UPDATE auto_service_point_memberships SET status = 'suspended' WHERE auto_service_point_id = $1::uuid
	`, suspendedOwnerID); err != nil {
		t.Fatal(err)
	}
	withoutApprovedID, rejectedClaimID := newClaimedPoint(3, "unverified")
	if _, err := tx.Exec(ctx, `UPDATE claim_requests SET status = 'rejected' WHERE id = $1::uuid`, rejectedClaimID); err != nil {
		t.Fatal(err)
	}
	managerOnlyID, _ := newClaimedPoint(4, "unverified")
	if _, err := tx.Exec(ctx, `
		UPDATE auto_service_point_memberships SET role = 'manager' WHERE auto_service_point_id = $1::uuid
	`, managerOnlyID); err != nil {
		t.Fatal(err)
	}
	alreadyRejectedID, _ := newClaimedPoint(5, "rejected")

	migrationSQL := readMigrationWithoutTransaction(t, "000009_backfill_verified_claims.up.sql")
	for range 2 {
		if _, err := tx.Exec(ctx, migrationSQL); err != nil {
			t.Fatalf("apply backfill migration: %v", err)
		}
	}
	assertVerificationStatuses(t, tx, map[string]string{
		eligibleID: "verified", suspendedOwnerID: "unverified", withoutApprovedID: "unverified",
		managerOnlyID: "unverified", alreadyRejectedID: "rejected",
	})

	downSQL := readMigrationWithoutTransaction(t, "000009_backfill_verified_claims.down.sql")
	if _, err := tx.Exec(ctx, downSQL); err != nil {
		t.Fatalf("apply no-op down migration: %v", err)
	}
	assertVerificationStatuses(t, tx, map[string]string{
		eligibleID: "verified", suspendedOwnerID: "unverified", withoutApprovedID: "unverified",
		managerOnlyID: "unverified", alreadyRejectedID: "rejected",
	})
}

func readMigrationWithoutTransaction(t *testing.T, name string) string {
	t.Helper()
	contents, err := os.ReadFile("../../migrations/" + name)
	if err != nil {
		t.Fatal(err)
	}
	statement := strings.ReplaceAll(string(contents), "BEGIN;", "")
	statement = strings.ReplaceAll(statement, "COMMIT;", "")
	return statement
}

func assertVerificationStatuses(t *testing.T, tx pgx.Tx, expected map[string]string) {
	t.Helper()
	for pointID, expectedStatus := range expected {
		var actual string
		if err := tx.QueryRow(context.Background(), `
			SELECT verification_status FROM auto_service_points WHERE id = $1::uuid
		`, pointID).Scan(&actual); err != nil {
			t.Fatal(err)
		}
		if actual != expectedStatus {
			t.Errorf("point %s verification_status = %q, want %q", pointID, actual, expectedStatus)
		}
	}
}
