import Link from "next/link";
import { appConfig } from "../../config/app";

const FOOTER_LINK =
  "rounded text-sm text-white/70 no-underline transition hover:text-white hover:underline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-white";

export default function SiteFooter({ loggedIn = false }: { loggedIn?: boolean }) {
  return (
    <footer className="bg-brand-deep py-8 font-sans text-white/70">
      <div className="mx-auto flex w-full max-w-[1376px] flex-wrap items-center justify-between gap-x-8 gap-y-4 px-4 sm:px-6 lg:px-8">
        <p className="text-sm"><strong className="mr-2 text-lg font-extrabold tracking-[-0.04em] text-white">{appConfig.domain}</strong>Каталог автосервисов города</p>
        <nav className="flex flex-wrap gap-x-5 gap-y-2" aria-label="Дополнительная навигация">
          <Link className={FOOTER_LINK} href="/garage">Мой гараж</Link>
          <Link className={FOOTER_LINK} href="/for-business">Для бизнеса</Link>
          <Link className={FOOTER_LINK} href={loggedIn ? "/garage" : "/login"}>{loggedIn ? "Аккаунт" : "Войти"}</Link>
        </nav>
        <p className="w-full border-t border-white/10 pt-4 text-xs leading-relaxed text-white/50">
          Стартовые карточки и картографические данные: © OpenStreetMap contributors, ODbL 1.0.
        </p>
      </div>
    </footer>
  );
}
