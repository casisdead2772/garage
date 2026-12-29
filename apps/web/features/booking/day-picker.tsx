import { CalendarX } from "lucide-react";
import type { ReactNode } from "react";
import { EmptyState } from "@/components/ui/states";
import { formatDate, formatDay, formatTime } from "@/lib/booking-time";
import type { BookingDay } from "@/lib/bookings";
import { cn } from "@/lib/cn";
import { SLOT_DAYS } from "./api";
import { choiceClass } from "./choice";

/** Free days of a service that takes cars without an hour. */
export function DayPicker({ days, value, timeZone, error, disabled, emptyDescription, emptyAction, onChange }: {
  days: BookingDay[];
  value: string;
  timeZone: string;
  error?: string;
  disabled: boolean;
  emptyDescription: string;
  emptyAction?: ReactNode;
  onChange: (day: BookingDay) => void;
}) {
  if (days.length === 0) {
    return <EmptyState icon={<CalendarX className="size-6" />} title={`Свободных дней на ближайшие ${SLOT_DAYS} дней нет`} description={emptyDescription} action={emptyAction} />;
  }
  return (
    <fieldset className="min-w-0" disabled={disabled}>
      <legend className="text-sm font-semibold text-ink">Когда привезёте машину</legend>
      <div className="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-3 xl:grid-cols-4" data-field="day">
        {days.map((day) => {
          const { weekday, date } = formatDay(day.starts_at, timeZone);
          return (
            <label className="relative min-w-0 cursor-pointer" key={day.date}>
              <input
                className="peer sr-only"
                type="radio"
                name="booking-whole-day"
                value={day.date}
                checked={day.date === value}
                aria-label={`${formatDate(day.starts_at, timeZone)}, привезти с ${formatTime(day.starts_at, timeZone)} до ${formatTime(day.drop_off_until, timeZone)}, мест: ${day.places_left}`}
                onChange={() => onChange(day)}
              />
              <span className={cn(choiceClass, "flex min-h-20 flex-col justify-center px-3 py-2")}>
                <strong className="text-sm text-ink"><span className="capitalize">{weekday}</span>, {date}</strong>
                <span className="mt-0.5 text-xs leading-5 text-muted">с {formatTime(day.starts_at, timeZone)} до {formatTime(day.drop_off_until, timeZone)}</span>
              </span>
            </label>
          );
        })}
      </div>
      {error && <p className="mt-2 text-sm font-medium text-danger" role="alert">{error}</p>}
      <p className="mt-3 text-xs leading-5 text-muted">Точный час выбирать не нужно. Когда машина будет готова, сервис сообщит после осмотра.</p>
    </fieldset>
  );
}
