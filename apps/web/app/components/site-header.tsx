"use client";

import Image from "next/image";
import { appConfig } from "../../config/app";
import Link from "next/link";
import { usePathname } from "next/navigation";
import LogoutButton from "./logout-button";

const NAV_LINK =
  "inline-flex min-h-10 shrink-0 items-center rounded-lg px-3 py-2 text-sm font-medium text-muted no-underline transition hover:bg-canvas hover:text-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand";
const ACTIVE_NAV_LINK = "bg-brand-soft font-bold text-brand-dark hover:bg-brand-soft hover:text-brand";

export default function SiteHeader({ loggedIn = false }: { loggedIn?: boolean }) {
  const pathname = usePathname();
  const items = [
    { href: "/#catalog-results", label: "Каталог", active: pathname === "/" || /^\/services\/[^/]+(?:\/claim)?$/.test(pathname) },
    { href: "/garage", label: "Мой гараж", active: pathname.startsWith("/garage") },
    { href: "/local/bookings", label: "Записи", active: pathname.startsWith("/local/bookings") || /^\/services\/[^/]+\/booking$/.test(pathname) },
    { href: "/cabinet", label: "Кабинет сервиса", active: pathname.startsWith("/cabinet") },
    { href: "/for-business", label: "Для бизнеса", active: pathname.startsWith("/for-business") },
  ];

  return (
    <header className="relative z-[1100] border-b border-line bg-white font-sans text-ink">
      <div className="mx-auto flex w-full max-w-[1376px] flex-wrap items-center justify-between gap-x-4 gap-y-2 px-4 py-3 sm:px-6 lg:min-h-[76px] lg:flex-nowrap lg:py-0 lg:px-8">
        <Link className="inline-flex shrink-0 items-center gap-2.5 rounded-lg text-ink no-underline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-brand" href="/" aria-label={`${appConfig.domain} — на главную`}>
          <Image className="h-auto w-14 object-contain sm:w-16" src="/passat-sticker.webp" width={64} height={29} priority alt="" />
          <span className="text-[22px] font-extrabold tracking-[-0.045em]">{appConfig.domain}</span>
        </Link>
        <nav className="flex w-full min-w-0 items-center gap-1 overflow-x-auto pb-1 [contain:inline-size] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden sm:w-auto sm:justify-end sm:gap-1.5 sm:overflow-visible sm:pb-0 lg:w-auto" aria-label="Основная навигация">
          {items.map((item) => (
            <Link className={`${NAV_LINK} ${item.active ? ACTIVE_NAV_LINK : ""}`} href={item.href} aria-current={item.active ? "page" : undefined} key={item.label}>{item.label}</Link>
          ))}
          {loggedIn ? <LogoutButton /> : (
            <Link className="ml-1 inline-flex min-h-11 shrink-0 items-center justify-center rounded-xl border border-line bg-white px-4 py-2 text-sm font-bold text-ink no-underline transition hover:border-brand/30 hover:bg-brand-soft hover:text-brand-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand" href="/login">Войти</Link>
          )}
        </nav>
      </div>
    </header>
  );
}
