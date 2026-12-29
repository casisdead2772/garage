import type { Metadata } from "next";
import { CabinetLayout, param } from "@/app/cabinet/cabinet-layout";
import { ConnectApp } from "@/features/cabinet/connect/connect-app";

export const metadata: Metadata = { title: "Подключить сервис", robots: { index: false } };

export default async function Page({ searchParams }: PageProps<"/cabinet/connect">) {
  const query = await searchParams;
  const params = { q: param(query.q), point: param(query.point), new: param(query.new) };
  return (
    <CabinetLayout
      path="/cabinet/connect"
      params={params}
      narrow
      loginTitle="Подключите свой сервис"
      loginText="Сначала войдите по своему номеру телефона. Затем найдите сервис в каталоге или создайте новый."
    >
      {() => <ConnectApp query={params.q} pointId={params.point} creating={params.new === "1"} />}
    </CabinetLayout>
  );
}
