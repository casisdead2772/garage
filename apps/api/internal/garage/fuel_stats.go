package garage

import (
	"math"
	"slices"
)

const (
	// Fewer intervals do not show what is usual for the car.
	minUsualIntervals = 3
	suspiciousShare   = 0.6
)

// calculateFuelStats takes entries from the oldest and returns them from the
// newest. Consumption is known only between two full tanks with nothing missed
// between them; an interval with a missed refuelling is left out, not guessed.
func calculateFuelStats(entries []FuelEntry, currency string) ([]FuelEntry, FuelStats) {
	stats := FuelStats{Currency: currency}
	var previousFullOdometer int
	var hasPreviousFull bool
	var pendingLiters float64
	var consumptionLiters float64
	for i := range entries {
		entry := &entries[i]
		stats.TotalLiters += entry.Liters
		if entry.CostMinor != nil {
			stats.TotalCostMinor += *entry.CostMinor
		}
		if entry.MissedPrevious {
			hasPreviousFull = false
		}
		pendingLiters += entry.Liters
		if entry.FullTank {
			if hasPreviousFull && entry.OdometerKm > previousFullOdometer {
				distance := entry.OdometerKm - previousFullOdometer
				consumption := math.Round(pendingLiters/float64(distance)*1000) / 10
				entry.DistanceFromPreviousFullKm = &distance
				entry.ConsumptionL100km = &consumption
				stats.TrackedDistanceKm += distance
				consumptionLiters += pendingLiters
				latest := consumption
				stats.LatestConsumptionL100km = &latest
			}
			previousFullOdometer = entry.OdometerKm
			hasPreviousFull = true
			pendingLiters = 0
		}
	}
	markPossibleMissedRefuels(entries)
	stats.TotalLiters = math.Round(stats.TotalLiters*1000) / 1000
	if stats.TrackedDistanceKm > 0 {
		average := math.Round(consumptionLiters/float64(stats.TrackedDistanceKm)*1000) / 10
		stats.AverageConsumptionL100km = &average
	}
	slices.Reverse(entries)
	return entries, stats
}

// markPossibleMissedRefuels only asks the driver to check: the value stays in the average.
func markPossibleMissedRefuels(entries []FuelEntry) {
	var known []float64
	for _, entry := range entries {
		if entry.ConsumptionL100km != nil {
			known = append(known, *entry.ConsumptionL100km)
		}
	}
	if len(known) < minUsualIntervals {
		return
	}
	slices.Sort(known)
	usual := known[len(known)/2]
	for i := range entries {
		if value := entries[i].ConsumptionL100km; value != nil && *value < usual*suspiciousShare {
			entries[i].PossibleMissedRefuel = true
		}
	}
}
