import type { GarageVehicleDetail } from "@/lib/garage";

export type CostSummary = {
  total: number;
  maintenance: number;
  fuel: number;
  /** Average price of a litre across priced refuels, in minor units. */
  literPrice: number | null;
  /** Average consumption at the average litre price, in minor units per 100 km. */
  fuelPer100Km: number | null;
};

export function summarizeCosts(vehicle: GarageVehicleDetail): CostSummary {
  const pricedFuel = vehicle.fuel_entries.filter((entry) => entry.cost_minor !== null);
  const pricedLiters = pricedFuel.reduce((sum, entry) => sum + entry.liters, 0);
  const literPrice = pricedLiters > 0 ? pricedFuel.reduce((sum, entry) => sum + (entry.cost_minor ?? 0), 0) / pricedLiters : null;
  const consumption = vehicle.fuel_stats.average_consumption_l_100km;

  return {
    // The API total covers maintenance and fuel together.
    total: vehicle.total_cost_minor,
    maintenance: vehicle.total_cost_minor - vehicle.fuel_stats.total_cost_minor,
    fuel: vehicle.fuel_stats.total_cost_minor,
    literPrice,
    fuelPer100Km: literPrice === null || consumption === null ? null : literPrice * consumption,
  };
}
