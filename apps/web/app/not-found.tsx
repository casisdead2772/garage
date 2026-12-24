import Link from "next/link";
import SiteFooter from "./components/site-footer";
import SiteHeader from "./components/site-header";

export default function NotFound() {
  return (
    <>
      <SiteHeader />
      <main id="main" className="grid min-h-screen place-items-center bg-canvas px-4 py-12 text-ink sm:px-6">
        <div className="w-full max-w-2xl rounded-3xl border border-line bg-white p-7 text-center shadow-card sm:p-10 lg:p-12">
          <p className="text-6xl font-extrabold tracking-[-0.06em] text-brand-soft" aria-hidden="true">404</p>
          <p className="mt-4 text-xs font-bold uppercase tracking-[0.14em] text-brand">Страница не найдена</p>
          <h1 className="mt-3 text-3xl font-extrabold leading-tight tracking-[-0.035em] sm:text-4xl">Карточка не найдена</h1>
          <p className="mx-auto mt-4 max-w-md text-sm leading-7 text-muted sm:text-base">Возможно, запись была удалена или ещё не опубликована в каталоге.</p>
          <Link className="mt-7 inline-flex min-h-12 items-center justify-center rounded-xl border border-brand bg-brand px-6 py-3 text-sm font-semibold text-white no-underline transition-colors hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/20" href="/">
            Вернуться в каталог
          </Link>
        </div>
      </main>
      <SiteFooter />
    </>
  );
}
