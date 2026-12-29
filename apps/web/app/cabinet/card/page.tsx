import type { Metadata } from "next";
import { CabinetLayout, param } from "@/app/cabinet/cabinet-layout";
import { CardPage } from "@/features/cabinet/card-page";

export const metadata: Metadata = { title: "Карточка сервиса", robots: { index: false } };

export default async function Page({ searchParams }: PageProps<"/cabinet/card">) {
  const pointId = param((await searchParams).point_id);
  return <CabinetLayout path="/cabinet/card" params={{ point_id: pointId }}>{() => <CardPage pointId={pointId} />}</CabinetLayout>;
}
