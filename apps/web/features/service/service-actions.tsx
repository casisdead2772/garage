import { CalendarDays, Phone } from "lucide-react";
import Link from "next/link";
import { Button } from "@/components/ui/button";
import { bookingActionLabel, phoneHref, type AutoServicePoint } from "@/lib/auto-service-points";

/** Booking is the main action; a call takes its place when the service has no online booking. */
export function ServiceActions({ point, compact = false }: { point: AutoServicePoint; compact?: boolean }) {
  const bookable = point.online_booking !== "none";
  return (
    <div className={compact ? "flex gap-2" : "grid gap-3"}>
      {bookable && (
        <Button asChild size={compact ? "md" : "lg"} className={compact ? "flex-1" : undefined}>
          <Link href={`/services/${point.id}/booking`}><CalendarDays className="size-5" aria-hidden="true" />{bookingActionLabel(point.online_booking)}</Link>
        </Button>
      )}
      {point.phone && (
        <Button asChild size={compact || bookable ? "md" : "lg"} variant={bookable ? "secondary" : "primary"} className={compact && !bookable ? "flex-1" : undefined}>
          <a href={phoneHref(point.phone)} aria-label={`Позвонить: ${point.phone}`}>
            <Phone className="size-5" aria-hidden="true" />{compact ? "Позвонить" : point.phone}
          </a>
        </Button>
      )}
    </div>
  );
}
