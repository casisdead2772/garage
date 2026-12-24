package garage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
)

const testSecret = "garage-integration-secret-of-32-characters"

type testGarage struct {
	*testing.T
	pool       *pgxpool.Pool
	echo       *echo.Echo
	privateDir string
}

type driver struct {
	garage *testGarage
	id     string
	token  string
}

func newTestGarage(t *testing.T) *testGarage {
	t.Helper()
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run garage PostgreSQL scenarios")
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	g := &testGarage{T: t, pool: pool, echo: echo.New(), privateDir: t.TempDir()}
	NewHandler(pool, "PLN", time.UTC, g.privateDir).Register(g.echo, auth.RequireAuth(auth.NewTokenManager(testSecret), pool))
	return g
}

func (g *testGarage) driver() *driver {
	g.Helper()
	ctx := context.Background()
	d := &driver{garage: g}
	nano := time.Now().UnixNano()
	if err := g.pool.QueryRow(ctx, `INSERT INTO users (phone) VALUES ($1) RETURNING id::text`, fmt.Sprintf("+48%012d", nano%1e12)).Scan(&d.id); err != nil {
		g.Fatal(err)
	}
	hash := sha256.Sum256(fmt.Append(nil, "refresh", d.id))
	var sessionID string
	if err := g.pool.QueryRow(ctx, `
		INSERT INTO auth_sessions (user_id, refresh_token_hash, expires_at)
		VALUES ($1::uuid, $2, now() + interval '1 hour') RETURNING id::text
	`, d.id, hash[:]).Scan(&sessionID); err != nil {
		g.Fatal(err)
	}
	var err error
	if d.token, err = auth.NewTokenManager(testSecret).Issue(d.id, sessionID, []string{"client"}); err != nil {
		g.Fatal(err)
	}
	return d
}

func (g *testGarage) send(token, method, path, contentType string, body io.Reader, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/v1/garage/"+path, body)
	req.Header.Set("Content-Type", contentType)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	recorder := httptest.NewRecorder()
	g.echo.ServeHTTP(recorder, req)
	return recorder
}

type object = map[string]any

// call sends JSON, checks the status and decodes the answer into out.
func (d *driver) call(method, path string, body any, status int, out any) {
	d.garage.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		d.garage.Fatal(err)
	}
	answer := d.garage.send(d.token, method, path, "application/json", bytes.NewReader(data))
	if answer.Code != status {
		d.garage.Fatalf("%s %s = %d, want %d: %s", method, path, answer.Code, status, answer.Body)
	}
	if out != nil {
		if err := json.Unmarshal(answer.Body.Bytes(), out); err != nil {
			d.garage.Fatal(err)
		}
	}
}

func (d *driver) vehicle(odometer any) Vehicle {
	d.garage.Helper()
	var vehicle Vehicle
	d.call(http.MethodPost, "vehicles", object{"make": "VW", "model": "Passat", "model_year": 2016, "license_plate": "WB777", "current_odometer_km": odometer, "notes": "secret car note"}, 201, &vehicle)
	return vehicle
}

func (d *driver) detail(id string) VehicleDetail {
	d.garage.Helper()
	var detail VehicleDetail
	d.call(http.MethodGet, "vehicles/"+id, nil, 200, &detail)
	return detail
}

func (d *driver) reminder(vehicleID string, body object) MaintenanceReminder {
	d.garage.Helper()
	body["is_active"] = true
	var reminder MaintenanceReminder
	d.call(http.MethodPost, "vehicles/"+vehicleID+"/reminders", body, 201, &reminder)
	return reminder
}

func (d *driver) entry(vehicleID string, body object) MaintenanceEntry {
	d.garage.Helper()
	var entry MaintenanceEntry
	d.call(http.MethodPost, "vehicles/"+vehicleID+"/entries", work(body), 201, &entry)
	return entry
}

// work fills in what every record needs.
func work(body object) object {
	full := object{"title": "Работа", "performed_on": "2026-06-01", "odometer_km": nil, "cost_minor": nil, "notes": "", "repeat_every_km": nil, "repeat_every_months": nil}
	for key, value := range body {
		full[key] = value
	}
	return full
}

