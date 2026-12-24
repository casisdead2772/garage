"use client";

import Link from "next/link";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import {
  bookingStatusLabel,
  formatBookingDateTime,
  localDateTimeToRfc3339,
  type Booking,
  type BookingListResponse,
  type BookingRequest,
  type BookingRequestListResponse,
  type BookingSchedule,
  type BookingScheduleRule,
} from "../../lib/bookings";

const fieldClass = "grid min-w-0 gap-2 text-sm font-semibold text-ink";
const inputClass = "min-h-12 w-full min-w-0 rounded-xl border border-line bg-white px-4 py-3 text-sm font-normal leading-6 text-ink outline-none transition placeholder:text-muted/70 hover:border-muted/50 focus:border-brand focus:ring-4 focus:ring-brand/10 disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted";
const primaryButtonClass = "inline-flex min-h-12 items-center justify-center rounded-xl border border-brand bg-brand px-5 py-3 text-center text-sm font-bold text-white no-underline transition hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/20 disabled:cursor-not-allowed disabled:border-line disabled:bg-line disabled:text-muted";
const secondaryButtonClass = "inline-flex min-h-11 items-center justify-center rounded-xl border border-line bg-white px-4 py-2.5 text-center text-sm font-bold text-ink no-underline transition hover:border-brand/30 hover:bg-brand-soft hover:text-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/15 disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted";
const smallButtonClass = "inline-flex min-h-10 items-center justify-center rounded-lg border border-line bg-white px-3.5 py-2 text-xs font-bold text-ink transition hover:border-brand/30 hover:bg-brand-soft hover:text-brand-dark focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted";
const errorClass = "rounded-xl border border-brand/15 bg-brand-soft px-4 py-3 text-sm leading-6 text-brand-dark";
const panelClass = "min-w-0 rounded-3xl border border-line bg-white p-5 shadow-card sm:p-6";

class ApiRequestError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
    this.name = "ApiRequestError";
  }
}

async function apiRequest<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response;
  try {
    response = await fetch(path, init);
  } catch {
    throw new ApiRequestError("Не удалось связаться с сервером. Проверьте соединение и попробуйте ещё раз.", 0);
  }
  const body = await response.json().catch(() => null) as (T & { error?: { message?: string } }) | null;
  if (!response.ok || body === null) {
    const fallback = response.status === 401
      ? "API неожиданно потребовал авторизацию. Проверьте локальную конфигурацию."
      : response.status === 403
        ? "API отклонил действие как недоступное."
        : response.status === 409
          ? "Запись уже изменилась. Обновите список перед следующим действием."
          : "Не удалось выполнить запрос. Попробуйте ещё раз.";
    throw new ApiRequestError(body?.error?.message || fallback, response.status);
  }
  return body;
}

type ActionName = "confirm" | "reject" | "propose-time" | "cancel";
type ActionHandler = (action: ActionName, id: string, body: Record<string, string>) => Promise<boolean>;

function statusClass(status: string): string {
  if (status === "confirmed" || status === "completed") return "bg-success-soft text-success";
  if (status === "rejected" || status === "cancelled" || status === "no_show") return "bg-brand-soft text-brand-dark";
  if (status === "proposed") return "bg-amber-50 text-amber-800";
  return "bg-canvas text-muted";
}

function toDateTimeLocal(value: string | null): string {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  return new Date(date.getTime() - date.getTimezoneOffset() * 60_000).toISOString().slice(0, 16);
}

const weekdays = [
  { weekday: 0, label: "Понедельник" },
  { weekday: 1, label: "Вторник" },
  { weekday: 2, label: "Среда" },
  { weekday: 3, label: "Четверг" },
  { weekday: 4, label: "Пятница" },
  { weekday: 5, label: "Суббота" },
  { weekday: 6, label: "Воскресенье" },
];

