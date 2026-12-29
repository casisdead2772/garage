"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { CalendarPlus, Navigation, Phone, RotateCcw } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { BookingTimeText } from "@/features/booking/booking-time-text";
import { DateTile } from "@/features/booking/date-tile";
import { VisitHistory } from "@/features/booking/visit-history";
import { downloadCalendar, phoneUrl, routeUrl } from "@/features/booking/visit-links";
import { VisitReportLink } from "@/features/reports/my-reports";
import { formatInterval, formatTime, formatVisit, resolveTimeZone, zonedDateKey } from "@/lib/booking-time";
import { bookingStatus, OTHER_WORK_LABEL } from "@/lib/bookings";
import { cn } from "@/lib/cn";
import { fetchVisitChanges, isConflict, myBookingsKey, sendVisitAction, visitErrorText, type VisitAction } from "./api";
import { MoveDialog } from "./move-dialog";
import { canChange, hint, type Visit } from "./visits";

const SUCCESS_TEXT: Record<VisitAction["type"], string> = {
  accept: "Время согласовано, вы записаны",
  cancel: "Запись отменена",
  move: "Время изменено",
};

export function VisitCard({ visit, now, large = false }: { visit: Visit; now: number; large?: boolean }) {
  const { item } = visit;
  const queryClient = useQueryClient();
  const [moving, setMoving] = useState(false);
  const refresh = () => queryClient.invalidateQueries({ queryKey: myBookingsKey });
  const mutation = useMutation({
    mutationFn: (action: VisitAction) => sendVisitAction(visit, action),
    onSuccess: async (_, { type }) => {
      setMoving(false);
      toast.success(type === "move" && visit.kind === "request" ? "Новое время отправлено сервису" : SUCCESS_TEXT[type]);
      await refresh();
    },
    onError: async (error) => {
      if (isConflict(error)) await refresh();
    },
  });

  const timeZone = resolveTimeZone(item.time_zone);
  const status = bookingStatus(item.status);
  const dropOffUntil = visit.kind === "booking" ? visit.item.drop_off_until : null;
  const servicePath = `/services/${item.auto_service_point_id}`;
  const vehicle = [item.vehicle_description, item.vehicle_plate].filter(Boolean).join(", ");
  const isProposal = visit.kind === "request" && visit.item.status === "proposed";
  const isPast = Date.parse(visit.startsAt) <= now;
  const changeable = canChange(visit, now);
  const note = hint(visit, now);
  const answer = visit.kind === "request" ? visit.item.decision_comment : visit.item.cancellation_reason;
  const error = mutation.isError ? visitErrorText(mutation.error) : null;
  const pendingAction = mutation.isPending ? mutation.variables.type : null;

  const repeat = new URLSearchParams();
  if (item.service_id) repeat.set("service_id", item.service_id);
  if (item.garage_vehicle_id) repeat.set("vehicle_id", item.garage_vehicle_id);

  const record = new URLSearchParams({ record: item.service_name || item.comment || "Ремонт", on: zonedDateKey(visit.startsAt, timeZone), at: item.service_point_name });
  if (item.garage_vehicle_id) record.set("vehicle", item.garage_vehicle_id);

  return (
    <article className={cn("flex min-w-0 flex-col rounded-2xl border border-line bg-white p-4 sm:p-5", large && "border-brand/30 sm:p-7", isProposal && "border-warning/40")}>
      <div className="flex items-start gap-3 sm:gap-4">
        <DateTile at={visit.startsAt} timeZone={timeZone} muted={!changeable} />
        <div className="min-w-0 flex-1">
          <Badge className="mb-1.5" tone={status.tone}>{status.label}</Badge>
          <h3 className={cn("break-words text-base font-bold", large && "text-xl sm:text-2xl")}>
            <Link className="text-ink underline-offset-4 hover:text-brand hover:underline" href={servicePath}>{item.service_point_name || "Автосервис"}</Link>
          </h3>
          {item.service_point_address && <p className="mt-1 break-words text-sm text-muted">{item.service_point_address}</p>}
        </div>
      </div>

      {isProposal ? (
        <div className="mt-4">
          <p className="text-lg font-bold leading-7">{proposalQuestion(visit, timeZone)}</p>
          <p className="mt-1 text-sm leading-6 text-muted">Вы просили: {formatInterval(visit.item.desired_starts_at, visit.item.desired_ends_at, timeZone)}</p>
        </div>
      ) : (
        <BookingTimeText className={cn("mt-4 text-sm", large && "text-lg")} startsAt={visit.startsAt} endsAt={visit.endsAt} dropOffUntil={dropOffUntil} timeZone={timeZone} />
      )}
      <p className="mt-3 break-words text-sm leading-6 text-muted">{[item.service_name || OTHER_WORK_LABEL, vehicle].filter(Boolean).join(" · ")}</p>
      {note && <p className="mt-3 rounded-xl bg-canvas p-3 text-sm leading-6">{note}</p>}
      {answer && <p className="mt-3 whitespace-pre-wrap break-words text-sm leading-6"><span className="text-muted">{visit.kind === "request" ? "Комментарий сервиса:" : "Причина отмены:"}</span> {answer}</p>}
      {item.comment && <p className="mt-1 whitespace-pre-wrap break-words text-sm leading-6"><span className="text-muted">Ваш комментарий:</span> {item.comment}</p>}
      <VisitHistory queryKey={[...myBookingsKey, "history", item.id, item.version]} fetchChanges={() => fetchVisitChanges(visit)} booking={visit.kind === "booking" ? visit.item : undefined} timeZone={timeZone} viewer="client" />
      {error && !moving && <Alert className="mt-4">{error}</Alert>}

      <div className="mt-auto flex flex-wrap gap-2 pt-4">
        {item.status === "completed" && <VisitReportLink visitId={item.id} recordHref={`/garage?${record}`} />}
        {isProposal && !isPast && (
          <Button size="sm" className="min-h-11" loading={pendingAction === "accept"} disabled={mutation.isPending} onClick={() => mutation.mutate({ type: "accept" })}>Согласиться</Button>
        )}
        {changeable && (
          <>
            {!isProposal && item.status === "confirmed" && (
              <>
                <Button asChild size="sm" className="min-h-11" variant={large ? "primary" : "secondary"}><a href={routeUrl(item)} target="_blank" rel="noreferrer"><Navigation className="size-4" aria-hidden="true" />Маршрут</a></Button>
                <Button size="sm" className="min-h-11" variant="secondary" onClick={() => downloadCalendar(item, visit.startsAt, dropOffUntil ?? visit.endsAt)}><CalendarPlus className="size-4" aria-hidden="true" />В календарь</Button>
              </>
            )}
            {item.service_point_phone && (
              <Button asChild size="sm" className="min-h-11" variant="secondary"><a href={phoneUrl(item.service_point_phone)}><Phone className="size-4" aria-hidden="true" />Позвонить</a></Button>
            )}
            <Button size="sm" className="min-h-11" variant="secondary" disabled={mutation.isPending} onClick={() => { mutation.reset(); setMoving(true); }}>{item.status === "confirmed" ? "Перенести" : "Другое время"}</Button>
            <ConfirmDialog
              trigger={<Button size="sm" className="min-h-11" variant="ghost" loading={pendingAction === "cancel"} disabled={mutation.isPending}>Отменить</Button>}
              title="Отменить запись?"
              description={`${item.service_point_name}, ${formatVisit(visit.startsAt, visit.endsAt, timeZone, dropOffUntil)}. Вернуть её нельзя, но можно записаться снова.`}
              confirmLabel="Отменить запись"
              cancelLabel="Не отменять"
              destructive
              onConfirm={() => mutation.mutate({ type: "cancel" })}
            />
          </>
        )}
        {!changeable && isPast && item.status === "confirmed" && (dropOffUntil || Date.parse(visit.endsAt) > now) && item.service_point_phone && (
          <Button asChild size="sm" className="min-h-11" variant="secondary"><a href={phoneUrl(item.service_point_phone)}><Phone className="size-4" aria-hidden="true" />Позвонить</a></Button>
        )}
        {!changeable && (
          <Button asChild size="sm" className="min-h-11" variant="soft"><Link href={`${servicePath}/booking?${repeat}`}><RotateCcw className="size-4" aria-hidden="true" />Повторить</Link></Button>
        )}
      </div>
      <MoveDialog
        visit={visit}
        open={moving}
        pending={mutation.isPending}
        error={error}
        onOpenChange={(open) => { if (!open && !mutation.isPending) setMoving(false); }}
        onSubmit={(body) => mutation.mutate({ type: "move", body })}
      />
    </article>
  );
}

/** Names only the time when the day is the one the driver asked for. */
function proposalQuestion(visit: Extract<Visit, { kind: "request" }>, timeZone: string): string {
  const sameDay = zonedDateKey(visit.startsAt, timeZone) === zonedDateKey(visit.item.desired_starts_at, timeZone);
  return `Сервис предлагает ${sameDay ? `${formatTime(visit.startsAt, timeZone)} в тот же день` : formatInterval(visit.startsAt, visit.endsAt, timeZone)}. Подходит?`;
}
