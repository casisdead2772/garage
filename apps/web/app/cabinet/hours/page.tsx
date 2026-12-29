import type { Metadata } from "next";
import { CabinetLayout, param } from "@/app/cabinet/cabinet-layout";
import { HoursPage } from "@/features/cabinet/card-page";

export const metadata: Metadata = { title: "График работы", robots: { index: false } };

export default async function Page({ searchParams }: PageProps<"/cabinet/hours">) {
  const pointId = param((await searchParams).point_id);
  return <CabinetLayout path="/cabinet/hours" params={{ point_id: pointId }}>{() => <HoursPage pointId={pointId} />}</CabinetLayout>;
}