type BookingScheduleFormRule = Omit<BookingScheduleRule, "opens_at" | "closes_at"> & {
  opens_at: string;
  closes_at: string;
};
type BookingScheduleForm = Omit<BookingSchedule, "rules"> & { rules: BookingScheduleFormRule[] };

function normalizeSchedule(schedule: BookingSchedule): BookingScheduleForm {
  if (!Array.isArray(schedule.rules) || schedule.rules.length !== 7 || weekdays.some(({ weekday }) => (
    !schedule.rules.some((rule) => rule.weekday === weekday)
  ))) {
    throw new Error("API вернуло неполное weekly-расписание. Проверьте совместимость backend.");
  }
  return {
    ...schedule,
    rules: weekdays.map(({ weekday }) => {
      const rule = schedule.rules.find((item) => item.weekday === weekday) as BookingScheduleRule;
      return { ...rule, opens_at: rule.opens_at ?? "", closes_at: rule.closes_at ?? "" };
    }),
  };
}

function CustomerDetails({ item }: { item: Booking | BookingRequest }) {
  const phone = item.customer_phone.replace(/[^+\d]/g, "");
  return (
    <dl className="mt-5 grid gap-4 border-t border-line pt-5 text-sm sm:grid-cols-2">
      <div className="grid gap-1"><dt className="text-xs font-semibold uppercase tracking-wide text-muted">Клиент</dt><dd className="break-words font-medium">{item.customer_name}</dd></div>
      <div className="grid gap-1"><dt className="text-xs font-semibold uppercase tracking-wide text-muted">Телефон</dt><dd><a className="break-words font-medium text-brand underline-offset-4 hover:underline" href={`tel:${phone}`}>{item.customer_phone}</a></dd></div>
      <div className="grid gap-1"><dt className="text-xs font-semibold uppercase tracking-wide text-muted">Автомобиль</dt><dd className="break-words leading-6">{item.vehicle_description}</dd></div>
      <div className="grid gap-1"><dt className="text-xs font-semibold uppercase tracking-wide text-muted">ID услуги</dt><dd className="break-all font-mono text-xs leading-5">{item.service_id}</dd></div>
      {item.comment && <div className="grid gap-1 sm:col-span-2"><dt className="text-xs font-semibold uppercase tracking-wide text-muted">Комментарий клиента</dt><dd className="whitespace-pre-wrap break-words leading-6">{item.comment}</dd></div>}
    </dl>
  );
}

