import {
  WEEKDAYS,
  formatOpeningHoursRule,
  rulesForWeekday,
  type OpeningHoursRule,
} from '@/lib/opening-hours';

export function OpeningHoursReadonly({ rules, raw }: { rules: OpeningHoursRule[]; raw: string }) {
  if (rules.length === 0) return <span className="opening-hours-raw">{raw || '—'}</span>;

  return (
    <div className="opening-hours-readonly">
      {WEEKDAYS.map(({ weekday, short, full }) => {
        const dayRules = rulesForWeekday(rules, weekday);
        return (
          <div className="opening-hours-readonly__day" key={weekday}>
            <span className="opening-hours-readonly__weekday" aria-label={full}>{short}</span>
            <span>
              {dayRules.length === 0 ? '—' : dayRules.some((rule) => rule.is_closed)
                ? 'Выходной'
                : dayRules.map((rule, index) => (
                  <span className="opening-hours-readonly__interval" key={`${rule.opens_at}-${rule.closes_at}-${index}`}>
                    {formatOpeningHoursRule(rule)}
                  </span>
                ))}
            </span>
          </div>
        );
      })}
    </div>
  );
}
