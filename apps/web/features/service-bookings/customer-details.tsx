import { Phone } from "lucide-react";
import { Plate } from "@/components/ui/plate";
import { OTHER_WORK_LABEL, type Booking, type BookingRequest } from "@/lib/bookings";

export function CustomerDetails({ item }: { item: Booking | BookingRequest }) {
  return (
    <dl className="mt-4 grid gap-3 border-t border-line pt-4 text-sm sm:grid-cols-2">
      {item.customer_phone && <div className="min-w-0">
        <dt className="text-xs text-muted">Телефон</dt>
        <dd><a className="inline-flex min-h-11 items-center gap-2 break-all font-semibold text-brand underline-offset-4 hover:underline" href={`tel:${item.customer_phone.replace(/[^+\d]/g, "")}`}><Phone className="size-4 shrink-0" aria-hidden="true" />{item.customer_phone}</a></dd>
      </div>}
      <div className="min-w-0"><dt className="text-xs text-muted">Услуга</dt><dd className="mt-1 break-words leading-6">{item.service_name || OTHER_WORK_LABEL}</dd></div>
      {(item.vehicle_description || item.vehicle_plate) && <div className="min-w-0"><dt className="text-xs text-muted">Автомобиль</dt><dd className="mt-1 grid justify-items-start gap-1.5 break-words leading-6">{item.vehicle_description}{item.vehicle_plate && <Plate>{item.vehicle_plate}</Plate>}</dd></div>}
      {item.comment && <div className="min-w-0 sm:col-span-2"><dt className="text-xs text-muted">Комментарий</dt><dd className="mt-1 whitespace-pre-wrap break-words leading-6">{item.comment}</dd></div>}
    </dl>
  );
}
