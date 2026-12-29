package bookings

import (
	"testing"
	"time"

	"pasat/apps/api/internal/onlinebooking"
)

func testResource(t *testing.T, zone string, weekday, opens, closes int) bookingResource {
	t.Helper()
	location, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	return bookingResource{id: zone, windows: []weeklyWindow{
		{weekday: weekday, opens: opens, closes: closes, slotMinutes: 60, location: location},
	}}
}

func TestStartTimesWhenClocksChange(t *testing.T) {
	const sunday = 6
	tests := []struct {
		name          string
		now           string
		opens, closes int
		first         string // UTC
		count         int
	}{
		// Warsaw skips 02:00-03:00 on 2027-03-28 and repeats it on 2027-10-31.
		{"day after winter time", "2027-03-27T12:00:00Z", 9 * 60, 18 * 60, "2027-03-28T07:00:00Z", 9},
		{"day after summer time", "2027-10-30T12:00:00Z", 9 * 60, 18 * 60, "2027-10-31T08:00:00Z", 9},
		{"night loses an hour", "2027-03-27T12:00:00Z", 60, 5 * 60, "2027-03-28T00:00:00Z", 3},
		{"night gains an hour", "2027-10-30T12:00:00Z", 60, 5 * 60, "2027-10-30T23:00:00Z", 5},
		{"closes at midnight", "2027-03-27T12:00:00Z", 22 * 60, minutesInDay, "2027-03-28T20:00:00Z", 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			now, _ := time.Parse(time.RFC3339, test.now)
			first, _ := time.Parse(time.RFC3339, test.first)
			var day []startTime
			for _, item := range testResource(t, "Europe/Warsaw", sunday, test.opens, test.closes).startTimes(now, 0, "") {
				if item.start.Before(now.Add(48 * time.Hour)) {
					day = append(day, item)
				}
			}
			if len(day) != test.count || !day[0].start.Equal(first) {
				t.Fatalf("got %d start times: %v", len(day), day)
			}
			for index, item := range day {
				if !item.fits || !item.free || !item.start.Equal(first.Add(time.Duration(index)*time.Hour)) {
					t.Fatalf("unexpected start time %d: %v", index, item)
				}
			}
		})
	}
}

func TestPlaceUsesNextResource(t *testing.T) {
	now := time.Date(2027, 1, 4, 6, 0, 0, 0, time.UTC) // Monday
	nine := now.Add(3 * time.Hour)
	first, second := testResource(t, "UTC", 0, 9*60, 12*60), testResource(t, "UTC", 0, 9*60, 12*60)
	first.id, second.id = "first", "second"
	first.busy = []busyInterval{{interval: interval{start: nine, end: nine.Add(time.Hour)}, bookingID: "own"}}
	point := pointAvailability{onlineBooking: onlinebooking.Slots, resources: []bookingResource{first, second}}

	place := func(startsAt time.Time, minutes int, ignore string) string {
		resource, _, err := point.place(now, startsAt, minutes, ignore)
		if err != nil {
			return err.Error()
		}
		return resource.id
	}
	for name, test := range map[string][2]string{
		"busy post":       {place(nine, 0, ""), "second"},
		"own booking":     {place(nine, 0, "own"), "first"},
		"long job":        {place(nine.Add(time.Hour), 120, ""), "first"},
		"too long":        {place(nine.Add(time.Hour), 121, ""), "The service does not fit into the selected time"},
		"not a slot time": {place(nine.Add(time.Minute), 0, ""), "Available slot not found"},
	} {
		if test[0] != test[1] {
			t.Errorf("%s: got %q, want %q", name, test[0], test[1])
		}
	}
	slots := point.freeSlots(slotSearch{now: now, from: now, limit: 200})
	if len(slots) != 6 { // three hours on each of two Mondays, without repeats
		t.Fatalf("got %d start times: %v", len(slots), slots)
	}
}

// hoursResource opens every weekday at the given intervals of local minutes.
func hoursResource(t *testing.T, slotMinutes int, intervals ...[2]int) bookingResource {
	t.Helper()
	location, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Fatal(err)
	}
	resource := bookingResource{id: "post"}
	for weekday := range 7 {
		for _, item := range intervals {
			resource.windows = append(resource.windows, weeklyWindow{
				weekday: weekday, opens: item[0], closes: item[1], slotMinutes: slotMinutes, location: location,
			})
		}
	}
	return resource
}