function RequestActions({ request, pending, onAction }: { request: BookingRequest; pending: boolean; onAction: ActionHandler }) {
  const [showProposal, setShowProposal] = useState(false);
  const [startsAt, setStartsAt] = useState(() => toDateTimeLocal(request.proposed_starts_at ?? request.desired_starts_at));
  const [endsAt, setEndsAt] = useState(() => toDateTimeLocal(request.proposed_ends_at ?? request.desired_ends_at));
  const [comment, setComment] = useState("");
  const [error, setError] = useState("");
  const canDecide = request.status === "pending" || request.status === "proposed";
  const canCancel = canDecide || request.status === "confirmed";

  async function simpleAction(action: ActionName, body: Record<string, string>) {
    setError("");
    const succeeded = await onAction(action, request.id, body);
    if (succeeded) setComment("");
  }

  async function propose(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    const proposedStartsAt = localDateTimeToRfc3339(startsAt);
    const proposedEndsAt = localDateTimeToRfc3339(endsAt);
    if (!proposedStartsAt || !proposedEndsAt || new Date(proposedEndsAt) <= new Date(proposedStartsAt)) {
      setError("Проверьте интервал: окончание должно быть позже начала.");
      return;
    }
    const succeeded = await onAction("propose-time", request.id, {
      starts_at: proposedStartsAt,
      ends_at: proposedEndsAt,
      decision_comment: comment.trim(),
    });
    if (succeeded) {
      setComment("");
      setShowProposal(false);
    }
  }

  if (!canCancel) return null;

  return (
    <div className="mt-5 border-t border-line pt-5">
      {(canDecide || canCancel) && (
        <label className={fieldClass}>
          <span>Комментарий к решению <span className="font-normal text-muted">(необязательно)</span></span>
          <textarea className={`${inputClass} min-h-24 resize-y`} value={comment} onChange={(event) => { setComment(event.target.value); setError(""); }} rows={3} maxLength={2000} placeholder="Причина или пояснение для клиента" disabled={pending} />
        </label>
      )}
      <div className="mt-4 flex flex-wrap gap-2">
        {canDecide && <button className={smallButtonClass} type="button" onClick={() => void simpleAction("confirm", {})} disabled={pending}>Подтвердить</button>}
        {canDecide && <button className={smallButtonClass} type="button" onClick={() => { setShowProposal((value) => !value); setError(""); }} disabled={pending} aria-expanded={showProposal}>Предложить время</button>}
        {canDecide && <button className={smallButtonClass} type="button" onClick={() => void simpleAction("reject", { decision_comment: comment.trim() })} disabled={pending}>Отклонить</button>}
        <button className={smallButtonClass} type="button" onClick={() => void simpleAction("cancel", { decision_comment: comment.trim() })} disabled={pending}>Отменить заявку</button>
      </div>
      {showProposal && canDecide && (
        <form className="mt-4 grid gap-4 rounded-2xl bg-canvas p-4" onSubmit={propose}>
          <h4 className="text-sm font-bold">Новый интервал <span className="font-normal text-muted">(местное время устройства)</span></h4>
          <div className="grid gap-4 sm:grid-cols-2">
            <label className={fieldClass}><span>Начало</span><input className={inputClass} type="datetime-local" value={startsAt} onChange={(event) => setStartsAt(event.target.value)} required disabled={pending} /></label>
            <label className={fieldClass}><span>Окончание</span><input className={inputClass} type="datetime-local" value={endsAt} onChange={(event) => setEndsAt(event.target.value)} required disabled={pending} /></label>
          </div>
          <p className="text-xs leading-5 text-muted">Для предложения используется комментарий из поля выше.</p>
          <button className={`${secondaryButtonClass} w-fit`} type="submit" disabled={pending}>{pending ? "Отправляем…" : "Отправить предложение"}</button>
        </form>
      )}
      {error && <p className={`${errorClass} mt-4`} role="alert">{error}</p>}
    </div>
  );
}

function BookingCancel({ booking, pending, onAction }: { booking: Booking; pending: boolean; onAction: ActionHandler }) {
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");
  if (booking.status !== "confirmed") return null;

  async function cancel() {
    setError("");
    if (!reason.trim()) {
      setError("Укажите причину отмены.");
      return;
    }
    const succeeded = await onAction("cancel", booking.id, { reason: reason.trim() });
    if (succeeded) setReason("");
  }

  return (
    <div className="mt-5 grid gap-3 border-t border-line pt-5">
      <label className={fieldClass}><span>Причина отмены брони</span><textarea className={`${inputClass} min-h-24 resize-y`} value={reason} onChange={(event) => { setReason(event.target.value); setError(""); }} rows={3} maxLength={2000} required disabled={pending} /></label>
      {error && <p className={errorClass} role="alert">{error}</p>}
      <button className={`${smallButtonClass} w-fit`} type="button" onClick={() => void cancel()} disabled={pending}>Отменить бронь</button>
    </div>
  );
}

