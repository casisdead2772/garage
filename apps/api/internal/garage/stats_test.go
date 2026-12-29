package garage

import (
	"testing"
	"time"
)

func testDay(value string) time.Time {
	day, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}
	return day
}

func TestFuelStats(t *testing.T) {
	full := func(km int, liters float64) FuelEntry {
		return FuelEntry{OdometerKm: km, Liters: liters, FullTank: true}
	}
	part := func(km int, liters float64) FuelEntry { return FuelEntry{OdometerKm: km, Liters: liters} }
	missed := func(entry FuelEntry) FuelEntry { entry.MissedPrevious = true; return entry }
	for _, test := range []struct {
		name    string
		entries []FuelEntry
		average string
		tracked int
	}{
		{"one tank", []FuelEntry{full(1000, 50)}, "-", 0},
		{"two full tanks", []FuelEntry{full(1000, 50), full(1500, 40)}, "8", 500},
		{"a part between them", []FuelEntry{full(1000, 50), part(1200, 10), full(1500, 30)}, "8", 500},
		{"fuel before the first full tank", []FuelEntry{part(900, 99), full(1000, 50), full(1500, 40)}, "8", 500},
		{"missed before a full tank", []FuelEntry{full(1000, 50), missed(full(2000, 40)), full(2500, 40)}, "8", 500},
		{"missed before a part", []FuelEntry{full(1000, 50), missed(part(1800, 10)), full(2000, 30), full(2500, 40)}, "8", 500},
		{"mileage went down", []FuelEntry{full(1000, 50), full(900, 40)}, "-", 0},
	} {
		_, stats := calculateFuelStats(test.entries, "PLN")
		if text(stats.AverageConsumptionL100km) != test.average || stats.TrackedDistanceKm != test.tracked {
			t.Errorf("%s: %s over %d km", test.name, text(stats.AverageConsumptionL100km), stats.TrackedDistanceKm)
		}
	}
	entries, _ := calculateFuelStats([]FuelEntry{full(1000, 50), full(1500, 40), full(2000, 40), full(3000, 40)}, "PLN")
	if !entries[0].PossibleMissedRefuel || entries[1].PossibleMissedRefuel {
		t.Errorf("a suspiciously low consumption is not marked: %+v", entries)
	}
}

func TestEstimateOdometer(t *testing.T) {
	today := testDay("2026-12-24")
	reading := func(day string, km int) odometerReading { return odometerReading{on: testDay(day), km: km} }
	for _, test := range []struct {
		name     string
		readings []odometerReading
		current  int
		want     int
	}{
		{"average continues", []odometerReading{reading("2026-10-15", 10000), reading("2026-12-04", 12000)}, 12000, 12800},
		{"one reading", []odometerReading{reading("2026-12-04", 12000)}, 12000, 0},
		{"short history", []odometerReading{reading("2026-12-01", 10000), reading("2026-12-04", 12000)}, 12000, 0},
		{"updated today", []odometerReading{reading("2026-10-15", 10000), reading("2026-12-24", 12000)}, 12000, 0},
		{"the car stands still", []odometerReading{reading("2026-10-15", 12000), reading("2026-12-04", 12000)}, 12000, 0},
		{"mileage without a date", []odometerReading{reading("2026-10-15", 10000), reading("2026-12-04", 12000)}, 15000, 0},
		{"a mistake in the past", []odometerReading{reading("2026-10-15", 10000), reading("2026-11-01", 99000), reading("2026-12-04", 12000)}, 12000, 12800},
		{"only the last year counts", []odometerReading{reading("2010-01-01", 0), reading("2026-10-15", 10000), reading("2026-12-04", 12000)}, 12000, 12800},
	} {
		got := 0
		if estimate := estimateOdometer(believableReadings(test.readings, today), &test.current, today); estimate != nil {
			got = estimate.OdometerKm
		}
		if got != test.want {
			t.Errorf("%s: %d, want %d", test.name, got, test.want)
		}
	}
}

func TestSummarizeCosts(t *testing.T) {
	minor := func(value int64) *int64 { return &value }
	km := func(value int) *int { return &value }
	entries := []MaintenanceEntry{
		{PerformedOn: "2025-12-31", OdometerKm: km(10000), CostMinor: minor(500000), workGroup: "engine"},
		{PerformedOn: "2026-01-05", OdometerKm: km(11000), CostMinor: minor(10000), workGroup: "maintenance"},
		{PerformedOn: "2026-01-06", CostMinor: minor(5000)},
		{PerformedOn: "2026-02-01", OdometerKm: km(12000)},
	}
	fuel := []FuelEntry{{FueledOn: "2026-01-07", OdometerKm: 11500, CostMinor: minor(25000)}}
	readings := []odometerReading{{on: testDay("2025-12-31"), km: 10000}, {on: testDay("2026-02-01"), km: 12000}}
	got := summarizeCosts(entries, fuel, readings, testDay("2026-12-24"), "PLN")
	if got.ThisYearMinor != 40000 || got.UnpricedCount != 1 || got.DistanceKm != 2000 || text(got.PerKmMinor) != "20" {
		t.Errorf("summary: %+v, per km %s", got, text(got.PerKmMinor))
	}
	if len(got.ByMonth) != 2 || got.ByMonth[0] != (MonthCost{Month: "2026-01", MaintenanceMinor: 15000, FuelMinor: 25000}) {
		t.Errorf("months: %+v", got.ByMonth)
	}
	if len(got.ByType) != 4 || got.ByType[0].Type != "engine" || got.ByType[1].Type != "fuel" || got.ByType[3] != (TypeCost{Type: "other", AmountMinor: 5000}) {
		t.Errorf("types: %+v", got.ByType)
	}
	if short := summarizeCosts(entries, fuel, readings[:1], testDay("2026-12-24"), "PLN"); short.PerKmMinor != nil {
		t.Error("a price per km without a distance")
	}
}
