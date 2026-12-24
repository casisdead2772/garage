package bookings_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"pasat/apps/api/internal/bookings"
)

type hoursRule map[string]any

func openDay(weekday int, opens, closes string) hoursRule {
	return hoursRule{"weekday": weekday, "is_closed": false, "opens_at": opens, "closes_at": closes}
}

func closedDay(weekday int) hoursRule {
	return hoursRule{"weekday": weekday, "is_closed": true, "opens_at": nil, "closes_at": nil}
}

func workWeek(opens, closes string) []hoursRule {
	rules := []hoursRule{closedDay(5), closedDay(6)}
	for weekday := range 5 {
		rules = append(rules, openDay(weekday, opens, closes))
	}
	return rules
}

func everyDay(intervals ...[2]string) []hoursRule {
	var rules []hoursRule
	for weekday := range 7 {
		for _, item := range intervals {
			rules = append(rules, openDay(weekday, item[0], item[1]))
		}
	}
	return rules
}

func saveHours(t *testing.T, user actor, baseURL, pointID, zone string, rules []hoursRule) bookings.LocalBookingSchedule {
	t.Helper()
	status, body := localAPIRequest(user.http, http.MethodPut, baseURL+"/api/v1/service/points/"+pointID+"/booking-schedule", map[string]any{
		"booking_resource_id": "", "time_zone": zone, "slot_duration_minutes": 60, "rules": rules,
	})
	assertLocalStatus(t, status, body, http.StatusOK)
	var schedule bookings.LocalBookingSchedule
	decodeLocalJSON(t, body, &schedule)
	return schedule
}

