"use client";

import { CalendarClock, Eraser, Plus, X } from "lucide-react";
import { useState, type ReactNode } from "react";
import { OPENING_HOURS_DAY_LABELS, OPENING_HOURS_WEEKDAYS } from "@/app/components/opening-hours";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, Textarea } from "@/components/ui/field";
import { TimeInput } from "@/components/ui/time-input";
import { ToggleChip } from "@/components/ui/toggle-chip";
import type { OpeningHoursWeekday } from "@/lib/auto-service-points";
import { CopyDayDialog } from "./copy-day-dialog";
import {
  allDayWeek,
  copyDay,
  newInterval,
  overnightTail,
  previousWeekday,
  workWeek,
  type HoursDays,
  type HoursDraft,
  type HoursErrors,
  type HoursInterval,
} from "./hours-draft";

const noteClass = "text-sm leading-6 text-muted";

/** One row for days with the same hours. The night shift of the previous day is told apart day by day. */
const WORK_DAYS: OpeningHoursWeekday[] = [0, 1, 2, 3, 4];

const sameIntervals = (left: HoursInterval[], right: HoursInterval[]) => left.length === right.length
  && left.every((item, index) => item.opens === right[index].opens && item.closes === right[index].closes);

function DayRow({ weekday, name, intervals, tail, forCard, error, details, onChange, onCopy }: {
  weekday: OpeningHoursWeekday;
  name?: string;
  intervals: HoursInterval[];
  tail: string | null;
  /** Explains how the public card shows a day off after a night shift. */
  forCard: boolean;
  error: string | undefined;
  details?: ReactNode;
  onChange: (intervals: HoursInterval[]) => void;
  onCopy?: (targets: ReadonlySet<OpeningHoursWeekday>) => void;
}) {
  const label = name ?? OPENING_HOURS_DAY_LABELS[weekday];
  const closed = intervals.length === 0;

  function setTime(id: number, patch: Partial<Pick<HoursInterval, "opens" | "closes">>) {
    onChange(intervals.map((interval) => interval.id === id ? { ...interval, ...patch } : interval));
  }

  return (
    <div className="min-w-0 rounded-xl border border-line bg-white p-3 sm:px-4 lg:grid lg:grid-cols-[17rem_minmax(0,1fr)] lg:gap-x-6" role="group" aria-label={label}>
      <div className="flex items-center gap-1 self-start sm:gap-2">
        <strong className="min-w-0 flex-1 text-sm font-bold text-ink">{label}</strong>
        <label className="inline-flex min-h-11 cursor-pointer items-center gap-2 rounded-lg px-1 text-sm text-muted sm:px-2">
          <input
            type="checkbox"
            checked={closed}
            onChange={(event) => onChange(event.target.checked ? [] : [newInterval("09:00", "18:00")])}
          />
          Выходной
        </label>
        {onCopy && <CopyDayDialog source={weekday} onCopy={onCopy} />}
      </div>
      {!closed && (
        <div className="mt-2 grid gap-2 lg:mt-0 lg:flex lg:flex-wrap lg:items-center">
          {intervals.map((interval, index) => (
            <div className="flex items-center gap-1 sm:gap-2" key={interval.id}>
              <TimeInput className="flex-1 sm:w-32 sm:flex-none" value={interval.opens} onValueChange={(opens) => setTime(interval.id, { opens })} aria-label={`${label}, интервал ${index + 1}, открытие`} aria-invalid={Boolean(error)} required />
              <span className="text-muted" aria-hidden="true">–</span>
              <TimeInput className="flex-1 sm:w-32 sm:flex-none" value={interval.closes} onValueChange={(closes) => setTime(interval.id, { closes })} aria-label={`${label}, интервал ${index + 1}, закрытие`} aria-invalid={Boolean(error)} required />
              <Button variant="ghost" size="icon" onClick={() => onChange(intervals.filter((item) => item.id !== interval.id))} aria-label={`Удалить интервал ${index + 1}: ${label}`}>
                <X className="size-4" aria-hidden="true" />
              </Button>
            </div>
          ))}
          <Button variant="ghost" size="sm" className="min-h-11 w-fit text-brand" onClick={() => onChange([...intervals, newInterval("", "")])}>
            <Plus className="size-4" aria-hidden="true" /> Ещё интервал
          </Button>
        </div>
      )}
      {tail && !error && (
        <p className="mt-1 text-xs leading-5 text-muted lg:col-span-2">
          До {tail} идёт ночная смена предыдущего дня ({OPENING_HOURS_DAY_LABELS[previousWeekday(weekday)].toLowerCase()}).
          {closed && forCard && ` После ${tail} сервис закрыт. В публичной карточке у этого дня будет указано 00:00–${tail}.`}
        </p>
      )}
      {error && <p className="mt-2 text-xs font-medium leading-5 text-danger lg:col-span-2" role="alert">{error}</p>}
      {details}
    </div>
  );
}

