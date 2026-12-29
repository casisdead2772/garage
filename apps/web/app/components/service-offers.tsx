import Link from "next/link";
import { Button } from "@/components/ui/button";
import { appConfig } from "@/config/app";
import { phoneHref, safeExternalUrl } from "@/lib/auto-service-points";
import {
  bookingPath,
  formatOfferDuration,
  formatOfferPrice,
  priceIncludesLabel,
  type ServiceOffer,
} from "@/lib/service-offers";

const LINK = "font-semibold text-brand underline decoration-brand/30 underline-offset-4 hover:text-brand-dark";

function OfferRow({ offer, bookable, heading: Heading }: { offer: ServiceOffer; bookable: boolean; heading: "h3" | "h4" }) {
  const source = offer.price_source_type === "external_url" ? safeExternalUrl(offer.price_source_url) : null;
  const attribution = offer.price_source_type === "local_document" ? offer.price_source_attribution.trim() : "";
  const updatedAt = offer.price_updated_at
    ? new Intl.DateTimeFormat(appConfig.regional.locale, { day: "numeric", month: "long", year: "numeric", timeZone: appConfig.regional.timeZone }).format(new Date(offer.price_updated_at))
    : null;
  const priced = offer.price_kind !== "unknown" && offer.price_minor !== null;

  return (
    <li className="py-5 sm:grid sm:grid-cols-[minmax(0,1fr)_auto] sm:gap-x-6">
      <div className="min-w-0">
        <div className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
          <Heading className="min-w-0 text-base font-semibold leading-6 text-ink wrap-anywhere">{offer.name}</Heading>
          <p className={priced ? "text-lg font-bold text-ink" : "text-sm text-muted"}>{formatOfferPrice(offer)}</p>
        </div>
        <p className="mt-1 flex flex-wrap gap-x-4 text-sm leading-6 text-muted">
          <span>{formatOfferDuration(offer.duration_minutes)}</span>
          {priced && <span>{priceIncludesLabel(offer.price_includes)}</span>}
          {offer.work && offer.work.name_ru !== offer.name && <span>{offer.work.name_ru}</span>}
        </p>
        {offer.description && <p className="mt-2 max-w-prose whitespace-pre-wrap text-sm leading-6 text-muted wrap-anywhere">{offer.description}</p>}
        {offer.price_conditions && <p className="mt-2 max-w-prose text-sm leading-6 text-muted wrap-anywhere"><strong className="font-semibold text-ink">Условия:</strong> {offer.price_conditions}</p>}
        {(updatedAt || source || attribution) && (
          <p className="mt-2 flex flex-wrap gap-x-4 text-xs leading-5 text-muted">
            {updatedAt && <span>Цена обновлена {updatedAt}</span>}
            {source && <a className={LINK} href={source} target="_blank" rel="noreferrer">Источник цены</a>}
            {attribution && <span>Источник цены: {attribution}</span>}
          </p>
        )}
      </div>
      {bookable && (
        <Button asChild size="sm" variant="soft" className="mt-3 sm:mt-0 sm:self-center">
          <Link href={bookingPath(offer.auto_service_point_id, { serviceId: offer.id })} aria-label={`Записаться: ${offer.name}`}>Записаться</Link>
        </Button>
      )}
    </li>
  );
}

function OfferList({ offers, bookable, heading }: { offers: ServiceOffer[]; bookable: boolean; heading: "h3" | "h4" }) {
  return <ul className="mt-4 divide-y divide-line rounded-2xl border border-line bg-white px-4 sm:px-5">{offers.map((offer) => <OfferRow offer={offer} bookable={bookable} heading={heading} key={offer.id} />)}</ul>;
}

export default function ServiceOffers({ offers, phone, bookable }: { offers: ServiceOffer[]; phone: string; bookable: boolean }) {
  const groups = [
    { id: "service-offers-basic", label: "Базовые работы", items: offers.filter((offer) => offer.work?.level === "basic") },
    { id: "service-offers-specialized", label: "Профильные работы", items: offers.filter((offer) => offer.work?.level === "specialized") },
    { id: "service-offers-other", label: "Другие услуги", items: offers.filter((offer) => !offer.work) },
  ].filter((group) => group.items.length > 0);

  return (
    <section aria-labelledby="service-prices">
      <h2 className="text-2xl font-bold tracking-[-0.03em] text-ink" id="service-prices">Услуги и цены</h2>
      {offers.length === 0 ? (
        <p className="mt-3 text-base leading-7 text-muted">
          Сервис пока не опубликовал цены.{" "}
          {phone && <a className={`inline-flex min-h-11 items-center ${LINK}`} href={phoneHref(phone)}>Уточнить по телефону</a>}
        </p>
      ) : (
        <>
          <p className="mt-2 text-sm leading-6 text-muted">Цены ориентировочные, точную назовут после осмотра.</p>
          {groups.length === 1 ? <OfferList offers={offers} bookable={bookable} heading="h3" /> : groups.map((group) => (
            <section className="mt-6" aria-labelledby={group.id} key={group.id}>
              <h3 className="text-lg font-bold tracking-[-0.02em] text-ink" id={group.id}>{group.label}</h3>
              <OfferList offers={group.items} bookable={bookable} heading="h4" />
            </section>
          ))}
        </>
      )}
    </section>
  );
}
