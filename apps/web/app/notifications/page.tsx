import type { Metadata } from "next";
import { CabinetLayout } from "@/app/cabinet/cabinet-layout";
import { NotificationsPage } from "@/features/notifications/notifications-page";

export const metadata: Metadata = { title: "Уведомления", robots: { index: false } };

export default function Page() {
  return (
    <CabinetLayout path="/notifications" loginTitle="Войдите, чтобы увидеть уведомления" loginText="Ответы сервисов, напоминания о визитах и обслуживании." narrow>
      {() => <NotificationsPage />}
    </CabinetLayout>
  );
}
