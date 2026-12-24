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
