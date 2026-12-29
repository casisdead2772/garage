import type { AutoServicePointCategory } from "@/lib/auto-service-points";
import { toggleValue, type CatalogFilters } from "./filters";
import type { Interpretation, SearchPart } from "./search-types";

/**
 * What to do with the car can be said in three ways: in the text, by a category and by a work. They
 * narrow each other, and "oil change" with "inspection" finds nobody. So the last choice replaces
 * the earlier ones, while the make, the place, the time and the price stay.
 */
type Patch = Partial<CatalogFilters>;

/** A make fits every kind of service: the API knows that a car wash takes any car. */
const KEPT_IN_TEXT: SearchPart["type"][] = ["make", "area", "address", "near", "hours", "today", "cheap"];

/** The text without the works and the names. Text that is not understood yet is dropped. */
function withoutSubject(understood: Interpretation | null): string {
  return (understood?.parts ?? []).filter((part) => KEPT_IN_TEXT.includes(part.type)).map((part) => part.text).join(" ");
}

/** A new text starts the choice over. The same text sent again changes nothing. */
export function chooseText(filters: CatalogFilters, q: string): Patch {
  return q && q !== filters.q ? { q, categories: [], tags: [], makes: [] } : { q };
}

export function toggleCategory(filters: CatalogFilters, category: AutoServicePointCategory, understood: Interpretation | null): Patch {
  const categories = toggleValue(filters.categories, category);
  return categories.includes(category) ? { categories, tags: [], q: withoutSubject(understood) } : { categories };
}

/** Several works widen the search, so they replace only the text and the category. */
export function toggleWork(filters: CatalogFilters, slug: string, understood: Interpretation | null): Patch {
  const tags = toggleValue(filters.tags, slug);
  if (!tags.includes(slug)) return { tags };
  return { tags, categories: [], q: withoutSubject(understood) };
}

export function toggleMake(filters: CatalogFilters, slug: string, understood: Interpretation | null): Patch {
  const makes = toggleValue(filters.makes, slug);
  if (!makes.includes(slug)) return { makes };
  const named = understood?.parts.find((part) => part.type === "make");
  return named ? { makes, q: named.query_without } : { makes };
}
