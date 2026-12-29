"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { BookingTimeText } from "@/features/booking/booking-time-text";
import { DateTile } from "@/features/booking/date-tile";
import { VisitHistory } from "@/features/booking/visit-history";
import { bookingStatus, type Booking } from "@/lib/bookings";
import { actionErrorText, isConflict } from "./action-error";
import { cancelBooking, fetchChanges, serviceBookingKeys } from "./api";
import { CustomerDetails } from "./customer-details";
import { ReadyDay } from "./ready-day";
import { ReasonDialog } from "./reason-dialog";
import { VisitActions } from "./visit-actions";

export function BookingCard({ booking, pointId, timeZone, now }: {
  booking: Booking;
  pointId: string;
  timeZone: string;
  now: number;
}) {
  const queryClient = useQueryClient();
  const [cancelling, setCancelling] = useState(false);
  const refresh = () => queryClient.invalidateQueries({ queryKey: serviceBookingKeys.bookings(pointId) });
  const mutation = useMutation({
    mutationFn: (reason: string) => cancelBooking(booking, reason || "Отменено сервисом"),
    onSuccess: async () => {
      setCancelling(false);
      toast.success("Бронь отменена");
      await refresh();
    },
    onError: async (error) => {
      if (!isConflict(error)) return;
      setCancelling(false);
      await refresh();
    },
  });
  const status = bookingStatus(booking.status);
  // Time that the service keeps for itself, without a customer.
  const isBlocked = booking.customer_name === "";
  const error = mutation.isError ? actionErrorText(mutation.error) : null;

  return (
    <article className="min-w-0 rounded-2xl border border-line bg-white p-4 sm:p-5">
      <div className="flex items-start gap-3 sm:gap-4">
        <DateTile at={booking.starts_at} timeZone={timeZone} muted={booking.status !== "confirmed"} />
        <div className="min-w-0 flex-1">
          <Badge className="mb-1.5" tone={status.tone}>{status.label}</Badge>
          <h3 className="break-words text-base font-bold">{booking.customer_name || "Время занято"}</h3>
          <BookingTimeText className="mt-1 text-sm" startsAt={booking.starts_at} endsAt={booking.ends_at} dropOffUntil={booking.drop_off_until} timeZone={timeZone} />
        </div>
      </div>
      {booking.cancellation_reason && <p className="mt-3 whitespace-pre-wrap break-words rounded-xl bg-canvas p-3 text-sm leading-6"><span className="text-muted">Причина отмены:</span> {booking.cancellation_reason}</p>}
      {isBlocked ? booking.comment && <p className="mt-3 whitespace-pre-wrap break-words text-sm leading-6">{booking.comment}</p> : <CustomerDetails item={booking} />}
      <VisitHistory queryKey={serviceBookingKeys.history(pointId, booking.id, booking.version)} fetchChanges={() => fetchChanges("bookings", booking)} booking={booking} timeZone={timeZone} viewer="service" />
      {error && !cancelling && <Alert className="mt-4">{error}</Alert>}
      {!isBlocked && <VisitActions className="mt-4" pointId={pointId} visit={{ kind: "bookings", id: booking.id, version: booking.version }} status={booking.status} startsAt={booking.starts_at} timeZone={timeZone} now={now} />}
      {booking.status === "confirmed" && booking.kind === "day" && <ReadyDay booking={booking} timeZone={timeZone} now={now} onChanged={refresh} />}
      {booking.status === "confirmed" && Date.parse(booking.starts_at) > now && (
        <Button size="sm" className="mt-4 min-h-11" variant="secondary" disabled={mutation.isPending} onClick={() => { mutation.reset(); setCancelling(true); }}>{isBlocked ? "Освободить время" : "Отменить бронь"}</Button>
      )}
      <ReasonDialog
        open={cancelling}
        onOpenChange={(open) => { if (!open && !mutation.isPending) setCancelling(false); }}
        title={isBlocked ? "Освободить время?" : "Отменить бронь?"}
        description={`${booking.kind === "day" ? "Место" : "Время"} снова станет доступно для записи. Вернуть бронь нельзя.`}
        submitLabel={isBlocked ? "Освободить" : "Отменить бронь"}
        // Only a client with an account is told why.
        required={booking.client_id !== ""}
        pending={mutation.isPending}
        error={error}
        onSubmit={(reason) => mutation.mutate(reason)}
      />
    </article>
  );
}
