package bookings_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"pasat/apps/api/internal/bookings"
)

func TestServiceAddsVisitsItself(t *testing.T) {
	f := newDayFixture(t, 1)
	url := f.point() + "/bookings"
	start := time.Now().Add(48 * time.Hour).Truncate(time.Hour)
	add := func(who actor, status int, change map[string]any) bookings.Booking {
		t.Helper()
		payload := map[string]any{"starts_at": start, "duration_minutes": 90, "customer_name": "Звонок", "customer_phone": f.driver.phone}
		for key, value := range change {
			payload[key] = value
		}
		var booking bookings.Booking
		f.call(t, who, http.MethodPost, url, payload, status, nil)
		if status == http.StatusCreated {
			var list struct{ Items []bookings.Booking }
			f.call(t, who, http.MethodGet, url, nil, http.StatusOK, &list)
			booking = list.Items[0]
		}
		return booking
	}
	add(f.driver, http.StatusNotFound, nil)
	visit := add(f.owner, http.StatusCreated, nil)
	if visit.ClientID != "" || visit.EndsAt.Sub(visit.StartsAt) != 90*time.Minute || visit.Status != "confirmed" {
		t.Fatalf("unexpected visit: %+v", visit)
	}
	// The only post is taken.
	add(f.owner, http.StatusConflict, map[string]any{"starts_at": start.Add(time.Hour)})
	add(f.owner, http.StatusBadRequest, map[string]any{"starts_at": time.Now().Add(-5 * time.Hour)})
	add(f.owner, http.StatusBadRequest, map[string]any{"customer_name": ""})
	add(f.owner, http.StatusCreated, map[string]any{"starts_at": start.Add(4 * time.Hour), "customer_name": "", "customer_phone": ""})
	// A day may go over the places offered to clients.
	date := f.free(t)[0].Date
	for range 2 {
		add(f.owner, http.StatusCreated, map[string]any{"starts_at": time.Time{}, "date": date})
	}
	var events int
	if err := f.pool.QueryRow(context.Background(), `
		SELECT count(*) FROM outbox_events WHERE payload->>'point_id' = $1
	`, f.pointID).Scan(&events); err != nil || events != 0 {
		t.Fatalf("a visit without an account must send nothing: %d, %v", events, err)
	}
	f.call(t, f.owner, http.MethodPost, url+"/"+visit.ID+"/no-show", map[string]any{"version": visit.Version}, http.StatusConflict, nil)
	f.call(t, f.owner, http.MethodPost, url+"/"+visit.ID+"/complete", map[string]any{"version": visit.Version}, http.StatusConflict, nil)
	f.call(t, f.owner, http.MethodPost, url+"/"+visit.ID+"/cancel", map[string]any{"version": visit.Version, "reason": "Передумал"}, http.StatusOK, nil)
	add(f.owner, http.StatusCreated, nil)
}

func TestCloseVisit(t *testing.T) {
	f := newDayFixture(t, 1)
	url := f.point() + "/bookings"
	for _, item := range []struct{ action, status string }{{"no-show", "no_show"}, {"complete", "completed"}} {
		var visit, closed bookings.Booking
		f.call(t, f.owner, http.MethodPost, url, map[string]any{
			"starts_at": time.Now().Add(-time.Minute), "duration_minutes": 60, "customer_name": "Клиент",
		}, http.StatusCreated, &visit)
		f.call(t, f.owner, http.MethodPost, url+"/"+visit.ID+"/"+item.action, map[string]any{"version": visit.Version + 1}, http.StatusConflict, nil)
		f.call(t, f.owner, http.MethodPost, url+"/"+visit.ID+"/"+item.action, map[string]any{"version": visit.Version}, http.StatusOK, &closed)
		if closed.Status != item.status {
			t.Fatalf("status %q, want %q", closed.Status, item.status)
		}
		f.call(t, f.owner, http.MethodPost, url+"/"+visit.ID+"/complete", map[string]any{"version": closed.Version}, http.StatusConflict, nil)
	}
}

func TestSeveralPosts(t *testing.T) {
	f := newDayFixture(t, 1)
	rules := make([]map[string]any, 7)
	for weekday := range rules {
		rules[weekday] = map[string]any{"weekday": weekday, "opens_at": "08:00", "closes_at": "18:00", "is_closed": false}
	}
	save := func(posts, status int) {
		t.Helper()
		var saved bookings.LocalBookingSchedule
		payload := map[string]any{"time_zone": "Europe/Warsaw", "slot_duration_minutes": 60, "posts": posts, "rules": rules}
		if status != http.StatusOK {
			f.call(t, f.owner, http.MethodPut, f.point()+"/booking-schedule", payload, status, nil)
			return
		}
		f.call(t, f.owner, http.MethodPut, f.point()+"/booking-schedule", payload, status, &saved)
		if want := max(posts, 1); saved.Posts != want && posts != 0 {
			t.Fatalf("posts %d, want %d", saved.Posts, want)
		}
	}
	save(21, http.StatusBadRequest)
	save(3, http.StatusOK)
	var slots bookings.SlotsResponse
	f.call(t, f.driver, http.MethodGet, f.url+"/api/v1/auto-service-points/"+f.pointID+"/slots", nil, http.StatusOK, &slots)
	payload := f.payload("")
	delete(payload, "date")
	payload["starts_at"] = slots.Items[5].StartsAt
	for _, status := range []int{http.StatusCreated, http.StatusCreated, http.StatusCreated} {
		f.call(t, f.driver, http.MethodPost, f.url+"/api/v1/bookings", payload, status, nil)
	}
	code, _ := localAPIRequest(f.driver.http, http.MethodPost, f.url+"/api/v1/bookings", payload)
	if code != http.StatusConflict && code != http.StatusNotFound {
		t.Fatalf("a fourth car was accepted: %d", code)
	}
	save(1, http.StatusOK)
	save(2, http.StatusOK)
}
