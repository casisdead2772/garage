import { appConfig } from "@/config/app";
import type { ServiceOffer, WorkLevel } from "@/lib/service-offers";

export const CATEGORY_LABELS = {
  car_repair: "СТО",
  car_wash: "Автомойка",
  tyres: "Шиномонтаж",
  vehicle_inspection: "Техосмотр",
  car_detailing: "Детейлинг",
} as const;

export const PRICE_CATEGORY_LABELS = {
  economy: "Эконом",
  medium: "Средний",
  premium: "Премиум",
} as const;

export type AutoServicePointCategory = keyof typeof CATEGORY_LABELS;

export type OpeningHoursWeekday = 0 | 1 | 2 | 3 | 4 | 5 | 6;

export type OpeningHoursRule = {
  weekday: OpeningHoursWeekday;
  is_closed: boolean;
  opens_at: string | null;
  closes_at: string | null;
};

export type ServiceTag = {
  kind: "specialization" | "vehicle_make" | "feature" | "amenity";
  slug: string;
  name_ru: string;
  level?: WorkLevel | null;
};

export type TagListResponse = {
  items: ServiceTag[];
};

export type SpecializationTagListResponse = TagListResponse;
export type VehicleMakeListResponse = TagListResponse;

export type AutoServicePoint = {
  id: string;
  name: string;
  name_ru: string;
  category: AutoServicePointCategory;
  phone: string;
  address: string;
  city: string;
  latitude: number;
  longitude: number;
  website: string;
  opening_hours: string;
  opening_hours_rules: OpeningHoursRule[];
  description: string;
  brand: string;
  image_url: string;
  time_zone: string;
  price_category: "" | keyof typeof PRICE_CATEGORY_LABELS;
  /** The setting of the service. Buttons follow online_booking. */
  booking_mode: "none" | "slots" | "request" | "both";
  /** What the API accepts now: free times, requests, both or only a call. */
  online_booking: "none" | "slots" | "request" | "both";
  /** The car can be left for a day without choosing an hour. Independent of online_booking. */
  day_booking: boolean;
  claim_status: "unclaimed" | "pending" | "claimed";
  verification_status: "unverified" | "verified" | "rejected";
  quality_flags: string[];
  tags: ServiceTag[];
  services?: ServiceOffer[];
  source_url: string;
  source_attribution: string;
  updated_at: string;
};

export type AutoServicePointListItem = AutoServicePoint & {
  distance_meters: number | null;
};

export type AutoServicePointListResponse = {
  items: AutoServicePointListItem[];
  total: number;
  next_cursor: string | null;
};

export const CATALOG_CATEGORIES: AutoServicePointCategory[] = [
  "car_repair",
  "car_wash",
  "tyres",
  "vehicle_inspection",
  "car_detailing",
];

export function formatPriceCategory(category: keyof typeof PRICE_CATEGORY_LABELS): string {
  return `Ценовой сегмент: ${PRICE_CATEGORY_LABELS[category].toLocaleLowerCase(appConfig.regional.locale)}`;
}

export function formatDistance(distanceMeters: number | null | undefined): string | null {
  if (distanceMeters == null || !Number.isFinite(distanceMeters) || distanceMeters < 0) return null;
  if (distanceMeters < 1000) return `${Math.round(distanceMeters)} м`;
  return `${new Intl.NumberFormat(appConfig.regional.locale, {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1,
  }).format(distanceMeters / 1000)} км`;
}

type BookingOptions = Pick<AutoServicePoint, "online_booking" | "day_booking">;

/** Clients can book or at least ask for a time on the site. */
export function isBookable({ online_booking: mode, day_booking: byDay }: BookingOptions): boolean {
  return byDay || mode !== "none";
}

export function onlineBookingLabel({ online_booking: mode, day_booking: byDay }: BookingOptions): string {
  const byTime = mode === "slots" || mode === "both";
  if (byDay) return byTime ? "Можно выбрать день или время" : "Можно выбрать день";
  if (byTime) return "Можно выбрать время";
  if (mode === "request") return "Нужно согласовать время";
  return "Онлайн-запись недоступна";
}

/** A service that only takes requests confirms the time itself, so the button does not promise a visit. */
export function bookingActionLabel({ online_booking: mode, day_booking: byDay }: BookingOptions): string {
  return mode === "request" && !byDay ? "Оставить заявку" : "Записаться";
}

export function phoneHref(phone: string): string {
  return `tel:${phone.replace(/[^+\d]/g, "")}`;
}

export function displayName(point: AutoServicePoint): string {
  return point.name_ru || point.name;
}

export function formatAddress(address: string, city = ""): string {
  let value = (address || city).trim().replace(/\s+/g, " ");
  if (!value) return "";

  value = value
    .replace(/^(?=,|$)/, "")
    .replace(/(^|,\s*)(?:вуліца|улица)\s+/g, "$1ул. ")
    .replace(/(^|,\s*)(?:завулак|переулок)\s+/g, "$1пер. ")
    .replace(/(^|,\s*)(?:праспект|проспект)\s+/g, "$1пр. ")
    .replace(/(^|,\s*)(?:плошча|площадь)\s+/g, "$1пл. ")
    .replace(/,(?=\S)/g, ", ")
    .replace(/\s+,/g, ",");

  return value.replace(
    /([^,])\s+(\d+(?:[/-]\d+)?[A-Za-zА-Яа-яЁёІіЎў]*(?:\s*к\.?\s*\d+)?)$/u,
    "$1, $2",
  );
}

export function safeExternalUrl(value: string): string | null {
  try {
    const url = new URL(value);
    return url.protocol === "http:" || url.protocol === "https:" ? url.href : null;
  } catch {
    return null;
  }
}
