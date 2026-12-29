package workreports_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/garage"
	"pasat/apps/api/internal/httpserver"
	"pasat/apps/api/internal/workreports"
)

const testSecret = "work-reports-integration-secret-of-32-chars"

var phoneSequence atomic.Int64

type object = map[string]any

type env struct {
	*testing.T
	pool    *pgxpool.Pool
	server  http.Handler
	pointID string
	owner   user
	staff   user
	driver  user
}

type user struct{ id, phone, token string }

func newEnv(t *testing.T) *env {
	t.Helper()
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run work report PostgreSQL scenarios")
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &env{T: t, pool: pool, server: newServer(t, pool, "test")}
	e.pointID = e.value(`
		INSERT INTO auto_service_points (name, category, location, booking_mode, time_zone)
		VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint(21, 52.2), 4326)::geography, 'both', 'Europe/Warsaw')
		RETURNING id::text
	`, fmt.Sprintf("work-reports-%d", time.Now().UnixNano()))
	e.owner, e.staff, e.driver = e.user(), e.user(), e.user()
	e.member(e.owner, "owner")
	e.member(e.staff, "staff")
	return e
}

func newServer(t *testing.T, pool *pgxpool.Pool, environment string) http.Handler {
	t.Helper()
	cfg := &config.Config{AllowedOrigins: []string{"http://localhost"}, Environment: environment, AuthTokenSecret: testSecret, UploadDir: t.TempDir(), PrivateDir: t.TempDir()}
	return httpserver.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), pool)
}

func (e *env) value(sql string, args ...any) string {
	e.Helper()
	var value string
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&value); err != nil {
		e.Fatalf("%v: %s", err, sql)
	}
	return value
}

func (e *env) count(sql string, args ...any) string {
	e.Helper()
	return e.value(`SELECT count(*)::text FROM `+sql, args...)
}

func (e *env) user() user {
	e.Helper()
	u := user{phone: fmt.Sprintf("+48%09d", (time.Now().UnixNano()/1000+phoneSequence.Add(1))%1e9)}
	u.id = e.value(`INSERT INTO users (phone) VALUES ($1) RETURNING id::text`, u.phone)
	hash := sha256.Sum256([]byte(u.id))
	sessionID := e.value(`
		INSERT INTO auth_sessions (user_id, refresh_token_hash, expires_at)
		VALUES ($1::uuid, $2, now() + interval '1 hour') RETURNING id::text
	`, u.id, hash[:])
	var err error
	if u.token, err = auth.NewTokenManager(testSecret).Issue(u.id, sessionID, []string{"client"}); err != nil {
		e.Fatal(err)
	}
	return u
}

func (e *env) member(u user, role string) {
	e.Helper()
	e.value(`
		INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role)
		VALUES ($1::uuid, $2::uuid, $3) RETURNING user_id::text
	`, e.pointID, u.id, role)
}

func (e *env) tag(slug string) string {
	e.Helper()
	return e.value(`SELECT id::text FROM tags WHERE slug = $1`, slug)
}

func (e *env) vehicle(u user) string {
	e.Helper()
	return e.value(`
		INSERT INTO garage_vehicles (user_id, make, model, current_odometer_km) VALUES ($1::uuid, 'VW', 'Passat', 100000) RETURNING id::text
	`, u.id)
}

