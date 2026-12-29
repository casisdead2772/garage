"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, CopyPlus } from "lucide-react";
import { useState, type FormEvent, type ReactNode } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Combobox } from "@/components/ui/combobox";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Field, Input } from "@/components/ui/field";
import { Skeleton } from "@/components/ui/states";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { ToggleChip } from "@/components/ui/toggle-chip";
import { hoursDraft, hoursErrors, hoursPatch, type HoursDays } from "@/features/cabinet/hours/hours-draft";
import { WeekEditor } from "@/features/cabinet/hours/hours-editor";
import { formatMinutes, hoursAreComplete, slotChips, toggleSlot, widenFrame, type SlotFrames } from "@/features/cabinet/hours/slot-chips";
import { useLeaveWarning } from "@/features/cabinet/unsaved-changes";
import { errorText } from "@/lib/api-client";
import type { OpeningHoursRule, OpeningHoursWeekday } from "@/lib/auto-service-points";
import type { BookingSchedule } from "@/lib/bookings";
import { canEditCard, type ServiceProfilePoint } from "@/lib/service-cabinet";
import { DayBooking } from "./day-booking";
import { deleteSchedule, fetchDayBooking, fetchSchedule, saveSchedule, serviceBookingKeys } from "./api";

/** Longer lists start folded. */
const OPEN_CHIPS = 24;

const daysOf = (rules: OpeningHoursRule[]): HoursDays => hoursDraft({ opening_hours: null, opening_hours_rules: rules }).days;

/** The rules as the API expects them; the API splits night shifts itself. */
function rulesOf(days: HoursDays): OpeningHoursRule[] {
  const patch = hoursPatch({ mode: "structured", days, raw: "", cleared: false });
  return "opening_hours_rules" in patch ? patch.opening_hours_rules ?? [] : [];
}

/** Booking by day first, then by time. Both stay closed until somebody saves them here. */
export function BookingHours({ point }: { point: ServiceProfilePoint }) {
  const query = useQuery({
    queryKey: serviceBookingKeys.schedule(point.id),
    queryFn: () => fetchSchedule(point.id),
    staleTime: Infinity,
    gcTime: 0,
  });
  const days = useQuery({ queryKey: serviceBookingKeys.dayBooking(point.id), queryFn: () => fetchDayBooking(point.id), staleTime: Infinity, gcTime: 0 });
  const [way, setWay] = useState<string | null>(null);
  return (
    <Card className="scroll-mt-40" id="booking-hours">
      <SectionHeader title="Онлайн-запись" description="Клиент может оставить машину на день или приехать к определённому часу. Можно включить что-то одно или оба способа." />
      <Tabs className="mt-5" value={way ?? (days.data?.is_enabled || !query.data?.is_enabled ? "day" : "time")} onValueChange={setWay}>
        <TabsList className="relative flex w-full sm:inline-flex sm:w-auto" aria-label="Способ записи">
          <TabsTrigger value="day">На день{days.data?.is_enabled && <Badge tone="success"><Check className="size-3.5" aria-hidden="true" /><span className="sr-only">Включено</span></Badge>}</TabsTrigger>
          <TabsTrigger value="time">По времени{query.data?.is_enabled && <Badge tone="success"><Check className="size-3.5" aria-hidden="true" /><span className="sr-only">Включено</span></Badge>}</TabsTrigger>
        </TabsList>
        {/* The hidden form stays mounted, so nothing typed is lost. */}
        <TabsContent className="data-[state=inactive]:hidden" value="day" forceMount><DayBooking point={point} /></TabsContent>
        <TabsContent className="mt-5 data-[state=inactive]:hidden" value="time" forceMount>
        <p className="text-sm leading-6 text-muted">Часы, в которые клиенты сами выбирают свободное время. Они не зависят от часов работы в карточке.</p>
      {query.isPending && <div className="mt-5" role="status" aria-label="Загружаем часы записи"><Skeleton className="h-72" /></div>}
      {query.isError && (
        <Alert className="mt-5" title="Не удалось загрузить часы записи" action={<Button size="sm" variant="secondary" className="min-h-11" loading={query.isFetching} onClick={() => void query.refetch()}>Повторить</Button>}>
          {errorText(query.error)}
        </Alert>
      )}
      {query.data && <ScheduleForm key={query.dataUpdatedAt} point={point} schedule={query.data} />}
        </TabsContent>
      </Tabs>
    </Card>
  );
}

