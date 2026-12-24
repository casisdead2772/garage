import type { Metadata } from "next";
import { CabinetLayout, param } from "@/app/cabinet/cabinet-layout";
import { ServiceNotifications } from "@/features/notifications/service-notifications";

export const metadata: Metadata = { title: "Уведомления сервиса", robots: { index: false } };

export default async function Page({ searchParams }: PageProps<"/cabinet/notifications">) {
  const pointId = param((await searchParams).point_id);
  return <CabinetLayout path="/cabinet/notifications" params={{ point_id: pointId }}>{() => <ServiceNotifications pointId={pointId} />}</CabinetLayout>;
}
