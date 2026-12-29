"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { BookingTimeText } from "@/features/booking/booking-time-text";
import { DateTile } from "@/features/booking/date-tile";
import { VisitHistory } from "@/features/booking/visit-history";
import { ReportButton } from "@/features/reports/report-button";
import { formatInterval, formatTimeZone } from "@/lib/booking-time";
import { bookingStatus, isOpenRequest, type BookingRequest } from "@/lib/bookings";
import { actionErrorText, isConflict } from "./action-error";
import { fetchChanges, sendRequestAction, serviceBookingKeys, type RequestAction } from "./api";
import { CustomerDetails } from "./customer-details";
import { ProposeDialog } from "./propose-dialog";
import { ReasonDialog } from "./reason-dialog";

const SUCCESS_TEXT: Record<RequestAction["action"], string> = {
  confirm: "Заявка подтверждена. Она теперь в «Записях»",
  reject: "Заявка отклонена",
  cancel: "Заявка отменена",
  "propose-time": "Предложение отправлено",
};

export function RequestCard({ request, pointId, timeZone, now }: {
  request: BookingRequest;
  pointId: string;
  timeZone: string;
  now: number;
}) {
  const queryClient = useQueryClient();
  const [dialog, setDialog] = useState<"propose" | "reject" | "cancel" | null>(null);
  const refresh = () => queryClient.invalidateQueries({ queryKey: serviceBookingKeys.requests(pointId) });
  const mutation = useMutation({
    mutationFn: (action: RequestAction) => sendRequestAction(request, action),
    onSuccess: async (_, { action }) => {
      setDialog(null);
      toast.success(SUCCESS_TEXT[action]);
      await refresh();
    },
    onError: async (error) => {
      if (!isConflict(error)) return;
      setDialog(null);
      await refresh();
    },
  });

  const status = bookingStatus(request.status);
  const isOpen = isOpenRequest(request);
  const isAgreedAhead = request.status === "confirmed" && request.agreed_starts_at !== null && Date.parse(request.agreed_starts_at) > now;
  const isProposed = request.status === "proposed";
  const error = mutation.isError ? actionErrorText(mutation.error) : null;
  const confirmInterval = request.proposed_starts_at && request.proposed_ends_at
    ? { startsAt: request.proposed_starts_at, endsAt: request.proposed_ends_at }
    : { startsAt: request.desired_starts_at, endsAt: request.desired_ends_at };

  function openDialog(next: typeof dialog) {
    mutation.reset();
    setDialog(next);
  }

  const dialogProps = {
    onOpenChange: (open: boolean) => { if (!open && !mutation.isPending) setDialog(null); },
    pending: mutation.isPending,
    error,
  };

  return (
    <article className="min-w-0 rounded-2xl border border-line bg-white p-4 sm:p-5">
      <div className="flex items-start gap-3 sm:gap-4">
        <DateTile at={request.agreed_starts_at ?? confirmInterval.startsAt} timeZone={timeZone} muted={!isOpen && request.status !== "confirmed"} />
        <div className="min-w-0 flex-1">
          <Badge className="mb-1.5" tone={status.tone}>{status.label}</Badge>
          <h3 className="break-words text-base font-bold">{request.customer_name}</h3>
        </div>
      </div>
      <dl className="mt-3 grid gap-3 text-sm">
        {request.agreed_starts_at && request.agreed_ends_at && (
          <div><dt className="text-xs text-muted">Согласовано</dt><dd><BookingTimeText startsAt={request.agreed_starts_at} endsAt={request.agreed_ends_at} timeZone={timeZone} /></dd></div>
        )}
        {request.proposed_starts_at && request.proposed_ends_at && (
          <div><dt className="text-xs text-muted">Вы предложили</dt><dd><BookingTimeText startsAt={request.proposed_starts_at} endsAt={request.proposed_ends_at} timeZone={timeZone} /></dd></div>
        )}
        <div><dt className="text-xs text-muted">Клиент просит</dt><dd><BookingTimeText startsAt={request.desired_starts_at} endsAt={request.desired_ends_at} timeZone={timeZone} /></dd></div>
      </dl>
      {request.decision_comment && <p className="mt-3 whitespace-pre-wrap break-words rounded-xl bg-canvas p-3 text-sm leading-6"><span className="text-muted">Ваш ответ:</span> {request.decision_comment}</p>}
      <CustomerDetails item={request} />
      <VisitHistory queryKey={serviceBookingKeys.history(pointId, request.id, request.version)} fetchChanges={() => fetchChanges("booking-requests", request)} timeZone={timeZone} viewer="service" />
      {error && !dialog && <Alert className="mt-4">{error}</Alert>}

      {isOpen && (
        <div className="mt-4 flex flex-wrap gap-2 border-t border-line pt-4">
          <ConfirmDialog
            trigger={<Button size="sm" className="min-h-11" loading={mutation.isPending && !dialog}>{isProposed ? "Клиент согласен" : "Подтвердить"}</Button>}
            title={isProposed ? "Клиент согласился на это время?" : "Подтвердить заявку?"}
            description={`${formatInterval(confirmInterval.startsAt, confirmInterval.endsAt, timeZone)} (${formatTimeZone(timeZone, confirmInterval.startsAt)}). Пост будет занят на это время.`}
            confirmLabel="Подтвердить"
            onConfirm={() => mutation.mutate({ action: "confirm", body: {} })}
          />
          <Button size="sm" className="min-h-11" variant="secondary" disabled={mutation.isPending} onClick={() => openDialog("propose")}>Другое время</Button>
          <Button size="sm" className="min-h-11" variant="ghost" disabled={mutation.isPending} onClick={() => openDialog("reject")}>Отклонить</Button>
        </div>
      )}
      <ReportButton className="mr-2 mt-4" pointId={pointId} visit={{ booking_request_id: request.id }} status={request.status} startsAt={request.agreed_starts_at} timeZone={timeZone} now={now} />
      {(isOpen || isAgreedAhead) && (
        <Button size="sm" className="mt-2 min-h-11" variant="ghost" disabled={mutation.isPending} onClick={() => openDialog("cancel")}>{isAgreedAhead ? "Отменить запись" : "Отменить заявку"}</Button>
      )}

      <ProposeDialog
        {...dialogProps}
        open={dialog === "propose"}
        request={request}
        timeZone={timeZone}
        onSubmit={(body) => mutation.mutate({ action: "propose-time", body })}
      />
      <ReasonDialog
        {...dialogProps}
        open={dialog === "reject"}
        title="Отклонить заявку?"
        description="Клиент увидит отказ. Вернуть заявку в работу нельзя."
        submitLabel="Отклонить"
        onSubmit={(reason) => mutation.mutate({ action: "reject", body: { decision_comment: reason } })}
      />
      <ReasonDialog
        {...dialogProps}
        open={dialog === "cancel"}
        title={isAgreedAhead ? "Отменить запись?" : "Отменить заявку?"}
        description="Используйте, если клиент отказался или визит не состоится. Вернуть заявку нельзя."
        submitLabel={isAgreedAhead ? "Отменить запись" : "Отменить заявку"}
        onSubmit={(reason) => mutation.mutate({ action: "cancel", body: { decision_comment: reason } })}
      />
    </article>
  );
}
