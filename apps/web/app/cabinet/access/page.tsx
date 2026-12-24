import type { Metadata } from "next";
import { CabinetLayout, param } from "@/app/cabinet/cabinet-layout";
import { AccessPage } from "@/features/cabinet/access/access-page";

export const metadata: Metadata = { title: "Доступ к сервису", robots: { index: false } };

export default async function Page({ searchParams }: PageProps<"/cabinet/access">) {
  const pointId = param((await searchParams).point_id);
  return <CabinetLayout path="/cabinet/access" params={{ point_id: pointId }}>{(user) => <AccessPage pointId={pointId} userId={user.id} />}</CabinetLayout>;
}
