import { formatDropOff, formatInterval, formatReadyDay, formatTimeZone } from "@/lib/booking-time";
import { cn } from "@/lib/cn";

/** An interval, or a drop-off window of a booking by day, that always names its time zone. */
export function BookingTimeText({ startsAt, endsAt, dropOffUntil, timeZone, className }: {
  startsAt: string;
  endsAt: string;
  /** Set for a booking by day. */
  dropOffUntil?: string | null;
  timeZone: string;
  className?: string;
}) {
  const ready = dropOffUntil ? formatReadyDay(startsAt, endsAt, timeZone) : null;
  return (
    <span className={cn("block font-semibold leading-6 text-ink", className)}>
      {dropOffUntil ? formatDropOff(startsAt, dropOffUntil, timeZone) : formatInterval(startsAt, endsAt, timeZone)}
      {ready && <span className="block">Срок готовности: {ready}</span>}
      <span className="block text-xs font-normal leading-5 text-muted">Часовой пояс: {formatTimeZone(timeZone, startsAt)}</span>
    </span>
  );
}
