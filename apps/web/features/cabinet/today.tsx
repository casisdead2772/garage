"use client";

import { useQuery } from "@tanstack/react-query";
import { CalendarDays, Check, ChevronRight, ExternalLink, Plus } from "lucide-react";
import Link from "next/link";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { notificationKeys, type ServiceNotificationsView } from "@/features/notifications/api";
import { fetchDayBooking, fetchSchedule } from "@/features/service-bookings/api";
import { TodayVisits } from "@/features/reports/today-visits";
import { cn } from "@/lib/cn";
import { canEditCard, hasApproximateLocation, serviceDisplayName, type ServiceProfilePoint } from "@/lib/service-cabinet";
import { pointOffersOptions, pointPath, useCabinetRequest } from "./api";
import { OwnerAppeals } from "./appeals/owner-appeals";
import { CabinetPage, cabinetUrl } from "./cabinet-page";

const OFFERS_GOAL = 3;

function Checklist({ point }: { point: ServiceProfilePoint }) {
  const request = useCabinetRequest();
  const offers = useQuery(pointOffersOptions(request, point.id));
  const notifications = useQuery({
    queryKey: notificationKeys.service(point.id),
    queryFn: () => request<ServiceNotificationsView>(`${pointPath(point.id)}/notifications`),
  });
  // Its own key: the editor of the hours must always load a fresh schedule.
  const schedule = useQuery({ queryKey: ["cabinet", point.id, "online-booking"], queryFn: () => fetchSchedule(point.id), staleTime: 0 });
  const days = useQuery({ queryKey: ["cabinet", point.id, "day-booking"], queryFn: () => fetchDayBooking(point.id), staleTime: 0 });
  const bookingOpen = days.data?.is_enabled || schedule.data?.is_enabled || schedule.data?.online_booking === "request";
  const telegram = notifications.data?.telegram_configured
    ? { done: Boolean(notifications.data.members.find((member) => member.is_you)?.telegram_connected) }
    : null;
  const priced = offers.data?.filter((offer) => offer.is_active && offer.price_kind !== "unknown").length ?? 0;
  const steps = [
    ...(hasApproximateLocation(point) ? [{ done: false, title: "Уточните место", text: "Сейчас вместо вашего адреса указан центр города", href: `${cabinetUrl("/cabinet/card", point.id)}#location` }] : []),
    { done: Boolean(point.image_url), title: "Добавьте фото", text: "Вывеска или бокс, чтобы вас узнали", href: `${cabinetUrl("/cabinet/card", point.id)}#photo` },
    { done: point.opening_hours_rules.length > 0 || Boolean(point.opening_hours), title: "Укажите часы работы", text: "Клиенты увидят, открыты ли вы сейчас", href: cabinetUrl("/cabinet/hours", point.id) },
    { done: Boolean(bookingOpen), title: "Откройте онлайн-запись", text: "Укажите, сколько машин берёте в день, или часы для записи", href: `${cabinetUrl("/cabinet/hours", point.id)}#booking-hours` },
    { done: priced >= OFFERS_GOAL, title: "Добавьте три услуги с ценами", text: `Готово: ${Math.min(priced, OFFERS_GOAL)} из ${OFFERS_GOAL}`, href: cabinetUrl("/cabinet/offers", point.id) },
    ...(telegram ? [{ ...telegram, title: "Подключить Telegram", text: "Новые записи придут сообщением, их можно подтвердить там же", href: cabinetUrl("/cabinet/notifications", point.id) }] : []),
  ];
  const left = steps.filter((step) => !step.done).length;
  if (offers.isPending || notifications.isPending || schedule.isPending || days.isPending || left === 0) return null;

  return (
    <Card>
      <SectionHeader title="Подготовьте карточку" description="Так клиентам проще выбрать вас." action={<Badge tone="brand">Осталось: {left}</Badge>} />
      <ul className="mt-5 grid gap-2">
        {steps.map((step) => (
          <li key={step.title}>
            <Link className="flex min-h-14 items-center gap-3 rounded-xl border border-line px-4 py-3 text-ink no-underline transition hover:bg-canvas" href={step.href}>
              <span className={cn("inline-flex size-6 shrink-0 items-center justify-center rounded-full border", step.done ? "border-success bg-success text-white" : "border-field bg-white")}>
                {step.done && <Check className="size-4" aria-hidden="true" />}
              </span>
              <span className="min-w-0 flex-1">
                <span className={cn("block text-sm font-semibold", step.done && "text-muted")}>{step.title}{step.done && <span className="sr-only"> — готово</span>}</span>
                {!step.done && <span className="block text-sm text-muted">{step.text}</span>}
              </span>
              <ChevronRight className="size-5 shrink-0 text-muted" aria-hidden="true" />
            </Link>
          </li>
        ))}
      </ul>
    </Card>
  );
}

export function Today({ pointId }: { pointId: string }) {
  return (
    <CabinetPage pointId={pointId} title="Сегодня">
      {(point) => (
        <>
          {!point.is_active && <Alert tone="warning" title="Карточка скрыта">Клиенты её не видят. Если это ошибка, обратитесь к администратору.</Alert>}
          {point.membership_role === "owner" && <OwnerAppeals pointId={point.id} />}
          <TodayVisits pointId={point.id} pointTimeZone={point.time_zone} />
          <Card>
            <SectionHeader title={serviceDisplayName(point)} description={[point.address, point.city].filter(Boolean).join(", ")} />
            <div className="mt-5 flex flex-col gap-3 sm:flex-row sm:flex-wrap">
              <Button asChild><Link href={cabinetUrl("/cabinet/bookings", point.id)}><CalendarDays className="size-4" aria-hidden="true" />Открыть записи клиентов</Link></Button>
              {point.is_active && <Button asChild variant="secondary"><Link href={`/services/${point.id}`}><ExternalLink className="size-4" aria-hidden="true" />Как видят клиенты</Link></Button>}
            </div>
          </Card>
          {canEditCard(point) && <Checklist point={point} />}
          <p><Link className="inline-flex min-h-11 items-center gap-2 text-sm font-semibold text-brand underline-offset-4 hover:underline" href="/cabinet/connect"><Plus className="size-4" aria-hidden="true" />Подключить ещё один сервис</Link></p>
        </>
      )}
    </CabinetPage>
  );
}
