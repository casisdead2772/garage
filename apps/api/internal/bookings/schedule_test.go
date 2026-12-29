package bookings

import (
	"testing"

	"pasat/apps/api/internal/openinghours"
)

func TestLocalBookingScheduleInputNormalize(t *testing.T) {
	input := validLocalScheduleInput()
	input.Rules[0], input.Rules[6] = input.Rules[6], input.Rules[0]
	if err := input.normalize(); err != nil {
		t.Fatalf("normalize valid schedule: %v", err)
	}
	for weekday, rule := range input.Rules {
		if rule.Weekday != weekday {
			t.Fatalf("rule %d has weekday %d", weekday, rule.Weekday)
		}
	}
	if input.Rules[0].IsClosed || *input.Rules[0].OpensAt != "08:30" || *input.Rules[0].ClosesAt != "00:00" {
		t.Fatalf("unexpected open rule: %#v", input.Rules[0])
	}
	if !input.Rules[6].IsClosed || input.Rules[6].OpensAt != nil || input.Rules[6].ClosesAt != nil {
		t.Fatalf("unexpected closed rule: %#v", input.Rules[6])
	}
}

func TestLocalBookingScheduleInputSplitsTheNight(t *testing.T) {
	input := validLocalScheduleInput()
	input.Rules = nil
	for weekday := range 7 {
		input.Rules = append(input.Rules,
			openinghours.Rule{Weekday: weekday, OpensAt: localScheduleTime("10:00"), ClosesAt: localScheduleTime("13:00")},
			openinghours.Rule{Weekday: weekday, OpensAt: localScheduleTime("18:00"), ClosesAt: localScheduleTime("02:00")})
	}
	if err := input.normalize(); err != nil {
		t.Fatal(err)
	}
	if len(input.Rules) != 21 {
		t.Fatalf("got %d rules: %v", len(input.Rules), input.Rules)
	}
	for index, want := range []string{"00:00-02:00", "10:00-13:00", "18:00-00:00"} {
		if rule := input.Rules[index]; rule.Weekday != 0 || *rule.OpensAt+"-"+*rule.ClosesAt != want {
			t.Fatalf("rule %d = %#v, want %s", index, rule, want)
		}
	}
}

func TestLocalBookingScheduleInputNormalizeRejectsInvalidRules(t *testing.T) {
	tests := map[string]func(*localBookingScheduleInput){
		"incomplete week":   func(input *localBookingScheduleInput) { input.Rules = input.Rules[:6] },
		"duplicate weekday": func(input *localBookingScheduleInput) { input.Rules[1].Weekday = 0 },
		"closed with times": func(input *localBookingScheduleInput) {
			input.Rules[6].OpensAt = localScheduleTime("09:00")
		},
		"open without time": func(input *localBookingScheduleInput) { input.Rules[0].OpensAt = nil },
		"seconds":           func(input *localBookingScheduleInput) { input.Rules[0].OpensAt = localScheduleTime("08:30:00") },
		"overlap": func(input *localBookingScheduleInput) {
			input.Rules = append(input.Rules, openinghours.Rule{Weekday: 0, OpensAt: localScheduleTime("12:00"), ClosesAt: localScheduleTime("13:00")})
		},
		"night into a closed day": func(input *localBookingScheduleInput) {
			input.Rules[0].OpensAt = localScheduleTime("22:00")
			input.Rules[0].ClosesAt = localScheduleTime("02:00")
		},
		"empty interval": func(input *localBookingScheduleInput) { input.Rules[0].ClosesAt = localScheduleTime("08:30") },
		"nothing open":   func(input *localBookingScheduleInput) { input.Rules[0] = openinghours.Rule{Weekday: 0, IsClosed: true} },
		"short duration": func(input *localBookingScheduleInput) { input.SlotDurationMinutes = 4 },
		"long duration":  func(input *localBookingScheduleInput) { input.SlotDurationMinutes = 241 },
		"bad time zone":  func(input *localBookingScheduleInput) { input.TimeZone = "city" },
		"bad resource":   func(input *localBookingScheduleInput) { input.BookingResourceID = "resource" },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			input := validLocalScheduleInput()
			mutate(&input)
			if err := input.normalize(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func validLocalScheduleInput() localBookingScheduleInput {
	rules := make([]openinghours.Rule, 7)
	for weekday := range 7 {
		rules[weekday] = openinghours.Rule{Weekday: weekday, IsClosed: true}
	}
	rules[0] = openinghours.Rule{
		Weekday: 0, OpensAt: localScheduleTime("08:30"), ClosesAt: localScheduleTime("00:00"),
	}
	return localBookingScheduleInput{
		BookingResourceID:   "123e4567-e89b-42d3-a456-426614174000",
		TimeZone:            "UTC",
		SlotDurationMinutes: 30,
		Rules:               rules,
	}
}

func localScheduleTime(value string) *string { return &value }