func (d *driver) upload(path, name string, data []byte) *httptest.ResponseRecorder {
	d.garage.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", name)
	if err != nil {
		d.garage.Fatal(err)
	}
	_, _ = part.Write(data)
	_ = writer.Close()
	return d.garage.send(d.token, http.MethodPost, path, writer.FormDataContentType(), &body)
}

func (d *driver) uploaded(path, name string, data []byte) StoredFile {
	d.garage.Helper()
	answer := d.upload(path, name, data)
	var file StoredFile
	if answer.Code != 201 || json.Unmarshal(answer.Body.Bytes(), &file) != nil {
		d.garage.Fatalf("upload to %s = %d: %s", path, answer.Code, answer.Body)
	}
	return file
}

func (g *testGarage) tag(slug string) string {
	g.Helper()
	var id string
	if err := g.pool.QueryRow(context.Background(), `SELECT id::text FROM tags WHERE slug = $1 AND kind IN ('specialization', 'vehicle_make')`, slug).Scan(&id); err != nil {
		g.Fatal(err)
	}
	return id
}

func (g *testGarage) filesOnDisk() int {
	items, err := os.ReadDir(filepath.Join(g.privateDir, "garage"))
	if err != nil && !os.IsNotExist(err) {
		g.Fatal(err)
	}
	return len(items)
}

func text[T any](value *T) string {
	if value == nil {
		return "-"
	}
	return fmt.Sprint(*value)
}

func photo(t *testing.T) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, image.NewGray(image.Rect(0, 0, 4, 4)), nil); err != nil {
		t.Fatal(err)
	}
	data := buffer.Bytes()
	comment := append([]byte{0xff, 0xfe, 0x00, 0x0c}, "GPS SECRET"...)
	return append(append(append([]byte{}, data[:2]...), comment...), data[2:]...)
}

