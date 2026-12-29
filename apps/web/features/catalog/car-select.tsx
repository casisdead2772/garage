"use client";

import { useQuery } from "@tanstack/react-query";
import { Select } from "@/components/ui/select";
import { apiRequest } from "@/lib/api-client";
import type { GarageVehicle, GarageVehicleList } from "@/lib/garage";

/** What the search needs to know about a car; the plate never gets into the address bar. */
export function carName(vehicle: GarageVehicle): string {
  return `${vehicle.make} ${vehicle.model}`.trim().slice(0, 100).trim();
}

/** Shares the cache with the garage. A failure only hides the choice of a car. */
export function useGarageCars(loggedIn: boolean): GarageVehicle[] {
  const { data } = useQuery({
    queryKey: ["garage", "vehicles"],
    queryFn: ({ signal }) => apiRequest<GarageVehicleList>("/api/garage/vehicles", { signal }),
    enabled: loggedIn,
  });
  return data?.items ?? [];
}

/** Raises services that work with the chosen car. Others stay in the list. */
export function CarSelect({ cars, value, onChange }: { cars: GarageVehicle[]; value: string; onChange: (value: string) => void }) {
  const names = [...new Set(cars.map(carName))].filter(Boolean);
  if (names.length === 0) return null;
  return (
    <Select
      className="min-h-11 w-auto max-w-56 py-2"
      aria-label="Сначала сервисы для моей машины"
      value={value}
      placeholder={value || undefined}
      options={[{ value: "", label: "Любая машина" }, ...names.map((name) => ({ value: name, label: name }))]}
      onValueChange={onChange}
    />
  );
}
