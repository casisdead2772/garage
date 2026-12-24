import { formatDay } from "@/lib/booking-time";
import { cn } from "@/lib/cn";

/** Calendar leaf for scanning a list by day. Decorative: the full date is always written next to it. */
export function DateTile({ at, timeZone, muted = false }: { at: string; timeZone: string; muted?: boolean }) {
  const { weekday, date } = formatDay(at, timeZone);
  const [day, month] = date.split(" ");
  return (
    <span className="flex w-14 shrink-0 flex-col self-start overflow-hidden rounded-xl border border-edge bg-white text-center" aria-hidden="true">
      <span className={cn("py-0.5 text-xs font-semibold text-white", muted ? "bg-muted" : "bg-plate")}>{weekday}</span>
      <span className="pt-1 text-xl font-extrabold leading-6 tabular-nums">{day}</span>
      <span className="pb-1 text-xs leading-4 text-muted">{month}</span>
    </span>
  );
}