// booking is a confirmed visit that started some hours from now and occupies its time.
func (e *env) booking(u user, vehicleID, workTagID string, startsIn time.Duration) string {
	e.Helper()
	serviceID := e.value(`
		INSERT INTO services (auto_service_point_id, name, duration_minutes, work_tag_id)
		VALUES ($1::uuid, $3, 60, $2::uuid) RETURNING id::text
	`, e.pointID, workTagID, fmt.Sprint("Замена масла ", phoneSequence.Add(1)))
	resourceID := e.value(`
		INSERT INTO booking_resources (auto_service_point_id, name, kind) VALUES ($1::uuid, $2, 'post') RETURNING id::text
	`, e.pointID, serviceID)
	startsAt := time.Now().Add(startsIn)
	id := e.value(`
		INSERT INTO bookings (auto_service_point_id, booking_resource_id, service_id, client_id, customer_name, customer_phone, garage_vehicle_id, vehicle_description, time_range)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'Клиент', $5, $6::uuid, 'VW Passat', tstzrange($7, $8)) RETURNING id::text
	`, e.pointID, resourceID, serviceID, u.id, u.phone, vehicleID, startsAt, startsAt.Add(time.Hour))
	e.value(`
		INSERT INTO booking_resource_intervals (booking_resource_id, booking_id, time_range)
		VALUES ($1::uuid, $2::uuid, tstzrange($3, $4)) RETURNING id::text
	`, resourceID, id, startsAt, startsAt.Add(time.Hour))
	return id
}

func (e *env) request(server http.Handler, u user, method, path, contentType string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/v1/"+path, body)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer "+u.token)
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, req)
	return recorder
}

// call sends JSON, checks the status and decodes the answer.
func call[T any](e *env, u user, method, path string, body any, status int) T {
	e.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		e.Fatal(err)
	}
	answer := e.request(e.server, u, method, path, "application/json", bytes.NewReader(data))
	var out T
	if answer.Code != status {
		e.Fatalf("%s %s = %d, want %d: %s", method, path, answer.Code, status, answer.Body)
	}
	if answer.Body.Len() > 0 {
		if err := json.Unmarshal(answer.Body.Bytes(), &out); err != nil {
			e.Fatal(err)
		}
	}
	return out
}

func (e *env) reports(rest string) string {
	return "service/points/" + e.pointID + "/work-reports" + rest
}

func (e *env) upload(reportID, name string) workreports.Photo {
	e.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		e.Fatal(err)
	}
	if err := png.Encode(part, image.NewGray(image.Rect(0, 0, 4, 4))); err != nil {
		e.Fatal(err)
	}
	if err := form.Close(); err != nil {
		e.Fatal(err)
	}
	answer := e.request(e.server, e.staff, http.MethodPost, e.reports("/"+reportID+"/photos"), form.FormDataContentType(), &body)
	if answer.Code != http.StatusCreated {
		e.Fatalf("upload = %d: %s", answer.Code, answer.Body)
	}
	var photo workreports.Photo
	if err := json.Unmarshal(answer.Body.Bytes(), &photo); err != nil {
		e.Fatal(err)
	}
	return photo
}

// input is the body of a save or a send: one work with this price and mileage.
func input(report workreports.ServiceReport, workTagID any, price int, odometer any) object {
	return object{
		"version": report.Version, "customer_name": report.CustomerName, "customer_phone": report.CustomerPhone,
		"vehicle_description": report.VehicleDescription, "vehicle_plate": "", "performed_on": report.PerformedOn,
		"odometer_km": odometer, "recommendations": "Проверить колодки", "total_minor": price,
		"items": []object{{"kind": "labor", "title": "Замена масла", "work_tag_id": workTagID, "quantity": 1, "unit": "", "unit_price_minor": price}},
	}
}

