import type { Metadata } from "next";
import { CabinetLayout } from "@/app/cabinet/cabinet-layout";
import { FavoritesPage } from "@/features/favorites/favorites-page";

export const metadata: Metadata = { title: "Избранное", robots: { index: false } };

export default function Page() {
  return (
    <CabinetLayout path="/favorites" loginTitle="Войдите, чтобы увидеть избранное" loginText="Сохранённые сервисы будут под рукой на любом устройстве.">
      {() => <FavoritesPage />}
    </CabinetLayout>
  );
}
