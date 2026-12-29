"use client";

import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { DatePicker } from "@/components/ui/date-picker";
import { Dialog } from "@/components/ui/dialog";
import { Field } from "@/components/ui/field";
import { lastDayKey, toZonedInput, zonedDateKey } from "@/lib/booking-time";
import type { Booking } from "@/lib/bookings";
import { actionErrorText, isConflict } from "./action-error";
import { setReadyDay } from "./api";

/** After the inspection the service tells when the car will be ready. Its days are closed for other clients. */
export function ReadyDay({ booking, timeZone, now, onChanged }: {
  booking: Booking;
  timeZone: string;
  now: number;
  onChanged: () => Promise<unknown>;
}) {
  const [open, setOpen] = useState(false);
  const saved = lastDayKey(booking.ends_at, timeZone);
  const [day, setDay] = useState(saved);
  const mutation = useMutation({
    mutationFn: () => setReadyDay(booking, day),
    onSuccess: async () => {
      setOpen(false);
      toast.success("Срок сохранён, клиент получит сообщение");
      await onChanged();
    },
    onError: async (error) => {
      if (!isConflict(error)) return;
      setOpen(false);
      await onChanged();
    },
  });
  const today = toZonedInput(now, timeZone).slice(0, 10);
  const first = zonedDateKey(booking.starts_at, timeZone);

  return (
    <>
      <Button size="sm" className="mr-2 mt-4 min-h-11" variant="secondary" onClick={() => { mutation.reset(); setDay(saved); setOpen(true); }}>Срок готовности</Button>
      {mutation.isError && !open && <Alert className="mt-4">{actionErrorText(mutation.error)}</Alert>}
      <Dialog open={open} onOpenChange={(next) => { if (!mutation.isPending) setOpen(next); }} title="Когда машина будет готова?" description="Клиент получит сообщение, а место будет занято до этого дня включительно.">
        <div className="grid gap-4">
          <Field label="Последний день">
            <DatePicker value={day} min={first > today ? first : today} disabled={mutation.isPending} onValueChange={setDay} />
          </Field>
          {mutation.isError && <Alert>{actionErrorText(mutation.error)}</Alert>}
          <Button loading={mutation.isPending} disabled={!day || day === saved} onClick={() => mutation.mutate()}>Сохранить срок</Button>
        </div>
      </Dialog>
    </>
  );
}
