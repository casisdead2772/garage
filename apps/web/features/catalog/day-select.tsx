"use client";

import { Select } from "@/components/ui/select";
import { appConfig } from "@/config/app";
import { zonedDateKey } from "@/lib/booking-time";
import type { CatalogFilters, SortOrder } from "./filters";
import type { UpdateFilters } from "./use-catalog-filters";

/** As far ahead as clients can book. */
const DAYS = 14;
const DAY_MS = 24 * 60 * 60_000;
const NAMED: Record<string, string> = { today: "сегодня", tomorrow: "завтра" };

export function dayName(day: string): string {
  return NAMED[day] ?? new Intl.DateTimeFormat(appConfig.regional.locale, { weekday: "short", day: "numeric", month: "long", timeZone: "UTC" }).format(new Date(`${day}T12:00:00Z`));
}

/** "Когда удобно": hides the services without free time on the chosen day. */
export function DaySelect({ filters, update, renderedAt }: { filters: CatalogFilters; update: UpdateFilters; renderedAt: number }) {
  const dates = Array.from({ length: DAYS - 2 }, (_, index) => zonedDateKey(new Date(renderedAt + (index + 2) * DAY_MS).toISOString(), appConfig.regional.timeZone));
  // A date from an old link stays visible, so that it can be changed.
  const days = ["today", "tomorrow", ...(filters.freeOn && !NAMED[filters.freeOn] && !dates.includes(filters.freeOn) ? [filters.freeOn] : []), ...dates];
  return (
    <Select
      aria-label="Когда удобно"
      className="min-h-11 w-auto border-edge py-2 text-sm font-semibold"
      value={filters.freeOn}
      options={[{ value: "", label: "Любой день" }, ...days.map((day) => ({ value: day, label: `Запись: ${dayName(day)}` }))]}
      onValueChange={(freeOn) => update({ freeOn })}
    />
  );
}

export function SortSelect({ filters, update, onNeedPlace }: { filters: CatalogFilters; update: UpdateFilters; onNeedPlace: () => void }) {
  return (
    <Select
      aria-label="Порядок"
      className="min-h-11 w-auto border-edge py-2 text-sm font-semibold"
      value={filters.sort}
      options={[{ value: "", label: "Сначала подходящие" }, { value: "distance", label: "Сначала ближе" }, { value: "soon", label: "Раньше примут" }]}
      onValueChange={(value) => {
        // The place is asked first; the answer turns the order on.
        if (value === "distance" && !filters.geo) onNeedPlace();
        else update({ sort: value as SortOrder });
      }}
    />
  );
}
