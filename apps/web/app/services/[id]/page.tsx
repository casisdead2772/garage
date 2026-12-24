import type { Metadata } from "next";
import { appConfig } from "../../../config/app";
import Link from "next/link";
import { notFound } from "next/navigation";
import SiteFooter from "../../components/site-footer";
import SiteHeader from "../../components/site-header";
import VerificationBadge from "../../components/verification-badge";
import OpeningHours from "../../components/opening-hours";
import ServiceOffers from "../../components/service-offers";
import ServiceFavoriteButton from "../../components/service-favorite-button";
import ShareServiceButton from "../../components/share-service-button";
import {
  CATEGORY_LABELS,
  bookingModeLabel,
  displayName,
  formatAddress,
  formatPriceCategory,
  safeExternalUrl,
} from "../../../lib/auto-service-points";
import { getAutoServicePoint } from "../../../lib/server-api";
import { servicePointImageUrl } from "../../../lib/service-point-image";
import { currentUser } from "../../../lib/auth";

export async function generateMetadata({ params }: PageProps<"/services/[id]">): Promise<Metadata> {
  const { id } = await params;
  try {
    const point = await getAutoServicePoint(id);
    if (!point) return { title: "Карточка не найдена" };
    return {
      title: displayName(point),
      description: `${CATEGORY_LABELS[point.category]} в городе: адрес, телефон, часы работы и контакты.`,
    };
  } catch {
    return { title: "Карточка автосервиса" };
  }
}