func TestReminderMovement(t *testing.T) {
	g := newTestGarage(t)
	d := g.driver()
	oil := g.tag("oil-change")
	vehicle := d.vehicle(119000)

	check := func(name, reminderID, wantDate, wantKm string) MaintenanceReminder {
		t.Helper()
		for _, reminder := range d.detail(vehicle.ID).Reminders {
			if reminder.ID == reminderID {
				if text(reminder.NextDueDate) != wantDate || text(reminder.NextDueOdometerKm) != wantKm {
					t.Fatalf("%s: due %s, %s; want %s, %s", name, text(reminder.NextDueDate), text(reminder.NextDueOdometerKm), wantDate, wantKm)
				}
				return reminder
			}
		}
		t.Fatalf("%s: reminder not found", name)
		return MaintenanceReminder{}
	}

	reminder := d.reminder(vehicle.ID, object{"title": "Масло", "repeat_every_km": 7000, "repeat_every_months": 12, "next_due_date": "2026-03-01", "next_due_odometer_km": 119500})
	if text(reminder.WorkTagID) != oil {
		t.Fatal("an unambiguous title got no tag")
	}
	check("typed by the driver", reminder.ID, "2026-03-01", "119500")

	// The tag finds the reminder; 120000 + 7000, never 119500 + 7000.
	entry := d.entry(vehicle.ID, object{"title": "Масло Castrol", "work_tag_id": oil, "odometer_km": 120000})
	if text(entry.ReminderID) != reminder.ID {
		t.Fatalf("the work did not find its reminder: %+v", entry)
	}
	check("completed", reminder.ID, "2027-06-01", "127000")

	d.call(http.MethodPatch, "entries/"+entry.ID, work(object{"title": "Масло Castrol", "performed_on": "2026-07-31", "odometer_km": 121000, "reminder_id": reminder.ID}), 200, &entry)
	check("record edited", reminder.ID, "2027-07-31", "128000")
	if text(entry.WorkTagID) != oil {
		t.Fatal("an old client that does not send the tag dropped it")
	}

	second := d.entry(vehicle.ID, object{"title": "Масло", "performed_on": "2026-08-31", "reminder_id": reminder.ID})
	if !check("without mileage only the date moves", reminder.ID, "2027-08-31", "128000").NeedsOdometer {
		t.Fatal("the mileage is not asked for")
	}
	d.call(http.MethodDelete, "entries/"+second.ID, nil, 200, nil)
	check("record deleted", reminder.ID, "2027-07-31", "128000")
	d.call(http.MethodPost, "entries/"+second.ID+"/restore", nil, 204, nil)
	check("record restored", reminder.ID, "2027-08-31", "128000")
	d.call(http.MethodDelete, "entries/"+second.ID, nil, 200, nil)

	d.entry(vehicle.ID, object{"title": "Масло", "performed_on": "2024-01-01", "odometer_km": 100000, "work_tag_id": oil})
	check("an older record changes nothing", reminder.ID, "2027-07-31", "128000")

	patch := object{"title": "Масло и фильтр", "work_tag_id": oil, "repeat_every_km": 7000, "repeat_every_months": 12, "next_due_date": "2027-07-31", "next_due_odometer_km": 128000, "is_active": true}
	d.call(http.MethodPatch, "reminders/"+reminder.ID, patch, 200, nil)
	d.call(http.MethodPatch, "entries/"+entry.ID, work(object{"title": "Масло", "odometer_km": 120500, "reminder_id": reminder.ID}), 200, nil)
	check("a new title does not freeze the due values", reminder.ID, "2027-06-01", "127500")

	patch["next_due_date"], patch["next_due_odometer_km"], patch["repeat_every_km"] = "2027-06-01", 127500, 10000
	d.call(http.MethodPatch, "reminders/"+reminder.ID, patch, 200, nil)
	check("a new interval counts from the last work", reminder.ID, "2027-06-01", "130500")

	patch["next_due_odometer_km"] = 126000
	d.call(http.MethodPatch, "reminders/"+reminder.ID, patch, 200, nil)
	check("the driver's own mileage wins", reminder.ID, "2027-06-01", "126000")
	last := d.entry(vehicle.ID, object{"title": "Масло", "performed_on": "2026-09-30", "odometer_km": 125000, "work_tag_id": oil})
	check("until the next work", reminder.ID, "2027-09-30", "135000")

	d.call(http.MethodPatch, "entries/"+last.ID, work(object{"title": "Масло", "performed_on": "2026-09-30", "odometer_km": 125000, "reminder_id": nil}), 200, nil)
	check("the record no longer completes it", reminder.ID, "2027-06-01", "126000")

	d.call(http.MethodDelete, "reminders/"+reminder.ID, nil, 200, nil)
	d.call(http.MethodPatch, "entries/"+entry.ID, work(object{"title": "Масло", "odometer_km": 120500, "reminder_id": nil}), 200, &entry)
	if entry.ReminderID != nil {
		t.Fatal("a deleted reminder is visible in the record")
	}
	d.call(http.MethodPost, "reminders/"+reminder.ID+"/restore", nil, 204, nil)
	check("restored with its history", reminder.ID, "2027-06-01", "126000")

	once := d.reminder(vehicle.ID, object{"title": "Поменять дворники", "next_due_date": "2026-05-01"})
	d.entry(vehicle.ID, object{"title": "Дворники", "reminder_id": once.ID})
	if done := check("a reminder without repeat is done", once.ID, "-", "-"); done.IsOverdue || text(done.LastPerformedOn) != "2026-06-01" {
		t.Fatalf("a completed reminder is still due: %+v", done)
	}

	created := d.entry(vehicle.ID, object{"title": "Развал", "performed_on": "2026-01-31", "odometer_km": 118000, "repeat_every_months": 1, "reminder_id": nil})
	check("a new reminder from a record, end of month", text(created.ReminderID), "2026-02-28", "-")
}

