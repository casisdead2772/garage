package notifications

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/bookings"
	"pasat/apps/api/internal/messaging"
	"pasat/apps/api/internal/outbox"
)

const testSecret = "notification-test-secret-at-least-32-bytes"

// fakeChannels stands in for the SMS gateway and the Bot API.
type fakeChannels struct {
	*httptest.Server
	mu        sync.Mutex
	smsStatus int
	tgStatus  int
	sms       []string // "to|text"
	calls     []telegramCall
	updates   []messaging.TelegramUpdate
}

type telegramCall struct {
	Method string
	Body   struct {
		ChatID int64  `json:"chat_id"`
		Text   string `json:"text"`
		Markup struct {
			Rows [][]messaging.Button `json:"inline_keyboard"`
		} `json:"reply_markup"`
		Offset int64 `json:"offset"`
	}
}

func newFakeChannels(t *testing.T) *fakeChannels {
	fake := &fakeChannels{smsStatus: 200, tgStatus: 200}
	fake.Server = httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(fake.Close)
	return fake
}

func (f *fakeChannels) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.URL.Path == "/sms" {
		w.WriteHeader(f.smsStatus)
		if f.smsStatus == 200 {
			_ = r.ParseForm()
			f.sms = append(f.sms, r.PostForm.Get("to")+"|"+r.PostForm.Get("message"))
		}
		return
	}
	call := telegramCall{Method: r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]}
	_ = json.NewDecoder(r.Body).Decode(&call.Body)
	switch call.Method {
	case "getMe":
		_, _ = io.WriteString(w, `{"ok":true,"result":{"id":1,"username":"garage_test_bot"}}`)
		return
	case "getUpdates":
		fresh := []messaging.TelegramUpdate{}
		for _, update := range f.updates {
			if update.ID >= call.Body.Offset {
				fresh = append(fresh, update)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": fresh})
		return
	}
	f.calls = append(f.calls, call)
	if f.tgStatus != 200 {
		w.WriteHeader(f.tgStatus)
		_, _ = io.WriteString(w, `{"ok":false,"description":"refused"}`)
		return
	}
	_, _ = io.WriteString(w, `{"ok":true,"result":{}}`)
}

func (f *fakeChannels) take() (sms []string, calls []telegramCall) {
	f.mu.Lock()
	defer f.mu.Unlock()
	sms, calls = f.sms, f.calls
	f.sms, f.calls = nil, nil
	return sms, calls
}

type testEnv struct {
	t         *testing.T
	pool      *pgxpool.Pool
	fake      *fakeChannels
	d         *Dispatcher
	api       *httptest.Server
	pointID   string
	serviceID string
	day       time.Time // tomorrow, 00:00 in Warsaw
}

type person struct{ id, phone, token string }

var personCounter atomic.Int64

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run notification scenarios")
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &testEnv{t: t, pool: pool, fake: newFakeChannels(t)}
	// Rows that tests of other packages left behind would be sent here too: the
	// worker looks at the whole database.
	e.exec(`DELETE FROM outbox_events`)
	e.exec(`DELETE FROM ownership_appeals`)
	e.pointID = e.scalar(`
		INSERT INTO auto_service_points (name, category, location, booking_mode, time_zone)
		VALUES ('Сервис Тест', 'car_repair', ST_SetSRID(ST_MakePoint(21, 52), 4326)::geography, 'both', 'Europe/Warsaw')
		RETURNING id::text`)
	e.serviceID = e.scalar(`INSERT INTO services (auto_service_point_id, name, duration_minutes) VALUES ($1::uuid, 'Замена масла', 60) RETURNING id::text`, e.pointID)
	resource := e.scalar(`INSERT INTO booking_resources (auto_service_point_id, name, kind) VALUES ($1::uuid, 'Основной пост', 'post') RETURNING id::text`, e.pointID)
	e.exec(`INSERT INTO schedules (booking_resource_id, weekday, opens_at, closes_at, time_zone, slot_duration_minutes, valid_from)
		SELECT $1::uuid, day, '06:00', '22:00', 'Europe/Warsaw', 60, current_date - 1 FROM generate_series(0, 6) day`, resource)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	telegram := messaging.NewTelegram(e.fake.URL, "1:test")
	e.d = NewDispatcher(pool, Options{
		SMS:      messaging.NewSMS("production", messaging.SMSConfig{URL: e.fake.URL + "/sms"}, logger),
		Telegram: telegram, PublicURL: "https://garage.example", Location: warsaw(t),
	}, logger)
	noon := time.Now().In(warsaw(t))
	e.day = time.Date(noon.Year(), noon.Month(), noon.Day()+1, 0, 0, 0, 0, warsaw(t))
	// Noon today: outside the quiet hours, whenever the test runs.
	e.setNow(e.day.Add(-12 * time.Hour))

	server := echo.New()
	requireAuth := auth.RequireAuth(auth.NewTokenManager(testSecret), pool)
	bookings.NewHandler(pool).Register(server, requireAuth)
	NewHandler(pool, telegram, true).Register(server, requireAuth)
	e.api = httptest.NewServer(server)
	t.Cleanup(e.api.Close)
	t.Cleanup(func() {
		e.exec(`DELETE FROM booking_requests WHERE auto_service_point_id = $1::uuid`, e.pointID)
		e.exec(`DELETE FROM bookings WHERE auto_service_point_id = $1::uuid`, e.pointID)
		e.exec(`DELETE FROM auto_service_points WHERE id = $1::uuid`, e.pointID)
		e.exec(`DELETE FROM outbox_events`)
	})
	return e
}

