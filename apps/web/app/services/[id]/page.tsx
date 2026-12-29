import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import type { ReactNode } from "react";
import OpenStatus from "@/app/components/open-status";
import OpeningHours from "@/app/components/opening-hours";
import ServiceDistance from "@/app/components/service-distance";
import ServiceFavoriteButton from "@/app/components/service-favorite-button";
import ServiceOffers from "@/app/components/service-offers";
import ShareServiceButton from "@/app/components/share-service-button";
import SiteFooter from "@/app/components/site-footer";
import SiteHeader from "@/app/components/site-header";
import VerificationBadge from "@/app/components/verification-badge";
import { Alert } from "@/components/ui/alert";
import { Card } from "@/components/ui/card";
import { appConfig } from "@/config/app";
import { ServiceActions } from "@/features/service/service-actions";
import { ServicePhoto } from "@/features/service/service-photo";
import { serviceImageUrl, serviceJsonLd } from "@/features/service/structured-data";
import { currentUser } from "@/lib/auth";
import {
  CATEGORY_LABELS,
  isBookable,
  onlineBookingLabel,
  displayName,
  formatAddress,
  formatPriceCategory,
  safeExternalUrl,
  type AutoServicePoint,
  type ServiceTag,
} from "@/lib/auto-service-points";
import { weekdayAt } from "@/lib/opening-state";
import { getAutoServicePoint, renderTime } from "@/lib/server-api";
import { formatOfferPrice } from "@/lib/service-offers";
import { servicePointImageUrl } from "@/lib/service-point-image";
import { siteUrl } from "@/lib/site-url";

const LINK = "inline-flex min-h-11 items-center font-semibold text-brand underline decoration-brand/30 underline-offset-4 hover:text-brand-dark";

function pageDescription(point: AutoServicePoint): string {
  const works = point.tags.filter((tag) => tag.kind !== "vehicle_make").slice(0, 5).map((tag) => tag.name_ru).join(", ");
  return [
    [CATEGORY_LABELS[point.category], formatAddress(point.address, point.city)].filter(Boolean).join(", "),
    works && `Работы: ${works}`,
    isBookable(point) ? "Часы работы, цены, контакты и онлайн-запись" : "Часы работы, цены и контакты",
  ].filter(Boolean).join(". ") + ".";
}

export async function generateMetadata({ params }: PageProps<"/services/[id]">): Promise<Metadata> {
  const { id } = await params;
  const point = await getAutoServicePoint(id).catch(() => null);
  // The page itself answers with 404 or the error screen.
  if (!point) return { title: "Карточка автосервиса", robots: { index: false } };

  const title = displayName(point);
  const description = pageDescription(point);
  const url = siteUrl(`/services/${point.id}`);
  return {
    title,
    description,
    alternates: { canonical: url },
    openGraph: {
      type: "website",
      url,
      siteName: appConfig.domain,
      locale: appConfig.regional.mapLocale,
      title,
      description,
      images: serviceImageUrl(point) ?? siteUrl("/icons/pasat-icon-512.png"),
    },
  };
}

function TagSection({ id, title, tags }: { id: string; title: string; tags: ServiceTag[] }) {
  if (tags.length === 0) return null;
  return (
    <section aria-labelledby={id}>
      <h2 className="text-2xl font-bold tracking-[-0.03em]" id={id}>{title}</h2>
      <ul className="mt-4 flex flex-wrap gap-2">
        {tags.map((tag) => <li className="rounded-lg bg-white px-3 py-1.5 text-sm font-medium text-ink ring-1 ring-line" key={tag.slug}>{tag.name_ru}</li>)}
      </ul>
    </section>
  );
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="border-t border-line py-4 last:pb-0">
      <dt className="text-sm text-muted">{label}</dt>
      <dd className="mt-1 text-[15px] leading-6 text-ink wrap-anywhere">{children}</dd>
    </div>
  );
}