func TestTimeOpensOnlyBySavedHours(t *testing.T) {
	pool := localBookingTestPool(t)
	server := newLocalBookingServer(t, pool)
	ctx := context.Background()
	fixture := newPlainPoint(t, pool)
	driver, manager := newActor(t, pool, fixture), newMember(t, pool, fixture, "manager", "active")
	pointURL := server.URL + "/api/v1/auto-service-points/" + fixture.pointID
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, fixture.pointID); err != nil {
			t.Fatal(err)
		}
	}
	get := func(user actor, url string, destination any) {
		t.Helper()
		status, body := localAPIRequest(user.http, http.MethodGet, url, nil)
		assertLocalStatus(t, status, body, http.StatusOK)
		decodeLocalJSON(t, body, destination)
	}
	slots := func(url string) []bookings.Slot {
		t.Helper()
		var response bookings.SlotsResponse
		get(driver, url, &response)
		return response.Items
	}
	// expect compares the card, the nearest time and the answers of the API.
	start := time.Now().UTC().Add(72 * time.Hour).Truncate(time.Hour)
	expect := func(step, online string, bookingStatus, requestStatus int) {
		t.Helper()
		var card struct {
			OnlineBooking string `json:"online_booking"`
		}
		get(driver, pointURL, &card)
		var nearest listOf[bookings.NearestSlot]
		get(driver, server.URL+"/api/v1/auto-service-points/nearest-slots?ids="+fixture.pointID, &nearest)
		free := slots(pointURL + "/slots")
		withTime := online == "both" || online == "slots"
		if card.OnlineBooking != online || (len(free) > 0) != withTime || (len(nearest.Items) > 0) != withTime {
			t.Fatalf("%s: online booking = %q, %d times, %d nearest", step, card.OnlineBooking, len(free), len(nearest.Items))
		}
		payload := map[string]any{
			"auto_service_point_id": fixture.pointID, "service_id": "", "starts_at": start,
			"customer_name": "Клиент", "customer_phone": driver.phone, "comment": "Диагностика",
		}
		if withTime {
			payload["starts_at"] = free[0].StartsAt
		}
		status, body := localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/bookings", payload)
		if status != bookingStatus {
			t.Fatalf("%s: booking = %d: %s", step, status, body)
		}
		delete(payload, "starts_at")
		payload["desired_starts_at"], payload["desired_ends_at"] = start, start.Add(time.Hour)
		status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/booking-requests", payload)
		if status != requestStatus {
			t.Fatalf("%s: request = %d: %s", step, status, body)
		}
	}
	const created, refused = http.StatusCreated, http.StatusConflict

	exec(`INSERT INTO auto_service_point_opening_hours (point_id, weekday, opens_at, closes_at) SELECT $1::uuid, day, '09:00', '18:00' FROM generate_series(0, 6) day`)
	expect("opening hours of the card only", "request", refused, created)
	exec(`UPDATE auto_service_points SET booking_mode = 'slots' WHERE id = $1::uuid`)
	expect("times only, but no hours", "none", refused, refused)
	exec(`UPDATE auto_service_points SET booking_mode = 'both' WHERE id = $1::uuid`)

	if saved := saveHours(t, manager, server.URL, fixture.pointID, "UTC", everyDay([2]string{"00:00", "00:00"})); !saved.IsEnabled || saved.OnlineBooking != "both" {
		t.Fatalf("saved hours did not open booking: %+v", saved)
	}
	expect("saved hours", "both", created, created)
	var mine listOf[bookings.Booking]
	get(driver, server.URL+"/api/v1/my/bookings", &mine)
	moveURL := server.URL + "/api/v1/my/bookings/" + mine.Items[0].ID
	if len(slots(moveURL+"/slots")) == 0 {
		t.Fatal("no time to move to")
	}

	status, body := localAPIRequest(manager.http, http.MethodDelete, server.URL+"/api/v1/service/points/"+fixture.pointID+"/booking-schedule", nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	expect("switched off", "request", refused, created)
	assertIntervals(t, pool, fixture.pointID, 1)
	if free := slots(moveURL + "/slots"); len(free) != 0 {
		t.Fatalf("move offers closed time: %+v", free)
	}
	status, body = localAPIRequest(driver.http, http.MethodPost, moveURL+"/move", map[string]any{"version": 1, "starts_at": start})
	assertLocalStatus(t, status, body, refused)

	saveHours(t, manager, server.URL, fixture.pointID, "UTC", everyDay([2]string{"00:00", "00:00"}))
	var requests listOf[bookings.BookingRequest]
	get(driver, server.URL+"/api/v1/my/booking-requests", &requests)
	exec(`UPDATE auto_service_point_memberships SET status = 'suspended' WHERE auto_service_point_id = $1::uuid`)
	expect("no active member", "none", refused, refused)
	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/my/booking-requests/"+requests.Items[0].ID+"/move",
		map[string]any{"version": 1, "desired_starts_at": start, "desired_ends_at": start.Add(time.Hour)})
	assertLocalStatus(t, status, body, refused)
}

func TestSavingHoursKeepsModeChosenByHand(t *testing.T) {
	pool := localBookingTestPool(t)
	server := newLocalBookingServer(t, pool)
	for _, test := range []struct{ mode, flags, wantMode, wantOnline string }{
		{"none", "{}", "both", "both"},
		{"none", "{booking_mode_manual}", "none", "none"},
		{"request", "{booking_mode_manual}", "request", "request"},
	} {
		fixture := newPlainPoint(t, pool)
		owner := newMember(t, pool, fixture, "owner", "active")
		if _, err := pool.Exec(context.Background(), `
			UPDATE auto_service_points SET booking_mode = $2, quality_flags = $3::text[] WHERE id = $1::uuid
		`, fixture.pointID, test.mode, test.flags); err != nil {
			t.Fatal(err)
		}
		saved := saveHours(t, owner, server.URL, fixture.pointID, "UTC", workWeek("09:00", "18:00"))
		var mode string
		if err := pool.QueryRow(context.Background(), `SELECT booking_mode FROM auto_service_points WHERE id = $1::uuid`, fixture.pointID).Scan(&mode); err != nil {
			t.Fatal(err)
		}
		if mode != test.wantMode || saved.OnlineBooking != test.wantOnline || !saved.IsEnabled {
			t.Errorf("%+v: mode %s, saved %+v", test, mode, saved)
		}
	}
}

