"use client";

import type { OpeningHoursRule, OpeningHoursWeekday } from "../../lib/auto-service-points";
import type { ServiceProfilePoint } from "../../lib/service-cabinet";
import {
  OPENING_HOURS_DAY_LABELS,
  OPENING_HOURS_DAY_SHORT_LABELS,
  OPENING_HOURS_WEEKDAYS,
} from "./opening-hours";
import UiIcon from "./ui-icon";

const modeButtonClass = "inline-flex min-h-11 flex-1 items-center justify-center rounded-lg border border-transparent bg-transparent px-3 py-2 text-sm font-semibold text-muted transition hover:bg-white/70 hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand disabled:cursor-not-allowed disabled:bg-transparent disabled:text-muted";
const activeModeButtonClass = "inline-flex min-h-11 flex-1 items-center justify-center rounded-lg border border-line bg-white px-3 py-2 text-sm font-semibold text-ink shadow-sm transition hover:bg-white focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand disabled:cursor-not-allowed disabled:bg-white disabled:text-muted";
const secondaryButtonClass = "inline-flex min-h-11 items-center justify-center gap-2 rounded-xl border border-line bg-white px-4 py-2 text-sm font-bold text-ink transition hover:border-brand/30 hover:bg-brand-soft hover:text-brand-dark focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:border-line disabled:bg-line disabled:text-muted";
const textButtonClass = "inline-flex min-h-11 w-fit items-center justify-center gap-2 rounded-lg px-2 py-2 text-sm font-bold text-brand underline-offset-4 transition hover:bg-brand-soft hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:border-transparent disabled:bg-transparent disabled:text-muted";
const noteClass = "text-sm leading-6 text-muted";
const timeInputClass = "min-h-11 w-full min-w-0 rounded-lg border border-line bg-white px-2 py-2 text-sm text-ink outline-none transition hover:border-muted/50 focus:border-brand focus:ring-2 focus:ring-brand/15 disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted sm:px-3";

export type OpeningHoursEditorValue = {
  mode: "structured" | "text";
  rules: OpeningHoursRule[];
  raw: string;
  cleared: boolean;
};

export function openingHoursEditorValue(
  point: Pick<ServiceProfilePoint, "opening_hours" | "opening_hours_rules">,
): OpeningHoursEditorValue {
  const rules = point.opening_hours_rules ?? [];
  return {
    mode: rules.length > 0 ? "structured" : "text",
    rules,
    raw: point.opening_hours ?? "",
    cleared: false,
  };
}

export function openingHoursPatch(
  value: OpeningHoursEditorValue,
): { opening_hours_rules: OpeningHoursRule[] | null } | { opening_hours: string } {
  if (value.cleared) return { opening_hours_rules: null };
  if (value.mode === "text") return { opening_hours: value.raw.trim() };

  return {
    opening_hours_rules: OPENING_HOURS_WEEKDAYS.flatMap((weekday) => {
      const dayRules = value.rules.filter((rule) => rule.weekday === weekday);
      if (dayRules.length > 0) return dayRules;
      return [{ weekday, is_closed: true, opens_at: null, closes_at: null }];
    }),
  };
}

function closedRule(weekday: OpeningHoursWeekday): OpeningHoursRule {
  return { weekday, is_closed: true, opens_at: null, closes_at: null };
}

function defaultOpenRule(weekday: OpeningHoursWeekday): OpeningHoursRule {
  return { weekday, is_closed: false, opens_at: "09:00", closes_at: "18:00" };
}

