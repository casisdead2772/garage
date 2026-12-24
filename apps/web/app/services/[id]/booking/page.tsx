import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import BookingApp from "../../../components/booking-app";
import SiteFooter from "../../../components/site-footer";
import SiteHeader from "../../../components/site-header";
import { displayName, formatAddress } from "../../../../lib/auto-service-points";
import { getAutoServicePoint } from "../../../../lib/server-api";

export const metadata: Metadata = {
  title: "Онлайн-запись",
  description: "Выберите доступный слот или оставьте заявку на удобное время в автосервисе.",
};

export default async function BookingPage({ params }: PageProps<"/services/[id]/booking">) {
  const { id } = await params;
  const point = await getAutoServicePoint(id);
  if (!point) notFound();

  return (
    <>
      <SiteHeader />
      <main id="main" className="min-h-[70vh] bg-canvas py-6 text-ink sm:py-8 lg:py-10">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-[1100px] sm:w-[calc(100%-3rem)]">
          <nav className="flex min-w-0 flex-wrap items-center gap-2 text-sm text-muted" aria-label="Хлебные крошки">
            <Link className="font-medium text-muted transition-colors hover:text-brand" href="/">Каталог</Link>
            <span className="text-line" aria-hidden="true">/</span>
            <Link className="font-medium text-muted transition-colors hover:text-brand" href={`/services/${point.id}`}>{displayName(point)}</Link>
            <span className="text-line" aria-hidden="true">/</span>
            <span aria-current="page">Запись</span>
          </nav>
          <header className="mt-7">
            <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Онлайн-запись</p>
            <h1 className="mt-3 text-3xl font-extrabold leading-tight tracking-[-0.04em] sm:text-4xl">{displayName(point)}</h1>
            <p className="mt-3 text-sm leading-6 text-muted sm:text-base">
              {formatAddress(point.address, point.city) || "Адрес не указан"}
              {point.time_zone ? ` · время сервиса: ${point.time_zone}` : ""}
            </p>
          </header>
          <BookingApp point={point} />
        </div>
      </main>
      <SiteFooter />
    </>
  );
}
