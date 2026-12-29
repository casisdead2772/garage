"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CalendarPlus } from "lucide-react";
import { useState, type FormEvent } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { DatePicker, DateTimePicker } from "@/components/ui/date-picker";
import { Dialog } from "@/components/ui/dialog";
import { Field, Input } from "@/components/ui/field";
import { Select } from "@/components/ui/select";
import { ToggleChip } from "@/components/ui/toggle-chip";
import { appConfig } from "@/config/app";
import { fetchBookingServices } from "@/features/booking/api";
import { errorText } from "@/lib/api-client";
import { fromZonedInput, resolveTimeZone, toZonedInput } from "@/lib/booking-time";
import { OTHER_WORK_LABEL } from "@/lib/bookings";
import { fullPhone, isValidPhone } from "@/lib/phone";
import { createVisit, serviceBookingKeys } from "./api";

type Mode = "time" | "day" | "busy";

const MODES: { value: Mode; label: string }[] = [
  { value: "time", label: "К времени" },
  { value: "day", label: "На день" },
  { value: "busy", label: "Занять время" },
];

/** The next quarter of an hour that a client can still make. */
const nextQuarter = (now: number, timeZone: string) => toZonedInput(Math.ceil(now / 900_000) * 900_000, timeZone);

/** A visit agreed by phone or on the spot. Only the time and a name are needed. */
export function NewVisitButton({ pointId, pointTimeZone, variant = "primary" }: { pointId: string; pointTimeZone: string; variant?: "primary" | "secondary" }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button variant={variant} onClick={() => setOpen(true)}><CalendarPlus className="size-4" aria-hidden="true" />Записать</Button>
      <Dialog open={open} onOpenChange={setOpen} title="Новая запись" description="Для клиента, который позвонил или приехал сам. Это время закроется для записи на сайте.">
        <NewVisitForm pointId={pointId} timeZone={resolveTimeZone(pointTimeZone)} onSaved={() => setOpen(false)} />
      </Dialog>
    </>
  );
}

function NewVisitForm({ pointId, timeZone, onSaved }: { pointId: string; timeZone: string; onSaved: () => void }) {
  const queryClient = useQueryClient();
  const services = useQuery({ queryKey: ["booking-services", pointId], queryFn: () => fetchBookingServices(pointId) }).data;
  const [mode, setMode] = useState<Mode>("time");
  const [today] = useState(() => toZonedInput(Date.now(), timeZone).slice(0, 10));
  const [startsAt, setStartsAt] = useState(() => nextQuarter(Date.now(), timeZone));
  const [duration, setDuration] = useState("");
  const [values, setValues] = useState({ service_id: "", customer_name: "", customer_phone: "", vehicle_description: "", vehicle_plate: "", comment: "" });
  const [problem, setProblem] = useState("");
  const service = services?.services.find((item) => item.id === values.service_id);
  const usual = service?.duration_minutes ?? services?.slot_duration_minutes ?? 60;
  const save = useMutation({
    mutationFn: () => {
      const start = fromZonedInput(startsAt, timeZone);
      const visit = mode === "busy" ? { ...values, service_id: "", customer_name: "", customer_phone: "", vehicle_description: "", vehicle_plate: "" } : values;
      return createVisit(pointId, {
        ...visit,
        customer_phone: visit.customer_phone && fullPhone(visit.customer_phone),
        duration_minutes: mode === "day" ? 0 : Number(duration) || usual,
        ...(mode === "day" ? { date: startsAt.slice(0, 10) } : { starts_at: start ?? "" }),
      });
    },
    onSuccess: async () => {
      toast.success(mode === "busy" ? "Время закрыто для записи" : "Клиент записан");
      onSaved();
      await queryClient.invalidateQueries({ queryKey: serviceBookingKeys.bookings(pointId) });
    },
  });
  const input = (name: keyof typeof values) => ({
    value: values[name],
    onChange: (event: { target: { value: string } }) => setValues((current) => ({ ...current, [name]: event.target.value })),
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    if (mode !== "day" && !fromZonedInput(startsAt, timeZone)) return setProblem("Укажите дату и время");
    if (mode !== "busy" && !values.customer_name.trim()) return setProblem("Укажите имя клиента");
    if (mode !== "busy" && values.customer_phone.trim() && !isValidPhone(values.customer_phone)) return setProblem("Проверьте номер телефона");
    setProblem("");
    save.mutate();
  }

  return (
    <form className="grid gap-4" onSubmit={submit} noValidate>
      <div className="flex flex-wrap gap-2" role="group" aria-label="Как записать">
        {MODES.map((item) => <ToggleChip className="min-h-11" pressed={mode === item.value} onClick={() => { setMode(item.value); setProblem(""); }} key={item.value}>{item.label}</ToggleChip>)}
      </div>
      {mode === "day" ? (
        <Field label="День"><DatePicker value={startsAt.slice(0, 10)} min={today} onValueChange={(date) => setStartsAt(date + startsAt.slice(10))} /></Field>
      ) : (
        <div className="grid gap-4 sm:grid-cols-[minmax(0,1fr)_9rem]">
          <Field label="Начало"><DateTimePicker aria-label="Начало, дата" timeLabel="Начало, время" value={startsAt} onValueChange={setStartsAt} /></Field>
          <Field label="Минут"><Input type="number" inputMode="numeric" min={5} max={1440} step={5} value={duration} placeholder={String(usual)} onChange={(event) => setDuration(event.target.value)} /></Field>
        </div>
      )}
      {mode === "busy" ? (
        <Field label="Причина" hint="Видна только сотрудникам"><Input {...input("comment")} maxLength={2000} placeholder="Обед, свой ремонт" /></Field>
      ) : (
        <>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Имя клиента"><Input {...input("customer_name")} maxLength={200} autoComplete="off" /></Field>
            <Field label="Телефон" hint="Необязательно"><Input {...input("customer_phone")} type="tel" inputMode="tel" maxLength={32} autoComplete="off" placeholder={appConfig.regional.phoneExample} /></Field>
          </div>
          <Field label="Работа">
            <Select value={values.service_id} onValueChange={(service_id) => setValues((current) => ({ ...current, service_id }))} options={[{ value: "", label: OTHER_WORK_LABEL }, ...(services?.services ?? []).map((item) => ({ value: item.id, label: item.name }))]} />
          </Field>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Автомобиль"><Input {...input("vehicle_description")} maxLength={500} placeholder="Skoda Octavia" /></Field>
            <Field label="Номер"><Input {...input("vehicle_plate")} maxLength={32} /></Field>
          </div>
          <Field label="Комментарий"><Input {...input("comment")} maxLength={2000} /></Field>
        </>
      )}
      {(problem || save.isError) && <Alert>{problem || errorText(save.error)}</Alert>}
      <Button type="submit" loading={save.isPending}>{mode === "busy" ? "Занять время" : "Записать клиента"}</Button>
    </form>
  );
}
