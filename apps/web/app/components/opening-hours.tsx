import type { OpeningHoursRule, OpeningHoursWeekday } from "@/lib/auto-service-points";
import { cn } from "@/lib/cn";

export const OPENING_HOURS_WEEKDAYS: OpeningHoursWeekday[] = [0, 1, 2, 3, 4, 5, 6];

export const OPENING_HOURS_DAY_LABELS: Record<OpeningHoursWeekday, string> = {
  0: "Понедельник",
  1: "Вторник",
  2: "Среда",
  3: "Четверг",
  4: "Пятница",
  5: "Суббота",
  6: "Воскресенье",
};

export const OPENING_HOURS_DAY_SHORT_LABELS: Record<OpeningHoursWeekday, string> = {
  0: "Пн",
  1: "Вт",
  2: "Ср",
  3: "Чт",
  4: "Пт",
  5: "Сб",
  6: "Вс",
};

function formatInterval(rule: OpeningHoursRule): string {
  if (rule.opens_at === "00:00" && rule.closes_at === "00:00") return "Круглосуточно";
  return `${rule.opens_at ?? "—"}–${rule.closes_at ?? "—"}`;
}

function isFullDay(rule: OpeningHoursRule): boolean {
  return !rule.is_closed && rule.opens_at === "00:00" && rule.closes_at === "00:00";
}

function openingHoursSummaryParts(rules: OpeningHoursRule[]): string[] {
  if (OPENING_HOURS_WEEKDAYS.every((weekday) => rules.some((rule) => rule.weekday === weekday && isFullDay(rule)))) {
    return ["Круглосуточно"];
  }

  const groups: { start: OpeningHoursWeekday; end: OpeningHoursWeekday; value: string }[] = [];
  for (const weekday of OPENING_HOURS_WEEKDAYS) {
    const dayRules = rules.filter((rule) => rule.weekday === weekday && !rule.is_closed);
    const value = dayRules.length > 0 ? dayRules.map(formatInterval).join(", ") : "выходной";
    const previous = groups[groups.length - 1];
    if (previous && previous.value === value) {
      previous.end = weekday;
    } else {
      groups.push({ start: weekday, end: weekday, value });
    }
  }

  return groups.map(({ start, end, value }) => {
    const days = start === end
      ? OPENING_HOURS_DAY_SHORT_LABELS[start]
      : `${OPENING_HOURS_DAY_SHORT_LABELS[start]}–${OPENING_HOURS_DAY_SHORT_LABELS[end]}`;
    return `${days}: ${value}`;
  });
}

export function OpeningHoursSummary({
  openingHours,
  rules,
  fallback,
}: {
  openingHours: string | null;
  rules: OpeningHoursRule[] | undefined;
  fallback: string;
}) {
  const parts = rules && rules.length > 0
    ? openingHoursSummaryParts(rules)
    : [openingHours?.trim() === "24/7" ? "Круглосуточно" : openingHours || fallback];

  return (
    <span className="wrap-anywhere" aria-label="Краткие часы работы">
      {parts.map((part, index) => (
        <span key={`${part}-${index}`}>
          {index > 0 && ", "}
          {part}
        </span>
      ))}
    </span>
  );
}

export function OpeningHoursWeekly({
  rules,
  shortLabels = false,
  today = null,
}: {
  rules: OpeningHoursRule[];
  shortLabels?: boolean;
  /** Highlighted day. */
  today?: OpeningHoursWeekday | null;
}) {
  const labels = shortLabels ? OPENING_HOURS_DAY_SHORT_LABELS : OPENING_HOURS_DAY_LABELS;

  return (
    <dl
      className={shortLabels ? "grid w-full min-w-0 gap-1.5 text-sm" : "grid w-full min-w-0 gap-2"}
      aria-label="Часы работы по дням недели, местное время сервиса"
    >
      {OPENING_HOURS_WEEKDAYS.map((weekday) => {
        const dayRules = rules.filter((rule) => rule.weekday === weekday && !rule.is_closed);
        return (
          <div
            className={cn(
              "grid items-start",
              shortLabels ? "grid-cols-[2.25rem_minmax(0,1fr)] gap-2" : "grid-cols-[minmax(92px,0.55fr)_minmax(0,1fr)] gap-3",
              weekday === today && "font-semibold",
            )}
            aria-current={weekday === today ? "date" : undefined}
            key={weekday}
          >
            <dt className="text-muted">{labels[weekday]}</dt>
            <dd className="min-w-0 break-words text-ink">
              {dayRules.length === 0 ? "Выходной" : (
                <ul className="grid gap-0.5">
                  {dayRules.map((rule, index) => (
                    <li key={`${rule.opens_at}-${rule.closes_at}-${index}`}>{formatInterval(rule)}</li>
                  ))}
                </ul>
              )}
            </dd>
          </div>
        );
      })}
    </dl>
  );
}

export default function OpeningHours({
  openingHours,
  rules,
  fallback,
  shortLabels = false,
  today = null,
}: {
  openingHours: string | null;
  rules: OpeningHoursRule[] | undefined;
  fallback: string;
  shortLabels?: boolean;
  today?: OpeningHoursWeekday | null;
}) {
  if (rules && rules.length > 0) {
    if (OPENING_HOURS_WEEKDAYS.every((weekday) => rules.some((rule) => rule.weekday === weekday && isFullDay(rule)))) {
      return <OpeningHoursSummary openingHours={openingHours} rules={rules} fallback={fallback} />;
    }
    return <OpeningHoursWeekly rules={rules} shortLabels={shortLabels} today={today} />;
  }
  return <OpeningHoursSummary openingHours={openingHours} rules={rules} fallback={fallback} />;
}