func TestRecordWork(t *testing.T) {
	g := newTestGarage(t)
	d, stranger := g.driver(), g.driver()
	oil, brakes, filter := g.tag("oil-change"), g.tag("brake-fluid-replacement"), g.tag("air-filter-replacement")
	vehicle := d.vehicle(100000)
	oilReminder := d.reminder(vehicle.ID, object{"title": "Масло", "repeat_every_km": 7000, "next_due_odometer_km": 101000})
	once := d.reminder(vehicle.ID, object{"title": "Тормозная жидкость", "next_due_date": "2026-01-01"})
	for range 2 {
		d.reminder(vehicle.ID, object{"title": "Воздушный фильтр", "next_due_date": "2026-01-01"})
	}

	record := func(completed CompletedWork) (RecordedWork, error) {
		t.Helper()
		var recorded RecordedWork
		err := withTx(context.Background(), g.pool, "test", func(tx pgx.Tx) error {
			var err error
			recorded, err = RecordWork(context.Background(), tx, completed)
			return err
		})
		return recorded, err
	}
	odometer, suggested, months := 120000, 15000, 24
	completed := CompletedWork{
		UserID: d.id, VehicleID: vehicle.ID, Title: "Визит", PerformedOn: "2026-06-01", OdometerKm: &odometer, Currency: "PLN",
		Works: []WorkItem{
			{WorkTagID: &oil, SuggestedEveryKm: &suggested},
			{WorkTagID: &brakes, SuggestedEveryMonths: &months},
			{WorkTagID: &filter},
			{},
		},
	}
	recorded, err := record(completed)
	if err != nil {
		t.Fatal(err)
	}
	if len(recorded.Moved) != 2 || recorded.Moved[0].ID != oilReminder.ID || text(recorded.Moved[0].NextDueOdometerKm) != "127000" {
		t.Fatalf("the driver's interval was not used: %+v", recorded.Moved)
	}
	if recorded.Moved[1].ID != once.ID || text(recorded.Moved[1].NextDueDate) != "2028-06-01" {
		t.Fatalf("the suggested interval was not used: %+v", recorded.Moved)
	}
	if len(recorded.Unmatched) != 2 || recorded.Unmatched[0].Index != 2 || len(recorded.Unmatched[0].CandidateIDs) != 2 || len(recorded.Unmatched[1].CandidateIDs) != 0 {
		t.Fatalf("unmatched works: %+v", recorded.Unmatched)
	}

	// A corrected report replaces the record; its smaller mileage does not lower the car's.
	odometer = 119000
	completed.EntryID = recorded.EntryID
	if recorded, err = record(completed); err != nil || text(recorded.Moved[0].NextDueOdometerKm) != "126000" {
		t.Fatalf("corrected report: %+v, %v", recorded, err)
	}
	// The driver's form knows one reminder and must not drop the other.
	var entry MaintenanceEntry
	d.call(http.MethodPatch, "entries/"+recorded.EntryID, work(object{"title": "Визит", "odometer_km": 119000, "reminder_id": oilReminder.ID}), 200, &entry)
	detail := d.detail(vehicle.ID)
	if len(detail.Entries) != 1 || len(entry.ReminderIDs) != 2 || *detail.CurrentOdometerKm != 120000 {
		t.Fatalf("after the correction: %d entries, reminders %v, odometer %d", len(detail.Entries), entry.ReminderIDs, *detail.CurrentOdometerKm)
	}

	completed.UserID = stranger.id
	if _, err := record(completed); err == nil {
		t.Fatal("a stranger recorded work")
	}
	foreign := stranger.vehicle(1)
	completed.VehicleID = foreign.ID
	if _, err := record(completed); err == nil {
		t.Fatal("a record moved to another car")
	}
}

