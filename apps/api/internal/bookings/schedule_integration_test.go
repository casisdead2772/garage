package bookings_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"pasat/apps/api/internal/bookings"
	"pasat/apps/api/internal/openinghours"
)

func TestLocalBookingStructuredScheduleAndReplacement(t *testing.T) {
	pool := localBookingTestPool(t)
	server := newLocalBookingServer(t, pool)
	client := server.Client()
	ctx := context.Background()
	fixture := &localFixture{}

	if err := pool.QueryRow(ctx, `
		INSERT INTO auto_service_points (name, category, location, booking_mode, time_zone)
		VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography,
			'none', 'Europe/Vilnius')
		RETURNING id::text
	`, fmt.Sprintf("local-booking-schedule-%d", time.Now().UnixNano())).Scan(&fixture.pointID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM booking_requests WHERE auto_service_point_id = $1::uuid`, fixture.pointID); err != nil {
			t.Errorf("clean up schedule requests: %v", err)
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM bookings WHERE auto_service_point_id = $1::uuid`, fixture.pointID); err != nil {
			t.Errorf("clean up schedule bookings: %v", err)
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM auto_service_points WHERE id = $1::uuid`, fixture.pointID); err != nil {
			t.Errorf("clean up schedule point: %v", err)
		}
		if len(fixture.phoneValues) > 0 {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE phone = ANY($1::text[])`, fixture.phoneValues); err != nil {
				t.Errorf("clean up schedule clients: %v", err)
			}
		}
	})

	type openingHour struct {
		weekday int
		closed  bool
		opens   *string
		closes  *string
	}
	timePtr := func(value string) *string { return &value }
	openingRules := []openingHour{
		{weekday: 0, opens: timePtr("08:00"), closes: timePtr("12:00")},
		{weekday: 0, opens: timePtr("13:00"), closes: timePtr("17:00")},
		{weekday: 1, opens: timePtr("10:00"), closes: timePtr("16:00")},
		{weekday: 2, closed: true},
		{weekday: 3, closed: true},
		{weekday: 4, opens: timePtr("09:00"), closes: timePtr("00:00")},
		{weekday: 5, opens: timePtr("11:00"), closes: timePtr("15:00")},
		{weekday: 6, closed: true},
	}
	for _, rule := range openingRules {
		if _, err := pool.Exec(ctx, `
			INSERT INTO auto_service_point_opening_hours (point_id, weekday, is_closed, opens_at, closes_at)
			VALUES ($1::uuid, $2, $3, $4::time, $5::time)
		`, fixture.pointID, rule.weekday, rule.closed, rule.opens, rule.closes); err != nil {
			t.Fatal(err)
		}
	}

	driver := newActor(t, pool, fixture).http
	client = newMember(t, pool, fixture, "owner", "active").http
	scheduleURL := server.URL + "/api/v1/service/points/" + fixture.pointID + "/booking-schedule"
	status, body := localAPIRequest(client, http.MethodGet, scheduleURL, nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var initial bookings.LocalBookingSchedule
	decodeLocalJSON(t, body, &initial)
	if initial.TimeZone != "Europe/Vilnius" || initial.SlotDurationMinutes != 60 || len(initial.Rules) != 7 {
		t.Fatalf("unexpected initial schedule: %s", body)
	}
	if initial.BookingResourceID != "" {
		t.Fatalf("reading the schedule created a resource: %s", body)
	}
	// The opening hours of the card open nothing by themselves.
	if initial.IsEnabled || initial.OnlineBooking != "none" {
		t.Fatalf("booking is on before the hours are saved: %s", body)
	}
	for weekday := range 7 {
		assertScheduleRule(t, initial, weekday, true, "", "")
	}
	saveHours(t, actor{http: client}, server.URL, fixture.pointID, "Europe/Vilnius", workWeek("09:00", "18:00"))
	if err := pool.QueryRow(ctx, `
		INSERT INTO services (auto_service_point_id, name, duration_minutes) VALUES ($1::uuid, 'Диагностика', 60) RETURNING id::text
	`, fixture.pointID).Scan(&fixture.serviceID); err != nil {
		t.Fatal(err)
	}

	status, body = localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points/"+fixture.pointID+"/slots?limit=200", nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var slots bookings.SlotsResponse
	decodeLocalJSON(t, body, &slots)
	if len(slots.Items) < 3 {
		t.Fatalf("not enough start times: %s", body)
	}
	fixture.slotStarts = []time.Time{slots.Items[0].StartsAt}

	status, body = localAPIRequest(driver, http.MethodPost, server.URL+"/api/v1/bookings", map[string]any{
		"auto_service_point_id": fixture.pointID, "starts_at": fixture.slotStarts[0], "service_id": fixture.serviceID,
		"customer_name": "Занятый Слот", "customer_phone": fixture.phone(t),
	})
	assertLocalStatus(t, status, body, http.StatusCreated)
	var occupied bookings.Booking
	decodeLocalJSON(t, body, &occupied)
	fixture.resourceID = occupied.BookingResourceID
	confirmedRequest := createLocalRequest(t, driver, server.URL, fixture,
		time.Now().UTC().Add(96*time.Hour).Truncate(time.Hour), time.Now().UTC().Add(97*time.Hour).Truncate(time.Hour))
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+fixture.pointID+"/booking-requests/"+confirmedRequest.ID+"/confirm", map[string]any{"version": 1})
	assertLocalStatus(t, status, body, http.StatusOK)

	putRules := make([]map[string]any, 7)
	for weekday := range 7 {
		putRules[weekday] = map[string]any{
			"weekday": weekday, "is_closed": true, "opens_at": nil, "closes_at": nil,
		}
	}
	putRules[2] = map[string]any{"weekday": 2, "is_closed": false, "opens_at": "10:15", "closes_at": "12:45"}
	putRules[5] = map[string]any{"weekday": 5, "is_closed": false, "opens_at": "12:00", "closes_at": "14:00"}
	payload := map[string]any{
		"booking_resource_id": fixture.resourceID,
		"time_zone":           "Europe/Vilnius", "slot_duration_minutes": 30, "rules": putRules,
	}
	status, body = localAPIRequest(client, http.MethodPut, scheduleURL, payload)
	assertLocalStatus(t, status, body, http.StatusOK)
	var replaced bookings.LocalBookingSchedule
	decodeLocalJSON(t, body, &replaced)
	assertScheduleRule(t, replaced, 2, false, "10:15", "12:45")
	assertScheduleRule(t, replaced, 5, false, "12:00", "14:00")
	assertScheduleRule(t, replaced, 0, true, "", "")

	// The new hours are offered at once, in the zone of the service.
	status, body = localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points/"+fixture.pointID+"/slots?limit=200", nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	decodeLocalJSON(t, body, &slots)
	vilnius, err := time.LoadLocation("Europe/Vilnius")
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range slots.Items {
		local := slot.StartsAt.In(vilnius)
		clock := local.Format("15:04")
		if local.Weekday() == time.Wednesday && clock >= "10:15" && clock <= "12:15" ||
			local.Weekday() == time.Saturday && clock >= "12:00" && clock <= "13:30" {
			continue
		}
		t.Fatalf("start time %s is outside the saved hours", local)
	}
	if len(slots.Items) == 0 || slots.SlotDurationMinutes != 30 {
		t.Fatalf("saved hours are not offered: %s", body)
	}
	var bookingCount, confirmedRequestCount int
	if err := pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM bookings WHERE auto_service_point_id = $1::uuid),
			(SELECT count(*) FROM booking_requests WHERE id = $2::uuid AND status = 'confirmed')
	`, fixture.pointID, confirmedRequest.ID).Scan(&bookingCount, &confirmedRequestCount); err != nil {
		t.Fatal(err)
	}
	if bookingCount != 1 || confirmedRequestCount != 1 {
		t.Fatalf("PUT removed domain records: bookings=%d confirmedRequests=%d", bookingCount, confirmedRequestCount)
	}
	var scheduleCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schedules WHERE booking_resource_id = $1::uuid`, fixture.resourceID).Scan(&scheduleCount); err != nil {
		t.Fatal(err)
	}
	if scheduleCount != 2 {
		t.Fatalf("replacement schedule count = %d, want 2", scheduleCount)
	}

	// Switching off closes the time, but keeps the hours and the records.
	status, body = localAPIRequest(client, http.MethodDelete, scheduleURL, nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var closedSchedule bookings.LocalBookingSchedule
	decodeLocalJSON(t, body, &closedSchedule)
	if closedSchedule.IsEnabled || closedSchedule.OnlineBooking != "request" || closedSchedule.SlotDurationMinutes != 30 {
		t.Fatalf("unexpected state after switching off: %s", body)
	}
	if !slices.ContainsFunc(closedSchedule.Rules, func(rule openinghours.Rule) bool { return !rule.IsClosed }) {
		t.Fatalf("the saved hours are lost after switching off: %s", body)
	}
	assertIntervals(t, pool, fixture.pointID, 2)

	badPayload := map[string]any{
		"booking_resource_id": fixture.resourceID, "time_zone": "Europe/Vilnius",
		"slot_duration_minutes": 4, "rules": putRules,
	}
	status, body = localAPIRequest(client, http.MethodPut, scheduleURL, badPayload)
	assertLocalStatus(t, status, body, http.StatusBadRequest)
	status, body = localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/service/points/not-a-uuid/booking-schedule", nil)
	assertLocalStatus(t, status, body, http.StatusBadRequest)
}

func assertScheduleRule(t *testing.T, schedule bookings.LocalBookingSchedule, weekday int, closed bool, opensAt, closesAt string) {
	t.Helper()
	rule := schedule.Rules[weekday]
	if rule.Weekday != weekday || rule.IsClosed != closed {
		t.Fatalf("weekday %d rule = %#v, closed want %v", weekday, rule, closed)
	}
	if closed {
		if rule.OpensAt != nil || rule.ClosesAt != nil {
			t.Fatalf("closed weekday %d has times: %#v", weekday, rule)
		}
		return
	}
	if rule.OpensAt == nil || rule.ClosesAt == nil || *rule.OpensAt != opensAt || *rule.ClosesAt != closesAt {
		t.Fatalf("weekday %d times = %#v, want %s-%s", weekday, rule, opensAt, closesAt)
	}
}
