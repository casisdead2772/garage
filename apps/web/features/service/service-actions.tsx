import { CalendarDays, Phone } from "lucide-react";
import Link from "next/link";
import { Button } from "@/components/ui/button";
import { bookingActionLabel, isBookable, phoneHref, type AutoServicePoint } from "@/lib/auto-service-points";
import { bookingPath } from "@/lib/service-offers";

/** Booking is the main action; a call takes its place when the service has no online booking. */
export function ServiceActions({ point, choice, compact = false }: { point: AutoServicePoint; choice?: { serviceId?: string; vehicleId?: string }; compact?: boolean }) {
  const bookable = isBookable(point);
  return (
    <div className={compact ? "flex gap-2" : "grid gap-3"}>
      {bookable && (
        <Button asChild size={compact ? "md" : "lg"} className={compact ? "flex-1" : undefined}>
          <Link href={bookingPath(point.id, choice)}><CalendarDays className="size-5" aria-hidden="true" />{bookingActionLabel(point)}</Link>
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