func TestOdometer(t *testing.T) {
	g := newTestGarage(t)
	d := g.driver()
	vehicle := d.vehicle(nil)
	day := func(ago int) string { return time.Now().UTC().AddDate(0, 0, -ago).Format(time.DateOnly) }
	current := func(want int) VehicleDetail {
		t.Helper()
		detail := d.detail(vehicle.ID)
		if detail.CurrentOdometerKm == nil || *detail.CurrentOdometerKm != want {
			t.Fatalf("odometer %s, want %d", text(detail.CurrentOdometerKm), want)
		}
		return detail
	}
	d.entry(vehicle.ID, object{"performed_on": day(110), "odometer_km": 100000})
	current(100000)
	fuel := object{"fueled_on": day(10), "odometer_km": 105000, "liters": 40, "cost_minor": nil, "full_tank": true, "station": "", "notes": ""}
	d.call(http.MethodPost, "vehicles/"+vehicle.ID+"/fuel-entries", fuel, 201, nil)
	estimate := current(105000).OdometerEstimate
	if estimate == nil || *estimate != (OdometerEstimate{OdometerKm: 105500, DailyKm: 50, BasedOnDays: 100}) {
		t.Fatalf("estimate: %+v", estimate)
	}
	d.entry(vehicle.ID, object{"performed_on": day(200), "odometer_km": 90000})
	d.entry(vehicle.ID, object{"performed_on": day(1)})
	current(105000)

	d.call(http.MethodPost, "vehicles/"+vehicle.ID+"/odometer", object{"odometer_km": 104000}, 409, nil)
	d.call(http.MethodPost, "vehicles/"+vehicle.ID+"/odometer", object{"odometer_km": 106000}, 200, nil)
	if detail := current(106000); detail.OdometerEstimate != nil || text(detail.OdometerUpdatedOn) != day(0) {
		t.Fatalf("after an update today: %+v, %s", detail.OdometerEstimate, text(detail.OdometerUpdatedOn))
	}
	d.call(http.MethodPost, "vehicles/"+vehicle.ID+"/odometer", object{"odometer_km": 104000, "allow_decrease": true}, 200, nil)
	current(104000)
}

func TestTags(t *testing.T) {
	g := newTestGarage(t)
	d := g.driver()
	vehicle := d.vehicle(nil)
	if text(vehicle.MakeTagID) != g.tag("volkswagen") {
		t.Fatalf("VW is not Volkswagen: %s", text(vehicle.MakeTagID))
	}
	body := object{"make": "Самодельная", "model": "X", "model_year": nil, "license_plate": "", "current_odometer_km": nil, "notes": "", "vin": " wvw zzz3bz we689725 "}
	d.call(http.MethodPatch, "vehicles/"+vehicle.ID, body, 200, &vehicle)
	if vehicle.MakeTagID != nil || vehicle.VIN != "WVWZZZ3BZWE689725" {
		t.Fatalf("free text: %+v", vehicle)
	}
	delete(body, "vin")
	d.call(http.MethodPatch, "vehicles/"+vehicle.ID, body, 200, &vehicle)
	if vehicle.VIN == "" {
		t.Fatal("a client without VIN erased it")
	}
	if entry := d.entry(vehicle.ID, object{"title": "Диски"}); entry.WorkTagID != nil {
		t.Fatal("an ambiguous title got a tag")
	}
	body["make_tag_id"] = g.tag("oil-change")
	d.call(http.MethodPatch, "vehicles/"+vehicle.ID, body, 400, nil)
}

