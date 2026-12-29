package notifications

import (
	"strings"
	"testing"
	"time"

	"pasat/apps/api/internal/outbox"
)

func TestDayBookingTextsNameTheDropOffWindow(t *testing.T) {
	zone, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2027, 3, 2, 8, 0, 0, 0, zone)
	until := start.Add(2 * time.Hour)
	v := visit{
		StartsAt: start, DropOffUntil: &until, EndsAt: time.Date(2027, 3, 5, 0, 0, 0, 0, zone),
		Zone: zone, PointName: "Bawaria", ServiceName: "Ремонт", Status: "confirmed",
	}
	event := outbox.Visit{StartsAt: start}
	const window = "с 08:00 до 10:00"
	for name, text := range map[string]string{
		"new":      serviceText(outbox.BookingCreated, event, v).Body,
		"booked":   clientText(outbox.BookingCreated, event, v).Body,
		"moved":    serviceText(outbox.BookingMoved, event, v).Short,
		"tomorrow": reminderText(v, start.AddDate(0, 0, -1)).Title,
	} {
		if !strings.Contains(text, window) {
			t.Errorf("%s: %q does not name the window", name, text)
		}
	}
	if got := clientText(outbox.BookingExtended, event, v); got.Title != "Машина будет готова чт, 4 марта" {
		t.Errorf("extended = %q", got.Title)
	}
	if got := morningText([]visit{v}).Body; !strings.Contains(got, "08:00–10:00 на день Ремонт") {
		t.Errorf("morning list = %q", got)
	}
	v.DropOffUntil = nil
	if got := reminderText(v, start).Title; got != "Сегодня визит в 08:00" {
		t.Errorf("visit by time = %q", got)
	}
}
