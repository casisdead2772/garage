"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Check } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { ReportButton } from "@/features/reports/report-button";
import { errorText } from "@/lib/api-client";
import { toZonedInput, zonedDateKey } from "@/lib/booking-time";
import { cn } from "@/lib/cn";
import { closeVisit, serviceBookingKeys, type VisitRef } from "./api";

/** Closes a visit in one tap on its day or later. The report is a separate step that may be skipped. */
export function VisitActions({ pointId, visit, status, startsAt, timeZone, now, className }: {
  pointId: string;
  visit: VisitRef;
  status: string;
  startsAt: string | null;
  timeZone: string;
  now: number;
  className?: string;
}) {
  const queryClient = useQueryClient();
  const close = useMutation({
    mutationFn: (action: "complete" | "no-show") => closeVisit(pointId, visit, action),
    onSuccess: (_, action) => toast.success(action === "complete" ? "Визит завершён. Можно отправить клиенту отчёт" : "Отмечено: клиент не приехал"),
    onError: (error) => toast.error(errorText(error)),
    onSettled: () => Promise.all([
      queryClient.invalidateQueries({ queryKey: serviceBookingKeys.bookings(pointId) }),
      queryClient.invalidateQueries({ queryKey: serviceBookingKeys.requests(pointId) }),
    ]),
  });
  const link = visit.kind === "bookings" ? { booking_id: visit.id } : { booking_request_id: visit.id };
  if (status === "completed") return <div className={className}><ReportButton pointId={pointId} visit={link} /></div>;
  const hasCome = startsAt !== null && zonedDateKey(startsAt, timeZone) <= toZonedInput(now, timeZone).slice(0, 10);
  if (status !== "confirmed" || !hasCome) return null;
  return (
    <div className={cn("flex flex-wrap gap-2", className)}>
      <Button size="sm" className="min-h-11" loading={close.isPending && close.variables === "complete"} disabled={close.isPending} onClick={() => close.mutate("complete")}><Check className="size-4" aria-hidden="true" />Готово</Button>
      {Date.parse(startsAt) <= now && (
        <ConfirmDialog
          trigger={<Button size="sm" className="min-h-11" variant="ghost" loading={close.isPending && close.variables === "no-show"} disabled={close.isPending}>Не приехал</Button>}
          title="Клиент не приехал?"
          description="Визит закроется, время освободится. Отменить это нельзя."
          confirmLabel="Не приехал"
          onConfirm={() => close.mutate("no-show")}
        />
      )}
    </div>
  );
}