export default function OpeningHoursEditor({
  value,
  onChange,
  disabled,
}: {
  value: OpeningHoursEditorValue;
  onChange: (value: OpeningHoursEditorValue) => void;
  disabled: boolean;
}) {
  function update(patch: Partial<OpeningHoursEditorValue>) {
    onChange({ ...value, ...patch });
  }

  function replaceDay(weekday: OpeningHoursWeekday, dayRules: OpeningHoursRule[]) {
    update({
      rules: [...value.rules.filter((rule) => rule.weekday !== weekday), ...dayRules],
      cleared: false,
    });
  }

  function setDayClosed(weekday: OpeningHoursWeekday, isClosed: boolean) {
    replaceDay(weekday, [isClosed ? closedRule(weekday) : defaultOpenRule(weekday)]);
  }

  function updateRule(
    target: OpeningHoursRule,
    field: "opens_at" | "closes_at",
    fieldValue: string,
  ) {
    update({
      rules: value.rules.map((rule) => rule === target ? { ...rule, [field]: fieldValue } : rule),
      cleared: false,
    });
  }

  function removeRule(weekday: OpeningHoursWeekday, target: OpeningHoursRule) {
    const remaining = value.rules.filter((rule) => rule !== target);
    const remainingForDay = remaining.filter((rule) => rule.weekday === weekday);
    replaceDay(weekday, remainingForDay.length > 0 ? remainingForDay : [closedRule(weekday)]);
  }

  function setAllDay() {
    update({
      mode: "structured",
      rules: OPENING_HOURS_WEEKDAYS.map((weekday) => ({
        weekday,
        is_closed: false,
        opens_at: "00:00",
        closes_at: "00:00",
      })),
      cleared: false,
    });
  }

  return (
    <fieldset className="min-w-0 rounded-2xl border border-line bg-canvas/60 p-4 sm:p-5" disabled={disabled}>
      <legend className="px-1 text-sm font-bold text-ink">Часы работы</legend>
      <div className="mt-1 grid gap-1 rounded-xl bg-line/50 p-1 sm:grid-cols-2" role="group" aria-label="Режим редактирования часов работы">
        <button
          type="button"
          className={value.mode === "structured" ? activeModeButtonClass : modeButtonClass}
          aria-pressed={value.mode === "structured"}
          onClick={() => update({ mode: "structured", cleared: false })}
        >
          По дням недели
        </button>
        <button
          type="button"
          className={value.mode === "text" ? activeModeButtonClass : modeButtonClass}
          aria-pressed={value.mode === "text"}
          onClick={() => update({ mode: "text", cleared: false })}
        >
          Свободный текст
        </button>
      </div>

      {value.mode === "structured" && value.raw && (
        <p className={`${noteClass} mt-3`}>
          При сохранении расписание по дням заменит исходный текст. До сохранения текст сохраняется
          и доступен в режиме «Свободный текст».
        </p>
      )}
      {value.mode === "text" && value.rules.length > 0 && (
        <p className={`${noteClass} mt-3`}>
          При сохранении текст заменит weekly-расписание и удалит его интервалы. Несохранённые
          изменения по дням останутся в форме при переключении обратно.
        </p>
      )}

      {value.mode === "text" ? (
        <label className="mt-4 grid gap-2 text-sm font-semibold text-ink">
          <span>Исходное или сложное расписание</span>
          <textarea
            className="min-h-28 w-full resize-y rounded-xl border border-line bg-white px-4 py-3 text-[15px] font-normal leading-6 text-ink outline-none transition placeholder:text-muted/70 hover:border-muted/50 focus:border-brand focus:ring-2 focus:ring-brand/15 disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted"
            value={value.raw}
            onChange={(event) => update({ raw: event.target.value })}
            placeholder="Пн–Пт 09:00–19:00, Сб 10:00–16:00"
            maxLength={1000}
            rows={4}
          />
          <span className={noteClass}>
            Текст сохраняется без автоматического разбора. Пустое значение очищает часы и weekly-интервалы.
          </span>
        </label>
      ) : (
        <>
          <div className="mt-4 flex flex-col items-stretch gap-2 min-[420px]:flex-row min-[420px]:items-center min-[420px]:justify-between">
            <button className={secondaryButtonClass} type="button" onClick={setAllDay}>
              <UiIcon name="calendar" size={17} />
              Установить 24/7
            </button>
            <button
              className={textButtonClass}
              type="button"
              onClick={() => update({ cleared: true })}
              disabled={value.cleared}
            >
              <UiIcon name="close" size={16} />
              Очистить расписание
            </button>
          </div>
          <p className={`${noteClass} mt-3`}>
            Несколько интервалов и ночные часы допустимы: например, 22:00–02:00. 00:00–00:00 означает полные сутки.
          </p>

          {value.cleared ? (
            <div className="mt-4 rounded-xl border border-amber-200 bg-amber-50 p-4 text-sm leading-6 text-amber-900" role="status">
              <p>При сохранении structured-расписание и исходный текст будут очищены.</p>
              <button className={`${textButtonClass} mt-1 text-amber-900 hover:bg-amber-100`} type="button" onClick={() => update({ cleared: false })}>
                Восстановить редактирование
              </button>
            </div>
          ) : (
            <div className="mt-4 grid gap-2">
              {OPENING_HOURS_WEEKDAYS.map((weekday) => {
                const dayRules = value.rules.filter((rule) => rule.weekday === weekday);
                const isClosed = dayRules.length === 0 || dayRules.every((rule) => rule.is_closed);
                const openRules = dayRules.filter((rule) => !rule.is_closed);
                return (
                  <section className="min-w-0 rounded-xl border border-line bg-white p-3 sm:p-4" key={weekday} aria-label={OPENING_HOURS_DAY_LABELS[weekday]}>
                    <div className="flex items-center justify-between gap-3">
                      <strong className="min-w-8 text-sm font-bold text-ink">{OPENING_HOURS_DAY_SHORT_LABELS[weekday]}</strong>
                      <label className="inline-flex min-h-11 cursor-pointer items-center gap-2 rounded-lg px-2 text-xs font-semibold text-muted focus-within:ring-2 focus-within:ring-brand">
                        <input
                          className="size-4 shrink-0 accent-brand"
                          type="checkbox"
                          checked={isClosed}
                          onChange={(event) => setDayClosed(weekday, event.target.checked)}
                        />
                        Выходной
                      </label>
                    </div>
                    {!isClosed && (
                      <div className="mt-2 grid gap-2">
                        {openRules.map((rule, index) => (
                          <div className="grid grid-cols-[minmax(0,1fr)_2.75rem] items-center gap-2 sm:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)_2.75rem]" key={`${rule.opens_at}-${rule.closes_at}-${index}`}>
                            <label className="col-start-1 row-start-1 min-w-0 sm:col-auto sm:row-auto">
                              <span className="sr-only">{OPENING_HOURS_DAY_LABELS[weekday]}, открытие, интервал {index + 1}</span>
                              <input
                                className={timeInputClass}
                                type="time"
                                step={60}
                                value={rule.opens_at ?? ""}
                                onChange={(event) => updateRule(rule, "opens_at", event.target.value)}
                                required
                              />
                            </label>
                            <span className="hidden text-muted sm:block" aria-hidden="true">–</span>
                            <label className="col-start-1 row-start-2 min-w-0 sm:col-auto sm:row-auto">
                              <span className="sr-only">{OPENING_HOURS_DAY_LABELS[weekday]}, закрытие, интервал {index + 1}</span>
                              <input
                                className={timeInputClass}
                                type="time"
                                step={60}
                                value={rule.closes_at ?? ""}
                                onChange={(event) => updateRule(rule, "closes_at", event.target.value)}
                                required
                              />
                            </label>
                            <button
                              className="col-start-2 row-span-2 row-start-1 inline-flex size-11 items-center justify-center rounded-lg border border-line bg-white text-muted transition hover:border-brand hover:bg-brand-soft hover:text-brand focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted sm:col-auto sm:row-auto sm:row-span-1"
                              type="button"
                              onClick={() => removeRule(weekday, rule)}
                              aria-label={`Удалить интервал ${index + 1}: ${OPENING_HOURS_DAY_LABELS[weekday]}`}
                            >
                              <UiIcon name="close" size={17} />
                            </button>
                          </div>
                        ))}
                        <button
                          className={textButtonClass}
                          type="button"
                          onClick={() => replaceDay(weekday, [...openRules, defaultOpenRule(weekday)])}
                        >
                          <UiIcon name="plus" size={16} />
                          Интервал
                        </button>
                      </div>
                    )}
                  </section>
                );
              })}
            </div>
          )}
        </>
      )}
    </fieldset>
  );
}
