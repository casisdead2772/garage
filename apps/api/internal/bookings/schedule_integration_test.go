package bookings_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"pasat/apps/api/internal/bookings"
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

	scheduleURL := server.URL + "/api/v1/local/service-points/" + fixture.pointID + "/booking-schedule"
	status, body := localAPIRequest(client, http.MethodGet, scheduleURL, nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var initial bookings.LocalBookingSchedule
	decodeLocalJSON(t, body, &initial)
	if initial.TimeZone != "Europe/Vilnius" || initial.SlotDurationMinutes != 60 || len(initial.Rules) != 7 {
		t.Fatalf("unexpected initial schedule: %s", body)
	}
	fixture.resourceID = initial.BookingResourceID
	assertScheduleRule(t, initial, 0, false, "08:00", "17:00")
	assertScheduleRule(t, initial, 1, false, "10:00", "16:00")
	assertScheduleRule(t, initial, 2, true, "", "")
	assertScheduleRule(t, initial, 4, false, "09:00", "00:00")
	assertScheduleRule(t, initial, 5, false, "11:00", "15:00")
	assertScheduleRule(t, initial, 6, true, "", "")
	var scheduleCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schedules WHERE booking_resource_id = $1::uuid`, fixture.resourceID).Scan(&scheduleCount); err != nil {
		t.Fatal(err)
	}
	if scheduleCount != 4 {
		t.Fatalf("structured schedule count = %d, want 4", scheduleCount)
	}

	status, body = localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points/"+fixture.pointID+"/slots?limit=200", nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var slots bookings.SlotsResponse
	decodeLocalJSON(t, body, &slots)
	if len(slots.Items) < 3 || len(slots.Services) == 0 {
		t.Fatalf("not enough initialized slots/services: %s", body)
	}
	fixture.serviceID = slots.Services[0].ID
	occupiedSlotID := slots.Items[0].ID
	oldFreeSlotID := slots.Items[1].ID
	blockedSlotID := slots.Items[2].ID
	fixture.slotStarts = []time.Time{slots.Items[0].StartsAt}
	if _, err := pool.Exec(ctx, `UPDATE slots SET is_blocked = true WHERE id = $1::uuid`, blockedSlotID); err != nil {
		t.Fatal(err)
	}
	var pastSlotID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO slots (booking_resource_id, time_range)
		VALUES ($1::uuid, tstzrange($2, $3, '[)')) RETURNING id::text
	`, fixture.resourceID, time.Now().Add(-48*time.Hour), time.Now().Add(-47*time.Hour)).Scan(&pastSlotID); err != nil {
		t.Fatal(err)
	}

	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/bookings", map[string]any{
		"slot_id": occupiedSlotID, "service_id": fixture.serviceID,
		"customer_name": "Занятый Слот", "customer_phone": fixture.phone(t),
	})
	assertLocalStatus(t, status, body, http.StatusCreated)
	confirmedRequest := createLocalRequest(t, client, server.URL, fixture,
		time.Now().UTC().Add(96*time.Hour).Truncate(time.Hour), time.Now().UTC().Add(97*time.Hour).Truncate(time.Hour))
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/booking-requests/"+confirmedRequest.ID+"/confirm", map[string]any{})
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

	var occupiedExists, oldFreeExists, blockedExists, pastExists bool
	if err := pool.QueryRow(ctx, `
		SELECT
			EXISTS(SELECT 1 FROM slots WHERE id = $1::uuid),
			EXISTS(SELECT 1 FROM slots WHERE id = $2::uuid),
			EXISTS(SELECT 1 FROM slots WHERE id = $3::uuid AND is_blocked),
			EXISTS(SELECT 1 FROM slots WHERE id = $4::uuid)
	`, occupiedSlotID, oldFreeSlotID, blockedSlotID, pastSlotID).Scan(
		&occupiedExists, &oldFreeExists, &blockedExists, &pastExists,
	); err != nil {
		t.Fatal(err)
	}
	if !occupiedExists || oldFreeExists || !blockedExists || !pastExists {
		t.Fatalf("slot preservation: occupied=%v oldFree=%v blocked=%v past=%v",
			occupiedExists, oldFreeExists, blockedExists, pastExists)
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
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schedules WHERE booking_resource_id = $1::uuid`, fixture.resourceID).Scan(&scheduleCount); err != nil {
		t.Fatal(err)
	}
	if scheduleCount != 2 {
		t.Fatalf("replacement schedule count = %d, want 2", scheduleCount)
	}

	var slotCountBeforeRepeat int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM slots WHERE booking_resource_id = $1::uuid`, fixture.resourceID).Scan(&slotCountBeforeRepeat); err != nil {
		t.Fatal(err)
	}
	status, body = localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points/"+fixture.pointID+"/slots?limit=200", nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	status, body = localAPIRequest(client, http.MethodGet, scheduleURL, nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var slotCountAfterRepeat int
	if err := pool.QueryRow(ctx, `
		SELECT count(*), count(DISTINCT starts_at) FROM slots WHERE booking_resource_id = $1::uuid
	`, fixture.resourceID).Scan(&slotCountAfterRepeat, &scheduleCount); err != nil {
		t.Fatal(err)
	}
	if slotCountAfterRepeat != slotCountBeforeRepeat || scheduleCount != slotCountAfterRepeat {
		t.Fatalf("repeat replenishment duplicated slots: before=%d after=%d distinct=%d",
			slotCountBeforeRepeat, slotCountAfterRepeat, scheduleCount)
	}

	// An all-closed week has no schedules rows. Its metadata must prevent the
	// next lazy initialization from restoring the 09:00-18:00 fallback.
	for weekday := range 7 {
		putRules[weekday] = map[string]any{
			"weekday": weekday, "is_closed": true, "opens_at": nil, "closes_at": nil,
		}
	}
	closedPayload := map[string]any{
		"booking_resource_id": fixture.resourceID, "time_zone": "UTC",
		"slot_duration_minutes": 45, "rules": putRules,
	}
	status, body = localAPIRequest(client, http.MethodPut, scheduleURL, closedPayload)
	assertLocalStatus(t, status, body, http.StatusOK)
	status, body = localAPIRequest(client, http.MethodGet, scheduleURL, nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var closedSchedule bookings.LocalBookingSchedule
	decodeLocalJSON(t, body, &closedSchedule)
	if closedSchedule.TimeZone != "UTC" || closedSchedule.SlotDurationMinutes != 45 || len(closedSchedule.Rules) != 7 {
		t.Fatalf("all-closed metadata was not preserved: %s", body)
	}
	for weekday := range 7 {
		assertScheduleRule(t, closedSchedule, weekday, true, "", "")
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schedules WHERE booking_resource_id = $1::uuid`, fixture.resourceID).Scan(&scheduleCount); err != nil {
		t.Fatal(err)
	}
	if scheduleCount != 0 {
		t.Fatalf("all-closed week restored %d fallback schedules", scheduleCount)
	}

	badPayload := map[string]any{
		"booking_resource_id": fixture.resourceID, "time_zone": "Europe/Vilnius",
		"slot_duration_minutes": 4, "rules": putRules,
	}
	status, body = localAPIRequest(client, http.MethodPut, scheduleURL, badPayload)
	assertLocalStatus(t, status, body, http.StatusBadRequest)
	status, body = localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/local/service-points/not-a-uuid/booking-schedule", nil)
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
