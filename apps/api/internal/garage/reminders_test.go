package garage

import "testing"

func TestReminderInputAcceptsStandaloneDueAndLegacyRecurrence(t *testing.T) {
	dueDate := "2027-02-01"
	for _, input := range []maintenanceReminderInput{
		{Title: "  Осмотр  ", NextDueDate: &dueDate, IsActive: true},
		{Title: "Масло", RepeatEveryKm: reminderTestInt(10000), IsActive: true},
	} {
		if err := input.validate(); err != nil {
			t.Fatalf("valid reminder rejected: %v", err)
		}
	}
	if dueDate != "2027-02-01" {
		t.Fatal("validation mutated due date")
	}
}

func TestReminderInputRejectsMissingScheduleAndInvalidDue(t *testing.T) {
	for _, input := range []maintenanceReminderInput{
		{Title: "Осмотр", IsActive: true},
		{Title: "Осмотр", NextDueDate: reminderTestString("01.02.2027"), IsActive: true},
		{Title: "Осмотр", NextDueOdometerKm: reminderTestInt(-1), IsActive: true},
	} {
		if err := input.validate(); err == nil {
			t.Fatalf("invalid reminder accepted: %#v", input)
		}
	}
}

func TestDueStatus(t *testing.T) {
	const today = "2026-12-24"
	for _, test := range []struct {
		name        string
		date        *string
		km, current *int
		paused      bool
		remaining   *int
		overdue     bool
	}{
		{name: "both ahead", date: reminderTestString("2027-01-01"), km: reminderTestInt(260000), current: reminderTestInt(250000), remaining: reminderTestInt(10000)},
		{name: "the date comes first", date: reminderTestString("2026-12-23"), km: reminderTestInt(260000), current: reminderTestInt(250000), remaining: reminderTestInt(10000), overdue: true},
		{name: "the mileage comes first", date: reminderTestString("2027-01-01"), km: reminderTestInt(249999), current: reminderTestInt(250000), remaining: reminderTestInt(-1), overdue: true},
		{name: "due today is not overdue", date: reminderTestString(today)},
		{name: "unknown current mileage", km: reminderTestInt(260000)},
		{name: "paused", date: reminderTestString("2026-01-01"), paused: true},
	} {
		item := MaintenanceReminder{NextDueDate: test.date, NextDueOdometerKm: test.km, IsActive: !test.paused}
		setDueStatus(&item, test.current, today)
		if !equal(item.RemainingKm, test.remaining) || item.IsOverdue != test.overdue {
			t.Errorf("%s: remaining %v, overdue %t", test.name, item.RemainingKm, item.IsOverdue)
		}
	}
}

func TestVehicleInputAllowsUnknownOdometer(t *testing.T) {
	input := vehicleInput{Make: "Volkswagen", Model: "Passat"}
	if err := input.validate(); err != nil {
		t.Fatalf("vehicle without odometer rejected: %v", err)
	}
}

func reminderTestInt(value int) *int {
	return &value
}

func reminderTestString(value string) *string {
	return &value
}
