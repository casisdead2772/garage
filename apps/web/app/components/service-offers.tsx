import { appConfig } from "../../config/app";
import { safeExternalUrl } from "../../lib/auto-service-points";
import {
  formatOfferDuration,
  formatOfferPrice,
  priceIncludesLabel,
  workLevelLabel,
  type ServiceOffer,
} from "../../lib/service-offers";

function ServiceOfferCard({ offer, heading: Heading }: { offer: ServiceOffer; heading: "h3" | "h4" }) {
  const source = offer.price_source_type === "external_url"
    ? safeExternalUrl(offer.price_source_url)
    : null;
  const localAttribution = offer.price_source_type === "local_document"
    ? offer.price_source_attribution.trim()
    : "";
  const priceUpdatedAt = offer.price_updated_at
    ? new Intl.DateTimeFormat(appConfig.regional.locale, { day: "numeric", month: "long", year: "numeric", timeZone: appConfig.regional.timeZone }).format(new Date(offer.price_updated_at))
    : null;

  return (
    <li className="rounded-2xl border border-line bg-white p-5 sm:p-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div className="min-w-0">
          <Heading className="break-words text-base font-bold leading-6 text-ink">{offer.name}</Heading>
          {offer.work && (
            <p className="mt-1 text-xs font-semibold text-brand-dark">
              {workLevelLabel(offer.work.level)}: {offer.work.name_ru}
            </p>
          )}
          <p className="mt-1 text-xs font-semibold uppercase tracking-[0.06em] text-muted">{formatOfferDuration(offer.duration_minutes)}</p>
        </div>
        <p className="shrink-0 text-lg font-bold leading-7 text-brand-dark sm:text-right">{formatOfferPrice(offer)}</p>
      </div>
      {offer.description && <p className="mt-3 whitespace-pre-wrap break-words text-sm leading-6 text-muted">{offer.description}</p>}
      <div className="mt-4 flex flex-wrap gap-x-4 gap-y-2 text-xs leading-5 text-muted">
        <span>{priceIncludesLabel(offer.price_includes)}</span>
        {priceUpdatedAt && <span>Цена обновлена: {priceUpdatedAt}</span>}
        {source && <a className="font-semibold text-brand underline-offset-4 hover:underline" href={source} target="_blank" rel="noreferrer">Источник цены</a>}
        {localAttribution && <span>Источник цены: {localAttribution}</span>}
      </div>
      {offer.price_conditions && <p className="mt-3 rounded-xl bg-canvas px-4 py-3 text-sm leading-6 text-muted"><strong className="font-semibold text-ink">Условия:</strong> {offer.price_conditions}</p>}
    </li>
  );
}

export default function ServiceOffers({ offers, phone }: { offers: ServiceOffer[]; phone: string }) {
  const basicOffers = offers.filter((offer) => offer.work?.level === "basic");
  const specializedOffers = offers.filter((offer) => offer.work?.level === "specialized");
  const legacyOffers = offers.filter((offer) => offer.work === null);
  const grouped = basicOffers.length > 0 && specializedOffers.length > 0;
  const groups = [
    { id: "service-offers-basic", label: "Базовые работы", items: basicOffers },
    { id: "service-offers-specialized", label: "Профильные работы", items: specializedOffers },
  ];

  return (
    <section className="border-b border-line py-8" aria-labelledby="service-prices">
      <div className="flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
        <h2 className="text-xl font-bold tracking-[-0.02em] text-ink sm:text-2xl" id="service-prices">Услуги и цены</h2>
        {offers.length > 0 && <p className="text-xs leading-5 text-muted">Ориентировочная стоимость до осмотра или диагностики</p>}
      </div>
      {offers.length === 0 ? (
        <div className="mt-4 rounded-2xl border border-dashed border-line bg-white p-5 sm:p-6">
          <p className="text-sm leading-6 text-muted sm:text-base">Перечень услуг и цены пока не опубликованы.</p>
          {phone && (
            <a className="mt-3 inline-flex min-h-11 items-center font-semibold text-brand underline decoration-brand/30 underline-offset-4 transition-colors hover:text-brand-dark" href={`tel:${phone}`}>
              Уточнить по телефону
            </a>
          )}
        </div>
      ) : grouped ? (
        <div className="mt-5 grid gap-6">
          {groups.map((group) => (
            <section aria-labelledby={group.id} key={group.id}>
              <h3 className="text-sm font-bold uppercase tracking-[0.06em] text-muted" id={group.id}>{group.label}</h3>
              <ul className="mt-3 grid list-none gap-4">
                {group.items.map((offer) => <ServiceOfferCard offer={offer} heading="h4" key={offer.id} />)}
              </ul>
            </section>
          ))}
          {legacyOffers.length > 0 && (
            <ul className="grid list-none gap-4">
              {legacyOffers.map((offer) => <ServiceOfferCard offer={offer} heading="h3" key={offer.id} />)}
            </ul>
          )}
        </div>
      ) : (
        <ul className="mt-5 grid list-none gap-4">
          {offers.map((offer) => <ServiceOfferCard offer={offer} heading="h3" key={offer.id} />)}
        </ul>
      )}
    </section>
  );
}
