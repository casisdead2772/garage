package garage

import "math"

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
	stats.TotalLiters = math.Round(stats.TotalLiters*1000) / 1000
	if stats.TrackedDistanceKm > 0 {
		average := math.Round(consumptionLiters/float64(stats.TrackedDistanceKm)*1000) / 10
		stats.AverageConsumptionL100km = &average
	}
	for left, right := 0, len(entries)-1; left < right; left, right = left+1, right-1 {
		entries[left], entries[right] = entries[right], entries[left]
	}
	return entries, stats
}
