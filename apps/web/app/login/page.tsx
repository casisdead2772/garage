import type { Metadata } from "next";
import { appConfig } from "../../config/app";
import LoginForm from "../components/login-form";
import SiteFooter from "../components/site-footer";
import SiteHeader from "../components/site-header";

export const metadata: Metadata = { title: "Вход" };

export default async function LoginPage({ searchParams }: PageProps<"/login">) {
  const params = await searchParams;
  const requested = Array.isArray(params.next) ? params.next[0] : params.next;
  const nextPath = requested?.startsWith("/") && !requested.startsWith("//") ? requested : "/";

  return (
    <>
      <SiteHeader />
      <main id="main" className="min-h-screen bg-canvas px-4 py-8 text-ink sm:px-6 sm:py-12 lg:py-16">
        <div className="mx-auto w-full max-w-5xl">
          <div className="grid overflow-hidden rounded-3xl border border-line bg-white shadow-card lg:grid-cols-[0.95fr_1.05fr]">
            <section className="relative overflow-hidden bg-brand-deep p-7 text-white sm:p-10 lg:p-12" aria-labelledby="login-title">
              <div className="absolute -right-20 -top-20 size-64 rounded-full border border-white/10" aria-hidden="true" />
              <div className="absolute -right-8 -top-8 size-40 rounded-full border border-white/10" aria-hidden="true" />
              <div className="relative">
                <p className="text-xs font-bold uppercase tracking-[0.14em] text-white/70">Личный кабинет {appConfig.name}</p>
                <h1 className="mt-5 max-w-md text-3xl font-extrabold leading-tight tracking-[-0.035em] sm:text-4xl" id="login-title">
                  Ваш автомобиль и его обслуживание — в одном месте
                </h1>
                <p className="mt-5 max-w-md text-sm leading-7 text-white/75 sm:text-base">
                  Войдите по номеру телефона, чтобы открыть личный гараж, записи и заявки на управление карточками.
                </p>
                <ul className="mt-8 grid gap-3 text-sm text-white/85">
                  {["Без пароля", "Одноразовый код", "Переход к нужной странице после входа"].map((item) => (
                    <li className="flex items-center gap-3" key={item}>
                      <span className="inline-flex size-6 shrink-0 items-center justify-center rounded-full bg-white/10 text-xs" aria-hidden="true">✓</span>
                      {item}
                    </li>
                  ))}
                </ul>
              </div>
            </section>
            <section className="p-6 sm:p-10 lg:p-12" aria-label="Форма входа">
              <LoginForm nextPath={nextPath} />
            </section>
          </div>
          <p className="mx-auto mt-6 max-w-xl text-center text-xs leading-5 text-muted sm:text-sm">
            Вход нужен для личного гаража, записи и управления заявками.
          </p>
        </div>
      </main>
      <SiteFooter />
    </>
  );
}
