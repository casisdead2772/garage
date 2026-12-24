import {
  CATALOG_CATEGORIES,
  PRICE_CATEGORY_LABELS,
  type AutoServicePoint,
  type AutoServicePointCategory,
} from "@/lib/auto-service-points";

/** Shared by the server render and the browser. The URL is the only place where filters are stored. */
export type GeoFilter = { latitude: number; longitude: number; radiusMeters: number };

export type CatalogFilters = {
  q: string;
  /** Make and model of a car from the garage. It changes the order of results and hides nothing. */
  car: string;
  categories: AutoServicePointCategory[];
  tags: string[];
  makes: string[];
  priceCategory: AutoServicePoint["price_category"];
  openNow: boolean;
  hasPhone: boolean;
  hasWebsite: boolean;
  hasAddress: boolean;
  excludeDuplicates: boolean;
  geo: GeoFilter | null;
};

export type FlagFilter = "openNow" | "hasPhone" | "hasWebsite" | "hasAddress" | "excludeDuplicates";

export const EMPTY_FILTERS: CatalogFilters = {
  q: "",
  car: "",
  categories: [],
  tags: [],
  makes: [],
  priceCategory: "",
  openNow: false,
  hasPhone: false,
  hasWebsite: false,
  hasAddress: false,
  excludeDuplicates: false,
  geo: null,
};

export const MAX_QUERY_LENGTH = 200;
const MAX_CAR_LENGTH = 100;
export const DEFAULT_RADIUS_KM = 5;
export const RADIUS_OPTIONS_KM = [1, 3, 5, 10, 25, 50];
const MAX_RADIUS_METERS = 100_000;
const SLUG = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;

const FLAG_PARAMS: Record<FlagFilter, string> = {
  hasPhone: "has_phone",
  hasWebsite: "has_website",
  hasAddress: "has_address",
  excludeDuplicates: "exclude_duplicates",
  openNow: "open_now",
};
const FLAGS = Object.keys(FLAG_PARAMS) as FlagFilter[];

function isCategory(value: string): value is AutoServicePointCategory {
  return (CATALOG_CATEGORIES as string[]).includes(value);
}

export function isPriceCategory(value: string): value is keyof typeof PRICE_CATEGORY_LABELS {
  return Object.keys(PRICE_CATEGORY_LABELS).includes(value);
}

/** Repeated and comma-separated values are both accepted, as in the API. */
function listParam(params: URLSearchParams, name: string): string[] {
  const values = params.getAll(name).flatMap((value) => value.split(",")).map((value) => value.trim());
  return [...new Set(values)].filter(Boolean);
}

function numberParam(params: URLSearchParams, name: string): number {
  const value = params.get(name)?.trim();
  return value ? Number(value) : NaN;
}

/** Null when the coordinates or the radius are outside what the API accepts. */
export function makeGeoFilter(latitude: number, longitude: number, radiusMeters: number): GeoFilter | null {
  const valid = Math.abs(latitude) <= 90 && Math.abs(longitude) <= 180 && radiusMeters > 0 && radiusMeters <= MAX_RADIUS_METERS;
  return valid ? { latitude, longitude, radiusMeters } : null;
}

export function parseFilters(params: URLSearchParams): CatalogFilters {
  const price = params.get("price_category")?.trim() ?? "";
  const flag = (name: FlagFilter) => ["true", "1"].includes(params.get(FLAG_PARAMS[name]) ?? "");
  return {
    q: (params.get("q") ?? "").trim().slice(0, MAX_QUERY_LENGTH).trim(),
    car: (params.get("car_make") ?? "").trim().slice(0, MAX_CAR_LENGTH).trim(),
    categories: listParam(params, "category").filter(isCategory),
    tags: listParam(params, "tag").filter((value) => SLUG.test(value)),
    makes: listParam(params, "make").filter((value) => SLUG.test(value)),
    priceCategory: isPriceCategory(price) ? price : "",
    openNow: flag("openNow"),
    hasPhone: flag("hasPhone"),
    hasWebsite: flag("hasWebsite"),
    hasAddress: flag("hasAddress"),
    excludeDuplicates: flag("excludeDuplicates"),
    geo: makeGeoFilter(numberParam(params, "lat"), numberParam(params, "lng"), numberParam(params, "radius")),
  };
}

/** The same query string serves as the page URL, the API request and the cache key. */
export function serializeFilters(filters: CatalogFilters): string {
  const params = new URLSearchParams();
  if (filters.q) params.set("q", filters.q);
  if (filters.car) params.set("car_make", filters.car);
  for (const category of filters.categories) params.append("category", category);
  for (const tag of filters.tags) params.append("tag", tag);
  for (const make of filters.makes) params.append("make", make);
  if (filters.geo) {
    params.set("lat", String(filters.geo.latitude));
    params.set("lng", String(filters.geo.longitude));
    params.set("radius", String(filters.geo.radiusMeters));
  }
  for (const flag of FLAGS) if (filters[flag]) params.set(FLAG_PARAMS[flag], "true");
  if (filters.priceCategory) params.set("price_category", filters.priceCategory);
  return params.toString();
}

export function toSearchParams(record: Record<string, string | string[] | undefined>): URLSearchParams {
  const params = new URLSearchParams();
  for (const [name, value] of Object.entries(record)) {
    for (const item of Array.isArray(value) ? value : [value]) if (item !== undefined) params.append(name, item);
  }
  return params;
}

export function toggleValue<T>(values: T[], value: T): T[] {
  return values.includes(value) ? values.filter((item) => item !== value) : [...values, value];
}

/** Filters set in the panel. Search text and categories have their own controls. */
export function panelFilterCount(filters: CatalogFilters): number {
  return filters.tags.length + filters.makes.length + (filters.priceCategory ? 1 : 0) + (filters.geo ? 1 : 0)
    + FLAGS.filter((flag) => filters[flag]).length;
}
