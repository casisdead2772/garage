"use client";

import Link from "next/link";

export default function ErrorPage({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return (
    <main id="main" className="grid min-h-screen place-items-center bg-canvas px-4 py-12 text-ink sm:px-6">
      <div className="w-full max-w-2xl rounded-3xl border border-line bg-white p-7 text-center shadow-card sm:p-10 lg:p-12">
        <span className="mx-auto inline-flex size-14 items-center justify-center rounded-full bg-brand-soft text-2xl font-bold text-brand" aria-hidden="true">!</span>
        <p className="mt-6 text-xs font-bold uppercase tracking-[0.14em] text-brand">Ошибка загрузки</p>
        <h1 className="mt-3 text-3xl font-extrabold leading-tight tracking-[-0.035em] sm:text-4xl">Не удалось открыть страницу</h1>
        <p className="mx-auto mt-4 max-w-md text-sm leading-7 text-muted sm:text-base">Попробуйте повторить запрос или вернуться к списку автосервисов.</p>
        <div className="mt-7 flex flex-col justify-center gap-3 sm:flex-row">
          <button className="inline-flex min-h-12 items-center justify-center rounded-xl border border-brand bg-brand px-6 py-3 text-sm font-semibold text-white transition-colors hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/20" type="button" onClick={reset}>
            Повторить
          </button>
          <Link className="inline-flex min-h-12 items-center justify-center rounded-xl border border-line bg-white px-6 py-3 text-sm font-semibold text-ink no-underline transition-colors hover:border-brand/30 hover:bg-brand-soft focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/15" href="/">
            В каталог
          </Link>
        </div>
      </div>
    </main>
  );
}
