export type OpeningHoursWeekday = 0 | 1 | 2 | 3 | 4 | 5 | 6;

export interface OpeningHoursRule {
  weekday: OpeningHoursWeekday;
  is_closed: boolean;
  opens_at: string | null;
  closes_at: string | null;
}

export const WEEKDAYS: readonly { weekday: OpeningHoursWeekday; short: string; full: string }[] = [
  { weekday: 0, short: 'Пн', full: 'Понедельник' },
  { weekday: 1, short: 'Вт', full: 'Вторник' },
  { weekday: 2, short: 'Ср', full: 'Среда' },
  { weekday: 3, short: 'Чт', full: 'Четверг' },
  { weekday: 4, short: 'Пт', full: 'Пятница' },
  { weekday: 5, short: 'Сб', full: 'Суббота' },
  { weekday: 6, short: 'Вс', full: 'Воскресенье' },
];

export function rulesForWeekday(rules: OpeningHoursRule[], weekday: OpeningHoursWeekday) {
  return rules.filter((rule) => rule.weekday === weekday);
}

export function formatOpeningHoursRule(rule: OpeningHoursRule): string {
  if (rule.is_closed) return 'Выходной';
  if (!rule.opens_at || !rule.closes_at) return '—';
  if (rule.opens_at === '00:00' && rule.closes_at === '00:00') return 'Круглосуточно';
  return `${rule.opens_at}–${rule.closes_at}`;
}

export interface IntervalDraft {
  opens_at: string;
  closes_at: string;
}

/** `unset` days are never sent as closed: the administrator has to decide on every day. */
export type DayKind = 'unset' | 'open' | 'all_day' | 'closed';

export interface DayDraft {
  weekday: OpeningHoursWeekday;
  kind: DayKind;
  /** Used only when kind is `open`. */
  intervals: IntervalDraft[];
}

export interface HoursDraft {
  mode: 'structured' | 'raw';
  text: string;
  days: DayDraft[];
}

export function createHoursDraft(text: string, rules: OpeningHoursRule[]): HoursDraft {
  return {
    mode: rules.length > 0 ? 'structured' : 'raw',
    text,
    days: WEEKDAYS.map(({ weekday }): DayDraft => {
      const dayRules = rulesForWeekday(rules, weekday);
      const [first] = dayRules;
      if (!first) return { weekday, kind: 'unset', intervals: [] };
      if (dayRules.some((rule) => rule.is_closed)) return { weekday, kind: 'closed', intervals: [] };
      if (dayRules.length === 1 && first.opens_at === '00:00' && first.closes_at === '00:00') {
        return { weekday, kind: 'all_day', intervals: [] };
      }
      return {
        weekday,
        kind: 'open',
        intervals: dayRules.map((rule) => ({ opens_at: rule.opens_at ?? '', closes_at: rule.closes_at ?? '' })),
      };
    }),
  };
}

function minutes(value: string): number {
  return Number(value.slice(0, 2)) * 60 + Number(value.slice(3, 5));
}

function isOvernight({ opens_at, closes_at }: IntervalDraft): boolean {
  return closes_at !== '00:00' && minutes(opens_at) > minutes(closes_at);
}

/** Mirrors NormalizeWeek in apps/api/internal/openinghours. Returns an error text or an empty string. */
export function validateWeek(days: DayDraft[]): string {
  const unset = days.filter((day) => day.kind === 'unset').map((day) => WEEKDAYS[day.weekday]?.short);
  if (unset.length > 0) return `Укажите часы или выходной для каждого дня. Не заполнены: ${unset.join(', ')}.`;

  const occupied: [number, number][][] = WEEKDAYS.map(() => []);
  for (const day of days) {
    const label = WEEKDAYS[day.weekday]?.full;
    if (day.kind === 'all_day') occupied[day.weekday]?.push([0, 1440]);
    if (day.kind !== 'open') continue;
    if (day.intervals.length === 0) return `${label}: добавьте интервал или выберите «Выходной».`;
    for (const interval of day.intervals) {
      if (!interval.opens_at || !interval.closes_at) return `${label}: заполните начало и окончание каждого интервала.`;
      const opens = minutes(interval.opens_at);
      const closes = minutes(interval.closes_at) || 1440;
      if (opens === closes) return `${label}: начало и окончание интервала совпадают.`;
      if (opens < closes) {
        occupied[day.weekday]?.push([opens, closes]);
      } else {
        occupied[day.weekday]?.push([opens, 1440]);
        occupied[(day.weekday + 1) % 7]?.push([0, closes]);
      }
    }
  }

  for (const [weekday, intervals] of occupied.entries()) {
    intervals.sort((a, b) => a[0] - b[0]);
    if (intervals.some((item, index) => index > 0 && item[0] < (intervals[index - 1]?.[1] ?? 0))) {
      return `${WEEKDAYS[weekday]?.full}: интервалы пересекаются. Проверьте и работу предыдущего дня через полночь.`;
    }
  }
  return '';
}

export function weekToRules(days: DayDraft[]): OpeningHoursRule[] {
  return days.flatMap((day): OpeningHoursRule[] => {
    const { weekday } = day;
    if (day.kind === 'all_day') return [{ weekday, is_closed: false, opens_at: '00:00', closes_at: '00:00' }];
    if (day.kind === 'open') return day.intervals.map((interval) => ({ weekday, is_closed: false, ...interval }));
    // The API rejects a closed day that starts with the tail of the previous night, so the tail alone describes it.
    const previous = days[(weekday + 6) % 7];
    if (previous?.kind === 'open' && previous.intervals.some(isOvernight)) return [];
    return [{ weekday, is_closed: true, opens_at: null, closes_at: null }];
  });
}

export type HoursPatch = { opening_hours: string } | { opening_hours_rules: OpeningHoursRule[] };

/** Returns null when saving must leave the stored hours alone. */
export function hoursPatch(original: HoursDraft, draft: HoursDraft): HoursPatch | null {
  if (draft.mode === 'raw') {
    const text = draft.text.trim();
    return original.mode === 'raw' && text === original.text.trim() ? null : { opening_hours: text };
  }
  if (draft.days.every((day) => day.kind === 'unset')) return null;
  if (original.mode === 'structured' && JSON.stringify(draft.days) === JSON.stringify(original.days)) return null;
  return { opening_hours_rules: weekToRules(draft.days) };
}
