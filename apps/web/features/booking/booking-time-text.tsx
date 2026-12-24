import { formatInterval, formatTimeZone } from "@/lib/booking-time";
import { cn } from "@/lib/cn";

/** An interval that always names its time zone. */
export function BookingTimeText({ startsAt, endsAt, timeZone, className }: {
  startsAt: string;
  endsAt: string;
  timeZone: string;
  className?: string;
}) {
  return (
    <span className={cn("block font-semibold leading-6 text-ink", className)}>
      {formatInterval(startsAt, endsAt, timeZone)}
      <span className="block text-xs font-normal leading-5 text-muted">Часовой пояс: {formatTimeZone(timeZone, startsAt)}</span>
    </span>
  );
}
