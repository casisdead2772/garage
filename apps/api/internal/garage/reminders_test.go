package garage

import (
	"testing"
	"time"
)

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

func TestCalculateDueWithoutMaintenanceEntry(t *testing.T) {
	dueDate := time.Now().Add(30 * 24 * time.Hour).Format("2006-01-02")
	item := MaintenanceReminder{
		Title:             "Осмотр",
		NextDueDate:       &dueDate,
		NextDueOdometerKm: reminderTestInt(260000),
		IsActive:          true,
	}
	calculateDue(&item, nil, reminderTestInt(250000), time.UTC)
	if item.LastPerformedOn != nil {
		t.Fatal("standalone reminder acquired a maintenance date")
	}
	if item.RemainingKm == nil || *item.RemainingKm != 10000 {
		t.Fatalf("unexpected remaining distance: %v", item.RemainingKm)
	}
	if item.IsOverdue {
		t.Fatal("future standalone reminder is overdue")
	}
}

func TestCalculateDueWithoutCurrentOdometer(t *testing.T) {
	item := MaintenanceReminder{NextDueOdometerKm: reminderTestInt(260000), IsActive: true}
	calculateDue(&item, nil, nil, time.UTC)
	if item.RemainingKm != nil || item.IsOverdue {
		t.Fatalf("unknown current odometer produced distance status: %#v", item)
	}
}

func TestCalculateDuePrefersLatestLinkedMaintenance(t *testing.T) {
	manualDate := "2027-01-01"
	manualOdometer := 999999
	lastPerformedOn := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	lastOdometer := 250000
	item := MaintenanceReminder{
		RepeatEveryKm:     reminderTestInt(10000),
		RepeatEveryMonths: reminderTestInt(12),
		NextDueDate:       &manualDate,
		NextDueOdometerKm: &manualOdometer,
		LastOdometerKm:    &lastOdometer,
		IsActive:          true,
	}
	calculateDue(&item, &lastPerformedOn, reminderTestInt(251000), time.UTC)
	if item.NextDueDate == nil || *item.NextDueDate != "2027-12-01" {
		t.Fatalf("unexpected recurring due date: %v", item.NextDueDate)
	}
	if item.NextDueOdometerKm == nil || *item.NextDueOdometerKm != 260000 || item.RemainingKm == nil || *item.RemainingKm != 9000 {
		t.Fatalf("unexpected recurring odometer: %#v", item)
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
