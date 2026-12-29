package bookings_test

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/bookings"
)

type dayFixture struct {
	*localFixture
	pool          *pgxpool.Pool
	url           string
	owner, driver actor
}

// newDayFixture takes cars every day from 8 to 10 in Warsaw.
func newDayFixture(t *testing.T, places int) dayFixture {
	t.Helper()
	pool := localBookingTestPool(t)
	server := newLocalBookingServer(t, pool)
	fixture := newPlainPoint(t, pool)
	if _, err := pool.Exec(context.Background(), `UPDATE auto_service_points SET time_zone = 'Europe/Warsaw' WHERE id = $1::uuid`, fixture.pointID); err != nil {
		t.Fatal(err)
	}
	f := dayFixture{localFixture: fixture, pool: pool, url: server.URL, owner: newMember(t, pool, fixture, "owner", "active"), driver: newActor(t, pool, fixture)}
	saved := f.save(t, true, places)
	if !saved.IsEnabled || !saved.DayBooking {
		t.Fatalf("booking by day is not open: %+v", saved)
	}
	return f
}

func (f dayFixture) point() string { return f.url + "/api/v1/service/points/" + f.pointID }

func (f dayFixture) save(t *testing.T, enabled bool, places int) bookings.DayBookingSettings {
	t.Helper()
	week := []int{places, places, places, places, places, places, places}
	var saved bookings.DayBookingSettings
	f.call(t, f.owner, http.MethodPut, f.point()+"/day-booking", map[string]any{
		"is_enabled": enabled, "places": week, "drop_off_from": "08:00", "drop_off_until": "10:00",
	}, http.StatusOK, &saved)
	return saved
}

func (f dayFixture) call(t *testing.T, user actor, method, url string, payload any, want int, destination any) {
	t.Helper()
	status, body := localAPIRequest(user.http, method, url, payload)
	assertLocalStatus(t, status, body, want)
	if destination != nil {
		decodeLocalJSON(t, body, destination)
	}
}

func (f dayFixture) free(t *testing.T) []bookings.Day {
	t.Helper()
	var response bookings.SlotsResponse
	f.call(t, f.driver, http.MethodGet, f.url+"/api/v1/auto-service-points/"+f.pointID+"/slots", nil, http.StatusOK, &response)
	return response.Days
}

func (f dayFixture) payload(date string) map[string]any {
	return map[string]any{
		"auto_service_point_id": f.pointID, "service_id": "", "date": date,
		"customer_name": "Клиент", "customer_phone": f.driver.phone, "comment": "Замена сцепления",
	}
}

func (f dayFixture) book(t *testing.T, date string) bookings.Booking {
	t.Helper()
	var booking bookings.Booking
	f.call(t, f.driver, http.MethodPost, f.url+"/api/v1/bookings", f.payload(date), http.StatusCreated, &booking)
	return booking
}