func TestStrangersAndAnonymous(t *testing.T) {
	g := newTestGarage(t)
	owner, stranger := g.driver(), g.driver()
	vehicle := owner.vehicle(1000)
	entry := owner.entry(vehicle.ID, object{})
	reminder := owner.reminder(vehicle.ID, object{"title": "Масло", "next_due_date": "2027-01-01"})
	var fuel FuelEntry
	fuelBody := object{"fueled_on": "2026-06-01", "odometer_km": 1000, "liters": 40, "full_tank": true, "station": "", "notes": ""}
	owner.call(http.MethodPost, "vehicles/"+vehicle.ID+"/fuel-entries", fuelBody, 201, &fuel)
	var document Document
	documentBody := object{"kind": "insurance", "title": "", "expires_on": "2027-01-01", "notes": ""}
	owner.call(http.MethodPost, "vehicles/"+vehicle.ID+"/documents", documentBody, 201, &document)
	file := owner.uploaded("documents/"+document.ID+"/files", "a.jpg", photo(t))
	var share HistoryShare
	owner.call(http.MethodPost, "vehicles/"+vehicle.ID+"/shares", object{"expires_in_days": 7}, 201, &share)

	ids := map[string]string{"vehicles": vehicle.ID, "entries": entry.ID, "fuel-entries": fuel.ID, "reminders": reminder.ID, "documents": document.ID, "files": file.ID, "shares": share.ID}
	reminderBody := object{"title": "x", "next_due_date": "2027-01-01", "is_active": true}
	bodies := map[string]any{
		"PATCH vehicles": object{"make": "x", "model": "x"}, "PATCH entries": work(object{}), "PATCH fuel-entries": fuelBody,
		"PATCH reminders": reminderBody, "PATCH documents": documentBody, "POST vehicles entries": work(object{}),
		"POST vehicles fuel-entries": fuelBody, "POST vehicles reminders": reminderBody,
		"POST vehicles reminders batch": object{"items": []any{reminderBody}}, "POST vehicles odometer": object{"odometer_km": 2000},
		"POST vehicles documents": documentBody, "POST vehicles shares": object{"expires_in_days": 7},
	}
	checked := 0
	for _, route := range g.echo.Routes() {
		path := strings.TrimPrefix(route.Path, "/api/v1/garage/")
		if route.Method == echo.RouteNotFound || path == "shared-history" {
			continue
		}
		kind, rest, hasID := strings.Cut(path, "/:id")
		path = strings.Replace(path, ":id", ids[kind], 1)
		if answer := g.send("", route.Method, path, "application/json", strings.NewReader("{}")); answer.Code != 401 {
			t.Errorf("%s %s without a session = %d", route.Method, route.Path, answer.Code)
		}
		if !hasID {
			continue
		}
		checked++
		if strings.HasSuffix(path, "/files") {
			if answer := stranger.upload(path, "a.jpg", photo(t)); answer.Code != 404 {
				t.Errorf("a stranger uploaded to %s: %d", path, answer.Code)
			}
			continue
		}
		key := strings.Join(strings.Fields(route.Method+" "+kind+" "+strings.ReplaceAll(rest, "/", " ")), " ")
		stranger.call(route.Method, path, bodies[key], 404, nil)
	}
	if checked < 28 {
		t.Fatalf("only %d routes were checked", checked)
	}
	if g.filesOnDisk() != 1 {
		t.Fatal("a refused upload left a file")
	}
	var list struct{ Items []any }
	stranger.call(http.MethodGet, "vehicles", nil, 200, &list)
	if len(list.Items) != 0 {
		t.Fatal("a stranger sees the car in the list")
	}

	own := stranger.vehicle(1)
	stranger.call(http.MethodPost, "vehicles/"+own.ID+"/entries", work(object{"reminder_id": reminder.ID}), 404, nil)
	stranger.call(http.MethodPost, "vehicles/"+own.ID+"/entries", work(object{"reminder_id": reminder.ID, "repeat_every_km": 5}), 404, nil)
	if after := owner.detail(vehicle.ID); after.Reminders[0].RepeatEveryKm != nil || after.Make != "VW" {
		t.Fatal("a stranger changed the garage")
	}
}

