package garage

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestUpdateOwnedReminder(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run garage reminder PostgreSQL scenarios")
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
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })

	var userID, reminderID string
	phone := fmt.Sprintf("+48%09d", time.Now().UnixNano()%1000000000)
	if err := tx.QueryRow(ctx, `INSERT INTO users (phone) VALUES ($1) RETURNING id::text`, phone).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `
		WITH vehicle AS (
			INSERT INTO garage_vehicles (user_id, make, model, current_odometer_km)
			VALUES ($1::uuid, 'VW', 'Passat', 100000) RETURNING id
		)
		INSERT INTO garage_maintenance_reminders (vehicle_id, title, next_due_odometer_km)
		SELECT id, 'Oil', 110000 FROM vehicle RETURNING id::text
	`, userID).Scan(&reminderID); err != nil {
		t.Fatal(err)
	}

	assertDue := func(name string, input maintenanceReminderInput, wantDate string, wantOdometer int, wantActive bool) {
		t.Helper()
		if _, err := updateOwnedReminder(ctx, tx, userID, reminderID, input); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var date string
		var odometer int
		var active bool
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE(next_due_date::text, ''), COALESCE(next_due_odometer_km, 0), is_active
			FROM garage_maintenance_reminders WHERE id = $1::uuid
		`, reminderID).Scan(&date, &odometer, &active); err != nil {
			t.Fatal(err)
		}
		if date != wantDate || odometer != wantOdometer || active != wantActive {
			t.Fatalf("%s: due = %q, %d, active %t; want %q, %d, %t", name, date, odometer, active, wantDate, wantOdometer, wantActive)
		}
	}

	assertDue("change odometer", maintenanceReminderInput{Title: "Oil", NextDueOdometerKm: reminderTestInt(115000), IsActive: true}, "", 115000, true)
	assertDue("recurrence keeps stored due", maintenanceReminderInput{Title: "Oil", RepeatEveryKm: reminderTestInt(8000), IsActive: false}, "", 115000, false)
	assertDue("switch to date", maintenanceReminderInput{Title: "Oil", NextDueDate: reminderTestString("2027-03-01"), IsActive: true}, "2027-03-01", 0, true)
}
