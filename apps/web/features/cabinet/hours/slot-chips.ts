import { OPENING_HOURS_WEEKDAYS } from "@/app/components/opening-hours";
import type { OpeningHoursWeekday } from "@/lib/auto-service-points";
import { buildDays, joinOvernight, newInterval, type HoursDays } from "./hours-draft";

const DAY = 24 * 60;

/** Local minutes of one calendar day; `to` is 1440 at its end. */
type Segment = { from: number; to: number };
type Week = Record<OpeningHoursWeekday, Segment[]>;

/** A start time of the day. An open one is offered to clients. */
export type SlotChip = { start: number; open: boolean };
/** The widest hours of a day since it was last edited by hand, so that a removed first or last slot can come back. */
export type SlotFrames = Partial<Record<OpeningHoursWeekday, Segment>>;

const toMinutes = (time: string) => Number(time.slice(0, 2)) * 60 + Number(time.slice(3));

export function formatMinutes(value: number): string {
  const minutes = value % DAY;
  return `${String(Math.floor(minutes / 60)).padStart(2, "0")}:${String(minutes % 60).padStart(2, "0")}`;
}

const nextWeekday = (weekday: OpeningHoursWeekday) => ((weekday + 1) % 7) as OpeningHoursWeekday;

/** The week as the API stores it: a night shift becomes two parts, each in its own day. */
function toWeek(days: HoursDays): Week {
  const week: Week = { 0: [], 1: [], 2: [], 3: [], 4: [], 5: [], 6: [] };
  for (const weekday of OPENING_HOURS_WEEKDAYS) {
    for (const { opens, closes } of days[weekday]) {
      const from = toMinutes(opens);
      const to = toMinutes(closes);
      if (to > from) week[weekday].push({ from, to });
      else {
        week[weekday].push({ from, to: DAY });
        if (to > 0) week[nextWeekday(weekday)].push({ from: 0, to });
      }
    }
  }
  for (const weekday of OPENING_HOURS_WEEKDAYS) week[weekday].sort((left, right) => left.from - right.from);
  return week;
}

/** How long the open time goes on without a break after the segment, in minutes of its day. */
function openUntil(week: Week, weekday: OpeningHoursWeekday, segment: Segment): number {
  let until = segment.to;
  for (const next of week[weekday]) if (next.from === until) until = next.to;
  const tomorrow = until === DAY ? week[nextWeekday(weekday)].find((next) => next.from === 0) : undefined;
  return tomorrow ? DAY + tomorrow.to : until;
}

/** The start times of one calendar day, with the closed ones between and around them. */
export function slotChips(days: HoursDays, weekday: OpeningHoursWeekday, step: number, frame?: Segment): SlotChip[] {
  const week = toWeek(days);
  const segments = week[weekday];
  const chips: SlotChip[] = [];
  const closed = (from: number, to: number) => {
    for (let start = from; start + step <= to; start += step) chips.push({ start, open: false });
  };
  const first = segments[0];
  if (!first) {
    if (frame) closed(frame.from, frame.to);
    return chips;
  }
  if (frame) closed(first.from - Math.floor(Math.max(0, first.from - frame.from) / step) * step, first.from);
  segments.forEach((segment, index) => {
    const until = openUntil(week, weekday, segment);
    for (let start = segment.from; start < segment.to; start += step) {
      if (start + step <= until) chips.push({ start, open: true });
    }
    const next = segments[index + 1];
    if (next) closed(segment.to, next.from);
    else if (frame) closed(segment.to, frame.to);
  });
  return chips;
}

/** Removes an open slot, splitting the hours around it, or returns a closed one. */
export function toggleSlot(days: HoursDays, weekday: OpeningHoursWeekday, step: number, { start, open }: SlotChip, frame?: Segment): HoursDays {
  const week = toWeek(days);
  const end = Math.min(start + step, DAY);
  if (open) {
    week[weekday] = week[weekday].flatMap((segment) => {
      if (start < segment.from || start >= segment.to) return [segment];
      // A rest without room for a slot offers nothing, unless the time goes on after midnight.
      const rest = { from: end, to: segment.to };
      return [{ from: segment.from, to: start }, rest].filter(({ from, to }) => to - from >= step || (to > from && to === DAY));
    });
  } else {
    // The rest dropped with the last slot of the day comes back with it.
    const isLast = frame !== undefined && frame.to > end && frame.to - end < step && week[weekday].every((segment) => segment.to <= start);
    let added: Segment = { from: start, to: isLast ? frame.to : end };
    const others = week[weekday].filter((segment) => {
      if (segment.to !== added.from && segment.from !== added.to) return true;
      added = { from: Math.min(segment.from, added.from), to: Math.max(segment.to, added.to) };
      return false;
    });
    week[weekday] = [...others, added].sort((left, right) => left.from - right.from);
  }
  return joinOvernight(buildDays((day) => week[day].map(({ from, to }) => newInterval(formatMinutes(from), formatMinutes(to)))));
}

/** Call before a slot is changed: remembers the present bounds of the day. */
export function widenFrame(days: HoursDays, weekday: OpeningHoursWeekday, frames: SlotFrames): SlotFrames {
  const segments = toWeek(days)[weekday];
  if (segments.length === 0) return frames;
  const frame = frames[weekday];
  return {
    ...frames,
    [weekday]: {
      from: Math.min(segments[0].from, frame?.from ?? DAY),
      to: Math.max(...segments.map((segment) => segment.to), frame?.to ?? 0),
    },
  };
}

/** Chips need complete times without overlaps. */
export function hoursAreComplete(days: HoursDays): boolean {
  return OPENING_HOURS_WEEKDAYS.every((weekday) => days[weekday].every(({ opens, closes }) => opens && closes));
}
