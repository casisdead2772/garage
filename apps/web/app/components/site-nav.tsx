"use client";

import { useQuery } from "@tanstack/react-query";
import { Bell, CalendarDays, CarFront, CircleUserRound, Heart, Search, Store, type LucideIcon } from "lucide-react";
import Link from "next/link";
import { usePathname, useSearchParams } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Sheet } from "@/components/ui/dialog";
import { apiRequest } from "@/lib/api-client";
import { cn } from "@/lib/cn";
import { NotificationBell } from "@/features/notifications/notification-bell";
import LogoutButton from "./logout-button";

type NavItem = { href: string; label: string; icon: LucideIcon; active: (path: string) => boolean };

const DRIVER_ITEMS: NavItem[] = [
  { href: "/", label: "Поиск", icon: Search, active: (path) => path === "/" || /^\/services\/[^/]+$/.test(path) },
  { href: "/garage", label: "Гараж", icon: CarFront, active: (path) => path.startsWith("/garage") },
  { href: "/bookings", label: "Записи", icon: CalendarDays, active: (path) => path.startsWith("/bookings") || /^\/services\/[^/]+\/booking$/.test(path) },
];

const CABINET_SECTIONS = [
  { label: "Сегодня", pages: [{ href: "/cabinet", label: "Сегодня" }] },
  { label: "Записи", pages: [{ href: "/cabinet/bookings", label: "Записи клиентов" }, { href: "/cabinet/reports", label: "Отчёты" }] },
  {
    label: "Сервис",
    pages: [
      { href: "/cabinet/card", label: "Карточка" },
      { href: "/cabinet/offers", label: "Услуги и цены" },
      { href: "/cabinet/hours", label: "График" },
      { href: "/cabinet/access", label: "Доступ" },
      { href: "/cabinet/notifications", label: "Уведомления" },
    ],
  },
];

const menuLink = "flex min-h-12 items-center gap-3 rounded-xl px-3 text-base font-medium text-ink no-underline transition hover:bg-canvas";

function ProfileMenu({ phone }: { phone: string }) {
  const [open, setOpen] = useState(false);
  const summary = useQuery({
    queryKey: ["cabinet", "summary"],
    queryFn: () => apiRequest<{ points: number; invitations: number }>("/api/service/summary"),
    enabled: open,
  });
  // The cabinet of a person without services offers to connect one, so it is a safe default.
  const connect = summary.data?.points === 0 && summary.data.invitations === 0;
  const close = () => setOpen(false);

  return (
    <Sheet
      open={open}
      onOpenChange={setOpen}
      title="Профиль"
      description={phone}
      trigger={<Button variant="ghost" size="icon" aria-label="Открыть профиль"><CircleUserRound className="size-6" aria-hidden="true" /></Button>}
      footer={<LogoutButton block />}
    >
      <nav className="grid gap-1" aria-label="Профиль">
        {DRIVER_ITEMS.map(({ href, label, icon: Icon }) => (
          <Link className={cn(menuLink, "lg:hidden")} href={href} onClick={close} key={href}><Icon className="size-5" aria-hidden="true" />{label}</Link>
        ))}
        <Link className={menuLink} href="/favorites" onClick={close}><Heart className="size-5" aria-hidden="true" />Избранное</Link>
        <Link className={menuLink} href="/notifications" onClick={close}><Bell className="size-5" aria-hidden="true" />Уведомления</Link>
        <Link className={menuLink} href={connect ? "/cabinet/connect" : "/cabinet"} onClick={close}>
          <Store className="size-5" aria-hidden="true" />{connect ? "Подключить сервис" : "Мои сервисы"}
          {Boolean(summary.data?.invitations) && <span className="ml-auto text-sm font-semibold text-brand">Вас пригласили</span>}
        </Link>
      </nav>
    </Sheet>
  );
}

function LoginLink() {
  const pathname = usePathname();
  const search = useSearchParams().toString();
  if (pathname === "/login") return null;
  const next = search ? `${pathname}?${search}` : pathname;
  return <Button asChild size="sm" variant="secondary"><Link href={`/login?next=${encodeURIComponent(next)}`}>Войти</Link></Button>;
}

