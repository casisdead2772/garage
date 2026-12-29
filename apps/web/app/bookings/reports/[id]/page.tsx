import type { Metadata } from "next";
import { CabinetLayout } from "@/app/cabinet/cabinet-layout";
import { DriverReportPage } from "@/features/reports/driver-report";

export const metadata: Metadata = { title: "Отчёт о работе", robots: { index: false } };

export default async function Page({ params }: PageProps<"/bookings/reports/[id]">) {
  const { id } = await params;
  return (
    <CabinetLayout narrow path={`/bookings/reports/${id}`} loginTitle="Войдите, чтобы открыть отчёт" loginText="Отчёт виден только клиенту, которому его отправил сервис.">
      {() => <DriverReportPage reportId={id} />}
    </CabinetLayout>
  );
}