func TestFilesDeletionAndCleanup(t *testing.T) {
	g := newTestGarage(t)
	d := g.driver()
	vehicle := d.vehicle(1000)
	entry := d.entry(vehicle.ID, object{"cost_minor": 100})
	path := "entries/" + entry.ID + "/files"

	file := d.uploaded(path, "чек.png", photo(t))
	answer := g.send(d.token, http.MethodGet, "files/"+file.ID, "", nil)
	if answer.Code != 200 || answer.Header().Get("Content-Type") != "image/jpeg" || bytes.Contains(answer.Body.Bytes(), []byte("SECRET")) ||
		answer.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(answer.Header().Get("Cache-Control"), "no-store") {
		t.Fatalf("download: %d %v", answer.Code, answer.Header())
	}
	if code := d.upload(path, "a.jpg", []byte("<html>")).Code; code != 415 {
		t.Fatalf("a page as a photo = %d", code)
	}
	if code := d.upload(path, "a.pdf", append([]byte("%PDF-1.4"), make([]byte, maxFileSize)...)).Code; code != 413 {
		t.Fatalf("a large file = %d", code)
	}
	pdf := d.uploaded(path, "a.pdf", []byte("%PDF-1.4\n%%EOF"))

	d.call(http.MethodDelete, "files/"+pdf.ID, nil, 200, nil)
	d.call(http.MethodGet, "files/"+pdf.ID, nil, 404, nil)
	d.call(http.MethodPost, "files/"+pdf.ID+"/restore", nil, 204, nil)
	d.call(http.MethodDelete, "entries/"+entry.ID, nil, 200, nil)
	d.call(http.MethodGet, "files/"+file.ID, nil, 404, nil)
	d.call(http.MethodDelete, "entries/"+entry.ID, nil, 404, nil)
	d.call(http.MethodPatch, "entries/"+entry.ID, work(object{}), 404, nil)
	if detail := d.detail(vehicle.ID); len(detail.Entries) != 0 || detail.TotalCostMinor != 0 || detail.EntriesCount != 0 {
		t.Fatalf("a deleted record is counted: %+v", detail.Vehicle)
	}
	var deleted struct{ Items []DeletedItem }
	d.call(http.MethodGet, "deleted", nil, 200, &deleted)
	if len(deleted.Items) != 1 || deleted.Items[0].Kind != "entry" || deleted.Items[0].ID != entry.ID {
		t.Fatalf("deleted items: %+v", deleted.Items)
	}
	d.call(http.MethodPost, "entries/"+entry.ID+"/restore", nil, 204, nil)
	if detail := d.detail(vehicle.ID); len(detail.Entries) != 1 || len(detail.Entries[0].Files) != 2 {
		t.Fatal("the record came back without its files")
	}

	// A booking keeps its own text about the car.
	ctx := context.Background()
	cleaner := NewCleaner(g.pool, g.privateDir)
	reminder := d.reminder(vehicle.ID, object{"title": "Масло", "next_due_date": "2027-01-01"})
	d.entry(vehicle.ID, object{"reminder_id": reminder.ID})
	d.call(http.MethodDelete, "vehicles/"+vehicle.ID, nil, 200, nil)
	d.call(http.MethodGet, "vehicles/"+vehicle.ID, nil, 404, nil)
	d.call(http.MethodPost, "entries/"+entry.ID+"/restore", nil, 404, nil)
	if err := cleaner.Clean(ctx, time.Now().Add(restoreWindow)); err != nil {
		t.Fatal(err)
	}
	d.call(http.MethodPost, "vehicles/"+vehicle.ID+"/restore", nil, 204, nil)
	if len(d.detail(vehicle.ID).Entries) != 2 || g.filesOnDisk() != 2 {
		t.Fatal("the car came back incomplete")
	}

	d.call(http.MethodDelete, "vehicles/"+vehicle.ID, nil, 200, nil)
	if _, err := g.pool.Exec(ctx, `UPDATE garage_vehicles SET deleted_at = now() - interval '7 days 1 minute' WHERE id = $1::uuid`, vehicle.ID); err != nil {
		t.Fatal(err)
	}
	d.call(http.MethodPost, "vehicles/"+vehicle.ID+"/restore", nil, 404, nil)
	if err := cleaner.Clean(ctx, time.Now().Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := g.pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM garage_vehicles WHERE id = $1::uuid) + (SELECT count(*) FROM garage_files WHERE vehicle_id = $1::uuid)
			+ (SELECT count(*) FROM garage_maintenance_entries WHERE vehicle_id = $1::uuid)
	`, vehicle.ID).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 || g.filesOnDisk() != 0 {
		t.Fatalf("after the cleanup: %d rows, %d files", left, g.filesOnDisk())
	}
}

func TestHistoryShare(t *testing.T) {
	g := newTestGarage(t)
	d := g.driver()
	vehicle := d.vehicle(1000)
	d.call(http.MethodPatch, "vehicles/"+vehicle.ID, object{"make": "VW", "model": "Passat", "license_plate": "WB777", "current_odometer_km": 1000, "notes": "secret car note", "vin": "WVWZZZ3BZWE689725"}, 200, nil)
	d.entry(vehicle.ID, object{"title": "Замена масла", "odometer_km": 900, "cost_minor": 98765, "notes": "secret work note"})
	open := func(token string, status int) string {
		t.Helper()
		answer := g.send("", http.MethodGet, "shared-history", "", nil, ShareTokenHeader, token)
		if answer.Code != status {
			t.Fatalf("shared history = %d, want %d: %s", answer.Code, status, answer.Body)
		}
		return answer.Body.String()
	}
	secrets := map[string]string{"show_plate": "WB777", "show_vin": "WVWZZZ3BZWE689725", "show_prices": "98765", "show_notes": "secret work note"}
	fields := map[string]string{"show_plate": `"license_plate"`, "show_vin": `"vin"`, "show_prices": `"cost_minor"`, "show_notes": `"notes"`}
	var share HistoryShare
	for _, shown := range []string{"", "show_plate", "show_vin", "show_prices", "show_notes"} {
		body := object{"expires_in_days": 7}
		if shown != "" {
			body[shown] = true
		}
		d.call(http.MethodPost, "vehicles/"+vehicle.ID+"/shares", body, 201, &share)
		history := open(share.Token, 200)
		if !strings.Contains(history, "Замена масла") || strings.Contains(history, "secret car note") || strings.Contains(history, vehicle.ID) {
			t.Fatalf("history: %s", history)
		}
		for name, secret := range secrets {
			if strings.Contains(history, secret) != (name == shown) || strings.Contains(history, fields[name]) != (name == shown) {
				t.Errorf("with %q shown, %s is wrong: %s", shown, name, history)
			}
		}
	}
	if len(share.Token) != 43 {
		t.Fatalf("token of %d characters", len(share.Token))
	}
	open("", 404)
	open(share.Token[:42]+"-", 404)
	var list struct{ Items []HistoryShare }
	d.call(http.MethodGet, "vehicles/"+vehicle.ID+"/shares", nil, 200, &list)
	if len(list.Items) != 5 || list.Items[0].Token != "" {
		t.Fatalf("links: %+v", list.Items)
	}

	d.call(http.MethodDelete, "vehicles/"+vehicle.ID, nil, 200, nil)
	open(share.Token, 404)
	d.call(http.MethodPost, "vehicles/"+vehicle.ID+"/restore", nil, 204, nil)
	open(share.Token, 200)
	d.call(http.MethodDelete, "shares/"+share.ID, nil, 204, nil)
	open(share.Token, 404)

	d.call(http.MethodPost, "vehicles/"+vehicle.ID+"/shares", object{"expires_in_days": 1}, 201, &share)
	open(share.Token, 200)
	if _, err := g.pool.Exec(context.Background(), `UPDATE garage_history_shares SET expires_at = now() WHERE id = $1::uuid`, share.ID); err != nil {
		t.Fatal(err)
	}
	open(share.Token, 404)
	d.call(http.MethodPost, "vehicles/"+vehicle.ID+"/shares", object{"expires_in_days": 0}, 400, nil)
}

func TestReminderBatchIsAllOrNothing(t *testing.T) {
	g := newTestGarage(t)
	d := g.driver()
	vehicle := d.vehicle(1000)
	good := object{"title": "Масло", "next_due_odometer_km": 11000, "repeat_every_km": 10000, "is_active": true}
	bad := object{"title": "Фильтр", "next_due_odometer_km": 11000, "is_active": true, "work_tag_id": vehicle.ID}
	d.call(http.MethodPost, "vehicles/"+vehicle.ID+"/reminders/batch", object{"items": []any{good, bad}}, 400, nil)
	if len(d.detail(vehicle.ID).Reminders) != 0 {
		t.Fatal("a part of the set was saved")
	}
	d.call(http.MethodPost, "vehicles/"+vehicle.ID+"/reminders/batch", object{"items": []any{good}}, 201, nil)
	if len(d.detail(vehicle.ID).Reminders) != 1 {
		t.Fatal("the set was not saved")
	}
}
