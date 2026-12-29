import type { Metadata } from "next";
import { Check } from "lucide-react";
import Image from "next/image";
import LoginForm from "@/app/components/login-form";
import SiteFooter from "@/app/components/site-footer";
import SiteHeader from "@/app/components/site-header";
import { Card } from "@/components/ui/card";
import { safeNextPath } from "@/lib/safe-next";

export const metadata: Metadata = { title: "Вход" };

const benefits = ["История ТО, ремонта и заправок", "Ваши записи в автосервисы", "Управление карточкой своего сервиса"];

export default async function LoginPage({ searchParams }: PageProps<"/login">) {
  const params = await searchParams;
  const nextPath = safeNextPath(params.next, "/");

  return (
    <>
      <SiteHeader />
      <main id="main" className="min-h-[70vh] bg-canvas px-4 py-8 text-ink sm:px-6 sm:py-12 lg:py-16">
        <Card className="mx-auto grid w-full max-w-5xl overflow-hidden p-0 sm:p-0 lg:grid-cols-[0.95fr_1.05fr]">
          <div className="order-last flex flex-col bg-sky p-6 sm:p-10 lg:order-none lg:pb-0">
            <h2 className="max-w-md text-2xl font-extrabold leading-tight tracking-[-0.035em] sm:text-3xl">Один аккаунт для машины и для автосервиса</h2>
            <ul className="mt-5 grid gap-3 text-sm">
              {benefits.map((item) => (
                <li className="flex items-start gap-3" key={item}><Check className="mt-0.5 size-4 shrink-0 text-plate" aria-hidden="true" />{item}</li>
              ))}
            </ul>
            <Image className="mx-auto mt-auto hidden h-auto w-72 pt-8 lg:block" src="/passat-mascot.webp" width={900} height={784} sizes="288px" alt="" />
          </div>
          <div className="p-6 sm:p-10 lg:flex lg:min-h-[32rem] lg:flex-col lg:justify-center lg:p-12"><LoginForm nextPath={nextPath} /></div>
        </Card>
      </main>
      <SiteFooter />
    </>
  );
}
