"use client";

import { CalendarDays, MapPin, Phone } from "lucide-react";
import Link from "next/link";
import FavoriteButton from "@/app/components/favorite-button";
import OpenStatus from "@/app/components/open-status";
import { OpeningHoursSummary } from "@/app/components/opening-hours";
import ServiceLogo from "@/app/components/service-logo";
import VerificationBadge from "@/app/components/verification-badge";
import { Button } from "@/components/ui/button";
import { bookingActionLabel,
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
import { bookingPath, formatOfferDuration, formatOfferPrice } from "@/lib/service-offers";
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
export function ServiceCard({ point, vehicleId, selected, favorite, nearest, renderedAt, onShowOnMap }: {
  point: CatalogItem;
  /** Garage car to book with. */
  vehicleId?: string;
  selected: boolean;
  favorite: CardFavorite;
  nearest?: NearestSlot;
  renderedAt: number;
  onShowOnMap: (pointId: string) => void;
}) {
  const name = displayName(point);
  const distance = formatDistance(point.distance_meters);
  const works = point.tags.filter((tag) => tag.kind !== "vehicle_make");
  const makes = point.tags.filter((tag) => tag.kind === "vehicle_make");
  const bookable = isBookable(point);

  return (
    <article className={cn("relative rounded-2xl border bg-white p-4 transition-[border-color,box-shadow] hover:border-edge hover:shadow-card sm:p-5", selected ? "border-brand ring-1 ring-brand" : "border-line")}>
      <div className="flex gap-3 sm:gap-5">
        <ServiceLogo name={name} imageUrl={servicePointImageUrl(point.image_url)} category={point.category} />
        <div className="min-w-0 flex-1">
          <div className="pr-12">
            <h3 className="text-base font-bold leading-snug tracking-[-0.02em] text-ink wrap-anywhere sm:text-xl">
              <Link className="after:absolute after:inset-0 after:rounded-2xl hover:text-brand" href={`/services/${point.id}`}>{name}</Link>
            </h3>
            <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted">
              <span>{CATEGORY_LABELS[point.category]}</span>
              {point.verification_status === "verified" && <VerificationBadge />}
            </div>
          </div>
          <div className="mt-2.5 text-sm">
            {point.opening_hours_rules?.length > 0
              ? <OpenStatus rules={point.opening_hours_rules} timeZone={point.time_zone} renderedAt={renderedAt} />
              : <span className="text-muted"><OpeningHoursSummary openingHours={point.opening_hours} rules={undefined} fallback="Часы работы не указаны" /></span>}
          </div>
          <p className="mt-1 text-sm leading-6 text-ink wrap-anywhere">
            {distance && <strong className="mr-2 whitespace-nowrap font-semibold" title="По прямой от выбранной точки">{distance}</strong>}
            <span className="text-muted">{formatAddress(point.address, point.city) || "Адрес не указан"}</span>
          </p>
          {nearest && <NearestSlotText slot={nearest} />}
        </div>
      </div>

      {point.matched_offers.length > 0 && (
        <ul className="mt-3 grid gap-1.5 rounded-xl bg-canvas px-3 py-2.5 text-sm leading-6 sm:ml-[132px]" aria-label="Подходящие услуги">
          {point.matched_offers.map((offer) => (
            <li className="flex flex-wrap items-baseline justify-between gap-x-4" key={offer.id}>
              <span className="min-w-0 text-ink wrap-anywhere">{offer.name} <span className="whitespace-nowrap text-muted">{formatOfferDuration(offer.duration_minutes)}</span></span>
              <strong className="whitespace-nowrap font-semibold text-ink">{formatOfferPrice(offer)}</strong>
            </li>
          ))}
        </ul>
      )}
      {(works.length > 0 || makes.length > 0 || point.price_category) && (
        <dl className="mt-3 grid gap-1 text-sm leading-6 text-muted sm:pl-[132px]">
          {works.length > 0 && <div><dt className="inline font-medium text-ink">Работы: </dt><dd className="inline">{tagLine(works)}</dd></div>}
          {makes.length > 0 && <div><dt className="inline font-medium text-ink">Марки: </dt><dd className="inline">{tagLine(makes)}</dd></div>}
          {point.price_category && <div><dt className="sr-only">Цены</dt><dd>{formatPriceCategory(point.price_category)}</dd></div>}
        </dl>
      )}
      {point.quality_flags.includes("possible_duplicate") && <p className="mt-2 text-sm text-warning sm:pl-[132px]">Возможен дубль, данные проверяются</p>}

      <div className="mt-4 flex flex-wrap items-center gap-2 sm:pl-[132px]">
        {bookable && (
          <Button asChild size="sm" className="relative z-10 min-h-11 text-sm">
            <Link href={bookingPath(point.id, { serviceId: point.matched_offers[0]?.id, vehicleId })} title={onlineBookingLabel(point)}><CalendarDays className="size-4 max-[389px]:hidden" aria-hidden="true" />{bookingActionLabel(point)}</Link>
          </Button>
        )}
        {point.phone && (
          <Button asChild size="sm" variant={bookable ? "secondary" : "soft"} className="relative z-10 min-h-11 text-sm">
            <a href={phoneHref(point.phone)} aria-label={`Позвонить: ${point.phone}`}><Phone className="size-4 max-[389px]:hidden" aria-hidden="true" />{bookable ? "Позвонить" : point.phone}</a>
          </Button>
        )}
        <Button size="sm" variant="ghost" className="relative z-10 min-w-11 text-sm" onClick={() => onShowOnMap(point.id)}>
          <MapPin className="size-4" aria-hidden="true" /><span className="sr-only sm:not-sr-only">На карте</span>
        </Button>
      </div>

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