func (e *testEnv) setNow(now time.Time) { e.d.now = func() time.Time { return now } }

func (e *testEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatal(err)
	}
}

func (e *testEnv) scalar(sql string, args ...any) string {
	e.t.Helper()
	var value string
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&value); err != nil {
		e.t.Fatal(err)
	}
	return value
}

func (e *testEnv) person(role string) person {
	e.t.Helper()
	p := person{phone: fmt.Sprintf("+4860%07d", (time.Now().UnixNano()/1000+personCounter.Add(1)*7919)%10_000_000)}
	p.id = e.scalar(`INSERT INTO users (phone) VALUES ($1) RETURNING id::text`, p.phone)
	hash := sha256.Sum256([]byte(p.id))
	session := e.scalar(`INSERT INTO auth_sessions (user_id, refresh_token_hash, expires_at)
		VALUES ($1::uuid, $2, now() + interval '1 hour') RETURNING id::text`, p.id, hash[:])
	token, err := auth.NewTokenManager(testSecret).Issue(p.id, session, []string{"client"})
	if err != nil {
		e.t.Fatal(err)
	}
	p.token = token
	if role != "" {
		e.exec(`INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role) VALUES ($1::uuid, $2::uuid, $3)`, e.pointID, p.id, role)
	}
	return p
}

