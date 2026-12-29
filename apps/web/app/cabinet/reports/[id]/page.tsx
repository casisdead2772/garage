import type { Metadata } from "next";
import { CabinetLayout, param } from "@/app/cabinet/cabinet-layout";
import { ReportEditor } from "@/features/reports/report-editor";

export const metadata: Metadata = { title: "Отчёт о работе", robots: { index: false } };

export default async function Page({ params, searchParams }: PageProps<"/cabinet/reports/[id]">) {
  const [{ id }, search] = await Promise.all([params, searchParams]);
  const pointId = param(search.point_id);
  return <CabinetLayout path={`/cabinet/reports/${id}`} params={{ point_id: pointId }}>{() => <ReportEditor pointId={pointId} reportId={id} />}</CabinetLayout>;
}