func TestLongJobsAndTheEndOfTheDay(t *testing.T) {
	now := time.Date(2027, 1, 4, 5, 0, 0, 0, time.UTC) // Monday, 06:00 in Warsaw
	lunch := hoursResource(t, 60, [2]int{9 * 60, 13 * 60}, [2]int{14 * 60, 18 * 60})
	allDay := hoursResource(t, 60, [2]int{0, minutesInDay})
	night := hoursResource(t, 60, [2]int{0, 2 * 60}, [2]int{18 * 60, minutesInDay})
	unevenNight := hoursResource(t, 60, [2]int{0, 2 * 60}, [2]int{18*60 + 30, minutesInDay})
	for name, test := range map[string]struct {
		resource bookingResource
		start    string // local time of Monday
		minutes  int
		want     bool
	}{
		"ends at the break":            {lunch, "11:00", 120, true},
		"goes over the break":          {lunch, "12:00", 120, false},
		"starts in the break":          {lunch, "13:00", 0, false},
		"after the break":              {lunch, "14:00", 240, true},
		"one slot before midnight":     {allDay, "23:00", 0, true},
		"round the clock, over night":  {allDay, "23:00", 10 * 60, true},
		"open past midnight":           {night, "23:00", 180, true},
		"longer than the night":        {night, "23:00", 181, false},
		"slot itself crosses midnight": {unevenNight, "23:30", 0, true},
		"closed in the daytime":        {night, "12:00", 0, false},
	} {
		start, err := time.ParseInLocation("2006-01-02 15:04", "2027-01-04 "+test.start, test.resource.windows[0].location)
		if err != nil {
			t.Fatal(err)
		}
		got := false
		for _, item := range test.resource.startTimes(now, test.minutes, "") {
			got = got || item.start.Equal(start) && item.fits
		}
		if got != test.want {
			t.Errorf("%s: offered = %v", name, got)
		}
	}
	// The last day of the calendar is followed by an open one as well.
	starts := allDay.startTimes(now, 120, "")
	if last := starts[len(starts)-1]; !last.fits || len(starts) != bookingDays*24-7 {
		t.Fatalf("%d start times, the last is %+v", len(starts), last)
	}
}

func TestNightHoursWhenClocksChange(t *testing.T) {
	for name, test := range map[string]struct {
		now, from, to       string // UTC
		roundClock, evening int
	}{
		// From noon to noon: the night of 2027-03-28 is an hour shorter, of 2027-10-31 an hour longer.
		"to summer time": {"2027-03-27T10:30:00Z", "2027-03-27T11:00:00Z", "2027-03-28T10:00:00Z", 23, 8},
		"to winter time": {"2027-10-30T09:30:00Z", "2027-10-30T10:00:00Z", "2027-10-31T11:00:00Z", 25, 9},
	} {
		now, _ := time.Parse(time.RFC3339, test.now)
		from, _ := time.Parse(time.RFC3339, test.from)
		to, _ := time.Parse(time.RFC3339, test.to)
		count := func(resource bookingResource) (starts int) {
			var previous time.Time
			for _, item := range resource.startTimes(now, 0, "") {
				if item.start.Before(from) || !item.start.Before(to) || !item.fits {
					continue
				}
				if item.start.Sub(previous) < time.Hour {
					t.Errorf("%s: %s is offered less than an hour after %s", name, item.start, previous)
				}
				previous = item.start
				starts++
			}
			return starts
		}
		if got := count(hoursResource(t, 60, [2]int{0, minutesInDay})); got != test.roundClock {
			t.Errorf("%s: %d hours round the clock, want %d", name, got, test.roundClock)
		}
		// 18:00-02:00 ends at the second 02:00 in autumn and at 03:00 in spring, when 02:00 does not exist.
		if got := count(hoursResource(t, 60, [2]int{0, 2 * 60}, [2]int{18 * 60, minutesInDay})); got != test.evening {
			t.Errorf("%s: %d hours of the night shift, want %d", name, got, test.evening)
		}
		// A visit may last through the change, and its length is real time.
		night := hoursResource(t, 60, [2]int{0, minutesInDay}).startTimes(now, 12*60, "")
		if !night[10].fits || night[10].end.Sub(night[10].start) != 12*time.Hour {
			t.Errorf("%s: unexpected long visit %+v", name, night[10])
		}
	}
}