func TestReportOfVisit(t *testing.T) {
	e := newEnv(t)
	oil := e.tag("oil-change")
	vehicle := e.vehicle(e.driver)
	reminder := call[garage.MaintenanceReminder](e, e.driver, http.MethodPost, "garage/vehicles/"+vehicle+"/reminders",
		object{"title": "Масло", "work_tag_id": oil, "repeat_every_km": 7000, "repeat_every_months": 12, "next_due_odometer_km": 101000, "is_active": true}, 201)
	booking := e.booking(e.driver, vehicle, oil, -time.Hour)
	future := e.booking(e.driver, vehicle, oil, 72*time.Hour)

	call[any](e, e.staff, http.MethodPost, e.reports(""), object{"booking_id": future}, 409)
	report := call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports(""), object{"booking_id": booking}, 201)
	again := call[workreports.ServiceReport](e, e.owner, http.MethodPost, e.reports(""), object{"booking_id": booking}, 201)
	if again.ID != report.ID || report.Status != "draft" || len(report.Items) != 1 || report.Items[0].WorkTagID == nil || *report.Items[0].WorkTagID != oil || report.Recognition != "demo" {
		t.Fatalf("draft of the visit: %+v", report)
	}

	// The driver sees nothing until the report is sent.
	call[any](e, e.driver, http.MethodGet, "my/work-reports/"+report.ID, nil, 404)
	report = call[workreports.ServiceReport](e, e.staff, http.MethodPut, e.reports("/"+report.ID), input(report, oil, 15000, 120000), 200)
	call[any](e, e.staff, http.MethodPut, e.reports("/"+report.ID), object{"version": 1, "customer_name": "Клиент", "customer_phone": e.driver.phone, "performed_on": report.PerformedOn, "items": []object{}}, 409)
	wrongTotal := input(report, oil, 15000, 120000)
	wrongTotal["total_minor"] = 14000
	call[any](e, e.staff, http.MethodPost, e.reports("/"+report.ID+"/send"), wrongTotal, 400)

	report = call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports("/"+report.ID+"/send"), input(report, oil, 15000, 120000), 200)
	if report.Status != "completed" || report.TotalMinor != 15000 || report.CompletedAt == nil {
		t.Fatalf("sent report: %+v", report)
	}
	if status := e.value(`SELECT status FROM bookings WHERE id = $1::uuid`, booking); status != "completed" {
		t.Fatalf("the visit is %s", status)
	}
	for sql, want := range map[string]string{
		`booking_resource_intervals WHERE booking_id = $1::uuid`:                                        "0",
		`visits WHERE booking_id = $1::uuid AND work_order_id IS NOT NULL`:                              "1",
		`work_order_history h JOIN work_orders o ON o.id = h.work_order_id WHERE booking_id = $1::uuid`: "1",
	} {
		if got := e.count(sql, booking); got != want {
			t.Fatalf("%s: %s, want %s", sql, got, want)
		}
	}
	call[any](e, e.staff, http.MethodDelete, e.reports("/"+report.ID), nil, 409)

	accept := func(status int) workreports.AcceptedReport {
		t.Helper()
		return call[workreports.AcceptedReport](e, e.driver, http.MethodPost, "my/work-reports/"+report.ID+"/accept", object{"version": report.Version, "vehicle_id": vehicle}, status)
	}
	entries := func() []garage.MaintenanceEntry {
		t.Helper()
		return call[garage.VehicleDetail](e, e.driver, http.MethodGet, "garage/vehicles/"+vehicle, nil, 200).Entries
	}
	first := accept(200)
	if len(first.Moved) != 1 || first.Moved[0].ID != reminder.ID || *first.Moved[0].NextDueOdometerKm != 127000 {
		t.Fatalf("the reminder did not go to mileage + interval: %+v", first)
	}
	if second := accept(200); second.EntryID != first.EntryID {
		t.Fatalf("a repeated acceptance made another record: %+v", second)
	}

	// A correction is notified, needs a new acceptance and replaces the same record.
	report = call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports("/"+report.ID+"/send"), input(report, oil, 18000, 121000), 200)
	call[any](e, e.driver, http.MethodPost, "my/work-reports/"+report.ID+"/accept", object{"version": report.Version - 1, "vehicle_id": vehicle}, 409)
	call[any](e, e.driver, http.MethodDelete, "garage/entries/"+first.EntryID, nil, 200)
	corrected := accept(200)
	list := entries()
	if corrected.EntryID != first.EntryID || *corrected.Moved[0].NextDueOdometerKm != 128000 || len(list) != 1 ||
		*list[0].CostMinor != 18000 || list[0].WorkOrderID == nil || *list[0].WorkOrderID != report.ID || !list[0].ServiceConfirmed {
		t.Fatalf("after the correction: %+v, %+v", corrected, list)
	}
	if events := e.count(`outbox_events WHERE event_type = 'report.ready' AND aggregate_id = $1::uuid`, report.ID); events != "2" {
		t.Fatalf("%s messages for two sent versions", events)
	}
	// A buyer sees which records came from the service.
	share := call[garage.HistoryShare](e, e.driver, http.MethodPost, "garage/vehicles/"+vehicle+"/shares", object{"expires_in_days": 7}, 201)
	shared := httptest.NewRequest(http.MethodGet, "/api/v1/garage/shared-history", nil)
	shared.Header.Set(garage.ShareTokenHeader, share.Token)
	history := httptest.NewRecorder()
	e.server.ServeHTTP(history, shared)
	if history.Code != 200 || !bytes.Contains(history.Body.Bytes(), []byte(`"service_confirmed":true`)) || bytes.Contains(history.Body.Bytes(), []byte(report.ID)) {
		t.Fatalf("shared history = %d: %s", history.Code, history.Body)
	}
	other := e.vehicle(e.driver)
	call[any](e, e.driver, http.MethodPost, "my/work-reports/"+report.ID+"/accept", object{"version": report.Version, "vehicle_id": other}, 409)

	// The record of the service loses its mark when the driver changes the facts.
	call[any](e, e.driver, http.MethodPatch, "garage/entries/"+first.EntryID, object{"title": list[0].Title, "performed_on": list[0].PerformedOn, "odometer_km": 90000, "cost_minor": 18000, "notes": ""}, 200)
	if list = entries(); list[0].ServiceConfirmed || list[0].WorkOrderID == nil {
		t.Fatalf("a changed record is still confirmed: %+v", list[0])
	}
}

