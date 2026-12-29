import type { AutoServicePointCategory, AutoServicePointListItem, AutoServicePointListResponse } from "@/lib/auto-service-points";
import type { ServicePrice } from "@/lib/service-offers";

export type HoursCondition = "now" | "today" | "tomorrow" | "saturday" | "sunday" | "weekend" | "night" | "always";

/** One condition the API recognised in the search text. */
export type SearchPart = {
  type: "work" | "make" | "area" | "address" | "category" | "text" | "phone" | "hours" | "today" | "cheap" | "near";
  value?: string;
  label: string;
  text: string;
  slugs?: string[];
  /** Several meanings of one word, each with the text that chooses it. */
  options?: { slug: string; label: string; query: string }[];
  /** The search text without this condition. */
  query_without: string;
  /** Set when the work was guessed from a symptom; completes "Похоже на ...". */
  likely_cause?: string;
};

export type Interpretation = {
  parts: SearchPart[];
  corrected?: string;
  ignored?: string[];
  needs_location?: boolean;
  /** Nobody has free time today, so the services open today are shown. */
  open_today?: boolean;
};

export type MatchedOffer = Pick<ServicePrice, "price_kind" | "price_minor" | "price_to_minor" | "currency"> & {
  id: string;
  name: string;
  duration_minutes: number;
};

export type LimitingParameter =
  | "open_now" | "radius" | "price_category" | "category" | "make" | "tag"
  | "has_website" | "has_phone" | "has_address" | "exclude_duplicates";

export type CatalogItem = AutoServicePointListItem & { matched_offers: MatchedOffer[]; day_booking?: boolean };

export type CatalogPage = Omit<AutoServicePointListResponse, "items"> & {
  items: CatalogItem[];
  interpretation: Interpretation | null;
  /** The condition dropped because nothing matched all of them. */
  relaxed: SearchPart | null;
  /** The filter that alone hides every result. */
  limiting: { parameter: LimitingParameter; total: number } | null;
  car_make: { slug: string; name_ru: string } | null;
};

export type Suggestions = {
  works: { slug: string; label: string; query: string }[];
  makes: { slug: string; label: string; query: string }[];
  services: { id: string; name: string; address: string; category: AutoServicePointCategory }[];
  addresses: { kind: "area" | "street"; label: string; query: string }[];
};

export type PopularWork = { slug: string; name_ru: string };