function BookingScheduleEditor({ pointId }: { pointId: string }) {
  const [schedule, setSchedule] = useState<BookingScheduleForm | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [loadError, setLoadError] = useState("");
  const [saveError, setSaveError] = useState("");
  const [notice, setNotice] = useState("");

  const loadSchedule = useCallback(async () => {
    setLoading(true);
    setLoadError("");
    setNotice("");
    try {
      const result = await apiRequest<BookingSchedule>(`/api/local/booking-schedule/${encodeURIComponent(pointId)}`);
      setSchedule(normalizeSchedule(result));
    } catch (reason) {
      setLoadError(reason instanceof Error ? reason.message : "Не удалось загрузить расписание");
    } finally {
      setLoading(false);
    }
  }, [pointId]);

  useEffect(() => {
    void Promise.resolve().then(loadSchedule);
  }, [loadSchedule]);

  function updateRule(weekday: number, patch: Partial<BookingScheduleFormRule>) {
    setSchedule((current) => current ? {
      ...current,
      rules: current.rules.map((rule) => rule.weekday === weekday ? { ...rule, ...patch } : rule),
    } : current);
    setSaveError("");
    setNotice("");
  }

  async function saveSchedule(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!schedule) return;
    setSaveError("");
    setNotice("");
    if (!schedule.booking_resource_id.trim() || !schedule.time_zone.trim()) {
      setSaveError("Укажите ресурс и часовой пояс.");
      return;
    }
    if (!Number.isInteger(schedule.slot_duration_minutes) || schedule.slot_duration_minutes < 5 || schedule.slot_duration_minutes > 240) {
      setSaveError("Длительность слота должна быть целым числом от 5 до 240 минут.");
      return;
    }
    if (schedule.rules.some((rule) => !rule.is_closed && (!rule.opens_at || !rule.closes_at))) {
      setSaveError("Для каждого рабочего дня укажите время открытия и закрытия.");
      return;
    }

    setSaving(true);
    try {
      const result = await apiRequest<BookingSchedule>(`/api/local/booking-schedule/${encodeURIComponent(pointId)}`, {
        method: "PUT",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({
          booking_resource_id: schedule.booking_resource_id.trim(),
          time_zone: schedule.time_zone.trim(),
          slot_duration_minutes: schedule.slot_duration_minutes,
          rules: schedule.rules.map((rule) => ({
            weekday: rule.weekday,
            is_closed: rule.is_closed,
            opens_at: rule.is_closed ? null : rule.opens_at,
            closes_at: rule.is_closed ? null : rule.closes_at,
          })),
        }),
      });
      setSchedule(normalizeSchedule(result));
      setNotice("Расписание сохранено. Будущие свободные слоты на 14 дней обновлены; существующие записи сохранены.");
    } catch (reason) {
      setSaveError(reason instanceof ApiRequestError && reason.status === 409
        ? "Расписание уже изменилось в другом окне. Нажмите «Обновить», проверьте актуальные часы и затем примените свои изменения ещё раз."
        : reason instanceof Error ? reason.message : "Не удалось сохранить расписание");
    } finally {
      setSaving(false);
    }
  }

  return (
    <section className={`${panelClass} mt-6`} aria-labelledby="booking-schedule-title" aria-busy={loading || saving}>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Онлайн-запись по слотам</p>
          <h2 className="mt-2 text-2xl font-bold tracking-[-0.03em]" id="booking-schedule-title">Расписание</h2>
          <p className="mt-2 max-w-2xl text-sm leading-6 text-muted">Настройте ресурс, длительность и часы каждого дня недели. После сохранения клиенты увидят новые свободные слоты в публичной форме.</p>
        </div>
        <div className="flex shrink-0 flex-wrap gap-2">
          <button className={smallButtonClass} type="button" onClick={() => void loadSchedule()} disabled={loading || saving}>Обновить</button>
          <Link className={smallButtonClass} href={`/services/${encodeURIComponent(pointId)}/booking`} target="_blank" rel="noreferrer">Открыть форму</Link>
        </div>
      </div>

      {loading && !schedule && <p className="mt-6 rounded-2xl bg-canvas p-5 text-sm text-muted" role="status">Загружаем расписание…</p>}
      {loadError && (
        <div className={`${errorClass} mt-5`} role="alert">
          <p>{loadError}</p>
          <button className="mt-2 inline-flex min-h-10 items-center font-bold underline underline-offset-4" type="button" onClick={() => void loadSchedule()} disabled={loading || saving}>Повторить загрузку</button>
        </div>
      )}
      {notice && <p className="mt-5 rounded-xl border border-success/20 bg-success-soft px-4 py-3 text-sm leading-6 text-success" role="status">{notice}</p>}

      {schedule && (
        <form className="mt-6 grid gap-6" onSubmit={saveSchedule}>
          <div className="grid gap-4 lg:grid-cols-[minmax(0,2fr)_minmax(150px,1fr)_minmax(180px,1fr)]">
            <label className={fieldClass}>
              <span>ID ресурса бронирования</span>
              <input className={`${inputClass} font-mono text-xs`} value={schedule.booking_resource_id} onChange={(event) => {
                setSchedule((current) => current ? { ...current, booking_resource_id: event.target.value } : current);
                setSaveError("");
                setNotice("");
              }} required disabled={loading || saving} />
              <span className="text-xs font-normal leading-5 text-muted">{schedule.resource_name || "Название ресурса не указано"}</span>
            </label>
            <label className={fieldClass}>
              <span>Длительность, мин</span>
              <input className={inputClass} type="number" inputMode="numeric" min="5" max="240" step="1" value={schedule.slot_duration_minutes || ""} onChange={(event) => {
                setSchedule((current) => current ? { ...current, slot_duration_minutes: Number(event.target.value) } : current);
                setSaveError("");
                setNotice("");
              }} required disabled={loading || saving} />
            </label>
            <label className={fieldClass}>
              <span>Часовой пояс</span>
              <input className={inputClass} value={schedule.time_zone} onChange={(event) => {
                setSchedule((current) => current ? { ...current, time_zone: event.target.value } : current);
                setSaveError("");
                setNotice("");
              }} required disabled={loading || saving} />
            </label>
          </div>

          <fieldset className="m-0 min-w-0 border-0 p-0" disabled={loading || saving}>
            <legend className="text-sm font-semibold text-ink">Еженедельные часы</legend>
            <div className="mt-3 grid gap-3">
              {schedule.rules.map((rule) => {
                const weekday = weekdays.find((item) => item.weekday === rule.weekday);
                return (
                  <div className="grid min-w-0 gap-3 rounded-2xl border border-line bg-canvas p-3 sm:grid-cols-2 lg:grid-cols-[minmax(190px,1.2fr)_minmax(150px,1fr)_minmax(150px,1fr)] lg:items-end" key={rule.weekday}>
                    <label className="flex min-h-12 cursor-pointer items-center justify-between gap-3 rounded-xl bg-white px-4 py-3 text-sm font-semibold text-ink">
                      <span>{weekday?.label ?? `День ${rule.weekday}`}</span>
                      <span className="flex items-center gap-2 text-xs font-normal text-muted">
                        {rule.is_closed ? "Выходной" : "Рабочий"}
                        <input
                          className="size-4 accent-[var(--color-brand)]"
                          type="checkbox"
                          checked={!rule.is_closed}
                          onChange={(event) => updateRule(rule.weekday, event.target.checked ? {
                            is_closed: false,
                            opens_at: rule.opens_at || "09:00",
                            closes_at: rule.closes_at || "18:00",
                          } : { is_closed: true, opens_at: "", closes_at: "" })}
                        />
                      </span>
                    </label>
                    <label className={fieldClass}>
                      <span>Открытие</span>
                      <input className={inputClass} type="time" value={rule.opens_at} onChange={(event) => updateRule(rule.weekday, { opens_at: event.target.value })} required={!rule.is_closed} disabled={rule.is_closed || loading || saving} />
                    </label>
                    <label className={fieldClass}>
                      <span>Закрытие</span>
                      <input className={inputClass} type="time" value={rule.closes_at} onChange={(event) => updateRule(rule.weekday, { closes_at: event.target.value })} required={!rule.is_closed} disabled={rule.is_closed || loading || saving} />
                    </label>
                  </div>
                );
              })}
            </div>
          </fieldset>

          {saveError && <p className={errorClass} role="alert">{saveError}</p>}
          <div className="flex flex-col gap-3 border-t border-line pt-5 sm:flex-row sm:items-center sm:justify-between">
            <p className="max-w-2xl text-xs leading-5 text-muted">PUT полностью заменяет weekly-расписание. Новые слоты генерирует backend; уже созданные брони не отменяются.</p>
            <button className={`${primaryButtonClass} shrink-0`} type="submit" disabled={loading || saving}>{saving ? "Сохраняем…" : "Сохранить расписание"}</button>
          </div>
        </form>
      )}
    </section>
  );
}

