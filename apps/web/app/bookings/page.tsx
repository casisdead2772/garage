import type { Metadata } from "next";
import SiteFooter from "@/app/components/site-footer";
import SiteHeader from "@/app/components/site-header";
import { MyBookingsApp } from "@/features/my-bookings/my-bookings-app";
import { currentUser } from "@/lib/auth";

export const metadata: Metadata = {
  title: "Мои записи",
  description: "Предстоящие и прошедшие визиты в автосервисы.",
  robots: { index: false },
};

export default async function BookingsPage() {
  const user = await currentUser();
  return (
    <>
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-[70vh] bg-canvas py-8 text-ink sm:py-10">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-[1100px] sm:w-[calc(100%-3rem)]"><MyBookingsApp /></div>
      </main>
      <SiteFooter loggedIn={Boolean(user)} />
    </>
  );
}