func (e *testEnv) call(who person, method, path string, body any, want int) map[string]any {
	e.t.Helper()
	encoded, _ := json.Marshal(body)
	request, _ := http.NewRequest(method, e.api.URL+path, bytes.NewReader(encoded))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+who.token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		e.t.Fatal(err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	if response.StatusCode != want {
		e.t.Fatalf("%s %s: status %d, want %d: %s", method, path, response.StatusCode, want, raw)
	}
	result := map[string]any{}
	_ = json.Unmarshal(raw, &result)
	return result
}

func (e *testEnv) book(who person, startsAt time.Time, want int) string {
	e.t.Helper()
	result := e.call(who, "POST", "/api/v1/bookings", map[string]any{
		"auto_service_point_id": e.pointID, "starts_at": startsAt, "service_id": e.serviceID, "customer_name": "Анна Секретная",
		"customer_phone": who.phone, "vehicle_description": "BMW 320d",
	}, want)
	id, _ := result["id"].(string)
	return id
}

func (e *testEnv) request(who person, startsAt time.Time) string {
	e.t.Helper()
	return e.call(who, "POST", "/api/v1/booking-requests", map[string]any{
		"auto_service_point_id": e.pointID, "service_id": e.serviceID,
		"desired_starts_at": startsAt, "desired_ends_at": startsAt.Add(time.Hour),
		"customer_name": "Анна Секретная", "customer_phone": who.phone, "vehicle_description": "BMW 320d",
	}, http.StatusCreated)["id"].(string)
}

// drain handles everything that is due now. SMS is the last lane, because
// Telegram may hand a message over to it.
func (e *testEnv) drain() {
	e.t.Helper()
	queue := outbox.NewQueue(e.pool, e.d.logger)
	for _, lane := range e.d.lanes() {
		for {
			worked, err := queue.Work(context.Background(), lane)
			if err != nil {
				e.t.Fatal(err)
			}
			if !worked {
				break
			}
		}
	}
}

func (e *testEnv) connect(who person, chatID int64) {
	e.t.Helper()
	e.exec(`INSERT INTO telegram_connections (auto_service_point_id, user_id, chat_id) VALUES ($1::uuid, $2::uuid, $3)`, e.pointID, who.id, chatID)
}

func (e *testEnv) press(chatID int64, data string) {
	e.d.handleUpdate(context.Background(), messaging.TelegramUpdate{ID: 1, Callback: &messaging.TelegramCallback{
		ID: "cb", From: messaging.TelegramUser{ID: chatID}, Data: data,
		Message: &messaging.TelegramMessage{ID: 5, Chat: messaging.TelegramChat{ID: chatID, Type: "private"}},
	}})
}

func (e *testEnv) message(chatID int64, text string) {
	e.d.handleUpdate(context.Background(), messaging.TelegramUpdate{ID: 1, Message: &messaging.TelegramMessage{
		ID: 6, From: &messaging.TelegramUser{ID: chatID}, Chat: messaging.TelegramChat{ID: chatID, Type: "private"}, Text: text,
	}})
}

func (e *testEnv) requestStatus(id string) string {
	e.t.Helper()
	return e.scalar(`SELECT status || ':' || version FROM booking_requests WHERE id = $1::uuid`, id)
}

func TestRollbackLeavesNoEvent(t *testing.T) {
	e := newTestEnv(t)
	e.person("staff") // clients book online only where somebody can answer
	visitAt := e.day.Add(15 * time.Hour)
	e.book(e.person(""), visitAt, http.StatusCreated)
	e.book(e.person(""), visitAt, http.StatusConflict)
	if count := e.scalar(`SELECT count(*)::text FROM outbox_events`); count != "1" {
		t.Fatalf("events = %s, want only the successful booking", count)
	}
	tx, err := e.pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := outbox.AddVisit(context.Background(), tx, outbox.BookingMoved, outbox.Visit{Record: outbox.AggregateBooking, RecordID: e.pointID, Version: 2}); err != nil {
		t.Fatal(err)
	}
	_ = tx.Rollback(context.Background())
	if count := e.scalar(`SELECT count(*)::text FROM outbox_events`); count != "1" {
		t.Fatalf("events after rollback = %s", count)
	}
}

func TestParallelWorkersHandleEachEventOnce(t *testing.T) {
	e := newTestEnv(t)
	const total = 60
	for index := range total {
		if _, err := outbox.Add(context.Background(), e.pool, outbox.NewEvent{
			Type: "test.event", AggregateType: "test", AggregateID: e.pointID, Key: fmt.Sprintf("test:%d", index), Payload: map[string]int{"n": index},
		}); err != nil {
			t.Fatal(err)
		}
	}
	var mu sync.Mutex
	seen := map[string]int{}
	lane := outbox.Lane{Types: []string{"test.event"}, Workers: 4, Handle: func(_ context.Context, event outbox.Event) error {
		time.Sleep(2 * time.Millisecond)
		mu.Lock()
		defer mu.Unlock()
		seen[event.Key]++
		return nil
	}}
	ctx, stop := context.WithCancel(context.Background())
	var replicas sync.WaitGroup
	for range 2 {
		replicas.Go(func() { outbox.NewQueue(e.pool, e.d.logger, lane).Run(ctx) })
	}
	deadline := time.Now().Add(10 * time.Second)
	for e.scalar(`SELECT count(*)::text FROM outbox_events WHERE status <> 'delivered'`) != "0" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	stop()
	replicas.Wait()
	if len(seen) != total {
		t.Fatalf("handled %d of %d events", len(seen), total)
	}
	for key, count := range seen {
		if count != 1 {
			t.Fatalf("%s was handled %d times", key, count)
		}
	}
}

func TestRetryDeadLetterAndRecovery(t *testing.T) {
	e := newTestEnv(t)
	e.person("owner") // no Telegram: SMS by default
	e.fake.smsStatus = 500
	e.book(e.person(""), e.day.Add(15*time.Hour), http.StatusCreated)
	e.drain()
	state := func() string {
		return e.scalar(`SELECT status || ':' || attempts || ':' || (available_at > now()) FROM outbox_events WHERE event_type = 'deliver.sms'`)
	}
	if state() != "pending:1:true" {
		t.Fatalf("after the first failure: %s", state())
	}
	for range outbox.MaxAttempts - 1 {
		e.exec(`UPDATE outbox_events SET available_at = now() WHERE status = 'pending'`)
		e.drain()
	}
	if state() != fmt.Sprintf("dead_letter:%d:false", outbox.MaxAttempts) {
		t.Fatalf("after the last failure: %s", state())
	}
	if text := e.scalar(`SELECT last_error FROM outbox_events WHERE event_type = 'deliver.sms'`); text != "sms gateway answered with status 500" {
		t.Fatalf("unexpected stored error %q", text)
	}

	e.fake.smsStatus = 200
	e.exec(`UPDATE outbox_events SET status = 'processing', attempts = 1, locked_at = now() - interval '1 hour' WHERE event_type = 'deliver.sms'`)
	if err := outbox.NewQueue(e.pool, e.d.logger).Recover(context.Background()); err != nil {
		t.Fatal(err)
	}
	e.drain()
	sms, _ := e.fake.take()
	if len(sms) != 1 || !strings.Contains(sms[0], "Новая запись") || strings.Contains(sms[0], "Секретная") {
		t.Fatalf("unexpected messages after recovery: %q", sms)
	}
}

func TestLostClaimCannotOverwriteTheNextAttempt(t *testing.T) {
	e := newTestEnv(t)
	if _, err := outbox.Add(context.Background(), e.pool, outbox.NewEvent{Type: "test.event", AggregateType: "test", AggregateID: e.pointID, Key: "lost", Payload: map[string]int{}}); err != nil {
		t.Fatal(err)
	}
	lane := outbox.Lane{Types: []string{"test.event"}, Handle: func(context.Context, outbox.Event) error {
		// Recovery gives the event to another worker while this one is still busy.
		e.exec(`UPDATE outbox_events SET attempts = attempts + 1 WHERE deduplication_key = 'lost'`)
		return errors.New("late failure")
	}}
	if _, err := outbox.NewQueue(e.pool, e.d.logger).Work(context.Background(), lane); err != nil {
		t.Fatal(err)
	}
	if state := e.scalar(`SELECT status || ':' || attempts FROM outbox_events WHERE deduplication_key = 'lost'`); state != "processing:2" {
		t.Fatalf("the old worker changed the event: %s", state)
	}
}

func TestTelegramButtons(t *testing.T) {
	e := newTestEnv(t)
	owner, driver := e.person("owner"), e.person("")
	e.connect(owner, 1001)
	id := e.request(driver, e.day.Add(15*time.Hour))
	e.drain()
	sms, calls := e.fake.take()
	if len(sms) != 0 || len(calls) != 1 {
		t.Fatalf("a member with Telegram gets one message there: sms %q, telegram %d", sms, len(calls))
	}
	sent := calls[0].Body
	if sent.ChatID != 1001 || !strings.Contains(sent.Text, "Новая заявка") || !strings.Contains(sent.Text, "15:00") ||
		strings.Contains(sent.Text, "Секретная") || strings.Contains(sent.Text, driver.phone) {
		t.Fatalf("unexpected text: %q", sent.Text)
	}
	if len(sent.Markup.Rows) != 2 || sent.Markup.Rows[0][0].Text != "Принять" || sent.Markup.Rows[1][0].URL != "https://garage.example/cabinet/bookings?point_id="+e.pointID {
		t.Fatalf("unexpected buttons: %+v", sent.Markup.Rows)
	}
	accept := sent.Markup.Rows[0][0].Data

	e.press(999, accept) // a stranger with a copied message
	if got := e.requestStatus(id); got != "pending:1" {
		t.Fatalf("a stranger changed the request: %s", got)
	}
	e.press(1001, accept)
	e.press(1001, accept)
	e.press(1001, sent.Markup.Rows[0][1].Data)
	if got := e.requestStatus(id); got != "confirmed:2" {
		t.Fatalf("status after repeated presses: %s", got)
	}
	_, calls = e.fake.take()
	if last := calls[len(calls)-1]; last.Method != "answerCallbackQuery" || last.Body.Text != "Уже решено: заявка принята" {
		t.Fatalf("unexpected answer to a repeated press: %+v", last)
	}
	e.drain()
	sms, _ = e.fake.take()
	if len(sms) != 1 || !strings.HasPrefix(sms[0], driver.phone+"|") || !strings.Contains(sms[0], "подтверждена") {
		t.Fatalf("the driver must hear about the decision once: %q", sms)
	}
}

func TestRevokedMembershipStopsEverything(t *testing.T) {
	e := newTestEnv(t)
	e.person("owner")
	manager, driver := e.person("manager"), e.person("")
	e.connect(manager, 2002)
	id := e.request(driver, e.day.Add(15*time.Hour))
	if _, err := outbox.NewQueue(e.pool, e.d.logger).Work(context.Background(), e.d.lanes()[0]); err != nil {
		t.Fatal(err)
	}
	if count := e.call(manager, "GET", "/api/v1/notifications/unread", nil, 200)["count"]; count != 1.0 {
		t.Fatalf("unread before removal: %v", count)
	}
	e.exec(`UPDATE auto_service_point_memberships SET status = 'suspended' WHERE user_id = $1::uuid`, manager.id)
	e.drain()
	if _, calls := e.fake.take(); len(calls) != 0 {
		t.Fatalf("a removed member still gets messages: %+v", calls)
	}
	// Nobody called DisconnectMember: the chat is still there and gives no rights.
	if count := e.scalar(`SELECT count(*)::text FROM telegram_connections WHERE user_id = $1::uuid`, manager.id); count != "1" {
		t.Fatal("the test needs a chat that was not disconnected")
	}
	e.press(2002, "confirm:"+id+":1")
	if got := e.requestStatus(id); got != "pending:1" {
		t.Fatalf("a removed member decided: %s", got)
	}
	if count := e.call(manager, "GET", "/api/v1/notifications/unread", nil, 200)["count"]; count != 0.0 {
		t.Fatalf("unread after removal: %v", count)
	}
	e.call(manager, "GET", "/api/v1/service/points/"+e.pointID+"/notifications", nil, http.StatusNotFound)

	token, _, err := e.d.store.createTelegramToken(context.Background(), e.pointID, manager.id)
	if err != nil {
		t.Fatal(err)
	}
	e.message(2003, "/start "+token)
	if chat := e.scalar(`SELECT chat_id::text FROM telegram_connections WHERE user_id = $1::uuid`, manager.id); chat != "2002" {
		t.Fatalf("a former member connected a chat: %s", chat)
	}
	tx, err := e.pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := DisconnectMember(context.Background(), tx, e.pointID, manager.id); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(context.Background()); err != nil {
		t.Fatal(err)
	}
	if count := e.scalar(`SELECT count(*)::text FROM telegram_connections WHERE user_id = $1::uuid`, manager.id); count != "0" {
		t.Fatal("the chat is still connected")
	}
}

func TestTelegramLinkIsSingleUseAndBound(t *testing.T) {
	e := newTestEnv(t)
	owner := e.person("owner")
	path := "/api/v1/service/points/" + e.pointID + "/notifications/telegram-link"
	e.call(e.person(""), "POST", path, nil, http.StatusNotFound)
	link := func() string {
		t.Helper()
		return strings.TrimPrefix(e.call(owner, "POST", path, nil, http.StatusCreated)["url"].(string), "https://t.me/garage_test_bot?start=")
	}
	chats := func() string {
		return e.scalar(`SELECT COALESCE(string_agg(chat_id::text, ','), '') FROM telegram_connections WHERE auto_service_point_id = $1::uuid`, e.pointID)
	}
	replaced, token := link(), link()
	e.message(3003, "/start "+replaced)
	if chats() != "" {
		t.Fatal("a replaced link still works")
	}
	e.message(3003, "/start "+token)
	e.message(4004, "/start "+token)
	if chats() != "3003" {
		t.Fatalf("connected chats: %s", chats())
	}
	expired := link()
	e.exec(`UPDATE telegram_link_tokens SET expires_at = now() - interval '1 minute' WHERE user_id = $1::uuid`, owner.id)
	e.message(4004, "/start "+expired)
	if chats() != "3003" {
		t.Fatalf("an expired link worked: %s", chats())
	}
	e.message(3003, "/stop")
	if chats() != "" {
		t.Fatal("/stop did not disconnect the chat")
	}
}

func TestBlockedBotFallsBackToSMS(t *testing.T) {
	e := newTestEnv(t)
	owner := e.person("owner")
	e.connect(owner, 5005)
	e.fake.tgStatus = 403
	e.book(e.person(""), e.day.Add(15*time.Hour), http.StatusCreated)
	e.drain()
	sms, _ := e.fake.take()
	if len(sms) != 1 || !strings.HasPrefix(sms[0], owner.phone) {
		t.Fatalf("the booking did not reach the service: %q", sms)
	}
	if count := e.scalar(`SELECT count(*)::text FROM telegram_connections WHERE user_id = $1::uuid`, owner.id); count != "0" {
		t.Fatal("the blocked chat is still connected")
	}
}

func TestStaleRemindersAreNotSent(t *testing.T) {
	e := newTestEnv(t)
	e.person("staff") // clients book online only where somebody can answer
	driver := e.person("")
	e.exec(`INSERT INTO notification_preferences (user_id, sms_reminders) VALUES ($1::uuid, true)`, driver.id)
	schedule := func() {
		t.Helper()
		for range 2 { // two replicas scan the same visits
			if err := e.d.scheduleVisitReminders(context.Background()); err != nil {
				t.Fatal(err)
			}
		}
	}
	remind := func(now time.Time) []string {
		t.Helper()
		e.setNow(now)
		schedule()
		e.drain()
		sms, _ := e.fake.take()
		return sms
	}
	visitAt := e.day.AddDate(0, 0, 1).Add(14 * time.Hour)
	bookingID := e.book(driver, visitAt, http.StatusCreated)
	e.drain()
	e.fake.take()
	dayBefore := visitAt.AddDate(0, 0, -1)
	if sms := remind(dayBefore.Add(-time.Minute)); len(sms) != 0 {
		t.Fatalf("too early: %q", sms)
	}
	if sms := remind(dayBefore); len(sms) != 1 || !strings.Contains(sms[0], "Завтра визит в 14:00") {
		t.Fatalf("day before: %q", sms)
	}
	if sms := remind(dayBefore.Add(time.Hour)); len(sms) != 0 {
		t.Fatalf("repeated: %q", sms)
	}

	// The second reminder is already queued when the visit moves.
	e.setNow(visitAt.Add(-2 * time.Hour))
	schedule()
	moved := visitAt.Add(3 * time.Hour)
	e.call(driver, "POST", "/api/v1/my/bookings/"+bookingID+"/move", map[string]any{"version": 1, "starts_at": moved}, 200)
	e.drain()
	if sms, _ := e.fake.take(); len(sms) != 0 {
		t.Fatalf("a reminder of the old time was sent: %q", sms)
	}
	e.setNow(moved.Add(-2 * time.Hour))
	schedule()
	e.call(driver, "POST", "/api/v1/my/bookings/"+bookingID+"/cancel", map[string]any{"version": 2, "reason": ""}, 200)
	e.drain()
	if sms, _ := e.fake.take(); len(sms) != 0 {
		t.Fatalf("a reminder of a cancelled visit was sent: %q", sms)
	}
	if count := e.scalar(`SELECT count(*)::text FROM outbox_events WHERE event_type = 'visit.reminder' AND status = 'skipped'`); count != "2" {
		t.Fatalf("skipped reminders = %s, want both stale ones", count)
	}
	if sms := remind(moved.Add(-time.Hour)); len(sms) != 0 {
		t.Fatalf("a cancelled visit is still reminded of: %q", sms)
	}
}

func TestQuietHoursPostponeAndUrgentChange(t *testing.T) {
	e := newTestEnv(t)
	owner := e.person("owner")
	e.connect(owner, 6006)
	e.setNow(e.day.Add(-time.Hour)) // 23:00 today
	e.request(e.person(""), e.day.Add(15*time.Hour))
	e.drain()
	if _, calls := e.fake.take(); len(calls) != 0 {
		t.Fatalf("a message at night: %+v", calls)
	}
	var available time.Time
	var attempts int
	if err := e.pool.QueryRow(context.Background(), `SELECT available_at, attempts FROM outbox_events WHERE event_type = 'deliver.telegram' AND status = 'pending'`).Scan(&available, &attempts); err != nil {
		t.Fatal(err)
	}
	if !available.Equal(e.day.Add(8*time.Hour)) || attempts != 0 {
		t.Fatalf("postponed to %v after %d attempts", available, attempts)
	}
	e.request(e.person(""), e.day.Add(9*time.Hour))
	e.drain()
	if _, calls := e.fake.take(); len(calls) != 1 || !strings.Contains(calls[0].Body.Text, "09:00") {
		t.Fatalf("a visit early in the morning cannot wait: %+v", calls)
	}
	// In the morning the first message is still true and comes with its buttons.
	e.setNow(e.day.Add(8 * time.Hour))
	e.exec(`UPDATE outbox_events SET available_at = now() WHERE status = 'pending'`)
	e.drain()
	if _, calls := e.fake.take(); len(calls) != 1 || len(calls[0].Body.Markup.Rows) != 2 {
		t.Fatalf("the postponed message is missing: %+v", calls)
	}
}

func TestMorningList(t *testing.T) {
	e := newTestEnv(t)
	owner := e.person("owner")
	e.connect(owner, 7007)
	e.book(e.person(""), e.day.Add(10*time.Hour), http.StatusCreated)
	e.book(e.person(""), e.day.Add(9*time.Hour), http.StatusCreated)
	e.drain()
	e.fake.take()
	run := func(hour, minute int) []telegramCall {
		t.Helper()
		e.setNow(e.day.Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute))
		for range 2 {
			if err := e.d.scheduleMorningLists(context.Background()); err != nil {
				t.Fatal(err)
			}
		}
		e.exec(`UPDATE outbox_events SET available_at = now() WHERE status = 'pending'`)
		e.drain()
		_, calls := e.fake.take()
		return calls
	}
	if calls := run(6, 50); len(calls) != 0 {
		t.Fatalf("before the morning: %+v", calls)
	}
	if calls := run(7, 30); len(calls) != 0 {
		t.Fatalf("in the quiet hours: %+v", calls)
	}
	calls := run(8, 0)
	if len(calls) != 1 || !strings.Contains(calls[0].Body.Text, "Сегодня 2 визита\nСервис Тест\n09:00 Замена масла, BMW 320d\n10:00") {
		t.Fatalf("unexpected list: %+v", calls)
	}
	if calls := run(9, 0); len(calls) != 0 {
		t.Fatalf("the list came twice: %+v", calls)
	}
}