export default function LocalBookingsApp({ initialPointId }: { initialPointId: string }) {
  const [pointInput, setPointInput] = useState(initialPointId);
  const [pointId, setPointId] = useState(initialPointId);
  const [requests, setRequests] = useState<BookingRequest[]>([]);
  const [bookings, setBookings] = useState<Booking[]>([]);
  const [loading, setLoading] = useState(Boolean(initialPointId));
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [pendingAction, setPendingAction] = useState("");

  const loadData = useCallback(async (id: string): Promise<boolean> => {
    setLoading(true);
    const query = new URLSearchParams({ point_id: id });
    try {
      const [requestResult, bookingResult] = await Promise.all([
        apiRequest<BookingRequestListResponse>(`/api/local/booking-requests?${query.toString()}`),
        apiRequest<BookingListResponse>(`/api/local/bookings?${query.toString()}`),
      ]);
      setRequests(requestResult.items);
      setBookings(bookingResult.items);
      setError("");
      return true;
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Не удалось загрузить записи");
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (initialPointId) void Promise.resolve().then(() => loadData(initialPointId));
  }, [initialPointId, loadData]);

  async function selectPoint(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const id = pointInput.trim();
    if (!id) {
      setError("Укажите ID точки обслуживания.");
      return;
    }
    setNotice("");
    setRequests([]);
    setBookings([]);
    setPointId(id);
    window.history.replaceState(null, "", `/local/bookings?point_id=${encodeURIComponent(id)}`);
    await loadData(id);
  }

  async function performAction(action: ActionName, id: string, body: Record<string, string>): Promise<boolean> {
    const isBooking = bookings.some((booking) => booking.id === id);
    const basePath = isBooking ? "bookings" : "booking-requests";
    setPendingAction(`${action}:${id}`);
    setError("");
    setNotice("");
    try {
      await apiRequest(`/api/${basePath}/${encodeURIComponent(id)}/${action}`, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify(body),
      });
      const refreshed = await loadData(pointId);
      setNotice(refreshed
        ? "Действие выполнено, список записей обновлён."
        : "Действие выполнено, но обновить список не удалось. Повторите загрузку.");
      return true;
    } catch (reason) {
      if (reason instanceof ApiRequestError && reason.status === 409) {
        await loadData(pointId);
        setError("Запись уже изменилась в другом окне. Актуальный список загружен — проверьте статус перед новым действием.");
      } else {
        setError(reason instanceof Error ? reason.message : "Не удалось выполнить действие");
      }
      return false;
    } finally {
      setPendingAction("");
    }
  }

  const hasLoadedItems = requests.length > 0 || bookings.length > 0;

  return (
    <>
      <section className="relative overflow-hidden rounded-[28px] border border-line bg-white p-6 shadow-card sm:p-8 lg:p-10">
        <div className="absolute -right-16 -top-24 size-64 rounded-full bg-brand-soft/70" aria-hidden="true" />
        <div className="relative max-w-3xl">
          <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Локальный сценарий без авторизации</p>
          <h1 className="mt-3 text-4xl font-bold leading-[1.08] tracking-[-0.045em] sm:text-5xl">Обработка записей</h1>
          <p className="mt-4 max-w-2xl text-base leading-7 text-muted">Заявки и бронирования одной точки обслуживания: подтверждение, отклонение, предложение другого времени и отмена.</p>
        </div>
        <form className="relative mt-7 grid gap-3 rounded-2xl bg-canvas p-4 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-end" onSubmit={selectPoint}>
          <label className={fieldClass}>
            <span>ID точки обслуживания</span>
            <input className={`${inputClass} font-mono text-xs sm:text-sm`} value={pointInput} onChange={(event) => setPointInput(event.target.value)} placeholder="UUID из ссылки на сервис" required disabled={loading || Boolean(pendingAction)} />
          </label>
          <button className={primaryButtonClass} type="submit" disabled={loading || Boolean(pendingAction)}>{loading ? "Загружаем…" : "Показать записи"}</button>
        </form>
        {pointId && <p className="relative mt-3 break-all text-xs leading-5 text-muted">Текущая точка: <Link className="font-semibold text-brand underline-offset-4 hover:underline" href={`/services/${encodeURIComponent(pointId)}`}>{pointId}</Link></p>}
      </section>

      {!pointId && (
        <section className="mt-6 grid justify-items-start rounded-3xl border border-dashed border-line bg-white p-6 shadow-card sm:p-10">
          <h2 className="text-2xl font-bold tracking-[-0.025em]">Сначала выберите сервис</h2>
          <p className="mt-3 max-w-2xl text-sm leading-6 text-muted">ID можно скопировать из адреса карточки <span className="font-mono">/services/&lt;id&gt;</span>. После создания записи ссылка на эту страницу уже содержит нужный ID.</p>
          <Link className={`${secondaryButtonClass} mt-5`} href="/">Открыть каталог</Link>
        </section>
      )}

      {pointId && loading && !hasLoadedItems && !error && (
        <div className="mt-6 flex items-center justify-center gap-3 rounded-3xl border border-line bg-white px-6 py-12 text-sm text-muted shadow-card" role="status">
          <span className="size-2 animate-pulse rounded-full bg-brand" aria-hidden="true" />Загружаем заявки и бронирования…
        </div>
      )}

      {error && (
        <div className={`${errorClass} mt-6`} role="alert">
          <p>{error}</p>
          {pointId && <button className="mt-2 inline-flex min-h-10 items-center font-bold underline underline-offset-4" type="button" onClick={() => void loadData(pointId)} disabled={loading || Boolean(pendingAction)}>Повторить загрузку</button>}
        </div>
      )}
      {notice && <p className="mt-6 rounded-xl border border-success/20 bg-success-soft px-4 py-3 text-sm leading-6 text-success" role="status">{notice}</p>}
      {pointId && loading && hasLoadedItems && <p className="mt-5 text-sm text-muted" role="status">Обновляем список…</p>}

      {pointId && <BookingScheduleEditor key={pointId} pointId={pointId} />}

      {pointId && (!loading || hasLoadedItems) && (
        <div className="mt-6 grid items-start gap-6 xl:grid-cols-2">
          <section className={panelClass} aria-labelledby="local-requests-title">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div><p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Согласование</p><h2 className="mt-2 text-2xl font-bold tracking-[-0.03em]" id="local-requests-title">Заявки <span className="text-muted">({requests.length})</span></h2></div>
              <button className={smallButtonClass} type="button" onClick={() => void loadData(pointId)} disabled={loading || Boolean(pendingAction)}>Обновить</button>
            </div>
            {requests.length === 0 ? (
              <p className="mt-5 rounded-2xl border border-dashed border-line bg-canvas p-5 text-sm leading-6 text-muted">Заявок у этой точки пока нет.</p>
            ) : (
              <div className="mt-5 grid gap-4">
                {requests.map((request) => (
                  <article className="min-w-0 rounded-2xl border border-line bg-white p-4 sm:p-5" key={`${request.id}:${request.version}`}>
                    <div className="flex flex-col gap-3 min-[420px]:flex-row min-[420px]:items-start min-[420px]:justify-between">
                      <div className="min-w-0"><h3 className="break-words text-lg font-bold">{request.customer_name}</h3><p className="mt-1 break-all font-mono text-[11px] leading-4 text-muted">{request.id}</p></div>
                      <span className={`inline-flex w-fit shrink-0 items-center rounded-full px-3 py-1 text-xs font-bold ${statusClass(request.status)}`}>{bookingStatusLabel(request.status)}</span>
                    </div>
                    <div className="mt-4 grid gap-2 text-sm leading-6">
                      <p><strong className="font-semibold">Желаемое:</strong> {formatBookingDateTime(request.desired_starts_at)} — {formatBookingDateTime(request.desired_ends_at)}</p>
                      {request.proposed_starts_at && request.proposed_ends_at && <p><strong className="font-semibold">Предложено:</strong> {formatBookingDateTime(request.proposed_starts_at)} — {formatBookingDateTime(request.proposed_ends_at)}</p>}
                      {request.agreed_starts_at && request.agreed_ends_at && <p><strong className="font-semibold">Согласовано:</strong> {formatBookingDateTime(request.agreed_starts_at)} — {formatBookingDateTime(request.agreed_ends_at)}</p>}
                      {request.decision_comment && <p className="whitespace-pre-wrap break-words rounded-xl bg-canvas p-3"><strong className="font-semibold">Решение:</strong> {request.decision_comment}</p>}
                    </div>
                    <CustomerDetails item={request} />
                    <RequestActions request={request} pending={Boolean(pendingAction)} onAction={performAction} />
                  </article>
                ))}
              </div>
            )}
          </section>

          <section className={panelClass} aria-labelledby="local-bookings-title">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div><p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Расписание</p><h2 className="mt-2 text-2xl font-bold tracking-[-0.03em]" id="local-bookings-title">Бронирования <span className="text-muted">({bookings.length})</span></h2></div>
              <button className={smallButtonClass} type="button" onClick={() => void loadData(pointId)} disabled={loading || Boolean(pendingAction)}>Обновить</button>
            </div>
            {bookings.length === 0 ? (
              <p className="mt-5 rounded-2xl border border-dashed border-line bg-canvas p-5 text-sm leading-6 text-muted">Подтверждённых бронирований у этой точки пока нет.</p>
            ) : (
              <div className="mt-5 grid gap-4">
                {bookings.map((booking) => (
                  <article className="min-w-0 rounded-2xl border border-line bg-white p-4 sm:p-5" key={`${booking.id}:${booking.version}`}>
                    <div className="flex flex-col gap-3 min-[420px]:flex-row min-[420px]:items-start min-[420px]:justify-between">
                      <div className="min-w-0"><h3 className="break-words text-lg font-bold">{booking.customer_name}</h3><p className="mt-1 break-all font-mono text-[11px] leading-4 text-muted">{booking.id}</p></div>
                      <span className={`inline-flex w-fit shrink-0 items-center rounded-full px-3 py-1 text-xs font-bold ${statusClass(booking.status)}`}>{bookingStatusLabel(booking.status)}</span>
                    </div>
                    <p className="mt-4 text-sm leading-6"><strong className="font-semibold">Время:</strong> {formatBookingDateTime(booking.starts_at)} — {formatBookingDateTime(booking.ends_at)}</p>
                    {booking.cancellation_reason && <p className="mt-3 whitespace-pre-wrap break-words rounded-xl bg-canvas p-3 text-sm leading-6"><strong>Причина отмены:</strong> {booking.cancellation_reason}</p>}
                    <CustomerDetails item={booking} />
                    <BookingCancel booking={booking} pending={Boolean(pendingAction)} onAction={performAction} />
                  </article>
                ))}
              </div>
            )}
          </section>
        </div>
      )}
    </>
  );
}
