import type { Metadata } from "next";
import LocalBookingsApp from "../../components/local-bookings-app";
import MyBookingsApp from "../../components/my-bookings-app";
import SiteFooter from "../../components/site-footer";
import SiteHeader from "../../components/site-header";
import { currentUser } from "../../../lib/auth";

export const metadata: Metadata = {
  title: "Мои записи",
  description: "Заявки и подтверждённые бронирования в автосервисах.",
};

export default async function LocalBookingsPage({ searchParams }: PageProps<"/local/bookings">) {
  const query = await searchParams;
  const pointId = typeof query.point_id === "string" ? query.point_id : "";
  const user = await currentUser();

  return (
    <>
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-[70vh] bg-canvas py-8 text-ink sm:py-10 lg:py-12">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-[1312px] sm:w-[calc(100%-3rem)]">
          {pointId ? <LocalBookingsApp key={pointId} initialPointId={pointId} /> : <MyBookingsApp />}
        </div>
      </main>
      <SiteFooter />
    </>
  );
}