/** `phone` is null for a visitor who has not signed in. */
export default function SiteNav({ phone }: { phone: string | null }) {
  const pathname = usePathname();
  return (
    <div className="flex items-center gap-2">
      <nav className="hidden items-center gap-1 lg:flex" aria-label="Основная навигация">
        {DRIVER_ITEMS.map(({ href, label, active }) => (
          <Link
            key={href}
            href={href}
            aria-current={active(pathname) ? "page" : undefined}
            className={cn("inline-flex min-h-10 items-center rounded-lg px-3 text-sm font-medium text-muted no-underline transition hover:bg-canvas hover:text-ink", active(pathname) && "bg-brand-soft font-semibold text-brand-dark hover:bg-brand-soft hover:text-brand-dark")}
          >
            {label}
          </Link>
        ))}
      </nav>
      {phone ? (
        <div className="flex items-center">
          <NotificationBell />
          <ProfileMenu phone={phone} />
        </div>
      ) : (
        <>
          <Link className="hidden min-h-11 items-center rounded-lg px-3 text-sm font-medium text-muted no-underline hover:bg-canvas hover:text-ink sm:inline-flex" href="/for-business">Для бизнеса</Link>
          <LoginLink />
        </>
      )}
    </div>
  );
}

/** Three sections of the cabinet and, where there are several, the pages of the open one. Keeps the chosen service. */
export function CabinetNav() {
  const pathname = usePathname();
  const pointId = useSearchParams().get("point_id");
  const section = CABINET_SECTIONS.find(({ pages }) => pages.some(({ href }) => href === pathname));
  if (!section) return null;
  const search = pointId ? `?point_id=${encodeURIComponent(pointId)}` : "";
  const row = "relative mx-auto flex w-full max-w-[1376px] gap-1 overflow-x-auto px-2 sm:px-4 lg:px-6";
  return (
    <nav className="border-t border-line" aria-label="Кабинет сервиса">
      <div className={row}>
        {CABINET_SECTIONS.map(({ label, pages }) => (
          <Link
            key={label}
            href={pages[0].href + search}
            aria-current={section.label === label ? "true" : undefined}
            className={cn("inline-flex min-h-12 shrink-0 items-center border-b-2 border-transparent px-3 text-sm font-medium text-muted no-underline transition hover:text-ink", section.label === label && "border-brand font-semibold text-brand-dark")}
          >
            {label}
          </Link>
        ))}
      </div>
      {section.pages.length > 1 && (
        <div className={cn(row, "border-t border-line py-1")}>
          {section.pages.map(({ href, label }) => (
            <Link
              key={href}
              href={href + search}
              // On phones the row scrolls; the open page must stay in view.
              ref={pathname === href ? (node) => { if (node?.parentElement) node.parentElement.scrollLeft = node.offsetLeft - 40; } : undefined}
              aria-current={pathname === href ? "page" : undefined}
              className={cn("inline-flex min-h-11 shrink-0 items-center rounded-lg px-3 text-sm font-medium text-muted no-underline transition hover:text-ink", pathname === href && "bg-brand-soft font-semibold text-brand-dark")}
            >
              {label}
            </Link>
          ))}
        </div>
      )}
    </nav>
  );
}

/** Driver items at the bottom of phones. The cabinet has its own menu, and a service page has its booking button there. */
export function BottomBar() {
  const pathname = usePathname();
  if (pathname.startsWith("/cabinet") || pathname.startsWith("/services/")) return null;
  return (
    <>
      <div className="h-[calc(4rem+env(safe-area-inset-bottom))] bg-brand-deep lg:hidden" aria-hidden="true" />
      <nav className="fixed inset-x-0 bottom-0 z-[1000] grid grid-cols-3 border-t border-line bg-white pb-[env(safe-area-inset-bottom)] lg:hidden" aria-label="Нижнее меню">
        {DRIVER_ITEMS.map(({ href, label, icon: Icon, active }) => (
          <Link
            key={href}
            href={href}
            aria-current={active(pathname) ? "page" : undefined}
            className={cn("flex min-h-16 flex-col items-center justify-center gap-1 text-xs font-medium text-muted no-underline", active(pathname) && "font-semibold text-brand-dark")}
          >
            <Icon className="size-5" aria-hidden="true" />{label}
          </Link>
        ))}
      </nav>
    </>
  );
}
