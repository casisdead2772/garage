"use client";

import { X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { appConfig } from "@/config/app";
import { CATEGORY_LABELS, PRICE_CATEGORY_LABELS, type ServiceTag } from "@/lib/auto-service-points";
import { FLAG_LABELS } from "./filter-panel";
import { dayName } from "./day-select";
import { toggleValue, type CatalogFilters, type FlagFilter } from "./filters";
import { partLabel } from "./search-notes";
import type { Interpretation } from "./search-types";
import type { UpdateFilters } from "./use-catalog-filters";

type ActiveFilter = { key: string; label: string; patch: Partial<CatalogFilters> };

function activeFilters(filters: CatalogFilters, works: ServiceTag[], makes: ServiceTag[], understood: Interpretation | null): ActiveFilter[] {
  const nameOf = (tags: ServiceTag[], slug: string) => tags.find((tag) => tag.slug === slug)?.name_ru ?? slug;
  const result: ActiveFilter[] = [];
  if (filters.q && understood && understood.parts.length > 0) {
    for (const part of understood.parts) {
      result.push({ key: `q-${part.type}-${part.text}`, label: part.type === "text" ? part.label : partLabel(part), patch: { q: part.query_without } });
    }
  } else if (filters.q) {
    result.push({ key: "q", label: filters.q, patch: { q: "" } });
  }
  if (filters.car) result.push({ key: "car", label: `Сначала для ${filters.car}`, patch: { car: "" } });
  for (const category of filters.categories) {
    result.push({ key: category, label: CATEGORY_LABELS[category], patch: { categories: toggleValue(filters.categories, category) } });
  }
  if (filters.geo) {
    const radius = (filters.geo.radiusMeters / 1000).toLocaleString(appConfig.regional.locale);
    result.push({ key: "geo", label: `До ${radius} км от точки`, patch: { geo: null } });
  }
  if (filters.area) result.push({ key: "area", label: "Видимая часть карты", patch: { area: null } });
  if (filters.freeOn) result.push({ key: "day", label: `Есть запись: ${dayName(filters.freeOn)}`, patch: { freeOn: "" } });
  for (const slug of filters.makes) {
    result.push({ key: `make-${slug}`, label: nameOf(makes, slug), patch: { makes: toggleValue(filters.makes, slug) } });
  }
  for (const slug of filters.tags) {
    result.push({ key: `tag-${slug}`, label: nameOf(works, slug), patch: { tags: toggleValue(filters.tags, slug) } });
  }
  if (filters.priceCategory) {
    result.push({ key: "price", label: `Цены: ${PRICE_CATEGORY_LABELS[filters.priceCategory].toLocaleLowerCase()}`, patch: { priceCategory: "" } });
  }
  for (const flag of Object.keys(FLAG_LABELS) as FlagFilter[]) {
    if (filters[flag]) result.push({ key: flag, label: FLAG_LABELS[flag], patch: { [flag]: false } });
  }
  return result;
}

export function ActiveFilters({ filters, works, makes, understood, update, reset }: {
  filters: CatalogFilters;
  works: ServiceTag[];
  makes: ServiceTag[];
  /** How the current text was understood. Null while it is not known. */
  understood: Interpretation | null;
  update: UpdateFilters;
  reset: () => void;
}) {
  const active = activeFilters(filters, works, makes, understood);
  if (active.length === 0) return null;
  return (
    <div className="mt-3 flex flex-wrap items-center gap-2">
      <ul className="contents" aria-label="Условия поиска">
        {active.map(({ key, label, patch }) => (
          <li className="max-w-full" key={key}>
            <button
              type="button"
              className="inline-flex min-h-11 max-w-full items-center gap-1.5 rounded-full bg-brand-soft pl-4 pr-3 text-sm font-medium text-brand-dark transition hover:bg-brand/15 sm:min-h-9"
              aria-label={`Убрать условие ${label}`}
              onClick={() => update(patch)}
            >
              <span className="truncate">{label}</span>
              <X className="size-4 shrink-0" aria-hidden="true" />
            </button>
          </li>
        ))}
      </ul>
      <Button variant="ghost" size="sm" className="min-h-11 sm:min-h-9 sm:py-1" onClick={reset}>Сбросить всё</Button>
    </div>
  );
}
