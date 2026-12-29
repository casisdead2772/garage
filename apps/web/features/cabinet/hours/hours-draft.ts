import { OPENING_HOURS_DAY_LABELS, OPENING_HOURS_WEEKDAYS } from "@/app/components/opening-hours";
import type { OpeningHoursRule, OpeningHoursWeekday } from "@/lib/auto-service-points";
import type { ServiceProfilePoint } from "@/lib/service-cabinet";

/** The id only keeps the React key stable while the time is being typed. */
export type HoursInterval = { id: number; opens: string; closes: string };
/** A day without intervals is a day off. */
export type HoursDays = Record<OpeningHoursWeekday, HoursInterval[]>;

export type HoursDraft = {
  mode: "structured" | "text";
  days: HoursDays;
  raw: string;
  cleared: boolean;
};

const MIDNIGHT = "00:00";
let lastIntervalId = 0;

export function newInterval(opens: string, closes: string): HoursInterval {
  lastIntervalId += 1;
  return { id: lastIntervalId, opens, closes };
}

export function buildDays(intervals: (weekday: OpeningHoursWeekday) => HoursInterval[]): HoursDays {
  return { 0: intervals(0), 1: intervals(1), 2: intervals(2), 3: intervals(3), 4: intervals(4), 5: intervals(5), 6: intervals(6) };
}

/** The most common week, to start from instead of filling in five days. */
export function workWeek(): HoursDays {
  return buildDays((weekday) => weekday < 5 ? [newInterval("09:00", "18:00")] : []);
}

export function allDayWeek(): HoursDays {
  return buildDays(() => [newInterval(MIDNIGHT, MIDNIGHT)]);
}

export function previousWeekday(weekday: OpeningHoursWeekday): OpeningHoursWeekday {
  return ((weekday + 6) % 7) as OpeningHoursWeekday;
}

function isOvernight({ opens, closes }: HoursInterval): boolean {
  return closes !== "" && closes !== MIDNIGHT && opens > closes;
}

/** When the shift of the previous day runs past midnight, returns the time it ends on this day. */
export function overnightTail(days: HoursDays, weekday: OpeningHoursWeekday): string | null {
  const ends = days[previousWeekday(weekday)].filter(isOvernight).map((interval) => interval.closes);
  return ends.sort().at(-1) ?? null;
}

/**
 * The API stores 20:00-02:00 as 20:00-00:00 plus 00:00-02:00 on the next day.
 * Joins such pairs back, so the owner sees the shift the way it was entered.
 */
export function joinOvernight(days: HoursDays): HoursDays {
  const joined = { ...days };
  for (const weekday of OPENING_HOURS_WEEKDAYS) {
    const previous = previousWeekday(weekday);
    const tail = joined[weekday].find(({ opens, closes }) => opens === MIDNIGHT && closes !== MIDNIGHT);
    const evening = joined[previous].find(({ opens, closes }) => closes === MIDNIGHT && opens !== MIDNIGHT);
    if (!tail || !evening || tail.closes >= evening.opens) continue;
    joined[previous] = joined[previous].map((item) => item === evening ? { ...item, closes: tail.closes } : item);
    joined[weekday] = joined[weekday].filter((item) => item !== tail);
  }
  return joined;
}

export function hoursDraft(point: Pick<ServiceProfilePoint, "opening_hours" | "opening_hours_rules">): HoursDraft {
  const rules = point.opening_hours_rules ?? [];
  return {
    mode: rules.length > 0 || !point.opening_hours ? "structured" : "text",
    days: joinOvernight(buildDays((weekday) => rules
      .filter((rule) => rule.weekday === weekday && !rule.is_closed)
      .map((rule) => newInterval(rule.opens_at ?? "", rule.closes_at ?? "")))),
    raw: point.opening_hours ?? "",
    cleared: false,
  };
}

/** Exactly one of the two fields: the API rejects a request with both. */
export function hoursPatch(draft: HoursDraft): { opening_hours_rules: OpeningHoursRule[] | null } | { opening_hours: string } {
  if (draft.cleared) return { opening_hours_rules: null };
  if (draft.mode === "text") return { opening_hours: draft.raw.trim() };
  return {
    opening_hours_rules: OPENING_HOURS_WEEKDAYS.flatMap((weekday): OpeningHoursRule[] => {
      const intervals = draft.days[weekday];
      if (intervals.length > 0) {
        return intervals.map(({ opens, closes }) => ({ weekday, is_closed: false, opens_at: opens, closes_at: closes }));
      }
      // A closed row covers the whole day and would overlap the end of the previous
      // shift. Without the row the API keeps the rest of the day closed anyway.
      if (overnightTail(draft.days, weekday)) return [];
      return [{ weekday, is_closed: true, opens_at: null, closes_at: null }];
    }),
  };
}

export function sameHours(left: HoursDraft, right: HoursDraft): boolean {
  return JSON.stringify(hoursPatch(left)) === JSON.stringify(hoursPatch(right));
}

export type HoursErrors = Partial<Record<OpeningHoursWeekday, string>>;

/** The checks of openinghours.NormalizeWeek in the API. Unfilled times are left to the required attribute. */
export function hoursErrors(draft: HoursDraft): HoursErrors {
  const errors: HoursErrors = {};
  if (draft.cleared || draft.mode === "text") return errors;
  for (const weekday of OPENING_HOURS_WEEKDAYS) {
    const intervals = draft.days[weekday].filter(({ opens, closes }) => opens && closes);
    if (intervals.some(({ opens, closes }) => opens === closes && opens !== MIDNIGHT)) {
      errors[weekday] = "Время открытия и закрытия совпадает. Для работы круглые сутки укажите 00:00–00:00.";
      continue;
    }
    const sorted = [...intervals].sort((left, right) => left.opens.localeCompare(right.opens));
    const overlaps = sorted.some((interval, index) => {
      const next = sorted[index + 1];
      return next !== undefined && (interval.closes === MIDNIGHT || isOvernight(interval) || interval.closes > next.opens);
    });
    if (overlaps) {
      errors[weekday] = "Интервалы этого дня пересекаются. Измените время или удалите лишний интервал.";
      continue;
    }
    const tail = overnightTail(draft.days, weekday);
    if (tail && sorted[0] && sorted[0].opens < tail) {
      const previous = OPENING_HOURS_DAY_LABELS[previousWeekday(weekday)].toLowerCase();
      errors[weekday] = `Ночная смена предыдущего дня (${previous}) длится до ${tail} и пересекается с этими часами. Начните этот день не раньше ${tail} или закончите смену раньше.`;
    }
  }
  return errors;
}

export function copyDay(days: HoursDays, source: OpeningHoursWeekday, targets: ReadonlySet<OpeningHoursWeekday>): HoursDays {
  return buildDays((weekday) => weekday !== source && targets.has(weekday)
    ? days[source].map(({ opens, closes }) => newInterval(opens, closes))
    : days[weekday]);
}
