import { appConfig } from "@/config/app";

export type ServicePriceKind = "unknown" | "exact" | "from" | "range";
export type ServicePriceIncludes = "labor" | "labor_and_parts";
export type WorkLevel = "basic" | "specialized";
export type PriceSourceType = "owner" | "external_url" | "local_document";

export type Work = {
  id: string;
  slug: string;
  name_ru: string;
  level: WorkLevel;
};

export function workLevelLabel(level: WorkLevel): string {
  return level === "specialized" ? "Профильная работа" : "Базовая работа";
}

export type ServicePrice = {
  price_kind: ServicePriceKind;
  price_minor: number | null;
  price_to_minor: number | null;
  currency: string;
  price_includes: ServicePriceIncludes;
  price_conditions: string;
};

export type ServiceOffer = ServicePrice & {
  id: string;
  auto_service_point_id: string;
  work: Work | null;
  name: string;
  description: string;
  duration_minutes: number;
  price_updated_at: string | null;
  price_source_type: PriceSourceType;
  price_source_url: string;
  price_source_retrieved_at: string | null;
  price_source_attribution: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
};

export type ServiceOfferListResponse = {
  items: ServiceOffer[];
};

/** The booking page preselects the offer and the garage car. */
export function bookingPath(pointId: string, { serviceId, vehicleId, startsAt, date }: { serviceId?: string; vehicleId?: string; startsAt?: string; date?: string } = {}): string {
  const params = new URLSearchParams();
  if (serviceId) params.set("service_id", serviceId);
  if (vehicleId) params.set("vehicle_id", vehicleId);
  if (startsAt) params.set("starts_at", startsAt);
  if (date) params.set("date", date);
  return `/services/${pointId}/booking${params.size > 0 ? `?${params}` : ""}`;
}

/** The service page keeps the work found in the catalog for its booking button. */
export function servicePath(pointId: string, { serviceId, vehicleId }: { serviceId?: string; vehicleId?: string } = {}): string {
  const params = new URLSearchParams();
  if (serviceId) params.set("service_id", serviceId);
  if (vehicleId) params.set("vehicle_id", vehicleId);
  return `/services/${pointId}${params.size > 0 ? `?${params}` : ""}`;
}

export function formatMoney(minor: number, currency: string = appConfig.regional.currency): string {
  return `${(minor / 100).toLocaleString(appConfig.regional.locale, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })} ${currency}`;
}

/** Whole amounts go without ",00", so that ranges stay short. */
function offerAmount(minor: number): string {
  return (minor / 100).toLocaleString(appConfig.regional.locale, { minimumFractionDigits: minor % 100 === 0 ? 0 : 2, maximumFractionDigits: 2 });
}

export function formatOfferPrice(service: Pick<ServicePrice, "price_kind" | "price_minor" | "price_to_minor" | "currency">): string {
  if (service.price_kind === "unknown" || service.price_minor === null) return "Стоимость уточняется";
  if (service.price_kind === "from") return `от ${offerAmount(service.price_minor)} ${service.currency}`;
  if (service.price_kind === "range" && service.price_to_minor !== null) {
    return `${offerAmount(service.price_minor)}–${offerAmount(service.price_to_minor)} ${service.currency}`;
  }
  return `${offerAmount(service.price_minor)} ${service.currency}`;
}

export function priceIncludesLabel(includes: ServicePriceIncludes): string {
  return includes === "labor_and_parts" ? "Работа и запчасти" : "Только работа";
}

export function formatOfferDuration(minutes: number): string {
  const hours = Math.floor(minutes / 60);
  const remainder = minutes % 60;
  if (hours === 0) return `${remainder} мин`;
  return `${hours} ч${remainder === 0 ? "" : ` ${remainder} мин`}`;
}

export function minorToPriceInput(minor: number | null): string {
  if (minor === null) return "";
  const majorUnits = Math.floor(minor / 100);
  const fractionalUnits = minor % 100;
  return `${majorUnits}${fractionalUnits === 0 ? "" : `,${fractionalUnits.toString().padStart(2, "0")}`}`;
}

export function priceInputToMinor(value: string): number | null | undefined {
  const normalized = value.trim().replace(",", ".");
  if (!normalized) return null;
  const match = /^(0|[1-9]\d{0,8})(?:\.(\d{1,2}))?$/.exec(normalized);
  if (!match) return undefined;
  return Number(match[1]) * 100 + Number((match[2] ?? "").padEnd(2, "0") || 0);
}
