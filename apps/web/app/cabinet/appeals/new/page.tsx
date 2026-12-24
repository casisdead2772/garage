import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { CabinetLayout, param } from "@/app/cabinet/cabinet-layout";
import { AppealForm } from "@/features/cabinet/appeals/appeal-form";

export const metadata: Metadata = { title: "Обращение о сервисе", robots: { index: false } };

export default async function Page({ searchParams }: PageProps<"/cabinet/appeals/new">) {
  const pointId = param((await searchParams).point);
  if (!pointId) redirect("/cabinet/connect");
  return <CabinetLayout path="/cabinet/appeals/new" params={{ point: pointId }} narrow>{() => <AppealForm pointId={pointId} />}</CabinetLayout>;
}
