package bookings

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"pasat/apps/api/internal/openinghours"
)

const maxPosts = 20

type LocalBookingSchedule struct {
	BookingResourceID   string `json:"booking_resource_id"`
	ResourceName        string `json:"resource_name"`
	TimeZone            string `json:"time_zone"`
	SlotDurationMinutes int    `json:"slot_duration_minutes"`
	// Posts is how many cars can be served at the same time.
	Posts int `json:"posts"`
	// IsEnabled is false until the service saves its booking hours, and after it
	// switched them off. Then clients see no free time; Rules keep the saved hours.
	IsEnabled bool `json:"is_enabled"`
	// OnlineBooking is what clients can do now, see the onlinebooking package.
	OnlineBooking string              `json:"online_booking"`
	Rules         []openinghours.Rule `json:"rules"`
}

// localBookingScheduleInput follows the opening hours of the card: a weekday has
// one closed rule or several open ones, closes_at 00:00 is the end of the day,
// and an interval past midnight is saved as two.
type localBookingScheduleInput struct {
	BookingResourceID   string `json:"booking_resource_id"`
	TimeZone            string `json:"time_zone"`
	SlotDurationMinutes int    `json:"slot_duration_minutes"`
	// Posts keeps the current number when it is absent.
	Posts int                 `json:"posts"`
	Rules []openinghours.Rule `json:"rules"`
}

func (input *localBookingScheduleInput) normalize() error {
	input.BookingResourceID = strings.TrimSpace(input.BookingResourceID)
	// It is empty until the first saved schedule creates the resource.
	if input.BookingResourceID != "" && !uuidPattern.MatchString(input.BookingResourceID) {
		return badRequest("booking_resource_id must be a UUID or empty")
	}
	input.TimeZone = strings.TrimSpace(input.TimeZone)
	if input.TimeZone == "" || input.TimeZone == "Local" {
		return badRequest("time_zone must be a valid IANA name")
	}
	if _, err := time.LoadLocation(input.TimeZone); err != nil {
		return badRequest("time_zone must be a valid IANA name")
	}
	if input.SlotDurationMinutes < 5 || input.SlotDurationMinutes > 240 {
		return badRequest("slot_duration_minutes must be between 5 and 240")
	}
	if input.Posts < 0 || input.Posts > maxPosts {
		return badRequest("posts must be between 1 and 20")
	}
	rules, err := openinghours.NormalizeWeek(input.Rules)
	switch {
	case errors.Is(err, openinghours.ErrIncompleteWeek):
		return badRequest("rules must cover all seven weekdays")
	case errors.Is(err, openinghours.ErrOverlappingRule):
		return badRequest("rules of one weekday must not overlap")
	case err != nil:
		return badRequest("rules must be closed days or intervals with opens_at and closes_at as HH:MM")
	}
	if !slices.ContainsFunc(rules, func(rule openinghours.Rule) bool { return !rule.IsClosed }) {
		return badRequest("At least one weekday must be open; delete the schedule to switch online booking off")
	}
	input.Rules = rules
	return nil
}

// schedule shows the saved hours of the main resource.
func (p pointAvailability) schedule() (LocalBookingSchedule, error) {
	if !p.hasMain {
		return LocalBookingSchedule{}, notFound("Main booking resource not found")
	}
	main := p.resources[0]
	result := LocalBookingSchedule{
		BookingResourceID: main.id, ResourceName: mainLocalBookingResourceName,
		TimeZone: p.scheduleZone, SlotDurationMinutes: p.slotMinutes, Posts: len(p.resources),
		IsEnabled: p.timeEnabled && len(main.windows) > 0, OnlineBooking: p.onlineBooking,
		Rules: make([]openinghours.Rule, 0, 7),
	}
	for weekday := range 7 {
		closed := true
		for _, window := range main.windows {
			if window.weekday == weekday {
				closed = false
				opensAt, closesAt := formatLocalScheduleMinute(window.opens), formatLocalScheduleMinute(window.closes)
				result.Rules = append(result.Rules, openinghours.Rule{Weekday: weekday, OpensAt: &opensAt, ClosesAt: &closesAt})
			}
		}
		if closed {
			result.Rules = append(result.Rules, openinghours.Rule{Weekday: weekday, IsClosed: true})
		}
	}
	return result, nil
}

func formatLocalScheduleMinute(value int) string {
	value %= minutesInDay
	return fmt.Sprintf("%02d:%02d", value/60, value%60)
}