func TestHoursWithBreakAndNight(t *testing.T) {
	pool := localBookingTestPool(t)
	server := newLocalBookingServer(t, pool)
	fixture := newPlainPoint(t, pool)
	owner, driver := newMember(t, pool, fixture, "owner", "active"), newActor(t, pool, fixture)

	saved := saveHours(t, owner, server.URL, fixture.pointID, "Europe/Warsaw", everyDay([2]string{"10:00", "13:00"}, [2]string{"18:00", "02:00"}))
	var monday []string
	for _, rule := range saved.Rules {
		if rule.Weekday == 0 {
			monday = append(monday, *rule.OpensAt+"-"+*rule.ClosesAt)
		}
	}
	if got := strings.Join(monday, " "); got != "00:00-02:00 10:00-13:00 18:00-00:00" {
		t.Fatalf("Monday = %s", got)
	}

	warsaw, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Fatal(err)
	}
	day := time.Now().In(warsaw)
	at := func(hour int) time.Time {
		return time.Date(day.Year(), day.Month(), day.Day()+3, hour, 0, 0, 0, warsaw)
	}
	var longID string
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO services (auto_service_point_id, name, duration_minutes) VALUES ($1::uuid, 'Ремонт', 180) RETURNING id::text
	`, fixture.pointID).Scan(&longID); err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{"auto_service_point_id": fixture.pointID, "service_id": longID, "customer_name": "Клиент", "customer_phone": driver.phone}
	for _, step := range []struct {
		start time.Time
		want  int
	}{
		{at(11), http.StatusConflict}, // over the break
		{at(14), http.StatusNotFound}, // in the break
		{at(23), http.StatusCreated},  // until 02:00
		{at(22), http.StatusConflict}, // taken from 23:00
	} {
		payload["starts_at"] = step.start
		status, body := localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/bookings", payload)
		if status != step.want {
			t.Fatalf("%s = %d, want %d: %s", step.start, status, step.want, body)
		}
	}

	// The table refuses overlapping hours even without the check in the code.
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO schedules (booking_resource_id, weekday, opens_at, closes_at, time_zone, slot_duration_minutes)
		VALUES ($1::uuid, 0, '12:00', '15:00', 'Europe/Warsaw', 60)
	`, saved.BookingResourceID); err == nil {
		t.Fatal("overlapping hours were saved")
	}
}

