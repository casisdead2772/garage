"use client";

import type { UseQueryResult } from "@tanstack/react-query";
import { ToggleChip } from "@/components/ui/toggle-chip";
import { PRICE_CATEGORY_LABELS, type TagListResponse } from "@/lib/auto-service-points";
import { FilterOptions } from "./filter-options";
import { toggleMake, toggleWork } from "./choices";
import { isPriceCategory, type CatalogFilters, type FlagFilter } from "./filters";
import { GeoFields } from "./geo-fields";
import type { Interpretation } from "./search-types";
import type { UpdateFilters } from "./use-catalog-filters";
import type { Geolocation } from "./use-geolocation";

export const FLAG_LABELS: Record<FlagFilter, string> = {
  openNow: "Открыто сейчас",
  bookable: "Онлайн-запись",
  hasPhone: "Есть телефон",
};
const FLAGS = Object.keys(FLAG_LABELS) as FlagFilter[];

const WORK_GROUPS = [
  { title: "Базовые работы", matches: (tag: { level?: string | null }) => tag.level === "basic" },
  { title: "Профильные работы", matches: (tag: { level?: string | null }) => tag.level === "specialized" },
  { title: "Другие работы", matches: (tag: { level?: string | null }) => !tag.level },
];
const SINGLE_GROUP = [{ title: null, matches: () => true }];

/** Every change applies at once; the sheet footer shows how many services match. */
export function FilterPanel({ filters, understood, update, geolocation, works, makes }: {
  filters: CatalogFilters;
  /** How the current text was understood. Null while it is not known. */
  understood: Interpretation | null;
  update: UpdateFilters;
  geolocation: Geolocation;
  works: UseQueryResult<TagListResponse>;
  makes: UseQueryResult<TagListResponse>;
}) {
  return (
    <div className="grid gap-8">
      <GeoFields
        geo={filters.geo}
        geolocation={geolocation}
        onChange={(geo) => update({ geo })}
      />

      <fieldset className="min-w-0">
        <legend className="text-base font-bold text-ink">Цены</legend>
        <div className="mt-3 flex flex-wrap gap-2">
          {Object.entries(PRICE_CATEGORY_LABELS).map(([value, label]) => {
            const pressed = filters.priceCategory === value;
            return (
              <ToggleChip key={value} className="min-h-11" pressed={pressed} onClick={() => update({ priceCategory: !pressed && isPriceCategory(value) ? value : "" })}>
                {label}
              </ToggleChip>
            );
          })}
        </div>
      </fieldset>

      <fieldset className="min-w-0">
        <legend className="text-base font-bold text-ink">О сервисе</legend>
        <div className="mt-2 grid">
          {FLAGS.map((flag) => (
            <label className="flex min-h-11 cursor-pointer items-center gap-3 text-sm text-ink" key={flag}>
              <input type="checkbox" checked={filters[flag]} onChange={(event) => update({ [flag]: event.target.checked })} />
              {FLAG_LABELS[flag]}
            </label>
          ))}
        </div>
      </fieldset>

      <FilterOptions
        title="Марка машины"
        hint="Подойдёт сервис, который берёт хотя бы одну из выбранных марок."
        searchLabel="Найти марку"
        dictionary={makes}
        groups={SINGLE_GROUP}
        selected={filters.makes}
        onToggle={(slug) => update(toggleMake(filters, slug, understood))}
      />
      <FilterOptions
        title="Виды работ"
        hint="Подойдёт сервис, который делает хотя бы одну из выбранных работ."
        searchLabel="Найти работу"
        dictionary={works}
        groups={WORK_GROUPS}
        selected={filters.tags}
        onToggle={(slug) => update(toggleWork(filters, slug, understood))}
      />
    </div>
  );
}
