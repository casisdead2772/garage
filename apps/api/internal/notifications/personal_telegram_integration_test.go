package notifications

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

const personalTelegram = "/api/v1/notifications/telegram"

func (e *testEnv) connectSelf(who person, chatID int64) {
	e.t.Helper()
	url := e.call(who, "POST", "/api/v1/notifications/telegram-link", nil, http.StatusCreated)["url"].(string)
	e.message(chatID, "/start "+url[strings.LastIndex(url, "=")+1:])
	if e.call(who, "GET", personalTelegram, nil, http.StatusOK)["connected"] != true {
		e.t.Fatal("the personal chat is not connected")
	}
	e.fake.take()
}

func TestPersonalTelegramReplacesSMS(t *testing.T) {
	e := newTestEnv(t)
	staff, driver := e.person("staff"), e.person("")
	e.connect(staff, 6001)
	e.connectSelf(driver, 6002)
	id := e.request(driver, e.day.Add(15*time.Hour))
	e.drain()
	e.fake.take()
	e.call(staff, "POST", "/api/v1/service/points/"+e.pointID+"/booking-requests/"+id+"/confirm", map[string]any{"version": 1}, http.StatusOK)
	e.drain()
	sms, calls := e.fake.take()
	if len(sms) != 0 || len(calls) != 1 || calls[0].Body.ChatID != 6002 {
		t.Fatalf("the answer must reach only the chat of the driver: %q %+v", sms, calls)
	}

	e.message(6002, "/stop")
	if e.call(driver, "GET", personalTelegram, nil, http.StatusOK)["connected"] != false {
		t.Fatal("/stop did not disconnect the personal chat")
	}
	e.connectSelf(driver, 6002)
	e.call(driver, "DELETE", personalTelegram, nil, http.StatusOK)
	if e.call(driver, "GET", personalTelegram, nil, http.StatusOK)["connected"] != false {
		t.Fatal("the chat is still connected")
	}
}

func TestMaintenanceInTelegram(t *testing.T) {
	e := newTestEnv(t)
	silent, driver, blocked := e.person(""), e.person(""), e.person("")
	e.connectSelf(driver, 7001)
	e.connectSelf(blocked, 7002)
	due := func(who person) {
		vehicle := e.scalar(`INSERT INTO garage_vehicles (user_id, make, model) VALUES ($1::uuid, 'BMW', '320d') RETURNING id::text`, who.id)
		e.t.Cleanup(func() { e.exec(`UPDATE garage_vehicles SET deleted_at = now() WHERE id = $1::uuid`, vehicle) })
		e.exec(`INSERT INTO garage_maintenance_reminders (vehicle_id, title, next_due_date) VALUES ($1::uuid, 'Замена масла', $2::date - 1)`, vehicle, e.day)
	}
	scan := func() {
		t.Helper()
		if err := e.d.scheduleMaintenance(context.Background()); err != nil {
			t.Fatal(err)
		}
		e.drain()
	}
	due(silent)
	due(driver)
	scan()
	scan()
	sms, calls := e.fake.take()
	if len(sms) != 0 || len(calls) != 1 || calls[0].Body.ChatID != 7001 || !strings.Contains(calls[0].Body.Text, "Замена масла") {
		t.Fatalf("one message to the connected driver expected: %q %+v", sms, calls)
	}
	due(blocked)
	e.fake.tgStatus = http.StatusForbidden
	scan()
	if sms, _ := e.fake.take(); len(sms) != 0 {
		t.Fatalf("a maintenance reminder went out by SMS: %q", sms)
	}
}