export default async function ServicePointPage({ params, searchParams }: PageProps<"/services/[id]">) {
  const { id } = await params;
  const [point, user] = await Promise.all([getAutoServicePoint(id), currentUser()]);
  if (!point) notFound();
  // The work and the car chosen in the catalog go on to the booking page.
  const { service_id: serviceId, vehicle_id: vehicleId } = await searchParams;
  const offer = point.services?.find((item) => item.id === serviceId);
  const choice = { serviceId: offer?.id, vehicleId: typeof vehicleId === "string" ? vehicleId : undefined };

  const now = renderTime();
  const name = displayName(point);
  const address = formatAddress(point.address, point.city);
  const website = safeExternalUrl(point.website);
  const source = safeExternalUrl(point.source_url);
  const image = servicePointImageUrl(point.image_url);
  const works = point.tags.filter((tag) => tag.kind !== "vehicle_make");
  const makes = point.tags.filter((tag) => tag.kind === "vehicle_make");
  const hasActions = isBookable(point) || Boolean(point.phone);
  const yandexRoute = `https://yandex.ru/maps/?rtext=~${point.latitude},${point.longitude}`;
  const osmMap = `https://www.openstreetmap.org/?mlat=${point.latitude}&mlon=${point.longitude}#map=16/${point.latitude}/${point.longitude}`;
  const updatedAt = new Intl.DateTimeFormat(appConfig.regional.locale, {
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: appConfig.regional.timeZone,
  }).format(new Date(point.updated_at)).replace(/\s*г\.$/, "");

  return (
    <>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: serviceJsonLd(point) }} />
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-screen bg-canvas text-ink">
        <div className="mx-auto w-full max-w-[1376px] px-4 pb-12 pt-3 sm:px-6 lg:px-8 lg:pb-16 lg:pt-5">
          <nav className="flex min-w-0 items-center gap-2 text-sm text-muted" aria-label="Хлебные крошки">
            <Link className="inline-flex min-h-11 shrink-0 items-center font-medium hover:text-brand" href="/">Каталог</Link>
            <span aria-hidden="true">/</span>
            <span className="min-w-0 truncate" aria-current="page">{name}</span>
          </nav>

          <header className="mt-2 flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between lg:mt-4">
            <div className="min-w-0">
              <h1 className="max-w-4xl text-[1.75rem] font-extrabold leading-[1.12] tracking-[-0.035em] text-balance wrap-anywhere sm:text-4xl">{name}</h1>
              <div className="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2 text-base">
                <span>{CATEGORY_LABELS[point.category]}</span>
                <OpenStatus rules={point.opening_hours_rules} timeZone={point.time_zone} renderedAt={now} />
                {point.price_category && <span className="text-muted">{formatPriceCategory(point.price_category)}</span>}
                {point.verification_status === "verified" && <VerificationBadge />}
              </div>
            </div>
            <div className="flex shrink-0 items-start gap-2" role="group" aria-label="Действия с карточкой">
              <ServiceFavoriteButton pointId={point.id} serviceName={name} />
              <ShareServiceButton serviceName={name} />
            </div>
          </header>

          {point.quality_flags.includes("possible_duplicate") && (
            <Alert tone="warning" className="mt-6">Эта карточка может повторять другую запись. Данные проверяются.</Alert>
          )}

          <div className="mt-8 grid items-start gap-10 lg:grid-cols-[minmax(0,1fr)_380px] xl:gap-14">
            <aside className="min-w-0 lg:col-start-2 lg:row-start-1 lg:[@media(min-height:860px)]:sticky lg:[@media(min-height:860px)]:top-[97px]" aria-label="Запись и контакты">
              <Card>
                {offer && <p className="mb-3 flex justify-between gap-4 text-sm leading-6"><span className="min-w-0 wrap-anywhere">{offer.name}</span><strong className="shrink-0 font-semibold">{formatOfferPrice(offer)}</strong></p>}
                {hasActions && <ServiceActions point={point} choice={choice} />}
                <p className={hasActions ? "mt-3 text-center text-sm leading-6 text-muted" : "text-sm leading-6 text-muted"}>{onlineBookingLabel(point)}</p>
                <dl className="mt-5">
                  <Fact label="Адрес">
                    {address || "Не указан"}
                    <div className="mt-1 flex flex-wrap gap-x-5 text-sm">
                      <a className={LINK} href={yandexRoute} target="_blank" rel="noreferrer">Маршрут в Яндекс Картах</a>
                      <a className={LINK} href={osmMap} target="_blank" rel="noreferrer">OpenStreetMap</a>
                    </div>
                    <ServiceDistance latitude={point.latitude} longitude={point.longitude} />
                  </Fact>
                  <Fact label="Часы работы">
                    <OpeningHours
                      openingHours={point.opening_hours}
                      rules={point.opening_hours_rules}
                      fallback={point.phone ? "Уточните по телефону" : "Не указаны"}
                      shortLabels
                      today={weekdayAt(now, point.time_zone)}
                    />
                  </Fact>
                  {website && (
                    <Fact label="Сайт">
                      <a className={LINK} href={website} target="_blank" rel="noreferrer">{new URL(website).hostname.replace(/^www\./, "")}</a>
                    </Fact>
                  )}
                </dl>
              </Card>
            </aside>

            <div className="grid min-w-0 gap-10 lg:col-start-1 lg:row-start-1 lg:gap-12">
              {image && <ServicePhoto src={image} name={name} />}
              <ServiceOffers offers={point.services ?? []} phone={point.phone} bookable={isBookable(point)} />
              <TagSection id="service-works" title="Виды работ" tags={works} />
              <TagSection id="service-makes" title="Марки машин" tags={makes} />
              {(point.description || point.brand) && (
                <section aria-labelledby="service-about">
                  <h2 className="text-2xl font-bold tracking-[-0.03em]" id="service-about">О сервисе</h2>
                  {point.description && <p className="mt-4 max-w-prose whitespace-pre-wrap text-base leading-7 wrap-anywhere">{point.description}</p>}
                  {point.brand && <p className="mt-4 text-base">Бренд: {point.brand}</p>}
                </section>
              )}
              <footer className="border-t border-line pt-6 text-sm leading-6 text-muted">
                {point.claim_status === "claimed" ? (
                  <p>Карточкой управляет владелец: контакты и часы работы обновляет сам сервис.</p>
                ) : (
                  <p>Это ваш сервис? <Link className={LINK} href={`/services/${point.id}/claim`}>Подтвердить управление</Link></p>
                )}
                <p className="wrap-anywhere">
                  Данные обновлены {updatedAt}. Источник: {point.source_attribution || `каталог ${appConfig.name}`}.{" "}
                  {source && <a className={LINK} href={source} target="_blank" rel="noreferrer">Открыть источник</a>}
                </p>
              </footer>
            </div>
          </div>
        </div>

        {/* Sticky inside main, so it never covers the site footer. */}
        {hasActions && (
          <div className="sticky bottom-0 z-40 border-t border-line bg-white/95 px-4 pb-[max(0.75rem,env(safe-area-inset-bottom))] pt-3 backdrop-blur-md sm:px-6 lg:hidden" role="group" aria-label="Быстрые действия">
            <ServiceActions point={point} choice={choice} compact />
          </div>
        )}
      </main>
      <SiteFooter loggedIn={Boolean(user)} />
    </>
  );
}