func TestMaintenanceIsReportedOncePerState(t *testing.T) {
	e := newTestEnv(t)
	driver := e.person("")
	vehicle := e.scalar(`INSERT INTO garage_vehicles (user_id, make, model, current_odometer_km) VALUES ($1::uuid, 'BMW', '320d', 98000) RETURNING id::text`, driver.id)
	reminder := e.scalar(`INSERT INTO garage_maintenance_reminders (vehicle_id, title, next_due_odometer_km, next_due_date)
		VALUES ($1::uuid, 'Замена масла', 100000, $2::date + 90) RETURNING id::text`, vehicle, e.day)
	titles := func() string {
		t.Helper()
		for range 2 {
			if err := e.d.scheduleMaintenance(context.Background()); err != nil {
				t.Fatal(err)
			}
		}
		e.drain()
		return e.scalar(`SELECT COALESCE(string_agg(title, '|' ORDER BY created_at), '') FROM notifications WHERE user_id = $1::uuid`, driver.id)
	}
	odometer := func(value int) {
		e.exec(`UPDATE garage_vehicles SET current_odometer_km = $2 WHERE id = $1::uuid`, vehicle, value)
	}
	if got := titles(); got != "" {
		t.Fatalf("nothing is due yet: %s", got)
	}
	odometer(99200)
	if got := titles(); got != "Скоро пора: Замена масла" {
		t.Fatalf("soon: %s", got)
	}
	odometer(100100)
	want := "Скоро пора: Замена масла|Пора: Замена масла"
	if got := titles(); got != want {
		t.Fatalf("due: %s", got)
	}
	odometer(100900)
	if got := titles(); got != want {
		t.Fatalf("repeated: %s", got)
	}
	// A linked work moves the interval by date and starts a new state.
	e.exec(`UPDATE garage_maintenance_reminders SET repeat_every_months = 1 WHERE id = $1::uuid`, reminder)
	entry := e.scalar(`INSERT INTO garage_maintenance_entries (vehicle_id, title, performed_on, odometer_km)
		VALUES ($1::uuid, 'Замена масла', $2::date - 200, 100900) RETURNING id::text`, vehicle, e.day)
	e.exec(`INSERT INTO garage_entry_reminders (entry_id, reminder_id, vehicle_id) VALUES ($1::uuid, $2::uuid, $3::uuid)`, entry, reminder, vehicle)
	want += "|Пора: Замена масла"
	if got := titles(); got != want {
		t.Fatalf("by date: %s", got)
	}
	// Whatever is deleted is not reminded of.
	e.exec(`UPDATE garage_maintenance_entries SET performed_on = performed_on + 5 WHERE id = $1::uuid`, entry)
	e.exec(`UPDATE garage_vehicles SET deleted_at = now() WHERE id = $1::uuid`, vehicle)
	if got := titles(); got != want {
		t.Fatalf("deleted vehicle: %s", got)
	}
}

