import type { Metadata } from "next";
import { CabinetLayout, param } from "@/app/cabinet/cabinet-layout";
import { Today } from "@/features/cabinet/today";

export const metadata: Metadata = { title: "Кабинет сервиса", robots: { index: false } };

export default async function Page({ searchParams }: PageProps<"/cabinet">) {
  const pointId = param((await searchParams).point_id);
  return <CabinetLayout path="/cabinet" params={{ point_id: pointId }}>{() => <Today pointId={pointId} />}</CabinetLayout>;
}