export function WeekEditor({ days, errors, forCard = false, renderDetails, onChange }: {
  days: HoursDays;
  errors: HoursErrors;
  forCard?: boolean;
  /** Shown under the hours of each day. */
  renderDetails?: (weekday: OpeningHoursWeekday) => ReactNode;
  onChange: (days: HoursDays) => void;
}) {
  const [separate, setSeparate] = useState(false);
  const canGroup = WORK_DAYS.every((day) => sameIntervals(days[day], days[0]));
  const grouped = canGroup && !separate;
  return (
    <div className="grid gap-2">
      {grouped && (
        <DayRow
          weekday={0}
          name="Пн–Пт"
          intervals={days[0]}
          tail={null}
          forCard={forCard}
          error={WORK_DAYS.map((day) => errors[day]).find(Boolean)}
          onChange={(intervals) => onChange({ ...days, ...Object.fromEntries(WORK_DAYS.map((day) => [day, intervals])) })}
        />
      )}
      {OPENING_HOURS_WEEKDAYS.filter((weekday) => !grouped || !WORK_DAYS.includes(weekday)).map((weekday) => (
        <DayRow
          key={weekday}
          weekday={weekday}
          intervals={days[weekday]}
          tail={overnightTail(days, weekday)}
          forCard={forCard}
          error={errors[weekday]}
          details={renderDetails?.(weekday)}
          onChange={(intervals) => onChange({ ...days, [weekday]: intervals })}
          onCopy={(targets) => onChange(copyDay(days, weekday, targets))}
        />
      ))}
      {canGroup && <Button variant="ghost" size="sm" className="min-h-11 w-fit text-brand" onClick={() => setSeparate(!separate)}>{separate ? "Свернуть одинаковые дни" : "Настроить каждый день"}</Button>}
    </div>
  );
}

export function HoursEditor({ value, errors, onChange }: {
  value: HoursDraft;
  errors: HoursErrors;
  onChange: (value: HoursDraft) => void;
}) {
  const allClosed = OPENING_HOURS_WEEKDAYS.every((weekday) => value.days[weekday].length === 0);

  return (
    <fieldset className="min-w-0">
      <legend className="mb-3 text-xl font-bold tracking-[-0.025em] text-ink">Часы работы</legend>
      <div className="flex flex-wrap gap-2" role="group" aria-label="Как указать часы работы">
        <ToggleChip className="min-h-11" pressed={value.mode === "structured"} onClick={() => onChange({ ...value, mode: "structured", cleared: false })}>По дням недели</ToggleChip>
        <ToggleChip className="min-h-11" pressed={value.mode === "text"} onClick={() => onChange({ ...value, mode: "text", cleared: false })}>Свободный текст</ToggleChip>
      </div>

      {value.mode === "text" ? (
        <div className="mt-4 grid gap-3">
          {!allClosed && <p className={noteClass}>После сохранения текст заменит расписание по дням. До сохранения его можно вернуть, переключившись обратно.</p>}
          <Field label="Расписание текстом" hint="Показывается клиентам как есть. Чтобы удалить часы работы, оставьте поле пустым.">
            <Textarea value={value.raw} onChange={(event) => onChange({ ...value, raw: event.target.value })} placeholder="Пн–Пт 09:00–19:00, Сб 10:00–16:00" maxLength={1000} rows={4} />
          </Field>
        </div>
      ) : value.cleared ? (
        <Alert className="mt-4" tone="warning" action={<Button variant="secondary" size="sm" className="min-h-11" onClick={() => onChange({ ...value, cleared: false })}>Вернуть расписание</Button>}>
          После сохранения часы работы будут удалены из карточки.
        </Alert>
      ) : (
        <div className="mt-4 grid gap-3">
          <div className="flex flex-wrap gap-2">
            <Button variant="secondary" size="sm" className="min-h-11" onClick={() => onChange({ ...value, days: workWeek() })}>Пн–Пт 09:00–18:00</Button>
            <Button variant="secondary" size="sm" className="min-h-11" onClick={() => onChange({ ...value, days: allDayWeek() })}>
              <CalendarClock className="size-4" aria-hidden="true" /> Круглосуточно
            </Button>
            <Button variant="ghost" size="sm" className="min-h-11" onClick={() => onChange({ ...value, cleared: true })}>
              <Eraser className="size-4" aria-hidden="true" /> Удалить часы работы
            </Button>
          </div>
          <p className={noteClass}>Для ночной смены укажите закрытие следующего дня, например 20:00–02:00. Круглые сутки: 00:00–00:00.</p>
          {allClosed && <Alert tone="warning">Все дни отмечены выходными: клиенты увидят, что сервис не работает.</Alert>}
          <WeekEditor days={value.days} errors={errors} forCard onChange={(days) => onChange({ ...value, days })} />
        </div>
      )}
    </fieldset>
  );
}
