package bookings_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"pasat/apps/api/internal/bookings"
)

func TestLocalBookingSlotsFollowServiceLocalTime(t *testing.T) {
	pool := localBookingTestPool(t)
	server := newLocalBookingServer(t, pool)

	for _, zone := range []string{"Europe/Warsaw", "America/New_York", "UTC"} {
		t.Run(zone, func(t *testing.T) {
			fixture := newPlainPoint(t, pool)
			if _, err := pool.Exec(context.Background(), `UPDATE auto_service_points SET time_zone = $2 WHERE id = $1::uuid`, fixture.pointID, zone); err != nil {
				t.Fatal(err)
			}
			saveHours(t, newMember(t, pool, fixture, "manager", "active"), server.URL, fixture.pointID, zone, workWeek("09:00", "18:00"))

			status, body := localAPIRequest(server.Client(), http.MethodGet, server.URL+"/api/v1/auto-service-points/"+fixture.pointID+"/slots?limit=200", nil)
			assertLocalStatus(t, status, body, http.StatusOK)
			var response bookings.SlotsResponse
			if err := json.Unmarshal(body, &response); err != nil {
				t.Fatal(err)
			}
			location, err := time.LoadLocation(zone)
			if err != nil {
				t.Fatal(err)
			}

			// The saved hours are Monday to Friday, 09:00-18:00, one hour each.
			byDay := map[string][]int{}
			for _, slot := range response.Items {
				local := slot.StartsAt.In(location)
				if local.Weekday() == time.Saturday || local.Weekday() == time.Sunday {
					t.Fatalf("weekend slot %s", local)
				}
				byDay[local.Format(time.DateOnly)] = append(byDay[local.Format(time.DateOnly)], local.Hour())
			}
			fullDays := 0
			today := time.Now().In(location).Format(time.DateOnly)
			for day, hours := range byDay {
				if day == today {
					continue // Past slots of today are not returned.
				}
				fullDays++
				if len(hours) != 9 || hours[0] != 9 || hours[len(hours)-1] != 17 {
					t.Fatalf("%s: slot hours = %v, want 9..17", day, hours)
				}
			}
			if fullDays < 8 {
				t.Fatalf("full working days = %d, want at least 8", fullDays)
			}
		})
	}
}
