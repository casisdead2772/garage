"use client";

import { useQuery } from "@tanstack/react-query";
import { ChevronDown } from "lucide-react";
import { useState } from "react";
import { appConfig } from "@/config/app";
import { errorText } from "@/lib/api-client";
import { formatVisit } from "@/lib/booking-time";
import type { Booking, VisitChange } from "@/lib/bookings";

type Viewer = "client" | "service";

const REACHED: Record<string, string> = {
  pending: "Запрошено другое время",
  proposed: "Предложено другое время",
  confirmed: "Время подтверждено",
  rejected: "Заявка отклонена",
  cancelled: "Отменено",
  completed: "Визит завершён",
  no_show: "Клиент не приехал",
};

function title(change: VisitChange): string {
  const { from_status: from, to_status: to } = change;
  if (!from) return to === "pending" ? "Заявка отправлена" : "Запись создана";
  if (from === to && change.from_starts_at === change.starts_at) return "Изменён срок готовности";
  if (from === to && to === "confirmed") return "Визит перенесён";
  return REACHED[to] ?? "Запись изменена";
}

function author({ side, actor_name: name }: VisitChange, viewer: Viewer): string {
  if (side === "client") return viewer === "client" ? "Вы" : "Клиент";
  if (side === "service") return name || (viewer === "client" ? "Сервис" : "Сотрудник сервиса");
  return side === "administrator" ? "Администратор" : "Автоматически";
}

/** Loaded only when it is opened. The key must change with the version of the visit. */
export function VisitHistory({ queryKey, fetchChanges, booking, timeZone, viewer }: {
  queryKey: readonly unknown[];
  fetchChanges: () => Promise<{ items: VisitChange[] }>;
  /** The booking whose drop-off window the texts repeat, when it is by day. */
  booking?: Booking;
  timeZone: string;
  viewer: Viewer;
}) {
  const windowMs = booking?.drop_off_until ? Date.parse(booking.drop_off_until) - Date.parse(booking.starts_at) : null;
  const format = (startsAt: string, endsAt: string) => formatVisit(startsAt, endsAt, timeZone, windowMs === null ? null : new Date(Date.parse(startsAt) + windowMs).toISOString());
  const [open, setOpen] = useState(false);
  const query = useQuery({ queryKey, queryFn: fetchChanges, enabled: open, gcTime: 0 });
  const when = new Intl.DateTimeFormat(appConfig.regional.locale, { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit", timeZone });

  return (
    <details className="group mt-3 text-sm" onToggle={(event) => setOpen(event.currentTarget.open)}>
      <summary className="inline-flex min-h-11 cursor-pointer list-none items-center gap-1.5 font-medium text-muted hover:text-ink [&::-webkit-details-marker]:hidden">
        История изменений<ChevronDown className="size-4 transition-transform group-open:rotate-180" aria-hidden="true" />
      </summary>
      {query.isLoading && <p className="text-muted" role="status">Загружаем…</p>}
      {query.isError && <p className="text-danger" role="alert">{errorText(query.error)}</p>}
      {query.data?.items.length === 0 && <p className="text-muted">Изменений нет.</p>}
      {query.data && query.data.items.length > 0 && (
        <ol className="grid gap-3 border-l-2 border-line pl-4">
          {query.data.items.map((change) => {
            const moved = change.from_starts_at !== null && change.from_ends_at !== null
              && (change.from_starts_at !== change.starts_at || change.from_ends_at !== change.ends_at);
            return (
              <li className="min-w-0 break-words leading-6" key={change.created_at + change.to_status}>
                <p className="font-semibold text-ink">{title(change)}</p>
                {(moved || !change.from_status) && (
                  <p>
                    {moved && <><span className="sr-only">Было: </span><s className="text-muted">{format(change.from_starts_at!, change.from_ends_at!)}</s>{" "}<span className="sr-only">Стало: </span></>}
                    {format(change.starts_at, change.ends_at)}
                  </p>
                )}
                {change.reason && <p className="whitespace-pre-wrap">{change.reason}</p>}
                <p className="text-xs text-muted">{author(change, viewer)}, {when.format(new Date(change.created_at))}</p>
              </li>
            );
          })}
        </ol>
      )}
    </details>
  );
}