function ScheduleForm({ point, schedule }: { point: ServiceProfilePoint; schedule: BookingSchedule }) {
  const queryClient = useQueryClient();
  const canEdit = canEditCard(point);
  const [saved] = useState(() => daysOf(schedule.rules));
  const [days, setDays] = useState(saved);
  const [posts, setPosts] = useState(String(schedule.posts));
  const [slotMinutes, setSlotMinutes] = useState(String(schedule.slot_duration_minutes));
  const [timeZone, setTimeZone] = useState(schedule.time_zone);
  const [frames, setFrames] = useState<SlotFrames>({});
  const [problem, setProblem] = useState("");
  const [timeZones] = useState(() => Array.from(new Set([schedule.time_zone, "UTC", ...Intl.supportedValuesOf("timeZone")])).sort().map((value) => ({ value, label: value })));

  const show = (next: BookingSchedule) => queryClient.setQueryData(serviceBookingKeys.schedule(point.id), next);
  const save = useMutation({
    mutationFn: () => saveSchedule(point.id, {
      booking_resource_id: schedule.booking_resource_id,
      time_zone: timeZone,
      slot_duration_minutes: Number(slotMinutes),
      posts: Number(posts),
      rules: rulesOf(days),
    }),
    onSuccess: (next) => {
      toast.success("Часы записи сохранены");
      show(next);
    },
  });
  const close = useMutation({
    mutationFn: () => deleteSchedule(point.id),
    onSuccess: (next) => {
      toast.success("Запись по времени выключена");
      show(next);
    },
  });

  const errors = hoursErrors({ mode: "structured", days, raw: "", cleared: false });
  const minutes = Number(slotMinutes);
  const minutesError = Number.isInteger(minutes) && minutes >= 5 && minutes <= 240 ? undefined : "Целое число от 5 до 240";
  const postsError = Number.isInteger(Number(posts)) && Number(posts) >= 1 && Number(posts) <= 20 ? undefined : "Целое число от 1 до 20";
  const dirty = posts !== String(schedule.posts) || slotMinutes !== String(schedule.slot_duration_minutes) || timeZone !== schedule.time_zone
    || JSON.stringify(rulesOf(days)) !== JSON.stringify(rulesOf(saved));
  const hasSavedHours = schedule.rules.some((rule) => !rule.is_closed);
  const busy = save.isPending || close.isPending;
  const cardHours = point.opening_hours_rules.some((rule) => !rule.is_closed);
  useLeaveWarning(dirty);

  function change(apply: () => void) {
    apply();
    setProblem("");
    save.reset();
  }

  function editDays(next: HoursDays) {
    setFrames({});
    change(() => setDays(next));
  }

  const slotsEditable = !minutesError && Object.keys(errors).length === 0 && hoursAreComplete(days);
  const daySlots = (weekday: OpeningHoursWeekday) => {
    const chips = slotsEditable ? slotChips(days, weekday, minutes, frames[weekday]) : [];
    if (chips.length === 0) return null;
    return (
      <details className="mt-2 lg:col-span-2" open={chips.length <= OPEN_CHIPS || undefined}>
        <summary className="inline-flex min-h-11 cursor-pointer items-center text-sm font-medium text-muted hover:text-ink">Слоты для записи: {chips.filter((chip) => chip.open).length}</summary>
        <div className="flex flex-wrap gap-2">
          {chips.map((chip) => (
            <ToggleChip
              className={chip.open ? "min-h-11 tabular-nums" : "min-h-11 border-dashed tabular-nums text-muted line-through"}
              pressed={chip.open}
              key={chip.start}
              onClick={() => {
                setFrames(widenFrame(days, weekday, frames));
                change(() => setDays(toggleSlot(days, weekday, minutes, chip, frames[weekday])));
              }}
            >
              {formatMinutes(chip.start)}
            </ToggleChip>
          ))}
        </div>
      </details>
    );
  };

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    if (minutesError || postsError || Object.keys(errors).length > 0) setProblem("Исправьте отмеченные поля.");
    else if (rulesOf(days).every((rule) => rule.is_closed)) setProblem("Укажите часы хотя бы для одного дня.");
    else save.mutate();
  }

  return (
    <form className="mt-5 grid gap-5" onSubmit={submit}>
      <ScheduleState
        schedule={schedule}
        action={canEdit && schedule.is_enabled && (
          <ConfirmDialog
            trigger={<Button size="sm" variant="secondary" className="min-h-11" loading={close.isPending} disabled={busy}>Выключить запись</Button>}
            title="Выключить запись по времени?"
            description="Клиенты перестанут видеть свободное время. Уже созданные записи и указанные часы останутся, запись можно включить снова."
            confirmLabel="Выключить"
            destructive
            onConfirm={() => close.mutate()}
          />
        )}
      />
      {close.isError && <Alert>{errorText(close.error)}</Alert>}

      <fieldset className="grid min-w-0 gap-5" disabled={busy || !canEdit}>
        <legend className="sr-only">Часы записи</legend>
        <div className="grid gap-4 sm:grid-cols-3">
          <Field label="Машин одновременно" error={postsError}>
            <Input type="number" inputMode="numeric" min={1} max={20} value={posts} aria-invalid={Boolean(postsError)} onChange={(event) => change(() => setPosts(event.target.value))} />
          </Field>
          <Field label="Одна запись, мин" error={minutesError}>
            <Input type="number" inputMode="numeric" min={5} max={240} step={5} value={slotMinutes} aria-invalid={Boolean(minutesError)} onChange={(event) => change(() => setSlotMinutes(event.target.value))} />
          </Field>
          <Field label="Часовой пояс">
            <Combobox value={timeZone} options={timeZones} required disabled={busy || !canEdit} onChange={({ value }) => { if (value) change(() => setTimeZone(value)); }} />
          </Field>
        </div>
        {point.time_zone !== timeZone && (
          <Alert tone="warning">Клиенты видят время в поясе {point.time_zone}. Часы ниже считаются в поясе {timeZone}.</Alert>
        )}
        <div className="grid gap-3">
          {canEdit && cardHours && (
            <Button variant="secondary" size="sm" className="min-h-11 w-fit" onClick={() => editDays(daysOf(point.opening_hours_rules))}>
              <CopyPlus className="size-4" aria-hidden="true" /> Заполнить по часам работы
            </Button>
          )}
          <p className="text-sm leading-6 text-muted">Перерыв на обед: два интервала в одном дне. Ночная смена: 18:00–02:00. Круглые сутки: 00:00–00:00. Чтобы убрать отдельные слоты, откройте настройку каждого дня.</p>
          <WeekEditor days={days} errors={errors} renderDetails={daySlots} onChange={editDays} />
        </div>
      </fieldset>

      {(problem || save.isError) && <Alert>{problem || errorText(save.error)}</Alert>}
      {canEdit ? (
        <div className="flex flex-wrap items-center gap-3">
          <Button type="submit" className="w-full sm:w-auto" loading={save.isPending} disabled={busy || (!dirty && (schedule.is_enabled || !hasSavedHours))}>
            {schedule.is_enabled ? "Сохранить часы записи" : "Сохранить и включить запись"}
          </Button>
          {dirty && <p className="text-sm text-muted" role="status">Есть несохранённые изменения</p>}
        </div>
      ) : <p className="text-sm leading-6 text-muted">Изменить часы может владелец или менеджер.</p>}
    </form>
  );
}

function ScheduleState({ schedule, action }: { schedule: BookingSchedule; action: ReactNode }) {
  const { is_enabled: enabled, online_booking: online } = schedule;
  if (!enabled) {
    return (
      <Alert tone="info" title="Запись по времени выключена">
        Клиенты не видят свободного времени{online === "request" ? " и могут только прислать заявку с удобным им временем" : ""}. {schedule.rules.some((rule) => !rule.is_closed) ? "Ваши часы сохранены: проверьте их и включите запись." : "Чтобы включить запись, укажите часы и сохраните их."}
      </Alert>
    );
  }
  if (online === "slots" || online === "both") {
    return <Alert tone="success" title="Запись по времени включена" action={action}>Клиенты записываются на свободное время в эти часы.</Alert>;
  }
  return (
    <Alert tone="warning" title="Часы сохранены, но выбор времени отключён" action={action}>
      {online === "request" ? "Клиенты могут только прислать заявку." : "Клиенты не могут записаться на сайте."} Режим записи меняет администратор.
    </Alert>
  );
}