func (f dayFixture) assertPlaces(t *testing.T, want int) {
	t.Helper()
	var count int
	if err := f.pool.QueryRow(context.Background(), `SELECT count(*) FROM booking_day_places WHERE auto_service_point_id = $1::uuid`, f.pointID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != want {
		t.Fatalf("%d day places are taken, want %d", count, want)
	}
}

func TestDayIsNeverOverfilled(t *testing.T) {
	f := newDayFixture(t, 2)
	date := f.free(t)[3].Date
	results := make([]localResult, 8)
	var group sync.WaitGroup
	for index := range results {
		group.Go(func() {
			results[index].status, results[index].body, results[index].err = localAPIRequestWithError(f.driver.http, http.MethodPost, f.url+"/api/v1/bookings", f.payload(date))
		})
	}
	group.Wait()
	count := map[int]int{}
	for _, result := range results {
		if result.err != nil {
			t.Fatal(result.err)
		}
		count[result.status]++
	}
	if count[http.StatusCreated] != 2 || count[http.StatusConflict] != 6 {
		t.Fatalf("answers of the race = %v", count)
	}
	f.assertPlaces(t, 2)
	for _, day := range f.free(t) {
		if day.Date == date {
			t.Fatalf("a full day is offered: %+v", day)
		}
	}
}

func TestDayBookingLifecycle(t *testing.T) {
	f := newDayFixture(t, 1)
	days := f.free(t)
	if len(days) < 13 || len(days) > 14 {
		t.Fatalf("%d days are offered", len(days))
	}
	warsaw, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Fatal(err)
	}
	booking := f.book(t, days[2].Date)
	if booking.Kind != bookings.KindDay || booking.BookingResourceID != "" || booking.DropOffUntil == nil ||
		booking.StartsAt.In(warsaw).Format("2006-01-02 15:04") != days[2].Date+" 08:00" ||
		booking.DropOffUntil.In(warsaw).Format("2006-01-02 15:04") != days[2].Date+" 10:00" ||
		booking.EndsAt.In(warsaw).Format("2006-01-02 15:04") != days[3].Date+" 00:00" {
		t.Fatalf("booking = %+v", booking)
	}

	// The service keeps the car for two days more, over the place of another client.
	other := f.book(t, days[4].Date)
	extendURL := f.point() + "/bookings/" + booking.ID + "/days"
	extend := func(version int, lastDay string, want int) {
		t.Helper()
		f.call(t, f.owner, http.MethodPost, extendURL, map[string]any{"version": version, "last_day": lastDay}, want, nil)
	}
	extend(1, days[4].Date, http.StatusOK)
	f.assertPlaces(t, 4)
	extend(1, days[5].Date, http.StatusConflict)   // an old version
	extend(2, days[1].Date, http.StatusBadRequest) // before the visit
	var events int
	if err := f.pool.QueryRow(context.Background(), `SELECT count(*) FROM outbox_events WHERE aggregate_id = $1::uuid AND event_type = 'booking.extended'`, booking.ID).Scan(&events); err != nil || events != 1 {
		t.Fatalf("%d events, %v", events, err)
	}

	// The client moves it and the length stays; its own days do not get in the way.
	moveURL := f.url + "/api/v1/my/bookings/" + booking.ID
	var move bookings.SlotsResponse
	f.call(t, f.driver, http.MethodGet, moveURL+"/slots", nil, http.StatusOK, &move)
	if len(move.Items) != 0 || len(move.Days) != len(days)-1 {
		t.Fatalf("move offers %d times and %d days of %d", len(move.Items), len(move.Days), len(days))
	}
	f.call(t, f.driver, http.MethodPost, moveURL+"/move", map[string]any{"version": 2, "date": days[4].Date}, http.StatusConflict, nil)
	f.call(t, f.driver, http.MethodPost, moveURL+"/move", map[string]any{"version": 2, "starts_at": days[6].StartsAt}, http.StatusBadRequest, nil)
	f.call(t, f.driver, http.MethodPost, moveURL+"/move", map[string]any{"version": 2, "date": days[6].Date}, http.StatusOK, &booking)
	if got := booking.EndsAt.In(warsaw).Format(time.DateOnly); got != days[9].Date {
		t.Fatalf("moved until %s, want %s", got, days[9].Date)
	}
	f.assertPlaces(t, 4)

	f.call(t, f.driver, http.MethodPost, moveURL+"/cancel", map[string]any{"version": 3}, http.StatusOK, nil)
	f.assertPlaces(t, 1)
	f.call(t, f.driver, http.MethodPost, f.url+"/api/v1/my/bookings/"+other.ID+"/cancel", map[string]any{"version": 1}, http.StatusOK, nil)
	if left := f.free(t); len(left) != len(days) {
		t.Fatalf("%d of %d days are free after the cancellation", len(left), len(days))
	}
}

