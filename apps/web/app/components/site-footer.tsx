import Link from "next/link";
import { appConfig } from "@/config/app";
import { currentUser } from "@/lib/auth";
import { BottomBar } from "./site-nav";

export default async function SiteFooter({ loggedIn }: { loggedIn?: boolean }) {
  const authenticated = loggedIn ?? Boolean(await currentUser());
  const links = [
    { href: "/", label: "Поиск" },
    { href: "/garage", label: "Гараж" },
    { href: "/for-business", label: "Для бизнеса" },
    { href: "/cabinet/connect", label: "Подключить сервис" },
    ...(authenticated ? [] : [{ href: "/login", label: "Войти" }]),
  ];
  return (
    <>
      <footer className="bg-brand-deep py-8 text-white/75">
        <div className="mx-auto flex w-full max-w-[1376px] flex-wrap items-center justify-between gap-x-8 gap-y-3 px-4 sm:px-6 lg:px-8">
          <p className="text-sm">
            <strong className="mr-3 text-lg font-extrabold tracking-[-0.04em] text-white">{appConfig.domain}</strong>
            Каталог автосервисов города
          </p>
          <nav className="-mx-2 flex flex-wrap" aria-label="Дополнительная навигация">
            {links.map(({ href, label }) => (
              <Link className="inline-flex min-h-11 items-center rounded-lg px-2 text-sm text-white/75 underline-offset-4 hover:text-white hover:underline focus-visible:outline-white" href={href} key={href}>{label}</Link>
            ))}
          </nav>
          <p className="w-full border-t border-white/15 pt-4 text-xs leading-relaxed text-white/65">
            Стартовые карточки и картографические данные: © <a className="underline underline-offset-2 hover:text-white" href="https://www.openstreetmap.org/copyright" target="_blank" rel="noreferrer">OpenStreetMap contributors</a>, ODbL 1.0.
          </p>
        </div>
      </footer>
      <BottomBar />
    </>
  );
}
