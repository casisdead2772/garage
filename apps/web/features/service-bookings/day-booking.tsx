"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { toast } from "sonner";
import { OPENING_HOURS_DAY_LABELS, OPENING_HOURS_WEEKDAYS } from "@/app/components/opening-hours";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, Input } from "@/components/ui/field";
import { Skeleton } from "@/components/ui/states";
import { TimeInput } from "@/components/ui/time-input";
import { useLeaveWarning } from "@/features/cabinet/unsaved-changes";
import { errorText } from "@/lib/api-client";
import type { DayBookingSettings } from "@/lib/bookings";
import { canEditCard, type ServiceProfilePoint } from "@/lib/service-cabinet";
import { fetchDayBooking, saveDayBooking, serviceBookingKeys } from "./api";

const MAX_PLACES = 50;

/** The simple way to take bookings: how many cars a day, without hours. */
export function DayBooking({ point }: { point: ServiceProfilePoint }) {
  const query = useQuery({
    queryKey: serviceBookingKeys.dayBooking(point.id),
    queryFn: () => fetchDayBooking(point.id),
    staleTime: Infinity,
    gcTime: 0,
  });
  return (
    <section className="mt-6" id="day-booking">
      <h3 className="text-lg font-bold tracking-[-0.02em]">На день</h3>
      <p className="mt-1 text-sm leading-6 text-muted">Клиент выбирает день и привозит машину утром, час не нужен. Подходит для ремонта, когда заранее неизвестно, сколько он займёт.</p>
      {query.isPending && <div className="mt-4" role="status" aria-label="Загружаем запись на день"><Skeleton className="h-40" /></div>}
      {query.isError && (
        <Alert className="mt-4" title="Не удалось загрузить запись на день" action={<Button size="sm" variant="secondary" className="min-h-11" loading={query.isFetching} onClick={() => void query.refetch()}>Повторить</Button>}>
          {errorText(query.error)}
        </Alert>
      )}
      {query.data && <DayBookingForm key={query.dataUpdatedAt} point={point} settings={query.data} />}
    </section>
  );
}

function DayBookingForm({ point, settings }: { point: ServiceProfilePoint; settings: DayBookingSettings }) {
  const queryClient = useQueryClient();
  const canEdit = canEditCard(point);
  const [enabled, setEnabled] = useState(settings.is_enabled);
  const [places, setPlaces] = useState(() => settings.places.map(String));
  const [from, setFrom] = useState(settings.drop_off_from);
  const [until, setUntil] = useState(settings.drop_off_until);
  const [problem, setProblem] = useState("");
  const save = useMutation({
    mutationFn: () => saveDayBooking(point.id, { is_enabled: enabled, places: places.map(Number), drop_off_from: from, drop_off_until: until }),
    onSuccess: (next) => {
      toast.success(next.is_enabled ? "Запись на день сохранена" : "Запись на день выключена");
      queryClient.setQueryData(serviceBookingKeys.dayBooking(point.id), next);
    },
  });
  const dirty = enabled !== settings.is_enabled || from !== settings.drop_off_from || until !== settings.drop_off_until
    || places.some((value, index) => value !== String(settings.places[index]));
  useLeaveWarning(dirty);

  function change(apply: () => void) {
    apply();
    setProblem("");
    save.reset();
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (save.isPending) return;
    if (places.some((value) => value === "" || !Number.isInteger(Number(value)) || Number(value) < 0 || Number(value) > MAX_PLACES)) {
      setProblem(`Число машин: целое, от 0 до ${MAX_PLACES}.`);
    } else if (enabled && places.every((value) => Number(value) === 0)) setProblem("Укажите хотя бы одну машину хотя бы для одного дня.");
    else if (!from || !until || from >= until) setProblem("Укажите, с какого и до какого часа привозить машину.");
    else save.mutate();
  }

  return (
    <form className="mt-4 grid gap-4" onSubmit={submit} noValidate>
      <fieldset className="grid min-w-0 gap-4" disabled={save.isPending || !canEdit}>
        <legend className="sr-only">Запись на день</legend>
        <label className="flex min-h-11 w-fit cursor-pointer items-center gap-3 text-sm font-semibold">
          <input type="checkbox" role="switch" checked={enabled} onChange={(event) => change(() => setEnabled(event.target.checked))} />
          Принимать запись на день
        </label>
        {enabled && (
          <>
            <div>
              <p className="text-sm font-semibold">Сколько машин в день</p>
              <div className="mt-2 grid grid-cols-2 gap-3 min-[420px]:grid-cols-4 lg:grid-cols-7">
                {OPENING_HOURS_WEEKDAYS.map((weekday) => (
                  <Field label={OPENING_HOURS_DAY_LABELS[weekday]} key={weekday}>
                    <Input type="number" inputMode="numeric" min={0} max={MAX_PLACES} step={1} value={places[weekday]} onChange={(event) => change(() => setPlaces(places.map((value, index) => index === weekday ? event.target.value : value)))} />
                  </Field>
                ))}
              </div>
              <p className="mt-2 text-xs leading-5 text-muted">0: в этот день машины не принимаете. Записи по времени считаются отдельно.</p>
            </div>
            <div className="grid grid-cols-2 gap-3 sm:max-w-sm">
              <Field label="Привезти с"><TimeInput value={from} onValueChange={(value) => change(() => setFrom(value))} /></Field>
              <Field label="до"><TimeInput value={until} onValueChange={(value) => change(() => setUntil(value))} /></Field>
            </div>
          </>
        )}
      </fieldset>
      {settings.is_enabled && !settings.day_booking && <Alert tone="warning">Настройки сохранены, но клиенты пока не могут записаться на день: режим записи меняет администратор.</Alert>}
      {(problem || save.isError) && <Alert>{problem || errorText(save.error)}</Alert>}
      {canEdit && (
        <div className="flex flex-wrap items-center gap-3">
          <Button type="submit" className="w-full sm:w-auto" loading={save.isPending} disabled={!dirty || save.isPending}>Сохранить запись на день</Button>
          {dirty && <p className="text-sm text-muted" role="status">Есть несохранённые изменения</p>}
        </div>
      )}
    </form>
  );
}
