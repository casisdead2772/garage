"use client";

import { Phone } from "lucide-react";
import Link from "next/link";
import FavoriteButton from "@/app/components/favorite-button";
import OpenStatus from "@/app/components/open-status";
import { OpeningHoursSummary } from "@/app/components/opening-hours";
import ServiceLogo from "@/app/components/service-logo";
import VerificationBadge from "@/app/components/verification-badge";
import { Button } from "@/components/ui/button";
import {
  bookingActionLabel,
  CATEGORY_LABELS,
  isBookable,
  onlineBookingLabel,
  displayName,
  formatAddress,
  formatDistance,
  formatPriceCategory,
  phoneHref,
  type ServiceTag,
} from "@/lib/auto-service-points";
import { cn } from "@/lib/cn";
import { bookingPath, formatOfferDuration, formatOfferPrice, priceIncludesLabel, servicePath } from "@/lib/service-offers";
import { servicePointImageUrl } from "@/lib/service-point-image";
import { NearestSlotText, type NearestSlot } from "./nearest-slots";
import type { CatalogItem } from "./search-types";

const VISIBLE_TAGS = 4;

function tagLine(tags: ServiceTag[]): string {
  const names = tags.slice(0, VISIBLE_TAGS).map((tag) => tag.name_ru).join(", ");
  return tags.length > VISIBLE_TAGS ? `${names} и ещё ${tags.length - VISIBLE_TAGS}` : names;
}

export type CardFavorite = {
  active: boolean;
  pending: boolean;
  disabled: boolean;
  error?: string;
  onToggle: (pointId: string) => void;
};

/** The name link covers the whole card; other controls sit above it. */
export function ServiceCard({ point, vehicleId, selected, favorite, nearest, renderedAt }: {
  point: CatalogItem;
  /** Garage car to book with. */
  vehicleId?: string;
  selected: boolean;
  favorite: CardFavorite;
  nearest?: NearestSlot;
  renderedAt: number;
}) {
  const name = displayName(point);
  const distance = formatDistance(point.distance_meters);
  const works = point.tags.filter((tag) => tag.kind !== "vehicle_make");
  const makes = point.tags.filter((tag) => tag.kind === "vehicle_make");
  const bookable = isBookable(point);
  const priced = point.matched_offers.some((offer) => offer.price_minor !== null);

  const choice = { serviceId: point.matched_offers[0]?.id, vehicleId };

  return (
    <article className={cn("relative rounded-2xl border bg-white p-4 transition-[border-color,box-shadow] hover:border-edge hover:shadow-card", selected ? "border-brand ring-1 ring-brand" : "border-line")}>
      <div className="flex gap-3 sm:gap-4">
        <ServiceLogo name={name} imageUrl={servicePointImageUrl(point.image_url)} category={point.category} />
        <div className="min-w-0 flex-1">
          <h3 className="pr-11 text-base font-bold leading-snug tracking-[-0.02em] text-ink wrap-anywhere sm:text-lg">
            <Link className="after:absolute after:inset-0 after:rounded-2xl hover:text-brand" href={servicePath(point.id, choice)}>{name}</Link>
          </h3>
          <div className="mt-0.5 flex flex-wrap items-center gap-x-3 gap-y-0.5 pr-11 text-sm leading-6">
            <span className="text-muted">{CATEGORY_LABELS[point.category]}</span>
            {point.opening_hours_rules?.length > 0
              ? <OpenStatus rules={point.opening_hours_rules} timeZone={point.time_zone} renderedAt={renderedAt} />
              : <span className="text-muted"><OpeningHoursSummary openingHours={point.opening_hours} rules={undefined} fallback="Часы работы не указаны" /></span>}
            {point.verification_status === "verified" && <VerificationBadge />}
          </div>
          <p className="text-sm leading-6 text-muted wrap-anywhere">
            {distance && <strong className="mr-2 whitespace-nowrap font-semibold text-ink" title="По прямой от выбранной точки">{distance}</strong>}
            {formatAddress(point.address, point.city) || "Адрес не указан"}
          </p>
        </div>
      </div>

      {point.matched_offers.length > 0 ? (
        <ul className="mt-3 grid gap-1.5 rounded-xl bg-canvas px-3 py-2.5 text-sm leading-6" aria-label="Подходящие услуги">
          {point.matched_offers.map((offer) => (
            <li key={offer.id}>
              <div className="flex flex-wrap items-baseline justify-between gap-x-4">
                <span className="min-w-0 text-ink wrap-anywhere">{offer.name} <span className="whitespace-nowrap text-muted">{formatOfferDuration(offer.duration_minutes)}</span></span>
                <strong className="whitespace-nowrap font-semibold text-ink">{formatOfferPrice(offer)}</strong>
              </div>
              {offer.price_minor !== null && (
                <p className="text-xs leading-5 text-muted wrap-anywhere">{[priceIncludesLabel(offer.price_includes), offer.price_conditions].filter(Boolean).join(". ")}</p>
              )}
            </li>
          ))}
        </ul>
      ) : works.length > 0 && <p className="mt-2 text-sm leading-6 text-muted"><span className="font-medium text-ink">Работы:</span> {tagLine(works)}</p>}
      {makes.length > 0 && <p className="mt-2 text-sm leading-6 text-muted"><span className="font-medium text-ink">Марки:</span> {tagLine(makes)}</p>}
      {!priced && point.price_category && <p className="mt-1 text-sm leading-6 text-muted">{formatPriceCategory(point.price_category)}</p>}
      {point.quality_flags.includes("possible_duplicate") && <p className="mt-2 text-sm text-warning">Возможен дубль, данные проверяются</p>}

      {(bookable || point.phone) && (
        <div className="mt-3 flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
          {nearest ? <NearestSlotText className="mt-0" slot={nearest} pointId={point.id} choice={choice} /> : <span className="text-sm text-muted">{bookable ? onlineBookingLabel(point) : "Запись по телефону"}</span>}
          <div className="relative z-10 ml-auto flex gap-2">
            {point.phone && (
              <Button asChild size={bookable ? "icon" : "sm"} variant={bookable ? "secondary" : "soft"}>
                <a href={phoneHref(point.phone)} aria-label={`Позвонить: ${point.phone}`}><Phone className="size-4" aria-hidden="true" />{!bookable && point.phone}</a>
              </Button>
            )}
            {bookable && <Button asChild size="sm"><Link href={bookingPath(point.id, choice)}>{bookingActionLabel(point)}</Link></Button>}
          </div>
        </div>
      )}

      {/* Last in the DOM and above the card link. */}
      <FavoriteButton
        pointId={point.id}
        serviceName={name}
        isFavorite={favorite.active}
        isPending={favorite.pending}
        disabled={favorite.disabled}
        error={favorite.error}
        className="absolute right-3 top-3 z-20"
        onToggle={favorite.onToggle}
      />
    </article>
  );
}
