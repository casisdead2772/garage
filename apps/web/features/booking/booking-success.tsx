"use client";

import { CalendarPlus, CircleCheck, Navigation, Phone } from "lucide-react";
import Link from "next/link";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { OTHER_WORK_LABEL, type Booking, type BookingRequest } from "@/lib/bookings";
import { BookingTimeText } from "./booking-time-text";
import { SaveVehicle } from "./save-vehicle";
import { downloadCalendar, phoneUrl, routeUrl } from "./visit-links";

export type CreatedBooking =
  | { kind: "booking"; value: Booking }
  | { kind: "request"; value: BookingRequest };

function focusOnMount(node: HTMLHeadingElement | null) {
  node?.focus();
}

export function BookingSuccess({ created, timeZone, offerSaveVehicle, onReset }: {
  created: CreatedBooking;
  timeZone: string;
  offerSaveVehicle: boolean;
  onReset: () => void;
}) {
  const item = created.value;
  const isBooking = created.kind === "booking";
  const startsAt = isBooking ? created.value.starts_at : created.value.desired_starts_at;
  const endsAt = isBooking ? created.value.ends_at : created.value.desired_ends_at;
  const dropOffUntil = isBooking ? created.value.drop_off_until : null;
  const vehicle = [item.vehicle_description, item.vehicle_plate].filter(Boolean).join(", ");
  return (
    <Card className="mt-7 sm:p-9">
      <span className="inline-flex size-12 items-center justify-center rounded-full bg-success-soft text-success" aria-hidden="true"><CircleCheck className="size-7" /></span>
      <h2 className="mt-5 scroll-mt-28 text-2xl font-bold tracking-[-0.03em] outline-none sm:text-3xl" tabIndex={-1} ref={focusOnMount}>
        {isBooking ? "Вы записаны" : "Заявка отправлена"}
      </h2>
      <div className="mt-4 grid gap-1 rounded-2xl bg-canvas p-4 text-sm leading-6">
        <p className="break-words font-semibold">{item.service_point_name}</p>
        {item.service_point_address && <p className="break-words text-muted">{item.service_point_address}</p>}
        <BookingTimeText className="mt-2" startsAt={startsAt} endsAt={endsAt} dropOffUntil={dropOffUntil} timeZone={timeZone} />
        <p className="mt-2 break-words text-muted">{[item.service_name || OTHER_WORK_LABEL, vehicle].filter(Boolean).join(" · ")}</p>
      </div>
      {dropOffUntil && <Alert className="mt-4" tone="info" title="Когда забрать машину">Сервис назовёт срок после осмотра. Он появится в «Моих записях».</Alert>}
      {!isBooking && (
        <Alert className="mt-4" tone="info" title="Время ещё не подтверждено">
          Сервис подтвердит заявку или предложит другое время. Ответ появится в «Моих записях».
        </Alert>
      )}
      <div className="mt-4 flex flex-wrap gap-2">
        <Button asChild size="sm" className="min-h-11" variant="secondary"><a href={routeUrl(item)} target="_blank" rel="noreferrer"><Navigation className="size-4" aria-hidden="true" />Маршрут</a></Button>
        {isBooking && <Button size="sm" className="min-h-11" variant="secondary" onClick={() => downloadCalendar(item, startsAt, dropOffUntil ?? endsAt)}><CalendarPlus className="size-4" aria-hidden="true" />В календарь</Button>}
        {item.service_point_phone && <Button asChild size="sm" className="min-h-11" variant="secondary"><a href={phoneUrl(item.service_point_phone)}><Phone className="size-4" aria-hidden="true" />Позвонить</a></Button>}
      </div>
      {offerSaveVehicle && item.vehicle_description && <SaveVehicle car={item.vehicle_description} plate={item.vehicle_plate} />}
      <div className="mt-6 flex flex-col gap-3 sm:flex-row">
        <Button asChild><Link href="/bookings">Перенести или отменить</Link></Button>
        <Button variant="ghost" onClick={onReset}>Записаться ещё раз</Button>
      </div>
    </Card>
  );
}
