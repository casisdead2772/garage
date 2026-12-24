import type { Metadata } from "next";
import Link from "next/link";
import GarageApp from "../components/garage-app";
import SiteFooter from "../components/site-footer";
import SiteHeader from "../components/site-header";
import { currentUser } from "../../lib/auth";

export const metadata: Metadata = {
  title: "Мой гараж",
  description: "История обслуживания автомобиля, расходы и напоминания о следующем ТО.",
};

export default async function GaragePage() {
  const user = await currentUser();

  return (
    <>
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-[70vh] bg-canvas py-6 font-sans text-ink sm:py-8 lg:py-10">
        <div className="mx-auto w-[calc(100%-2.5rem)] max-w-[1312px]">
          {user ? (
            <GarageApp />
          ) : (
            <section className="grid overflow-hidden rounded-3xl border border-line bg-white shadow-card lg:grid-cols-[minmax(0,1.15fr)_minmax(22rem,0.85fr)]">
              <div className="flex flex-col items-start justify-center p-6 sm:p-10 lg:p-14">
                <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Всё обслуживание в одном месте</p>
                <h1 className="mt-3 max-w-xl text-4xl font-extrabold leading-[1.08] tracking-[-0.045em] sm:text-5xl">Ваш личный гараж</h1>
                <p className="mt-5 max-w-xl leading-7 text-muted">
                  Сохраняйте записи о ТО и ремонте, отмечайте стоимость и получайте
                  понятные ориентиры следующего обслуживания по дате и пробегу.
                </p>
                <Link className="mt-7 inline-flex min-h-12 w-full items-center justify-center rounded-xl bg-brand px-5 py-3 text-center text-sm font-bold text-white no-underline transition-colors hover:bg-brand-dark focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-brand sm:w-auto" href="/login?next=%2Fgarage">
                  Войти и открыть гараж
                </Link>
              </div>
              <ul className="grid content-center gap-0 bg-brand-soft/60 p-6 sm:p-10 lg:p-12">
                <li className="grid gap-1.5 py-5 first:pt-0">
                  <strong className="font-bold">История без потерянных чеков</strong>
                  <span className="text-sm leading-6 text-muted">Работа, дата, пробег, цена и свои заметки.</span>
                </li>
                <li className="grid gap-1.5 border-t border-brand/10 py-5">
                  <strong className="font-bold">Следующее ТО</strong>
                  <span className="text-sm leading-6 text-muted">Например, замена масла через 8000 км или раз в год.</span>
                </li>
                <li className="grid gap-1.5 border-t border-brand/10 py-5 last:pb-0">
                  <strong className="font-bold">Несколько автомобилей</strong>
                  <span className="text-sm leading-6 text-muted">Отдельная история и расходы по каждому.</span>
                </li>
              </ul>
            </section>
          )}
        </div>
      </main>
      <SiteFooter loggedIn={Boolean(user)} />
    </>
  );
}
