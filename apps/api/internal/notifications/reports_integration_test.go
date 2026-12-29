package notifications

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestReportReady(t *testing.T) {
	e := newTestEnv(t)
	t.Cleanup(func() { e.exec(`DELETE FROM work_orders WHERE auto_service_point_id = $1::uuid`, e.pointID) })
	driver := e.person("")
	report := func(number, phone string) string {
		t.Helper()
		return e.scalar(`
			INSERT INTO work_orders (auto_service_point_id, document_number, customer_name, customer_phone, performed_on, status, completed_at, created_by)
			VALUES ($1::uuid, $2, 'Клиент', $3, current_date, 'completed', now(), $4::uuid) RETURNING id::text
		`, e.pointID, number, phone, driver.id)
	}
	send := func(id string, version int, corrected bool) {
		t.Helper()
		e.inTx(func(ctx context.Context, tx pgx.Tx) error { return AddReportReady(ctx, tx, id, version, corrected) })
	}
	// A customer without a booking is found by the phone of the account.
	id := report("1", driver.phone)
	send(id, 1, false)
	send(report("2", "+48500600799"), 1, false)
	e.drain()
	sms, _ := e.fake.take()
	if len(sms) != 1 || !strings.HasPrefix(sms[0], driver.phone+"|") || !strings.Contains(sms[0], "/bookings/reports/"+id) {
		t.Fatalf("messages: %q", sms)
	}
	if count := e.scalar(`SELECT count(*)::text FROM notifications WHERE user_id = $1::uuid AND kind = $2`, driver.id, reportReady); count != "1" {
		t.Fatalf("in-app messages = %s", count)
	}

	// Only the last of two quick corrections is worth a message.
	e.exec(`UPDATE work_orders SET version = 3 WHERE id = $1::uuid`, id)
	send(id, 2, true)
	send(id, 3, true)
	e.drain()
	if sms, _ := e.fake.take(); len(sms) != 1 || !strings.Contains(sms[0], "исправлен") {
		t.Fatalf("corrections: %q", sms)
	}
}
