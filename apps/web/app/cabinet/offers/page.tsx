import type { Metadata } from "next";
import { CabinetLayout, param } from "@/app/cabinet/cabinet-layout";
import { OffersPage } from "@/features/cabinet/card-page";

export const metadata: Metadata = { title: "Услуги и цены", robots: { index: false } };

export default async function Page({ searchParams }: PageProps<"/cabinet/offers">) {
  const pointId = param((await searchParams).point_id);
  return <CabinetLayout path="/cabinet/offers" params={{ point_id: pointId }}>{() => <OffersPage pointId={pointId} />}</CabinetLayout>;
}
