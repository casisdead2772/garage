import { carName } from "@/features/catalog/car-select";
import { EMPTY_FILTERS, MAX_QUERY_LENGTH, serializeFilters } from "@/features/catalog/filters";
import type { GarageVehicle } from "@/lib/garage";

/** Search for a work and a car. The only place in the garage that knows the parameters of the search page. */
export function bookingHref(vehicle: GarageVehicle, work: string): string {
  return `/?${serializeFilters({ ...EMPTY_FILTERS, q: work.trim().slice(0, MAX_QUERY_LENGTH), car: carName(vehicle) })}`;
}
