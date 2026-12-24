package notifications

import (
	"strings"
	"testing"
	"time"

	"pasat/apps/api/internal/outbox"
)

func warsaw(t *testing.T) *time.Location {
	t.Helper()
	zone, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Fatal(err)
	}
	return zone
}

func at(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestQuietHours(t *testing.T) {
	zone := warsaw(t)
	night := quietHours{enabled: true, from: 22 * 60, to: 8 * 60}
	for _, test := range []struct {
		name, now, end string
		quiet          quietHours
	}{
		{"day", "2026-12-28T12:00:00+01:00", "", night},
		{"start", "2026-12-28T22:00:00+01:00", "2026-12-29T08:00:00+01:00", night},
		{"after midnight", "2026-12-29T03:00:00+01:00", "2026-12-29T08:00:00+01:00", night},
		{"end", "2026-12-29T08:00:00+01:00", "", night},
		{"disabled", "2026-12-29T03:00:00+01:00", "", quietHours{from: 22 * 60, to: 8 * 60}},
		{"within one day", "2026-12-29T13:00:00+01:00", "2026-12-29T14:00:00+01:00", quietHours{enabled: true, from: 12 * 60, to: 14 * 60}},
		// Clocks go forward on 28 March 2027 and back on 25 October 2026.
		{"spring night", "2027-03-27T23:00:00+01:00", "2027-03-28T08:00:00+02:00", night},
		{"autumn night", "2026-10-24T23:00:00+02:00", "2026-10-25T08:00:00+01:00", night},
	} {
		t.Run(test.name, func(t *testing.T) {
			end := test.quiet.until(at(t, test.now), zone)
			if test.end == "" && !end.IsZero() || test.end != "" && !end.Equal(at(t, test.end)) {
				t.Fatalf("until = %v, want %q", end, test.end)
			}
		})
	}
	now := at(t, "2026-12-28T23:00:00+01:00")
	if end := night.quietUntil(now, zone, true, at(t, "2026-12-29T09:00:00+01:00")); !end.IsZero() {
		t.Fatal("a change of an early visit must not wait for the morning")
	}
	if end := night.quietUntil(now, zone, true, at(t, "2026-12-29T15:00:00+01:00")); end.IsZero() {
		t.Fatal("a change of a later visit must wait")
	}
	if end := night.quietUntil(now, zone, false, at(t, "2026-12-29T09:00:00+01:00")); end.IsZero() {
		t.Fatal("a reminder is never urgent")
	}
}

func TestReminderStageFollowsWallClock(t *testing.T) {
	zone := warsaw(t)
	agreed := at(t, "2026-10-01T10:00:00+02:00")
	for _, test := range []struct{ name, visit, now, want string }{
		{"too early", "2026-12-29T15:00:00+01:00", "2026-12-28T14:59:00+01:00", ""},
		{"day before", "2026-12-29T15:00:00+01:00", "2026-12-28T15:00:00+01:00", "day"},
		{"two hours", "2026-12-29T15:00:00+01:00", "2026-12-29T13:00:00+01:00", "hours"},
		{"late day reminder is dropped", "2026-12-29T15:00:00+01:00", "2026-12-29T12:30:00+01:00", ""},
		{"started", "2026-12-29T15:00:00+01:00", "2026-12-29T15:00:00+01:00", ""},
		// 25 October 2026 has 25 hours: the reminder still comes at 15:00 local time.
		{"autumn early", "2026-10-25T15:00:00+01:00", "2026-10-24T14:59:00+02:00", ""},
		{"autumn", "2026-10-25T15:00:00+01:00", "2026-10-24T15:00:00+02:00", "day"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if stage := reminderStage(at(t, test.visit), agreed, at(t, test.now), zone); stage != test.want {
				t.Fatalf("stage = %q, want %q", stage, test.want)
			}
		})
	}
	visit := at(t, "2026-12-29T15:00:00+01:00")
	if stage := reminderStage(visit, visit.Add(-3*time.Hour), visit.Add(-150*time.Minute), zone); stage != "" {
		t.Fatalf("a visit booked today needs no reminder of tomorrow, got %q", stage)
	}
}

func TestTextsUseServiceTimeAndLittlePersonalData(t *testing.T) {
	zone := warsaw(t)
	v := visit{PointID: "p", PointName: "Автосервис", ServiceName: "Замена масла", Vehicle: "BMW 320d", Zone: zone, Version: 1}
	event := outbox.Visit{StartsAt: at(t, "2027-03-28T13:00:00Z"), Version: 1}
	text := serviceText(outbox.RequestCreated, event, v)
	if !strings.Contains(text.Body, "вс, 28 марта, 15:00") {
		t.Fatalf("summer time is missing: %q", text.Body)
	}
	if text.Short != "Новая заявка 28.03 в 15:00" {
		t.Fatalf("unexpected sms: %q", text.Short)
	}
	v.StartsAt = event.StartsAt
	if title := reminderText(v, event.StartsAt.Add(-20*time.Hour)).Title; title != "Завтра визит в 15:00" {
		t.Fatalf("unexpected title %q", title)
	}
	if title := reminderText(v, event.StartsAt.Add(-2*time.Hour)).Title; title != "Сегодня визит в 15:00" {
		t.Fatalf("unexpected title %q", title)
	}
	if got := thousands(1250000); got != "1\u00a0250\u00a0000" {
		t.Fatalf("thousands = %q", got)
	}
}

func TestMaintenanceStage(t *testing.T) {
	km := func(value int) *int { return &value }
	for _, test := range []struct {
		date          string
		due, odometer *int
		want          string
	}{
		{"2027-02-01", nil, nil, ""}, {"2027-01-20", nil, nil, stageSoon}, {"2026-12-24", nil, nil, stageDue},
		{"", km(100000), km(98000), ""}, {"", km(100000), km(99000), stageSoon}, {"", km(100000), km(100000), stageDue},
		{"", km(100000), nil, ""}, {"2027-12-01", km(100000), km(100500), stageDue},
	} {
		if got := maintenanceStage(test.date, test.due, test.odometer, "2026-12-24"); got != test.want {
			t.Errorf("%+v: stage %q, want %q", test, got, test.want)
		}
	}
}

func TestTelegramAcceptsLink(t *testing.T) {
	for link, want := range map[string]bool{
		"https://garage.example": true, "http://localhost:3000": false, "http://192.168.0.10:3000": false, "http://garage.local": false,
	} {
		if telegramAcceptsLink(link) != want {
			t.Errorf("%s: want %v", link, want)
		}
	}
}
