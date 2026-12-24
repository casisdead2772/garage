import type { Metadata } from "next";
import { appConfig } from "../../config/app";
import Link from "next/link";
import SiteFooter from "../components/site-footer";
import SiteHeader from "../components/site-header";

export const metadata: Metadata = {
  title: "Для автосервисов",
  description: `Управление карточкой автосервиса и онлайн-записью в ${appConfig.name}.`,
};

const steps = [
  ["Найдите карточку", "Проверьте адрес и контакты своей точки обслуживания в каталоге."],
  ["Подтвердите право управления", "Заявка проходит проверку по телефону компании, документу или вручную."],
  ["Откройте кабинет сервиса", "После подтверждения обновляйте профиль и отправляйте специализации на проверку в кабинете сервиса."],
];

export default function ForBusinessPage() {
  return (
    <>
      <SiteHeader />
      <main id="main" className="min-h-screen bg-canvas py-8 text-ink sm:py-12 lg:py-16">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-[1216px] sm:w-[calc(100%-3rem)]">
          <section className="relative overflow-hidden rounded-3xl bg-brand-deep px-6 py-10 text-white sm:px-10 sm:py-14 lg:px-16 lg:py-16">
            <div className="absolute -right-24 -top-28 size-80 rounded-full border border-white/10" aria-hidden="true" />
            <div className="absolute -right-10 -top-12 size-52 rounded-full border border-white/10" aria-hidden="true" />
            <div className="relative max-w-3xl">
              <p className="text-xs font-bold uppercase tracking-[0.14em] text-white/70">{appConfig.domain} для бизнеса</p>
              <h1 className="mt-5 text-3xl font-extrabold leading-tight tracking-[-0.04em] sm:text-4xl lg:text-5xl">
                Ваш сервис — в едином каталоге города
              </h1>
              <p className="mt-5 max-w-2xl text-sm leading-7 text-white/75 sm:text-base">
                Актуальная карточка помогает клиентам найти вас и понять, как связаться.
                Управление открывается только после проверки, поэтому посторонний не сможет изменить данные.
              </p>
              <div className="mt-8 flex flex-col gap-3 sm:flex-row sm:flex-wrap">
                <Link className="inline-flex min-h-12 items-center justify-center rounded-xl border border-white bg-white px-5 py-3 text-center text-sm font-semibold text-brand-deep no-underline transition-colors hover:bg-brand-soft focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-white/25" href="/cabinet">
                  Открыть кабинет сервиса
                </Link>
                <Link className="inline-flex min-h-12 items-center justify-center rounded-xl border border-white/30 bg-transparent px-5 py-3 text-center text-sm font-semibold text-white no-underline transition-colors hover:border-white/50 hover:bg-white/10 focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-white/25" href="/">
                  Найти свою карточку
                </Link>
              </div>
            </div>
          </section>

          <ol className="mt-8 grid gap-4 md:grid-cols-3 lg:mt-10 lg:gap-6">
            {steps.map(([title, description], index) => (
              <li className="rounded-3xl border border-line bg-white p-6 shadow-card sm:p-7" key={title}>
                <span className="inline-flex size-10 items-center justify-center rounded-full bg-brand-soft text-sm font-bold text-brand">
                  {index + 1}
                </span>
                <h2 className="mt-5 text-xl font-bold tracking-[-0.02em]">{title}</h2>
                <p className="mt-3 text-sm leading-6 text-muted">{description}</p>
              </li>
            ))}
          </ol>

          <section className="mt-6 grid gap-5 rounded-3xl border border-line bg-white p-6 sm:p-8 lg:grid-cols-2 lg:items-center lg:gap-12 lg:p-10" aria-labelledby="business-booking-title">
            <div>
              <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Два режима записи</p>
              <h2 className="mt-3 text-2xl font-bold tracking-[-0.025em] sm:text-3xl" id="business-booking-title">Слоты или заявка на приёмку</h2>
            </div>
            <p className="text-sm leading-7 text-muted sm:text-base">
              Сервис сможет принимать запись на конкретное свободное время либо подтверждать желаемый
              интервал вручную. Формы подключаются после защищённой аутентификации и API заявок.
            </p>
          </section>
        </div>
      </main>
      <SiteFooter />
    </>
  );
}
