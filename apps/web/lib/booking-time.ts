import { appConfig } from "@/config/app";

const locale = appConfig.regional.locale;
const HOUR_MS = 60 * 60 * 1000;

/** Returns the first zone the browser knows, or UTC. Call it once where a zone enters the UI. */
export function resolveTimeZone(...candidates: (string | null | undefined)[]): string {
  for (const timeZone of candidates) {
    if (!timeZone) continue;
    try {
      new Intl.DateTimeFormat("en-US", { timeZone });
      return timeZone;
    } catch {
      // Unknown to this browser: try the next candidate.
    }
  }
  return "UTC";
}

/** Wall-clock time in the zone as YYYY-MM-DDTHH:mm, the value format of a datetime-local input. */
export function toZonedInput(value: string | number, timeZone: string): string {
  const parts = new Intl.DateTimeFormat("en-US", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
    timeZone,
  }).formatToParts(new Date(value));
  const values = Object.fromEntries(parts.map((part) => [part.type, part.value]));
  return `${values.year}-${values.month}-${values.day}T${values.hour}:${values.minute}`;
}

/** Reads the wall-clock value as if it were UTC; null for a malformed or impossible date. */
function wallClockMs(value: string): number | null {
  if (!/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(value)) return null;
  const ms = Date.parse(`${value}:00Z`);
  return !Number.isNaN(ms) && new Date(ms).toISOString().startsWith(value) ? ms : null;
}

/**
 * Converts a datetime-local value, read as wall-clock time in the given zone, to a UTC timestamp.
 * Returns null for an invalid value and for a time skipped when clocks go forward.
 * A time that occurs twice when clocks go back resolves to its first occurrence.
 */
export function fromZonedInput(value: string, timeZone: string): string | null {
  const wallClock = wallClockMs(value);
  if (wallClock === null) return null;
  // The offsets a day before and a day after cover both sides of a nearby clock change.
  const matches = [wallClock - 24 * HOUR_MS, wallClock + 24 * HOUR_MS]
    .map((nearby) => {
      const offset = Date.parse(`${toZonedInput(nearby, timeZone)}:00Z`) - nearby;
      return wallClock - offset;
    })
    .filter((instant) => toZonedInput(instant, timeZone) === value);
  return matches.length > 0 ? new Date(Math.min(...matches)).toISOString() : null;
}

export function addMinutesToInput(value: string, minutes: number): string {
  const wallClock = wallClockMs(value);
  return wallClock === null ? "" : new Date(wallClock + minutes * 60_000).toISOString().slice(0, 16);
}

export type IntervalResult =
  | { ok: true; startsAt: string; endsAt: string }
  | { ok: false; field: "startsAt" | "endsAt"; message: string };

const INVALID_TIME = "Укажите дату и время. Если они указаны, такого времени нет из-за перевода часов";

export function parseZonedInterval(start: string, end: string, timeZone: string, now = Date.now()): IntervalResult {
  const startsAt = fromZonedInput(start, timeZone);
  if (!startsAt) return { ok: false, field: "startsAt", message: INVALID_TIME };
  if (Date.parse(startsAt) <= now) return { ok: false, field: "startsAt", message: "Это время уже прошло" };
  const endsAt = fromZonedInput(end, timeZone);
  if (!endsAt) return { ok: false, field: "endsAt", message: INVALID_TIME };
  if (Date.parse(endsAt) <= Date.parse(startsAt)) {
    return { ok: false, field: "endsAt", message: "Окончание должно быть позже начала" };
  }
  return { ok: true, startsAt, endsAt };
}

export function zonedDateKey(value: string, timeZone: string): string {
  return toZonedInput(value, timeZone).slice(0, 10);
}

export function formatDate(value: string, timeZone: string): string {
  return new Intl.DateTimeFormat(locale, { weekday: "short", day: "numeric", month: "long", year: "numeric", timeZone }).format(new Date(value));
}

export function formatDay(value: string, timeZone: string): { weekday: string; date: string } {
  const date = new Date(value);
  return {
    weekday: new Intl.DateTimeFormat(locale, { weekday: "short", timeZone }).format(date),
    date: new Intl.DateTimeFormat(locale, { day: "numeric", month: "short", timeZone }).format(date),
  };
}

export function formatTime(value: string, timeZone: string): string {
  return toZonedInput(value, timeZone).slice(11);
}

/** Word joiners keep "10:00–10:30" on one line. */
export function formatInterval(startsAt: string, endsAt: string, timeZone: string): string {
  const start = `${formatDate(startsAt, timeZone)}, ${formatTime(startsAt, timeZone)}`;
  return zonedDateKey(startsAt, timeZone) === zonedDateKey(endsAt, timeZone)
    ? `${start}\u2060–\u2060${formatTime(endsAt, timeZone)}`
    : `${start} — ${formatDate(endsAt, timeZone)}, ${formatTime(endsAt, timeZone)}`;
}

/** The last day of a stay that ends at the midnight after it, YYYY-MM-DD. */
export function lastDayKey(endsAt: string, timeZone: string): string {
  return toZonedInput(Date.parse(endsAt) - 1, timeZone).slice(0, 10);
}

/** "пт, 5 марта 2027 г., привезти с 08:00 до 10:00". */
export function formatDropOff(startsAt: string, dropOffUntil: string, timeZone: string): string {
  return `${formatDate(startsAt, timeZone)}, привезти с ${formatTime(startsAt, timeZone)} до ${formatTime(dropOffUntil, timeZone)}`;
}

/** The day when the car should be ready, or null when it is the day of the visit itself. */
export function formatReadyDay(startsAt: string, endsAt: string, timeZone: string): string | null {
  return lastDayKey(endsAt, timeZone) === zonedDateKey(startsAt, timeZone)
    ? null
    : formatDate(new Date(Date.parse(endsAt) - 1).toISOString(), timeZone);
}

/** Text of a visit of either kind; dropOffUntil is set for a booking by day. */
export function formatVisit(startsAt: string, endsAt: string, timeZone: string, dropOffUntil?: string | null): string {
  if (!dropOffUntil) return formatInterval(startsAt, endsAt, timeZone);
  const ready = formatReadyDay(startsAt, endsAt, timeZone);
  return formatDropOff(startsAt, dropOffUntil, timeZone) + (ready ? `. Срок готовности: ${ready}` : "");
}

/** Zone name with the offset in force at the given moment, for example "Europe/Warsaw, GMT+2". */
export function formatTimeZone(timeZone: string, at: string): string {
  const offset = new Intl.DateTimeFormat("en-US", { timeZoneName: "shortOffset", timeZone })
    .formatToParts(new Date(at))
    .find((part) => part.type === "timeZoneName")?.value;
  return offset ? `${timeZone}, ${offset}` : timeZone;
}