func TestReportWithoutMileageMovesOnlyTheDate(t *testing.T) {
	e := newEnv(t)
	oil := e.tag("oil-change")
	vehicle := e.vehicle(e.driver)
	call[any](e, e.driver, http.MethodPost, "garage/vehicles/"+vehicle+"/reminders",
		object{"title": "Масло", "work_tag_id": oil, "repeat_every_km": 7000, "repeat_every_months": 12, "next_due_odometer_km": 101000, "is_active": true}, 201)
	report := call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports(""), object{"booking_id": e.booking(e.driver, vehicle, oil, -time.Hour)}, 201)
	report = call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports("/"+report.ID+"/send"), input(report, oil, 15000, nil), 200)
	accepted := call[workreports.AcceptedReport](e, e.driver, http.MethodPost, "my/work-reports/"+report.ID+"/accept", object{"version": report.Version, "vehicle_id": vehicle}, 200)
	performedOn, err := time.Parse(time.DateOnly, report.PerformedOn)
	if err != nil {
		t.Fatal(err)
	}
	moved := accepted.Moved[0]
	if !moved.NeedsOdometer || moved.NextDueDate == nil || (*moved.NextDueDate)[:4] != fmt.Sprint(performedOn.Year()+1) || moved.NextDueOdometerKm != nil && *moved.NextDueOdometerKm != 101000 {
		t.Fatalf("without mileage: %+v", moved)
	}
}