export default async function ServicePointPage({ params }: PageProps<"/services/[id]">) {
  const { id } = await params;
  const [point, user] = await Promise.all([getAutoServicePoint(id), currentUser()]);
  if (!point) notFound();

  const website = safeExternalUrl(point.website);
  const source = safeExternalUrl(point.source_url);
  const imageUrl = servicePointImageUrl(point.image_url);
  const phone = point.phone.replace(/[^+\d]/g, "");
  const address = formatAddress(point.address, point.city);
  const specializations = point.tags.filter((tag) => tag.kind !== "vehicle_make");
  const vehicleMakes = point.tags.filter((tag) => tag.kind === "vehicle_make");
  const yandexMap = `https://yandex.ru/maps/?pt=${point.longitude},${point.latitude}&z=16&l=map`;
  const osmMap = `https://www.openstreetmap.org/?mlat=${point.latitude}&mlon=${point.longitude}#map=16/${point.latitude}/${point.longitude}`;
  const updatedAt = new Intl.DateTimeFormat(appConfig.regional.locale, {
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: appConfig.regional.timeZone,
  }).format(new Date(point.updated_at));

  return (
    <>
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-screen bg-canvas py-6 text-ink sm:py-8 lg:py-10">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-[1312px] sm:w-[calc(100%-3rem)]">
          <nav className="flex min-w-0 flex-wrap items-center gap-x-2 text-sm text-muted" aria-label="Хлебные крошки">
            <Link className="inline-flex min-h-11 items-center font-medium text-muted transition-colors hover:text-brand" href="/">
              Каталог
            </Link>
            <span className="text-line" aria-hidden="true">/</span>
            <span className="min-w-0 overflow-hidden text-ellipsis whitespace-nowrap" aria-current="page">
              {displayName(point)}
            </span>
          </nav>

          <header className="mt-5 sm:mt-7">
            <div className="flex flex-col gap-5 sm:flex-row sm:items-start sm:justify-between">
              <div className="min-w-0">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="inline-flex min-h-7 items-center rounded-full bg-brand-soft px-3 py-1 text-xs font-semibold text-brand-dark">
                    {CATEGORY_LABELS[point.category]}
                  </span>
                  {point.verification_status === "verified" && <VerificationBadge />}
                  {point.price_category && (
                    <span className="inline-flex min-h-7 items-center rounded-full bg-[#f1efec] px-3 py-1 text-xs font-semibold text-muted">
                      {formatPriceCategory(point.price_category)}
                    </span>
                  )}
                </div>
                <h1 className="mt-4 max-w-5xl break-words text-3xl font-extrabold leading-tight tracking-[-0.035em] text-ink sm:text-4xl lg:text-[44px]">
                  {displayName(point)}
                </h1>
              </div>
              <div className="flex shrink-0 flex-wrap items-start gap-3" aria-label="Действия с карточкой сервиса">
                <ServiceFavoriteButton pointId={point.id} serviceName={displayName(point)} />
                <ShareServiceButton serviceName={displayName(point)} />
              </div>
            </div>

            <div className="mt-4 flex flex-col gap-2 text-sm text-muted sm:mt-5 sm:flex-row sm:flex-wrap sm:gap-x-6 sm:gap-y-2">
              {point.phone && (
                <p className="flex items-start gap-2">
                  <svg className="mt-0.5 size-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden="true">
                    <path d="M7 3H4.5A1.5 1.5 0 0 0 3 4.5C3 13.6 10.4 21 19.5 21a1.5 1.5 0 0 0 1.5-1.5V17l-4-1-1.5 2a15.5 15.5 0 0 1-9.5-9.5L8 7 7 3Z" />
                  </svg>
                  <a className="inline-flex min-h-11 items-center break-words font-medium text-ink transition-colors hover:text-brand" href={`tel:${phone}`}>{point.phone}</a>
                </p>
              )}
            </div>
          </header>

          <div className="mt-8 grid items-start gap-8 lg:grid-cols-[minmax(0,1fr)_360px] lg:gap-x-8 lg:gap-y-0 xl:gap-x-12">
            <div className="min-w-0 lg:col-start-1 lg:row-start-1">
              <section className="overflow-hidden rounded-3xl border border-line bg-[#eeeae6]" aria-label="Фотография сервиса">
                {imageUrl ? (
                  /* eslint-disable-next-line @next/next/no-img-element */
                  <img
                    className="h-64 w-full object-cover sm:h-80 lg:h-[400px]"
                    src={imageUrl}
                    alt={`Фото ${displayName(point)}`}
                    fetchPriority="high"
                  />
                ) : (
                  <div className="flex h-64 flex-col items-center justify-center gap-4 px-6 text-center text-muted sm:h-80 lg:h-[400px]">
                    <svg className="size-14 text-brand/45" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                      <path d="M8 6 9.5 4h5L16 6h3a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h3Z" />
                      <circle cx="12" cy="13" r="4" />
                    </svg>
                    <p className="text-sm font-medium">Фото сервиса пока не добавлено</p>
                  </div>
                )}
              </section>

              {point.quality_flags.includes("possible_duplicate") && (
                <p className="mt-4 rounded-2xl border border-[#ead9b7] bg-[#fff7e7] px-5 py-4 text-sm leading-6 text-[#80500e]" role="status">
                  Эта карточка может дублировать другую запись. Данные требуют дополнительной проверки.
                </p>
              )}
            </div>

            <aside className="min-w-0 lg:col-start-2 lg:row-span-2 lg:row-start-1">
              <section className="rounded-3xl border border-line bg-white p-5 shadow-card sm:p-6" aria-labelledby="service-contacts">
                <h2 className="text-xl font-bold tracking-[-0.02em] text-ink" id="service-contacts">Запись в сервис</h2>
                <p className="mt-2 text-sm leading-5 text-muted">{bookingModeLabel(point.booking_mode)}</p>

                <div className="mt-5 grid gap-3">
                  {point.booking_mode !== "none" ? (
                    <Link className="inline-flex min-h-12 w-full items-center justify-center rounded-xl border border-brand bg-brand px-5 py-3 text-center text-sm font-semibold text-white no-underline transition-colors hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/20" href={`/services/${point.id}/booking`}>
                      Записаться онлайн
                    </Link>
                  ) : point.phone ? (
                    <a className="inline-flex min-h-12 w-full items-center justify-center rounded-xl border border-brand bg-brand px-5 py-3 text-center text-sm font-semibold text-white no-underline transition-colors hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/20" href={`tel:${phone}`}>
                      Позвонить в сервис
                    </a>
                  ) : null}
                  {point.phone && point.booking_mode !== "none" && (
                    <a className="inline-flex min-h-12 w-full items-center justify-center rounded-xl border border-line bg-white px-5 py-3 text-center text-sm font-semibold text-ink no-underline transition-colors hover:border-brand/30 hover:bg-brand-soft focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/15" href={`tel:${phone}`}>
                      Позвонить
                    </a>
                  )}
                </div>

                {point.claim_status === "claimed" && (
                  <div className="mt-5 grid gap-1 rounded-2xl bg-success-soft p-4 text-sm text-success">
                    <strong className="font-semibold">Карточкой управляет владелец</strong>
                    <span className="leading-5">Контакты и режим работы обновляет сам сервис</span>
                  </div>
                )}

                <dl className="mt-5">
                  {point.phone && (
                    <div className="grid gap-1.5 border-t border-line py-4">
                      <dt className="text-xs font-semibold uppercase tracking-[0.06em] text-muted">Телефон</dt>
                      <dd className="break-words text-[15px] font-medium">
                        <a className="inline-flex min-h-11 items-center transition-colors hover:text-brand" href={`tel:${phone}`}>{point.phone}</a>
                      </dd>
                    </div>
                  )}
                  {website && (
                    <div className="grid gap-1.5 border-t border-line py-4">
                      <dt className="text-xs font-semibold uppercase tracking-[0.06em] text-muted">Сайт</dt>
                      <dd className="break-words text-[15px] font-medium">
                        <a className="inline-flex min-h-11 items-center text-brand underline decoration-brand/30 underline-offset-4 transition-colors hover:text-brand-dark" href={website} target="_blank" rel="noreferrer">
                          Открыть сайт организации
                        </a>
                      </dd>
                    </div>
                  )}
                  <div className="grid gap-1.5 border-t border-line py-4">
                    <dt className="text-xs font-semibold uppercase tracking-[0.06em] text-muted">Адрес</dt>
                    <dd className="break-words text-[15px] leading-6">{address || "Адрес не указан"}</dd>
                  </div>
                  <div className="grid gap-2 border-t border-line pt-4">
                    <dt className="text-xs font-semibold uppercase tracking-[0.06em] text-muted">Часы работы</dt>
                    <dd className="min-w-0 text-[15px] leading-6">
                      <OpeningHours openingHours={point.opening_hours} rules={point.opening_hours_rules} fallback="Уточните по телефону" shortLabels />
                    </dd>
                  </div>
                </dl>
              </section>

              <section className="mt-4 rounded-3xl border border-line bg-white p-5 shadow-card sm:p-6" aria-labelledby="service-facts">
                <h2 className="text-xl font-bold tracking-[-0.02em] text-ink" id="service-facts">Дополнительно</h2>
                <dl className="mt-5 grid gap-4 text-sm">
                  <div className="grid gap-1.5">
                    <dt className="text-xs font-semibold uppercase tracking-[0.06em] text-muted">Онлайн-запись</dt>
                    <dd>{point.booking_mode === "none" ? "Недоступна" : bookingModeLabel(point.booking_mode)}</dd>
                  </div>
                  <div className="grid gap-1.5">
                    <dt className="text-xs font-semibold uppercase tracking-[0.06em] text-muted">Данные обновлены</dt>
                    <dd>{updatedAt}</dd>
                  </div>
                </dl>
                <div className="mt-3 flex flex-wrap gap-x-4 text-sm font-semibold text-brand" aria-label="Открыть местоположение на карте">
                  <a className="inline-flex min-h-11 items-center underline decoration-brand/30 underline-offset-4" href={yandexMap} target="_blank" rel="noreferrer">Яндекс Карты</a>
                  <a className="inline-flex min-h-11 items-center underline decoration-brand/30 underline-offset-4" href={osmMap} target="_blank" rel="noreferrer">OpenStreetMap</a>
                </div>
              </section>

              <div className="mt-4 break-words px-1 text-xs leading-5 text-muted">
                Данные: {point.source_attribution || `каталог ${appConfig.name}`}.{" "}
                {source && (
                  <a className="inline-flex min-h-11 items-center font-medium text-brand underline decoration-brand/30 underline-offset-4" href={source} target="_blank" rel="noreferrer">
                    Открыть источник
                  </a>
                )}
              </div>

              {point.claim_status !== "claimed" && (
                <div className="mt-5 rounded-2xl bg-brand-soft p-5">
                  <p className="text-sm font-medium text-brand-deep">Это ваш сервис?</p>
                  <Link className="mt-1 inline-flex min-h-11 items-center font-semibold text-brand underline decoration-brand/30 underline-offset-4 transition-colors hover:text-brand-dark" href={`/services/${point.id}/claim`}>
                    Подтвердить управление
                  </Link>
                </div>
              )}
            </aside>

            <div className="min-w-0 lg:col-start-1 lg:row-start-2 lg:pt-9">
              <section className="border-b border-line pb-8" aria-labelledby="service-about">
                <h2 className="text-xl font-bold tracking-[-0.02em] text-ink sm:text-2xl" id="service-about">О сервисе</h2>
                <p className="mt-4 whitespace-pre-wrap break-words text-[15px] leading-7 text-muted sm:text-base">
                  {point.description ||
                    `${CATEGORY_LABELS[point.category]} в городе. Владелец карточки ещё не добавил описание и перечень работ.`}
                </p>
                {point.brand && <p className="mt-4 text-sm font-medium text-ink">Бренд: {point.brand}</p>}
              </section>

              <section className="border-b border-line py-8" aria-labelledby="service-specializations">
                <h2 className="text-xl font-bold tracking-[-0.02em] text-ink sm:text-2xl" id="service-specializations">Виды работ</h2>
                {specializations.length > 0 ? (
                  <ul className="mt-4 flex flex-wrap gap-2" aria-label="Виды работ сервиса">
                    {specializations.map((tag) => (
                      <li className="rounded-full bg-brand-soft px-3.5 py-1.5 text-sm font-medium text-brand-dark" key={tag.slug}>
                        {tag.name_ru}
                      </li>
                    ))}
                  </ul>
                ) : (
                  <p className="mt-4 rounded-2xl border border-dashed border-line bg-white p-5 text-sm leading-6 text-muted sm:p-6 sm:text-base">
                    Виды работ пока не указаны.
                  </p>
                )}
              </section>

              {vehicleMakes.length > 0 && (
                <section className="border-b border-line py-8" aria-labelledby="service-vehicle-makes">
                  <h2 className="text-xl font-bold tracking-[-0.02em] text-ink sm:text-2xl" id="service-vehicle-makes">Обслуживаемые марки</h2>
                  <ul className="mt-4 flex flex-wrap gap-2" aria-label="Обслуживаемые марки автомобилей">
                    {vehicleMakes.map((tag) => (
                      <li className="rounded-full bg-brand-soft px-3.5 py-1.5 text-sm font-medium text-brand-dark" key={tag.slug}>
                        {tag.name_ru}
                      </li>
                    ))}
                  </ul>
                </section>
              )}

              <ServiceOffers offers={point.services ?? []} phone={phone} />
            </div>
          </div>
        </div>
      </main>
      <SiteFooter loggedIn={Boolean(user)} />
    </>
  );
}
