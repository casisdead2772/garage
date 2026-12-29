package bookings

import (
	"slices"
	"time"

	"pasat/apps/api/internal/onlinebooking"
)

const (
	// bookingDays is how far ahead clients can book, today included.
	bookingDays        = 14
	defaultSlotMinutes = 60
	minutesInDay       = 24 * 60
)

// Free time is calculated on every read from the booking hours that the service
// has saved and the booked intervals. Without saved hours there is none, and a
// read never writes. The exclusion
// constraint on booking_resource_intervals still decides who gets a time.

// weeklyWindow is one open interval of a weekday in local minutes. A client
// can start at its beginning and then every slotMinutes.
type weeklyWindow struct {
	weekday     int // 0 is Monday
	opens       int
	closes      int // 1440 is the end of the day
	slotMinutes int
	location    *time.Location
	validFrom   string // dates as YYYY-MM-DD, empty means no limit
	validUntil  string
}

type interval struct {
	start, end time.Time
}

func (i interval) contains(other interval) bool {
	return !other.start.Before(i.start) && !other.end.After(i.end)
}

func (i interval) overlaps(other interval) bool {
	return i.start.Before(other.end) && other.start.Before(i.end)
}

type busyInterval struct {
	interval
	bookingID string // empty for a confirmed request
}

// bookingResource has no ID while the default resource of a service is not
// stored yet; the first booking creates it.
type bookingResource struct {
	id      string
	windows []weeklyWindow
	busy    []busyInterval
}

// startTime is a time from the timetable for a job of the asked length.
type startTime struct {
	interval
	fits bool // the job ends before a break or the closing time
	free bool
}

// startTimes lists the future timetable in order. Zero minutes mean a job of
// one slot. A booking that is being moved does not get in its own way.
func (r bookingResource) startTimes(now time.Time, minutes int, ignoreBookingID string) []startTime {
	var open []interval
	var starts []startTime
	for _, window := range r.windows {
		today := now.In(window.location)
		// One more day is open for a job that crosses the last midnight.
		for offset := range bookingDays + 1 {
			// The minutes are wall-clock time, also when the clocks change.
			at := func(minute int) time.Time {
				return time.Date(today.Year(), today.Month(), today.Day()+offset, 0, minute, 0, 0, window.location)
			}
			day := at(0)
			date := day.Format(time.DateOnly)
			if (int(day.Weekday())+6)%7 != window.weekday || date < window.validFrom ||
				window.validUntil != "" && date > window.validUntil {
				continue
			}
			span := interval{start: at(window.opens), end: at(window.closes)}
			open = append(open, span)
			if offset == bookingDays {
				continue
			}
			slot := time.Duration(window.slotMinutes) * time.Minute
			length := max(slot, time.Duration(minutes)*time.Minute)
			// The last visit may go on after midnight, so its end is checked below.
			for start := span.start; start.Before(span.end); start = start.Add(slot) {
				if start.After(now) {
					starts = append(starts, startTime{interval: interval{start: start, end: start.Add(length)}})
				}
			}
		}
	}
	open = joinIntervals(open)
	slices.SortStableFunc(starts, func(a, b startTime) int { return a.start.Compare(b.start) })
	for index := range starts {
		item := &starts[index]
		item.fits = slices.ContainsFunc(open, func(span interval) bool { return span.contains(item.interval) })
		item.free = !slices.ContainsFunc(r.busy, func(busy busyInterval) bool {
			return busy.overlaps(item.interval) && (ignoreBookingID == "" || busy.bookingID != ignoreBookingID)
		})
	}
	return starts
}

// joinIntervals merges touching and overlapping intervals.
func joinIntervals(items []interval) []interval {
	slices.SortFunc(items, func(a, b interval) int { return a.start.Compare(b.start) })
	var joined []interval
	for _, item := range items {
		if last := len(joined) - 1; last >= 0 && !item.start.After(joined[last].end) {
			if item.end.After(joined[last].end) {
				joined[last].end = item.end
			}
			continue
		}
		joined = append(joined, item)
	}
	return joined
}

// pointAvailability is what a client can book at one service. The resources
// are in the order in which they are filled.
type pointAvailability struct {
	timeZone      string
	scheduleZone  string // may differ from the card for saved hours
	slotMinutes   int
	onlineBooking string // a value of the onlinebooking package
	hasMain       bool   // then the main resource is the first one
	resources     []bookingResource
	timeEnabled   bool        // false: the hours are saved, but switched off
	days          *dayBooking // nil when clients cannot book by day
}

type slotSearch struct {
	now             time.Time
	from            time.Time
	to              *time.Time
	limit           int
	minutes         int
	ignoreBookingID string
}

// freeSlots offers each start time once, whichever resource is free.
func (p pointAvailability) freeSlots(search slotSearch) []Slot {
	items := make([]Slot, 0)
	if !onlinebooking.AcceptsSlots(p.onlineBooking) {
		return items
	}
	for _, resource := range p.resources {
		for _, item := range resource.startTimes(search.now, search.minutes, search.ignoreBookingID) {
			if item.fits && item.free && !item.start.Before(search.from) && (search.to == nil || item.start.Before(*search.to)) {
				items = append(items, Slot{StartsAt: item.start.UTC(), EndsAt: item.end.UTC()})
			}
		}
	}
	slices.SortStableFunc(items, func(a, b Slot) int { return a.StartsAt.Compare(b.StartsAt) })
	items = slices.CompactFunc(items, func(a, b Slot) bool { return a.StartsAt.Equal(b.StartsAt) })
	return items[:min(search.limit, len(items))]
}

// place picks the resource for a job that starts at the given time.
func (p pointAvailability) place(now, startsAt time.Time, minutes int, ignoreBookingID string) (bookingResource, interval, error) {
	if !onlinebooking.AcceptsSlots(p.onlineBooking) {
		return bookingResource{}, interval{}, conflict("The service does not offer free time for online booking")
	}
	refusal := notFound("Available slot not found")
	for _, resource := range p.resources {
		for _, item := range resource.startTimes(now, minutes, ignoreBookingID) {
			switch {
			case !item.start.Equal(startsAt):
			case !item.fits:
				refusal = conflict("The service does not fit into the selected time")
			case !item.free:
				refusal = conflict("The requested time is no longer available")
			default:
				return resource, item.interval, nil
			}
		}
	}
	return bookingResource{}, interval{}, refusal
}
