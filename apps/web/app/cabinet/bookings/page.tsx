import type { Metadata } from "next";
import SiteFooter from "@/app/components/site-footer";
import SiteHeader from "@/app/components/site-header";
import { ServiceBookingsApp } from "@/features/service-bookings/service-bookings-app";
import { currentUser } from "@/lib/auth";

export const metadata: Metadata = {
  title: "Записи клиентов",
  description: "Заявки и записи клиентов автосервиса.",
  robots: { index: false },
};

export default async function ServiceBookingsPage({ searchParams }: PageProps<"/cabinet/bookings">) {
  const [{ point_id: pointId }, user] = await Promise.all([searchParams, currentUser()]);
  return (
    <>
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-[70vh] bg-canvas py-8 text-ink sm:py-10">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-[1100px] sm:w-[calc(100%-3rem)]">
          <ServiceBookingsApp pointId={typeof pointId === "string" ? pointId.trim() : ""} />
        </div>
      </main>
      <SiteFooter loggedIn={Boolean(user)} />
    </>
  );
}
