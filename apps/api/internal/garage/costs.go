package garage

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// A shorter distance would make one repair look like the usual price of a kilometre.
const minCostDistanceKm = 1000

const (
	fuelCosts  = "fuel"
	otherCosts = "other"
)

type CostSummary struct {
	Currency      string `json:"currency"`
	ThisYearMinor int64  `json:"this_year_minor"`
	// ByMonth has only months with costs, the latest first.
	ByMonth []MonthCost `json:"by_month"`
	// ByType has "fuel", groups of works from the dictionary and "other", the largest first.
	ByType []TypeCost `json:"by_type"`
	// PerKmMinor is nil until the history covers minCostDistanceKm.
	PerKmMinor *float64 `json:"per_km_minor"`
	DistanceKm int      `json:"distance_km"`
	// UnpricedCount is how many records have no price and are missing from the sums.
	UnpricedCount int `json:"unpriced_count"`
}

type MonthCost struct {
	Month            string `json:"month"`
	MaintenanceMinor int64  `json:"maintenance_minor"`
	FuelMinor        int64  `json:"fuel_minor"`
}

type TypeCost struct {
	Type        string `json:"type"`
	AmountMinor int64  `json:"amount_minor"`
}

type costRecord struct {
	date       string
	odometerKm *int
	kind       string
	minor      *int64
}

func summarizeCosts(entries []MaintenanceEntry, fuel []FuelEntry, readings []odometerReading, today time.Time, currency string) CostSummary {
	records := make([]costRecord, 0, len(entries)+len(fuel))
	for _, entry := range entries {
		records = append(records, costRecord{
			date: entry.PerformedOn, odometerKm: entry.OdometerKm, kind: cmp.Or(entry.workGroup, otherCosts), minor: entry.CostMinor,
		})
	}
	for _, entry := range fuel {
		records = append(records, costRecord{date: entry.FueledOn, odometerKm: &entry.OdometerKm, kind: fuelCosts, minor: entry.CostMinor})
	}

	summary := CostSummary{Currency: currency, ByMonth: []MonthCost{}, ByType: []TypeCost{}}
	var start odometerReading
	if len(readings) > 0 {
		start = readings[0]
		summary.DistanceKm = readings[len(readings)-1].km - start.km
	}
	months := map[string]MonthCost{}
	types := map[string]int64{}
	var sinceStart int64
	for _, record := range records {
		if record.minor == nil {
			summary.UnpricedCount++
			continue
		}
		minor := *record.minor
		types[record.kind] += minor
		month := months[record.date[:7]]
		month.Month = record.date[:7]
		if record.kind == fuelCosts {
			month.FuelMinor += minor
		} else {
			month.MaintenanceMinor += minor
		}
		months[month.Month] = month
		if strings.HasPrefix(record.date, today.Format("2006-")) {
			summary.ThisYearMinor += minor
		}
		// What was paid at the starting mileage belongs to the kilometres before it.
		if record.odometerKm != nil && *record.odometerKm > start.km || record.odometerKm == nil && record.date > start.on.Format(time.DateOnly) {
			sinceStart += minor
		}
	}
	for _, month := range months {
		summary.ByMonth = append(summary.ByMonth, month)
	}
	slices.SortFunc(summary.ByMonth, func(a, b MonthCost) int { return strings.Compare(b.Month, a.Month) })
	for kind, amount := range types {
		summary.ByType = append(summary.ByType, TypeCost{Type: kind, AmountMinor: amount})
	}
	slices.SortFunc(summary.ByType, func(a, b TypeCost) int {
		return cmp.Or(cmp.Compare(b.AmountMinor, a.AmountMinor), strings.Compare(a.Type, b.Type))
	})
	if summary.DistanceKm >= minCostDistanceKm {
		perKm := float64(sinceStart) / float64(summary.DistanceKm)
		summary.PerKmMinor = &perKm
	}
	return summary
}
