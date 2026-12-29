import {
  WEEKDAYS,
  formatOpeningHoursRule,
  rulesForWeekday,
  type OpeningHoursRule,
} from '@/lib/opening-hours';

export function OpeningHoursReadonly({ rules, raw }: { rules: OpeningHoursRule[]; raw: string }) {
  if (rules.length === 0) return <span className="whitespace-pre-line">{raw || '—'}</span>;

  return (
    <span className="grid gap-1">
      {WEEKDAYS.map(({ weekday, short }) => (
        <span className="grid grid-cols-[2.5rem_minmax(0,1fr)] tabular-nums" key={weekday}>
          <span className="text-muted">{short}</span>
          <span>{rulesForWeekday(rules, weekday).map(formatOpeningHoursRule).join(', ') || '—'}</span>
        </span>
      ))}
    </span>
  );
}
