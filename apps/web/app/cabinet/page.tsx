import type { Metadata } from "next";
import Link from "next/link";
import CabinetApp from "../components/cabinet-app";
import UiIcon from "../components/ui-icon";
import SiteFooter from "../components/site-footer";
import SiteHeader from "../components/site-header";
import { currentUser } from "../../lib/auth";

export const metadata: Metadata = {
  title: "Кабинет сервиса",
  description: "Управление карточками и специализациями своих точек обслуживания.",
};

export default async function CabinetPage() {
  const user = await currentUser();

  return (
    <>
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-[70vh] bg-canvas py-8 text-ink sm:py-12 lg:py-16">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-[1312px] sm:w-[calc(100%-3rem)]">
          {user ? (
            <CabinetApp />
          ) : (
            <section className="relative mx-auto max-w-4xl overflow-hidden rounded-[28px] border border-line bg-white p-6 shadow-card sm:p-10 lg:p-12">
              <div className="absolute -right-20 -top-20 size-56 rounded-full bg-brand-soft" aria-hidden="true" />
              <div className="relative">
                <span className="mb-6 inline-flex size-12 items-center justify-center rounded-2xl bg-brand-soft text-brand">
                  <UiIcon name="wrench" size={24} />
                </span>
                <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Для владельцев и команды сервиса</p>
                <h1 className="mt-3 text-4xl font-bold leading-[1.08] tracking-[-0.045em] text-ink sm:text-5xl">Кабинет сервиса</h1>
                <p className="mt-5 max-w-2xl text-base leading-7 text-muted sm:text-lg">
                  Обновляйте контакты и часы работы, отправляйте специализации на подтверждение
                  и следите за решением по каждой заявке.
                </p>
                <div className="mt-8 flex flex-col items-stretch gap-4 sm:flex-row sm:items-center">
                  <Link className="inline-flex min-h-12 items-center justify-center rounded-xl border border-brand bg-brand px-5 py-3 text-center text-sm font-bold text-white transition hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand focus-visible:ring-offset-2" href="/login?next=%2Fcabinet">
                    Войти и открыть кабинет
                  </Link>
                  <Link className="inline-flex min-h-11 items-center justify-center rounded-lg px-2 text-sm font-bold text-brand underline-offset-4 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand focus-visible:ring-offset-2" href="/for-business">
                    Как получить доступ к карточке
                  </Link>
                </div>
              </div>
            </section>
          )}
        </div>
      </main>
      <SiteFooter loggedIn={Boolean(user)} />
    </>
  );
}
