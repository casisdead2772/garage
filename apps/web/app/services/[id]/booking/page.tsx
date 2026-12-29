import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import SiteFooter from "@/app/components/site-footer";
import SiteHeader from "@/app/components/site-header";
import { BookingApp } from "@/features/booking/booking-app";
import { currentUser } from "@/lib/auth";
import { displayName, formatAddress } from "@/lib/auto-service-points";
import { getAutoServicePoint } from "@/lib/server-api";

export const metadata: Metadata = {
  title: "Онлайн-запись",
  description: "Выберите доступный слот или оставьте заявку на удобное время в автосервисе.",
};

export default async function BookingPage({ params, searchParams }: PageProps<"/services/[id]/booking">) {
  const { id } = await params;
  const query = await searchParams;
  const single = (value: string | string[] | undefined) => typeof value === "string" ? value : undefined;
  const [point, user] = await Promise.all([getAutoServicePoint(id), currentUser()]);
  if (!point) notFound();

  return (
    <>
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-[70vh] bg-canvas py-6 text-ink sm:py-8 lg:py-10">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-[1312px] sm:w-[calc(100%-3rem)]">
          <nav className="flex min-w-0 items-center gap-2 text-sm text-muted" aria-label="Хлебные крошки">
            <Link className="font-medium text-muted transition-colors hover:text-brand" href="/">Каталог</Link>
            <span aria-hidden="true">/</span>
            <Link className="min-w-0 truncate leading-[2.75rem] font-medium text-muted transition-colors hover:text-brand" href={`/services/${point.id}`}>{displayName(point)}</Link>
            <span aria-hidden="true">/</span>
            <span aria-current="page">Запись</span>
          </nav>
          <header className="mt-4">
            <h1 className="text-3xl font-extrabold leading-tight tracking-[-0.04em] sm:text-4xl">{displayName(point)}</h1>
            <p className="mt-3 text-sm leading-6 text-muted sm:text-base">
              {formatAddress(point.address, point.city) || "Адрес не указан"}
            </p>
          </header>
          <BookingApp
            point={point}
            contact={user && { name: user.display_name, phone: user.phone }}
            initialServiceId={single(query.service_id)}
            initialVehicleId={single(query.vehicle_id)}
            initialStartsAt={single(query.starts_at)}
            initialDate={single(query.date)}
          />
        </div>
      </main>
      <SiteFooter />
    </>
  );
}
