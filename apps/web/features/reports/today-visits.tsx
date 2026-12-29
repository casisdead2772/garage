"use client";

import { useQuery } from "@tanstack/react-query";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/states";
import { fetchBookings, fetchRequests, serviceBookingKeys } from "@/features/service-bookings/api";
import { errorText } from "@/lib/api-client";
import { formatTime, resolveTimeZone, toZonedInput, zonedDateKey } from "@/lib/booking-time";
import { OTHER_WORK_LABEL, type Booking, type BookingRequest } from "@/lib/bookings";
import { ReportButton } from "./report-button";
import { WalkInReport } from "./walk-in-dialog";

type Visit = { item: Booking | BookingRequest; startsAt: string; isDay: boolean; link: { booking_id: string } | { booking_request_id: string } };

/** Visits of the day by time, and cars left earlier that are still here. */
export function TodayVisits({ pointId, pointTimeZone }: { pointId: string; pointTimeZone: string }) {
  const bookings = useQuery({ queryKey: serviceBookingKeys.bookings(pointId), queryFn: () => fetchBookings(pointId), gcTime: 0 });
  const requests = useQuery({ queryKey: serviceBookingKeys.requests(pointId), queryFn: () => fetchRequests(pointId), gcTime: 0 });
  const timeZone = resolveTimeZone(pointTimeZone);
  const now = Math.max(bookings.dataUpdatedAt, requests.dataUpdatedAt);
  const error = bookings.error ?? requests.error;
  const isLoaded = bookings.data !== undefined && requests.data !== undefined;

  const today = toZonedInput(now, timeZone).slice(0, 10);
  const visits = [
    ...(bookings.data?.items ?? []).map((item): Visit => ({ item, startsAt: item.starts_at, isDay: item.kind === "day", link: { booking_id: item.id } })),
    ...(requests.data?.items ?? []).flatMap((item): Visit[] => item.agreed_starts_at ? [{ item, startsAt: item.agreed_starts_at, isDay: false, link: { booking_request_id: item.id } }] : []),
  ].filter(({ item, startsAt, isDay }) => {
    const day = zonedDateKey(startsAt, timeZone);
    return day === today && (item.status === "confirmed" || item.status === "completed") || isDay && item.status === "confirmed" && day < today;
  }).sort((a, b) => Date.parse(a.startsAt) - Date.parse(b.startsAt));

  return (
    <Card>
      <SectionHeader title="Визиты сегодня" description="Когда работа сделана, нажмите «Готово» и отправьте клиенту отчёт." action={<WalkInReport pointId={pointId} />} />
      {!isLoaded && !error && <div className="mt-5" role="status" aria-label="Загружаем визиты"><Skeleton className="h-24" /></div>}
      {error && <Alert className="mt-5" title="Не удалось загрузить визиты" action={<Button size="sm" variant="secondary" loading={bookings.isFetching || requests.isFetching} onClick={() => { void bookings.refetch(); void requests.refetch(); }}>Повторить</Button>}>{errorText(error)}</Alert>}
      {isLoaded && visits.length === 0 && <p className="mt-5 text-sm text-muted">На сегодня записей нет.</p>}
      {visits.length > 0 && (
        <ul className="mt-5 divide-y divide-line border-y border-line">
          {visits.map(({ item, startsAt, isDay, link }) => (
            <li className="flex flex-wrap items-center gap-x-4 gap-y-3 py-3" key={item.id}>
              <span className="w-20 shrink-0 text-lg font-bold">{isDay ? <span className="text-sm">На день</span> : formatTime(startsAt, timeZone)}</span>
              <span className="min-w-40 flex-1">
                <span className="block break-words font-semibold">{item.customer_name}</span>
                <span className="block break-words text-sm text-muted">{[item.service_name || OTHER_WORK_LABEL, item.vehicle_description].filter(Boolean).join(" · ")}</span>
              </span>
              <ReportButton pointId={pointId} visit={link} status={item.status} startsAt={startsAt} timeZone={timeZone} now={now} />
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
}
