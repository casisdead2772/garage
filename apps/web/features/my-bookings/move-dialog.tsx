"use client";

import { useState, type FormEvent } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { fetchMoveSlots } from "@/features/booking/api";
import { SlotPanel, useSlots } from "@/features/booking/slot-panel";
import { StartField } from "@/features/booking/start-field";
import { addMinutesToInput, formatInterval, parseZonedInterval, resolveTimeZone, toZonedInput } from "@/lib/booking-time";
import type { Booking, BookingRequest, BookingSlot } from "@/lib/bookings";
import type { VisitAction } from "./api";
import type { Visit } from "./visits";

type MoveBody = Extract<VisitAction, { type: "move" }>["body"];
type FormProps = { pending: boolean; error: string | null; onSubmit: (body: MoveBody) => void };

export function MoveDialog({ visit, open, onOpenChange, ...form }: FormProps & {
  visit: Visit;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const timeZone = resolveTimeZone(visit.item.time_zone);
  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title={visit.kind === "booking" ? "Перенести запись" : "Выбрать другое время"}
      description={`Время сервиса: ${timeZone}`}
    >
      {visit.kind === "booking"
        ? <MoveBooking {...form} booking={visit.item} timeZone={timeZone} />
        : <MoveRequest {...form} request={visit.item} startsAt={visit.startsAt} timeZone={timeZone} />}
    </Dialog>
  );
}

function MoveBooking({ booking, timeZone, pending, error, onSubmit }: FormProps & { booking: Booking; timeZone: string }) {
  const [slot, setSlot] = useState<BookingSlot | null>(null);
  const slots = useSlots({
    queryKey: ["booking", "move-slots", booking.id, booking.version],
    fetchPage: (from) => fetchMoveSlots(booking.id, from),
  });
  return (
    <div className="grid gap-4">
      <SlotPanel query={slots} timeZone={timeZone} slot={slot} disabled={pending} emptyDescription="Попробуйте позже или позвоните в сервис." onChange={setSlot} />
      <p className="text-sm leading-6 text-muted">Сейчас: {formatInterval(booking.starts_at, booking.ends_at, timeZone)}</p>
      {error && <Alert>{error}</Alert>}
      <Button loading={pending} disabled={!slot} onClick={() => slot && onSubmit({ starts_at: slot.starts_at })}>
        {slot ? `Перенести на ${formatInterval(slot.starts_at, slot.ends_at, timeZone)}` : "Выберите время"}
      </Button>
    </div>
  );
}

function MoveRequest({ request, startsAt: current, timeZone, pending, error, onSubmit }: FormProps & {
  request: BookingRequest;
  startsAt: string;
  timeZone: string;
}) {
  const [startsAt, setStartsAt] = useState(() => toZonedInput(current, timeZone));
  const [invalid, setInvalid] = useState("");
  const minutes = Math.round((Date.parse(request.desired_ends_at) - Date.parse(request.desired_starts_at)) / 60_000);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const interval = parseZonedInterval(startsAt, addMinutesToInput(startsAt, minutes), timeZone);
    if (!interval.ok) {
      setInvalid(interval.message);
      return;
    }
    onSubmit({ desired_starts_at: interval.startsAt, desired_ends_at: interval.endsAt });
  }

  return (
    <form className="grid gap-4" onSubmit={submit} noValidate>
      <StartField value={startsAt} minutes={minutes} error={invalid} disabled={pending} onChange={(value) => { setStartsAt(value); setInvalid(""); }} />
      {request.status === "confirmed" && <Alert tone="warning">Сервис должен подтвердить новое время. Прежнее сразу освободится.</Alert>}
      {error && <Alert>{error}</Alert>}
      <Button type="submit" loading={pending}>Отправить сервису</Button>
    </form>
  );
}