func TestSettingsAndAccess(t *testing.T) {
	e := newTestEnv(t)
	owner, staff := e.person("owner"), e.person("staff")
	base := "/api/v1/service/points/" + e.pointID + "/notifications"
	if members := e.call(owner, "GET", base, nil, 200)["members"].([]any); len(members) != 2 {
		t.Fatalf("the owner sees %d members", len(members))
	}
	if members := e.call(staff, "GET", base, nil, 200)["members"].([]any); len(members) != 1 {
		t.Fatalf("staff see %d members", len(members))
	}
	off := map[string]bool{"new_bookings": false, "changes": true, "morning_list": true, "sms": false}
	e.call(staff, "PUT", base+"/members/"+owner.id, off, http.StatusForbidden)
	e.call(owner, "PUT", base+"/members/"+owner.id, off, 200)
	e.book(e.person(""), e.day.Add(15*time.Hour), http.StatusCreated)
	e.drain()
	if sms, _ := e.fake.take(); len(sms) != 0 {
		t.Fatalf("the member turned this off: %q", sms)
	}
	if count := e.call(owner, "GET", "/api/v1/notifications/unread", nil, 200)["count"]; count != 0.0 {
		t.Fatalf("owner unread = %v", count)
	}
	list := e.call(staff, "GET", "/api/v1/notifications", nil, 200)["items"].([]any)
	if len(list) != 1 {
		t.Fatalf("staff notifications: %v", list)
	}
	first := list[0].(map[string]any)
	e.call(owner, "POST", "/api/v1/notifications/read", map[string]any{"ids": []any{first["id"]}}, http.StatusNoContent)
	if count := e.call(staff, "GET", "/api/v1/notifications/unread", nil, 200)["count"]; count != 1.0 {
		t.Fatal("somebody else marked the notification as read")
	}
	e.call(staff, "POST", "/api/v1/notifications/read", map[string]any{"before": first["created_at"]}, http.StatusNoContent)
	if count := e.call(staff, "GET", "/api/v1/notifications/unread", nil, 200)["count"]; count != 0.0 {
		t.Fatalf("unread after reading = %v", count)
	}
	prefs := map[string]any{"sms_changes": true, "sms_reminders": true, "quiet_enabled": true, "quiet_from": "23:00", "quiet_to": "07:30"}
	if saved := e.call(owner, "PUT", "/api/v1/notifications/settings", prefs, 200); saved["quiet_to"] != "07:30" {
		t.Fatalf("saved preferences: %v", saved)
	}
	stored, _, err := e.d.store.client(context.Background(), owner.id)
	if err != nil || stored.Quiet != (quietHours{enabled: true, from: 23 * 60, to: 7*60 + 30}) {
		t.Fatalf("quiet hours = %+v, %v", stored.Quiet, err)
	}
	prefs["quiet_to"] = "23:00"
	e.call(owner, "PUT", "/api/v1/notifications/settings", prefs, http.StatusBadRequest)
}