func TestWalkInReportIsFoundByPhone(t *testing.T) {
	e := newEnv(t)
	oil := e.tag("oil-change")
	const phone = "+48500600700"
	customer := object{"customer_name": "Гость", "customer_phone": e.driver.phone, "vehicle_description": "Skoda Octavia"}
	report := call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports(""), customer, 201)
	customer["customer_phone"] = phone
	unknown := call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports(""), customer, 201)
	if report.DocumentNumber != "1" || unknown.DocumentNumber != "2" {
		t.Fatalf("numbers: %s, %s", report.DocumentNumber, unknown.DocumentNumber)
	}
	for _, item := range []workreports.ServiceReport{report, unknown} {
		call[any](e, e.staff, http.MethodPost, e.reports("/"+item.ID+"/send"), input(item, oil, 10000, 50000), 200)
	}
	type list struct{ Items []workreports.DriverReport }
	mine := call[list](e, e.driver, http.MethodGet, "my/work-reports", nil, 200).Items
	if len(mine) != 1 || mine[0].ID != report.ID || mine[0].Garage != nil {
		t.Fatalf("reports of the phone: %+v", mine)
	}
	call[any](e, e.driver, http.MethodGet, "my/work-reports/"+unknown.ID, nil, 404)

	// Without a reminder the work comes back with the usual interval, for a new one.
	vehicle := e.vehicle(e.driver)
	accepted := call[workreports.AcceptedReport](e, e.driver, http.MethodPost, "my/work-reports/"+report.ID+"/accept", object{"version": 2, "vehicle_id": vehicle}, 200)
	if len(accepted.Unmatched) != 1 || len(accepted.Unmatched[0].Candidates) != 0 || accepted.Unmatched[0].RepeatEveryKm == nil {
		t.Fatalf("work without a reminder: %+v", accepted)
	}
	if clientID := e.value(`SELECT client_id::text FROM work_orders WHERE id = $1::uuid`, report.ID); clientID != e.driver.id {
		t.Fatalf("the report belongs to %s", clientID)
	}
}

func TestDriverChoosesAmongReminders(t *testing.T) {
	e := newEnv(t)
	oil := e.tag("oil-change")
	vehicle := e.vehicle(e.driver)
	var ids []string
	for _, title := range []string{"Масло в двигателе", "Масло в коробке"} {
		ids = append(ids, call[garage.MaintenanceReminder](e, e.driver, http.MethodPost, "garage/vehicles/"+vehicle+"/reminders",
			object{"title": title, "work_tag_id": oil, "repeat_every_km": 7000, "next_due_odometer_km": 101000, "is_active": true}, 201).ID)
	}
	report := call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports(""), object{"booking_id": e.booking(e.driver, vehicle, oil, -time.Hour)}, 201)
	report = call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports("/"+report.ID+"/send"), input(report, oil, 15000, 120000), 200)
	path := "my/work-reports/" + report.ID + "/accept"
	accepted := call[workreports.AcceptedReport](e, e.driver, http.MethodPost, path, object{"version": report.Version, "vehicle_id": vehicle}, 200)
	if len(accepted.Moved) != 0 || len(accepted.Unmatched) != 1 || len(accepted.Unmatched[0].Candidates) != 2 {
		t.Fatalf("ambiguous work: %+v", accepted)
	}
	choice := []object{{"item_id": accepted.Unmatched[0].ItemID, "reminder_id": ids[1]}}
	chosen := call[workreports.AcceptedReport](e, e.driver, http.MethodPost, path, object{"version": report.Version, "vehicle_id": vehicle, "reminders": choice}, 200)
	if chosen.EntryID != accepted.EntryID || len(chosen.Moved) != 1 || chosen.Moved[0].ID != ids[1] {
		t.Fatalf("chosen reminder: %+v", chosen)
	}
}

