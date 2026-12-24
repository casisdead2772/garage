package notifications

import "time"

// clock is a wall-clock time of day in minutes after midnight.
type clock int

func clockOf(value time.Time) clock { return clock(value.Hour()*60 + value.Minute()) }

type quietHours struct {
	enabled  bool
	from, to clock
}

// defaultQuietHours are for a number without an account; the table has the same defaults.
var defaultQuietHours = quietHours{enabled: true, from: 22 * 60, to: 8 * 60}

// until returns the end of the quiet period that contains now in the given
// zone, or the zero time when messages may be sent. The end is a wall-clock
// time, so a night with a clock change still ends at the chosen hour.
func (q quietHours) until(now time.Time, zone *time.Location) time.Time {
	if !q.enabled || q.from == q.to {
		return time.Time{}
	}
	local := now.In(zone)
	current := clockOf(local)
	days := 0
	if q.from < q.to {
		if current < q.from || current >= q.to {
			return time.Time{}
		}
	} else {
		if current < q.from && current >= q.to {
			return time.Time{}
		}
		if current >= q.from {
			days = 1
		}
	}
	return time.Date(local.Year(), local.Month(), local.Day()+days, int(q.to)/60, int(q.to)%60, 0, 0, zone)
}

// urgentMargin is the least time a person needs between the morning message
// and the visit.
const urgentMargin = 2 * time.Hour

// quietUntil applies the exception for changes: a message about a visit that
// would come too late after the quiet hours is sent at once.
func (q quietHours) quietUntil(now time.Time, zone *time.Location, change bool, visitAt time.Time) time.Time {
	end := q.until(now, zone)
	if !end.IsZero() && change && visitAt.Before(end.Add(urgentMargin)) {
		return time.Time{}
	}
	return end
}