func TestHistoryFollowsEveryAction(t *testing.T) {
	pool := localBookingTestPool(t)
	fixture := newLocalFixture(t, pool)
	server := newLocalBookingServer(t, pool)
	driver, staff := newActor(t, pool, fixture), newMember(t, pool, fixture, "staff", "active")
	if _, err := pool.Exec(context.Background(), `UPDATE users SET display_name = 'Мастер Павел' WHERE id = $1::uuid`, staff.id); err != nil {
		t.Fatal(err)
	}
	my, point := server.URL+"/api/v1/my", server.URL+"/api/v1/service/points/"+fixture.pointID
	start := fixture.slotStarts
	send := func(user actor, url string, payload map[string]any, want int) {
		t.Helper()
		status, body := localAPIRequest(user.http, http.MethodPost, url, payload)
		assertLocalStatus(t, status, body, want)
	}
	history := func(user actor, url string) []bookings.HistoryEntry {
		t.Helper()
		status, body := localAPIRequest(user.http, http.MethodGet, url+"/history", nil)
		assertLocalStatus(t, status, body, http.StatusOK)
		if user.id == driver.id && (strings.Contains(string(body), "Павел") || strings.Contains(string(body), staff.id) || strings.Contains(string(body), "actor")) {
			t.Fatalf("the client sees who works at the service: %s", body)
		}
		var list listOf[bookings.HistoryEntry]
		decodeLocalJSON(t, body, &list)
		return list.Items
	}
	type step struct {
		side, from, to string
		fromHour, hour int // indexes of start, -1 without an earlier time
		reason         string
	}
	check := func(path string, steps []step) {
		t.Helper()
		for _, view := range [][]bookings.HistoryEntry{history(driver, my+path), history(staff, point+path)} {
			if len(view) != len(steps) {
				t.Fatalf("%s: %d entries, want %d: %+v", path, len(view), len(steps), view)
			}
			for index, want := range steps {
				got := view[index]
				same := got.Side == want.side && got.FromStatus == want.from && got.ToStatus == want.to && got.Reason == want.reason &&
					got.StartsAt.Equal(start[want.hour]) && got.EndsAt.Equal(start[want.hour].Add(time.Hour)) &&
					(got.FromStartsAt == nil) == (want.fromHour < 0) && !got.CreatedAt.IsZero()
				if same && want.fromHour >= 0 {
					same = got.FromStartsAt.Equal(start[want.fromHour])
				}
				if !same {
					t.Fatalf("%s: entry %d = %+v, want %+v", path, index, got, want)
				}
			}
		}
		for _, item := range history(staff, point+path) {
			if (item.ActorName == "Мастер Павел") != (item.Side == bookings.SideService) {
				t.Fatalf("%s: unexpected name in %+v", path, item)
			}
		}
	}

	booking := createBookingAs(t, driver, server.URL, fixture, start[0], fixture.serviceID)
	path := "/bookings/" + booking.ID
	send(driver, my+path+"/move", map[string]any{"version": 1, "starts_at": start[1]}, http.StatusOK)
	send(driver, my+path+"/move", map[string]any{"version": 1, "starts_at": start[2]}, http.StatusConflict) // leaves no row
	send(staff, point+path+"/cancel", map[string]any{"version": 2, "reason": "Пост закрыт"}, http.StatusOK)
	check(path, []step{
		{"client", "", "confirmed", -1, 0, ""},
		{"client", "confirmed", "confirmed", 0, 1, ""},
		{"service", "confirmed", "cancelled", 1, 1, "Пост закрыт"},
	})

	request := createLocalRequest(t, driver.http, server.URL, fixture, start[0], start[0].Add(time.Hour))
	path = "/booking-requests/" + request.ID
	send(staff, point+path+"/propose-time", map[string]any{"version": 1, "starts_at": start[1], "ends_at": start[1].Add(time.Hour), "decision_comment": "Утром занято"}, http.StatusOK)
	send(driver, my+path+"/accept", map[string]any{"version": 2}, http.StatusOK)
	send(driver, my+path+"/move", map[string]any{"version": 3, "desired_starts_at": start[2], "desired_ends_at": start[2].Add(time.Hour)}, http.StatusOK)
	send(staff, point+path+"/confirm", map[string]any{"version": 4}, http.StatusOK)
	send(driver, my+path+"/cancel", map[string]any{"version": 5, "decision_comment": "Не смогу"}, http.StatusOK)
	check(path, []step{
		{"client", "", "pending", -1, 0, ""},
		{"service", "pending", "proposed", 0, 1, "Утром занято"},
		{"client", "proposed", "confirmed", 1, 1, ""},
		{"client", "confirmed", "pending", 1, 2, ""},
		{"service", "pending", "confirmed", 2, 2, ""},
		{"client", "confirmed", "cancelled", 2, 2, "Не смогу"},
	})

	// A Telegram button is the member who pressed it.
	declined := createLocalRequest(t, driver.http, server.URL, fixture, start[0], start[0].Add(time.Hour))
	if err := bookings.NewDecisions(pool).Reject(context.Background(), staff.id, fixture.pointID, declined.ID, 1); err != nil {
		t.Fatal(err)
	}
	check("/booking-requests/"+declined.ID, []step{
		{"client", "", "pending", -1, 0, ""},
		{"service", "pending", "rejected", 0, 0, ""},
	})
}