func TestOneReplicaPollsAndShutdownIsClean(t *testing.T) {
	e := newTestEnv(t)
	owner := e.person("owner")
	token, _, err := e.d.store.createTelegramToken(context.Background(), e.pointID, owner.id)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := e.pool.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(context.Background(), `SELECT pg_advisory_lock($1)`, telegramPollLock); err != nil {
		t.Fatal(err)
	}
	e.fake.updates = []messaging.TelegramUpdate{{ID: 10, Message: &messaging.TelegramMessage{
		From: &messaging.TelegramUser{ID: 8008}, Chat: messaging.TelegramChat{ID: 8008, Type: "private"}, Text: "/start " + token,
	}}}
	if err := e.d.pollWhileLocked(context.Background()); err != nil {
		t.Fatalf("the second replica must step back: %v", err)
	}
	connected := func() bool {
		return e.scalar(`SELECT count(*)::text FROM telegram_connections WHERE chat_id = 8008`) == "1"
	}
	if connected() {
		t.Fatal("the second replica read updates")
	}
	if _, err := conn.Exec(context.Background(), `SELECT pg_advisory_unlock_all()`); err != nil {
		t.Fatal(err)
	}
	conn.Release()

	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); e.d.Run(ctx) }()
	deadline := time.Now().Add(5 * time.Second)
	for !connected() && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if !connected() {
		t.Fatal("the link did not connect the chat")
	}
	stop()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the worker did not stop")
	}
}
