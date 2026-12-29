import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import SiteFooter from "@/app/components/site-footer";
import SiteHeader from "@/app/components/site-header";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { appConfig } from "@/config/app";
import { ConnectSteps } from "@/features/cabinet/connect/connect-steps";

export const metadata: Metadata = {
  title: "Для автосервисов",
  description: `Подключите свой автосервис к ${appConfig.name} и принимайте записи онлайн.`,
};

const questions = [
  ["Нет доступа к телефону из карточки?", "Отправьте обращение с документами, решение примет администратор."],
  ["У сервиса уже есть владелец?", "Попросите его пригласить вас по номеру телефона. Если сервис на самом деле ваш, отправьте обращение с документами."],
  ["Работаете не один?", "Пригласите менеджеров и сотрудников на странице «Доступ» в кабинете."],
];

export default function ForBusinessPage() {
  return (
    <>
      <SiteHeader />
      <main id="main" className="min-h-[70vh] bg-canvas py-6 text-ink sm:py-10 lg:py-14">
        <div className="mx-auto grid w-[calc(100%-2rem)] max-w-[1216px] gap-4 sm:w-[calc(100%-3rem)] lg:gap-6">
          <section className="grid items-end gap-x-8 overflow-hidden rounded-2xl bg-sky px-5 pt-8 sm:px-10 sm:pt-12 md:grid-cols-[minmax(0,1fr)_16rem] lg:grid-cols-[minmax(0,1fr)_20rem] lg:px-14">
            <div className="pb-8 sm:pb-12">
              <h1 className="max-w-2xl text-3xl font-extrabold leading-[1.1] tracking-[-0.04em] sm:text-4xl lg:text-5xl">Принимайте записи в свой автосервис</h1>
              <p className="mt-4 max-w-xl leading-7 text-ink/80">
                Клиенты находят вас по работам, адресу и марке машины и записываются онлайн. Подключение занимает пару минут.
              </p>
              <Button asChild className="mt-7 w-full sm:w-auto" size="lg"><Link href="/cabinet/connect">Подключить сервис</Link></Button>
              <p className="mt-3 text-sm leading-6 text-ink/80">Подходит и если сервис уже есть в каталоге, и если его там ещё нет.</p>
            </div>
            <Image className="mx-auto hidden h-auto w-full max-w-80 md:block" src="/passat-mascot.webp" width={900} height={784} sizes="320px" alt="" />
          </section>

          <Card className="sm:p-8"><ConnectSteps /></Card>

          <Card className="sm:p-8">
            <h2 className="text-xl font-bold tracking-[-0.02em]">Частые вопросы</h2>
            <dl className="mt-5 grid gap-5">
              {questions.map(([question, answer]) => (
                <div key={question}><dt className="font-semibold">{question}</dt><dd className="mt-1 text-sm leading-6 text-muted">{answer}</dd></div>
              ))}
            </dl>
          </Card>
        </div>
      </main>
      <SiteFooter />
    </>
  );
}
