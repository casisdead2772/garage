"use client";

import { useQuery } from "@tanstack/react-query";
import { Phone } from "lucide-react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/states";
import { fetchBookings, fetchRequests, serviceBookingKeys, type VisitRef } from "@/features/service-bookings/api";
import { NewVisitButton } from "@/features/service-bookings/new-visit-dialog";
import { RequestCard } from "@/features/service-bookings/request-card";
import { VisitActions } from "@/features/service-bookings/visit-actions";
import { errorText } from "@/lib/api-client";
import { formatDate, formatTime, resolveTimeZone, toZonedInput, zonedDateKey } from "@/lib/booking-time";
import { isOpenRequest, OTHER_WORK_LABEL, type Booking, type BookingRequest } from "@/lib/bookings";
import { WalkInReport } from "./walk-in-dialog";

type Visit = { item: Booking | BookingRequest; startsAt: string; isDay: boolean; ref: VisitRef };

/** Requests that wait for an answer, visits of the day by time and earlier ones that nobody has closed. */
export function TodayVisits({ pointId, pointTimeZone }: { pointId: string; pointTimeZone: string }) {
  const bookings = useQuery({ queryKey: serviceBookingKeys.bookings(pointId), queryFn: () => fetchBookings(pointId), gcTime: 0 });
  const requests = useQuery({ queryKey: serviceBookingKeys.requests(pointId), queryFn: () => fetchRequests(pointId), gcTime: 0 });
  const timeZone = resolveTimeZone(pointTimeZone);
  const now = Math.max(bookings.dataUpdatedAt, requests.dataUpdatedAt);
  const error = bookings.error ?? requests.error;
  const isLoaded = bookings.data !== undefined && requests.data !== undefined;

  const today = toZonedInput(now, timeZone).slice(0, 10);
  const visits = [
    ...(bookings.data?.items ?? []).map((item): Visit => ({ item, startsAt: item.starts_at, isDay: item.kind === "day", ref: { kind: "bookings", id: item.id, version: item.version } })),
    ...(requests.data?.items ?? []).flatMap((item): Visit[] => item.agreed_starts_at ? [{ item, startsAt: item.agreed_starts_at, isDay: false, ref: { kind: "booking-requests", id: item.id, version: item.version } }] : []),
  ].filter(({ item, startsAt }) => {
    const day = zonedDateKey(startsAt, timeZone);
    return day === today && ["confirmed", "completed", "no_show"].includes(item.status) || item.status === "confirmed" && day < today && item.customer_name !== "";
  }).sort((a, b) => Date.parse(a.startsAt) - Date.parse(b.startsAt));

  const waiting = (requests.data?.items ?? []).filter(isOpenRequest);

  return (
    <>
      {waiting.length > 0 && (
        <section>
          <h2 className="text-xl font-bold tracking-[-0.025em]">Ждут вашего ответа <span className="font-normal text-muted">{waiting.length}</span></h2>
          <div className="mt-3 grid items-start gap-4 lg:grid-cols-2">{waiting.map((request) => <RequestCard request={request} pointId={pointId} timeZone={timeZone} now={now} key={request.id} />)}</div>
        </section>
      )}
      <Card>
        <SectionHeader title="Визиты сегодня" description="Когда работа сделана, нажмите «Готово». Отчёт клиенту можно отправить сразу или позже." action={<div className="flex flex-wrap gap-2"><NewVisitButton pointId={pointId} pointTimeZone={pointTimeZone} /><WalkInReport pointId={pointId} /></div>} />
        {!isLoaded && !error && <div className="mt-5" role="status" aria-label="Загружаем визиты"><Skeleton className="h-24" /></div>}
        {error && <Alert className="mt-5" title="Не удалось загрузить визиты" action={<Button size="sm" variant="secondary" loading={bookings.isFetching || requests.isFetching} onClick={() => { void bookings.refetch(); void requests.refetch(); }}>Повторить</Button>}>{errorText(error)}</Alert>}
        {isLoaded && visits.length === 0 && <p className="mt-5 text-sm text-muted">На сегодня записей нет.</p>}
        {visits.length > 0 && (
          <ul className="mt-5 divide-y divide-line border-y border-line">
            {visits.map(({ item, startsAt, isDay, ref }) => (
              <li className="flex flex-wrap items-center gap-x-4 gap-y-3 py-3" key={item.id}>
                <span className="w-20 shrink-0 text-lg font-bold">{zonedDateKey(startsAt, timeZone) < today ? <span className="text-sm text-warning">{formatDate(startsAt, timeZone)}</span> : isDay ? <span className="text-sm">На день</span> : formatTime(startsAt, timeZone)}</span>
                <span className="min-w-40 flex-1">
                  <span className="block break-words font-semibold">{item.customer_name || "Время занято"}</span>
                  <span className="block break-words text-sm text-muted">{(item.customer_name ? [item.service_name || OTHER_WORK_LABEL, item.vehicle_description] : [item.comment]).filter(Boolean).join(" · ")}</span>
                  {item.customer_phone && <a className="inline-flex min-h-11 items-center gap-2 text-sm font-semibold text-brand underline-offset-4 hover:underline" href={`tel:${item.customer_phone}`}><Phone className="size-4" aria-hidden="true" />{item.customer_phone}</a>}
                </span>
                {item.status === "no_show" && <span className="text-sm text-muted">Не приехал</span>}
                {item.customer_name && <VisitActions pointId={pointId} visit={ref} status={item.status} startsAt={startsAt} timeZone={timeZone} now={now} />}
              </li>
            ))}
          </ul>
        )}
      </Card>
    </>
  );
}
