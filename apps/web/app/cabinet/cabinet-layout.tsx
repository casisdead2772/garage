import type { ReactNode } from "react";
import LoginForm from "@/app/components/login-form";
import SiteFooter from "@/app/components/site-footer";
import SiteHeader from "@/app/components/site-header";
import { Card } from "@/components/ui/card";
import { currentUser, type SessionUser } from "@/lib/auth";

/** Site chrome of the cabinet pages. Signs the visitor in on the spot, so nobody loses the page they came for. */
export async function CabinetLayout({ path, params = {}, loginTitle = "Войдите в кабинет сервиса", loginText = "Записи клиентов, карточка, цены и доступ сотрудников.", narrow = false, children }: {
  path: string;
  params?: Record<string, string>;
  loginTitle?: string;
  loginText?: string;
  narrow?: boolean;
  children: (user: SessionUser) => ReactNode;
}) {
  const user = await currentUser();
  const search = new URLSearchParams(Object.entries(params).filter(([, value]) => value)).toString();
  return (
    <>
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-[70vh] bg-canvas py-6 text-ink sm:py-10">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-[1312px] sm:w-[calc(100%-3rem)]">
          {/* A narrow page starts at the same left edge as the header. */}
          {user ? narrow ? <div className="max-w-2xl">{children(user)}</div> : children(user) : (
            <Card className="mx-auto max-w-2xl sm:p-10">
              <h1 className="text-3xl font-bold tracking-[-0.03em]">{loginTitle}</h1>
              <p className="mb-6 mt-3 leading-7 text-muted">{loginText}</p>
              <LoginForm compact nextPath={search ? `${path}?${search}` : path} />
            </Card>
          )}
        </div>
      </main>
      <SiteFooter loggedIn={Boolean(user)} />
    </>
  );
}

export function param(value: string | string[] | undefined): string {
  return typeof value === "string" ? value.trim() : "";
}
