import { appConfig } from "@/config/app";
import { minorToPriceInput, priceInputToMinor, type ServiceOffer, type ServicePriceIncludes, type ServicePriceKind } from "@/lib/service-offers";

export type OfferDraft = {
  workId: string;
  name: string;
  description: string;
  duration: string;
  priceKind: ServicePriceKind;
  priceFrom: string;
  priceTo: string;
  priceIncludes: ServicePriceIncludes;
  priceConditions: string;
  isActive: boolean;
};

export type OfferErrors = Partial<Record<keyof OfferDraft, string>>;

export function offerDraft(offer: ServiceOffer | null): OfferDraft {
  if (!offer) {
    return {
      workId: "", name: "", description: "", duration: "60", priceKind: "unknown",
      priceFrom: "", priceTo: "", priceIncludes: "labor", priceConditions: "", isActive: true,
    };
  }
  return {
    workId: offer.work?.id ?? "",
    name: offer.name,
    description: offer.description,
    duration: offer.duration_minutes.toString(),
    priceKind: offer.price_kind,
    priceFrom: minorToPriceInput(offer.price_minor),
    priceTo: minorToPriceInput(offer.price_to_minor),
    priceIncludes: offer.price_includes,
    priceConditions: offer.price_conditions,
    isActive: offer.is_active,
  };
}

export function sameOffer(left: OfferDraft, right: OfferDraft): boolean {
  return JSON.stringify(left) === JSON.stringify(right);
}

/** Accepts "1 200,50" as well as "1200.5". */
function parsePrice(value: string): number | null | undefined {
  return priceInputToMinor(value.replace(/\s/g, ""));
}

const PRICE_FORMAT_ERROR = "Введите сумму, например 120 или 120,50";

export function offerErrors(draft: OfferDraft): OfferErrors {
  const errors: OfferErrors = {};
  if (!draft.workId) errors.workId = "Выберите работу из справочника";
  if (!draft.name.trim()) errors.name = "Введите название";
  const duration = Number(draft.duration);
  if (!Number.isInteger(duration) || duration < 1 || duration > 10080) errors.duration = "Укажите от 1 до 10080 минут";
  if (draft.priceKind === "unknown") return errors;

  const from = parsePrice(draft.priceFrom);
  if (from === undefined || from === null) errors.priceFrom = PRICE_FORMAT_ERROR;
  if (draft.priceKind === "range") {
    const to = parsePrice(draft.priceTo);
    if (to === undefined || to === null) errors.priceTo = PRICE_FORMAT_ERROR;
    else if (typeof from === "number" && to < from) errors.priceTo = "Верхняя граница меньше нижней";
  }
  return errors;
}

/** Call after offerErrors() returned no errors. */
export function offerPayload(draft: OfferDraft, updatedAt?: string) {
  return {
    work_id: draft.workId,
    name: draft.name.trim(),
    description: draft.description.trim(),
    duration_minutes: Number(draft.duration),
    price_kind: draft.priceKind,
    price_minor: draft.priceKind === "unknown" ? null : parsePrice(draft.priceFrom),
    price_to_minor: draft.priceKind === "range" ? parsePrice(draft.priceTo) : null,
    currency: appConfig.regional.currency,
    price_includes: draft.priceIncludes,
    price_conditions: draft.priceConditions.trim(),
    is_active: draft.isActive,
    ...(updatedAt ? { updated_at: updatedAt } : {}),
  };
}