func TestStrangersGetNothing(t *testing.T) {
	e := newEnv(t)
	oil := e.tag("oil-change")
	vehicle, stranger := e.vehicle(e.driver), e.user()
	booking := e.booking(e.driver, vehicle, oil, -time.Hour)
	call[any](e, stranger, http.MethodPost, e.reports(""), object{"booking_id": booking}, 404)
	report := call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports(""), object{"booking_id": booking}, 201)
	photo := e.upload(report.ID, "list.png")
	photoPath := "/" + report.ID + "/photos/" + photo.ID
	sent := call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports("/"+report.ID+"/send"), input(report, oil, 15000, nil), 200)

	for _, u := range []user{stranger, e.driver} {
		call[any](e, u, http.MethodGet, e.reports(""), nil, 404)
		call[any](e, u, http.MethodGet, e.reports("/"+report.ID), nil, 404)
		call[any](e, u, http.MethodGet, e.reports(photoPath), nil, 404)
		call[any](e, u, http.MethodDelete, e.reports(photoPath), nil, 404)
		call[any](e, u, http.MethodPost, e.reports(photoPath+"/recognize"), nil, 404)
		call[any](e, u, http.MethodPost, e.reports("/"+report.ID+"/send"), input(sent, oil, 15000, nil), 404)
	}
	call[any](e, stranger, http.MethodGet, "my/work-reports/"+report.ID, nil, 404)
	call[any](e, stranger, http.MethodGet, "my/work-reports"+photoPath, nil, 404)
	call[any](e, stranger, http.MethodPost, "my/work-reports/"+report.ID+"/accept", object{"version": sent.Version, "vehicle_id": e.vehicle(stranger)}, 404)
	// The driver cannot put the report into someone else's car.
	call[any](e, e.driver, http.MethodPost, "my/work-reports/"+report.ID+"/accept", object{"version": sent.Version, "vehicle_id": e.vehicle(stranger)}, 404)

	for path, u := range map[string]user{e.reports(photoPath): e.staff, "my/work-reports" + photoPath: e.driver} {
		answer := e.request(e.server, u, http.MethodGet, path, "", nil)
		if answer.Code != 200 || answer.Header().Get("Content-Type") != "image/png" || answer.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("%s = %d %v", path, answer.Code, answer.Header())
		}
	}
	// A member of another service does not reach the report through that service.
	other := newEnv(t)
	call[any](other, other.owner, http.MethodGet, other.reports("/"+report.ID), nil, 404)
}

func TestRecognition(t *testing.T) {
	e := newEnv(t)
	report := call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports(""), object{"customer_name": "Гость", "customer_phone": e.driver.phone}, 201)
	recognize := func(name string) workreports.Recognition {
		t.Helper()
		photo := e.upload(report.ID, name)
		return call[workreports.Recognition](e, e.staff, http.MethodPost, e.reports("/"+report.ID+"/photos/"+photo.ID+"/recognize"), nil, 200)
	}
	full := recognize("list.png")
	if full.Status != "complete" || len(full.Lines) != 3 || full.Lines[0].WorkTagID == nil || full.Lines[0].Uncertain || !full.Lines[2].Uncertain || !slices.Equal(full.Uncertain, []string{"odometer"}) {
		t.Fatalf("complete: %+v", full)
	}
	if partial := recognize("partial.png"); partial.Status != "partial" || !slices.Contains(partial.Uncertain, "total") {
		t.Fatalf("partial: %+v", partial)
	}
	if unreadable := recognize("unreadable.png"); unreadable.Status != "unreadable" || len(unreadable.Lines) != 0 {
		t.Fatalf("unreadable: %+v", unreadable)
	}
	// The result is only offered: the report itself has not changed.
	saved := call[workreports.ServiceReport](e, e.staff, http.MethodGet, e.reports("/"+report.ID), nil, 200)
	if len(saved.Items) != 0 || saved.Version != report.Version || len(saved.Photos) != 3 {
		t.Fatalf("recognition changed the report: %+v", saved)
	}

	for _, environment := range []string{"production", "staging", ""} {
		if workreports.NewRecognizer(environment) != nil {
			t.Fatalf("the mock works in %q", environment)
		}
	}
	production := newServer(t, e.pool, "production")
	if answer := e.request(production, e.staff, http.MethodPost, e.reports("/"+report.ID+"/photos/"+saved.Photos[0].ID+"/recognize"), "", nil); answer.Code != 503 {
		t.Fatalf("recognition in production = %d: %s", answer.Code, answer.Body)
	}
	answer := e.request(production, e.staff, http.MethodGet, e.reports("/"+report.ID), "", nil)
	if !bytes.Contains(answer.Body.Bytes(), []byte(`"recognition":""`)) {
		t.Fatalf("production offers recognition: %s", answer.Body)
	}
	call[any](e, e.staff, http.MethodDelete, e.reports("/"+report.ID), nil, 204)
}
