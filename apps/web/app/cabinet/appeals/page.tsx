import type { Metadata } from "next";
import { CabinetLayout } from "@/app/cabinet/cabinet-layout";
import { AppealList } from "@/features/cabinet/appeals/appeal-list";

export const metadata: Metadata = { title: "Мои обращения", robots: { index: false } };

export default function Page() {
  return <CabinetLayout path="/cabinet/appeals" narrow>{() => <AppealList />}</CabinetLayout>;
}
