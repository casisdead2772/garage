package bookings

import (
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"pasat/apps/api/internal/openinghours"
)

type LocalBookingSchedule struct {
	BookingResourceID   string              `json:"booking_resource_id"`
	ResourceName        string              `json:"resource_name"`
	TimeZone            string              `json:"time_zone"`
	SlotDurationMinutes int                 `json:"slot_duration_minutes"`
	Rules               []openinghours.Rule `json:"rules"`
}

type localBookingScheduleInput struct {
	BookingResourceID   string              `json:"booking_resource_id"`
	TimeZone            string              `json:"time_zone"`
	SlotDurationMinutes int                 `json:"slot_duration_minutes"`
	Rules               []openinghours.Rule `json:"rules"`
}

func (input *localBookingScheduleInput) normalize() error {
	input.BookingResourceID = strings.TrimSpace(input.BookingResourceID)
	if !uuidPattern.MatchString(input.BookingResourceID) {
		return badRequest("booking_resource_id must be a UUID")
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
	if len(input.Rules) != 7 {
		return badRequest("rules must contain exactly seven weekdays")
	}
	seen := [7]bool{}
	for index := range input.Rules {
		rule := &input.Rules[index]
		if rule.Weekday < 0 || rule.Weekday > 6 || seen[rule.Weekday] {
			return badRequest("rules must contain each weekday exactly once")
		}
		seen[rule.Weekday] = true
		if rule.IsClosed {
			if rule.OpensAt != nil || rule.ClosesAt != nil {
				return badRequest("closed rules must have null opens_at and closes_at")
			}
			continue
		}
		if rule.OpensAt == nil || rule.ClosesAt == nil {
			return badRequest("open rules must include opens_at and closes_at")
		}
		opensAt, err := parseLocalScheduleMinute(*rule.OpensAt)
		if err != nil {
			return badRequest("opens_at must use HH:MM")
		}
		closesAt, err := parseLocalScheduleMinute(*rule.ClosesAt)
		if err != nil {
			return badRequest("closes_at must use HH:MM")
		}
		if opensAt == 0 && closesAt == 0 || closesAt != 0 && opensAt >= closesAt {
			return badRequest("overnight and full-day booking schedule rules are not supported")
		}
	}
	sort.Slice(input.Rules, func(i, j int) bool { return input.Rules[i].Weekday < input.Rules[j].Weekday })
	return nil
}

func parseLocalScheduleMinute(value string) (int, error) {
	if len(value) != 5 || value[2] != ':' {
		return 0, errors.New("invalid local schedule time")
	}
	hour, err := strconv.Atoi(value[:2])
	if err != nil || hour < 0 || hour > 23 {
		return 0, errors.New("invalid local schedule hour")
	}
	minute, err := strconv.Atoi(value[3:])
	if err != nil || minute < 0 || minute > 59 {
		return 0, errors.New("invalid local schedule minute")
	}
	return hour*60 + minute, nil
}
