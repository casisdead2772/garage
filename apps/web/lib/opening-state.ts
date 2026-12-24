import type { OpeningHoursRule, OpeningHoursWeekday } from "@/lib/auto-service-points";

export type OpeningState = {
  open: boolean;
  /** Less than an hour until closing. */
  closingSoon: boolean;
  label: string;
};

const DAY = 1440;
const WEEK = 7 * DAY;
const WEEKDAY_NAMES = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];
const ON_WEEKDAY = ["в понедельник", "во вторник", "в среду", "в четверг", "в пятницу", "в субботу", "в воскресенье"];

function toMinutes(value: string): number {
  const [hours, minutes] = value.split(":").map(Number);
  return hours * 60 + minutes;
}

function toClock(minute: number): string {
  const inDay = minute % DAY;
  return `${String(Math.floor(inDay / 60)).padStart(2, "0")}:${String(inDay % 60).padStart(2, "0")}`;
}

/** Minutes since Monday 00:00 on the service's own clock, or null for an unknown time zone. */
function minuteOfWeek(now: number, timeZone: string): number | null {
  try {
    const parts = new Intl.DateTimeFormat("en-GB", {
      weekday: "short", hour: "2-digit", minute: "2-digit", hourCycle: "h23", timeZone,
    }).formatToParts(new Date(now));
    const part = (type: Intl.DateTimeFormatPartTypes) => parts.find((item) => item.type === type)?.value ?? "";
    const weekday = WEEKDAY_NAMES.indexOf(part("weekday"));
    return weekday < 0 ? null : weekday * DAY + Number(part("hour")) * 60 + Number(part("minute"));
  } catch {
    return null;
  }
}

export function weekdayAt(now: number, timeZone: string): OpeningHoursWeekday | null {
  const minute = minuteOfWeek(now, timeZone);
  return minute === null ? null : (Math.floor(minute / DAY) as OpeningHoursWeekday);
}

/** Open intervals for the previous, current and next week, joined across midnight. */
function openIntervals(rules: OpeningHoursRule[]): { start: number; end: number }[] {
  const intervals = rules.flatMap((rule) => {
    if (rule.is_closed || !rule.opens_at || !rule.closes_at) return [];
    const start = rule.weekday * DAY + toMinutes(rule.opens_at);
    let end = rule.weekday * DAY + toMinutes(rule.closes_at);
    if (end <= start) end += DAY;
    return [-WEEK, 0, WEEK].map((shift) => ({ start: start + shift, end: end + shift }));
  }).sort((a, b) => a.start - b.start);

  const joined: { start: number; end: number }[] = [];
  for (const interval of intervals) {
    const previous = joined[joined.length - 1];
    if (previous && interval.start <= previous.end) previous.end = Math.max(previous.end, interval.end);
    else joined.push({ ...interval });
  }
  return joined;
}

/** Null when there is no structured schedule to judge by. */
export function openingState(rules: OpeningHoursRule[] | undefined, timeZone: string, now: number): OpeningState | null {
  if (!rules?.length) return null;
  const current = minuteOfWeek(now, timeZone);
  if (current === null) return null;

  const intervals = openIntervals(rules);
  const active = intervals.find((interval) => interval.start <= current && current < interval.end);
  if (active) {
    if (active.end - active.start >= WEEK) return { open: true, closingSoon: false, label: "Открыто круглосуточно" };
    const left = active.end - current;
    return { open: true, closingSoon: left <= 60, label: left < DAY ? `Открыто до ${toClock(active.end)}` : "Открыто" };
  }

  const next = intervals.find((interval) => interval.start > current);
  if (!next) return { open: false, closingSoon: false, label: "Закрыто" };
  const days = Math.floor(next.start / DAY) - Math.floor(current / DAY);
  const day = days === 0 ? "" : days === 1 ? "завтра " : `${ON_WEEKDAY[Math.floor(next.start / DAY) % 7]} `;
  return { open: false, closingSoon: false, label: `Закрыто, откроется ${day}в ${toClock(next.start)}` };
}
