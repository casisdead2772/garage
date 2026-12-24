import type { Metadata } from "next";
import Link from "next/link";
import { CalendarClock, CarFront, ReceiptText } from "lucide-react";
import SiteFooter from "@/app/components/site-footer";
import SiteHeader from "@/app/components/site-header";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { GarageApp } from "@/features/garage/garage-app";
import { currentUser } from "@/lib/auth";

export const metadata: Metadata = {
  title: "Мой гараж",
  description: "История обслуживания автомобиля, расходы и напоминания о следующем ТО.",
};

const benefits = [
  { icon: ReceiptText, title: "Вся история работ", text: "Что сделали, когда, на каком пробеге и за сколько." },
  { icon: CalendarClock, title: "Следующее ТО", text: "Например, замена масла через 8000 км или раз в год." },
  { icon: CarFront, title: "Несколько автомобилей", text: "Отдельная история и расходы по каждому." },
];

export default async function GaragePage() {
  const user = await currentUser();

  return (
    <>
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-[70vh] bg-canvas py-6 text-ink sm:py-8 lg:py-10">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-[1312px] sm:w-[calc(100%-3rem)]">
          {user ? <GarageApp /> : <GarageIntro />}
        </div>
      </main>
      <SiteFooter loggedIn={Boolean(user)} />
    </>
  );
}

function GarageIntro() {
  return (
    <Card className="grid overflow-hidden p-0 sm:p-0 lg:grid-cols-[1.15fr_0.85fr]">
      <div className="flex flex-col items-start justify-center p-6 sm:p-10 lg:p-14">
        <h1 className="max-w-xl text-4xl font-extrabold leading-[1.08] tracking-[-0.045em] sm:text-5xl">Ваш личный гараж</h1>
        <p className="mt-5 max-w-xl leading-7 text-muted">
          Записывайте ТО, ремонт и заправки. Гараж посчитает расходы и подскажет, когда пора на следующее обслуживание.
        </p>
        <Button asChild className="mt-7 w-full sm:w-auto"><Link href="/login?next=%2Fgarage">Войти и открыть гараж</Link></Button>
      </div>
      <ul className="grid content-center gap-7 bg-brand-soft/60 p-6 sm:p-10 lg:p-12">
        {benefits.map(({ icon: Icon, title, text }) => (
          <li className="flex items-start gap-4" key={title}>
            <Icon className="mt-0.5 size-6 shrink-0 text-brand" aria-hidden="true" />
            <div><p className="font-bold">{title}</p><p className="mt-1 text-sm leading-6 text-muted">{text}</p></div>
          </li>
        ))}
      </ul>
    </Card>
  );
}