func TestStartedDayBookingCanBeExtendedAndCompleted(t *testing.T) {
	f := newDayFixture(t, 1)
	booking := f.book(t, f.free(t)[1].Date)
	ctx := context.Background()
	if _, err := f.pool.Exec(ctx, `
		UPDATE bookings SET time_range = tstzrange(lower(time_range) - interval '7 days', upper(time_range) - interval '7 days', '[)'),
			drop_off_until = drop_off_until - interval '7 days' WHERE id = $1::uuid
	`, booking.ID); err != nil {
		t.Fatal(err)
	}
	last := time.Now().AddDate(0, 0, 3).Format(time.DateOnly)
	f.call(t, f.owner, http.MethodPost, f.point()+"/bookings/"+booking.ID+"/days", map[string]any{"version": 1, "last_day": last}, http.StatusOK, nil)
	for _, day := range f.free(t) {
		if day.Date <= last {
			t.Fatalf("%s is offered although the car is there", day.Date)
		}
	}
	tx, err := f.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := bookings.CompleteVisit(ctx, tx, bookings.BookedByBooking, booking.ID, f.owner.id); err != nil {
		t.Fatal(err)
	}
	if err := bookings.CompleteVisit(ctx, tx, bookings.BookedByBooking, booking.ID, f.owner.id); err == nil {
		t.Fatal("completed twice")
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	f.assertPlaces(t, 0)
}

func TestDayBookingAccessAndSwitches(t *testing.T) {
	f := newDayFixture(t, 1)
	stranger, staff := newActor(t, f.pool, f.localFixture), newMember(t, f.pool, f.localFixture, "staff", "active")
	date := f.free(t)[1].Date
	booking := f.book(t, date)
	settings := map[string]any{"is_enabled": true, "places": []int{1, 1, 1, 1, 1, 1, 1}, "drop_off_from": "08:00", "drop_off_until": "10:00"}
	extension := map[string]any{"version": 1, "last_day": date}
	f.call(t, stranger, http.MethodGet, f.point()+"/day-booking", nil, http.StatusNotFound, nil)
	f.call(t, stranger, http.MethodPut, f.point()+"/day-booking", settings, http.StatusNotFound, nil)
	f.call(t, stranger, http.MethodPost, f.point()+"/bookings/"+booking.ID+"/days", extension, http.StatusNotFound, nil)
	f.call(t, staff, http.MethodPut, f.point()+"/day-booking", settings, http.StatusForbidden, nil)
	f.call(t, staff, http.MethodPost, f.point()+"/bookings/"+booking.ID+"/days", extension, http.StatusOK, nil)
	for name, value := range map[string]any{"places": []int{1, 1}, "drop_off_from": "11:00", "drop_off_until": "25:00"} {
		broken := map[string]any{"is_enabled": true, "places": settings["places"], "drop_off_from": "08:00", "drop_off_until": "10:00"}
		broken[name] = value
		f.call(t, f.owner, http.MethodPut, f.point()+"/day-booking", broken, http.StatusBadRequest, nil)
	}
	both := f.payload(date)
	both["starts_at"] = time.Now().Add(48 * time.Hour)
	f.call(t, f.driver, http.MethodPost, f.url+"/api/v1/bookings", both, http.StatusBadRequest, nil)

	card := func() (value struct {
		OnlineBooking string `json:"online_booking"`
		DayBooking    bool   `json:"day_booking"`
	}) {
		f.call(t, f.driver, http.MethodGet, f.url+"/api/v1/auto-service-points/"+f.pointID, nil, http.StatusOK, &value)
		return value
	}
	nearest := func() []bookings.NearestSlot {
		var list listOf[bookings.NearestSlot]
		f.call(t, f.driver, http.MethodGet, f.url+"/api/v1/auto-service-points/nearest-slots?ids="+f.pointID, nil, http.StatusOK, &list)
		return list.Items
	}
	if got := card(); got.OnlineBooking != "request" || !got.DayBooking {
		t.Fatalf("card = %+v", got)
	}
	if got := nearest(); len(got) != 1 || got[0].Kind != bookings.KindDay || got[0].DropOffUntil == nil {
		t.Fatalf("nearest = %+v", got)
	}
	saveHours(t, f.owner, f.url, f.pointID, "Europe/Warsaw", everyDay([2]string{"00:00", "00:00"}))
	if got := nearest(); len(got) != 1 || got[0].Kind != bookings.KindTime {
		t.Fatalf("nearest with time = %+v", got)
	}

	// Both switches keep what was saved.
	var schedule bookings.LocalBookingSchedule
	f.call(t, f.owner, http.MethodDelete, f.point()+"/booking-schedule", nil, http.StatusOK, &schedule)
	if schedule.IsEnabled || schedule.Rules[0].IsClosed {
		t.Fatalf("switched off schedule = %+v", schedule)
	}
	if saved := f.save(t, false, 1); saved.DayBooking || saved.Places[0] != 1 {
		t.Fatalf("switched off days = %+v", saved)
	}
	if got := card(); got.OnlineBooking != "request" || got.DayBooking || len(nearest()) != 0 {
		t.Fatalf("card after switching off = %+v", got)
	}
	f.call(t, f.driver, http.MethodPost, f.url+"/api/v1/bookings", f.payload(f.dateIn(5)), http.StatusConflict, nil)
	f.assertPlaces(t, 1)
}

func (f dayFixture) dateIn(days int) string {
	return time.Now().AddDate(0, 0, days).Format(time.DateOnly)
}
