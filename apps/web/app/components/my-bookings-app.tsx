"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import {
  bookingStatusLabel,
  formatBookingDateTime,
  type Booking,
  type BookingListResponse,
  type BookingRequest,
  type BookingRequestListResponse,
} from "../../lib/bookings";

const panelClass = "min-w-0 rounded-3xl border border-line bg-white p-5 shadow-card sm:p-7";
const primaryButtonClass = "inline-flex min-h-12 items-center justify-center rounded-xl border border-brand bg-brand px-5 py-3 text-sm font-bold text-white no-underline transition hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/20";
const secondaryButtonClass = "inline-flex min-h-11 items-center justify-center rounded-xl border border-line bg-white px-4 py-2.5 text-sm font-bold text-ink no-underline transition hover:border-brand/30 hover:bg-brand-soft hover:text-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/15 disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted";
const errorClass = "rounded-xl border border-brand/15 bg-brand-soft px-4 py-3 text-sm leading-6 text-brand-dark";

function statusClass(status: string): string {
  if (status === "confirmed" || status === "completed") return "bg-success-soft text-success";
  if (status === "rejected" || status === "cancelled" || status === "no_show") return "bg-brand-soft text-brand-dark";
  if (status === "proposed") return "bg-amber-50 text-amber-800";
  return "bg-canvas text-muted";
}

async function fetchList<T>(path: string): Promise<T> {
  const response = await fetch(path);
  const body = await response.json().catch(() => null) as (T & { error?: { message?: string } }) | null;
  if (response.status === 401) throw new Error("auth");
  if (!response.ok || body === null) throw new Error(body?.error?.message || "Не удалось загрузить записи");
  return body;
}

export default function MyBookingsApp() {
  const [bookings, setBookings] = useState<Booking[]>([]);
  const [requests, setRequests] = useState<BookingRequest[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [unauthorized, setUnauthorized] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      const [bookingResult, requestResult] = await Promise.all([
        fetchList<BookingListResponse>("/api/my/bookings"),
        fetchList<BookingRequestListResponse>("/api/my/booking-requests"),
      ]);
      setBookings(bookingResult.items);
      setRequests(requestResult.items);
      setUnauthorized(false);
    } catch (reason) {
      if (reason instanceof Error && reason.message === "auth") {
        setUnauthorized(true);
      } else {
        setError(reason instanceof Error ? reason.message : "Не удалось загрузить записи");
      }
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void Promise.resolve().then(load);
  }, [load]);

  return (
    <>
      <header className="relative overflow-hidden rounded-[28px] border border-line bg-white p-6 shadow-card sm:p-8 lg:p-10">
        <div className="absolute -right-16 -top-24 size-64 rounded-full bg-brand-soft/70" aria-hidden="true" />
        <div className="relative max-w-3xl">
          <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Личный кабинет</p>
          <h1 className="mt-3 text-4xl font-bold leading-[1.08] tracking-[-0.045em] sm:text-5xl">Мои записи</h1>
          <p className="mt-4 max-w-2xl text-base leading-7 text-muted">Ваши заявки, согласованное время и подтверждённые посещения автосервисов.</p>
        </div>
      </header>

      {loading && <p className={`${panelClass} mt-6 text-center text-sm text-muted`} role="status">Загружаем ваши записи…</p>}
      {unauthorized && !loading && (
        <section className={`${panelClass} mt-6 text-center`}>
          <h2 className="text-2xl font-bold tracking-[-0.025em]">Войдите, чтобы увидеть записи</h2>
          <p className="mx-auto mt-3 max-w-xl text-sm leading-6 text-muted">Используйте тот же номер телефона, который указали при оформлении записи.</p>
          <Link className={`${primaryButtonClass} mt-6`} href="/login?next=%2Flocal%2Fbookings">Войти по номеру телефона</Link>
        </section>
      )}
      {error && !loading && (
        <div className={`${errorClass} mt-6`} role="alert">
          <p>{error}</p>
          <button className="mt-2 inline-flex min-h-10 items-center font-bold underline underline-offset-4" type="button" onClick={() => void load()}>Повторить загрузку</button>
        </div>
      )}
      {!loading && !unauthorized && !error && bookings.length === 0 && requests.length === 0 && (
        <section className="mt-6 grid justify-items-start rounded-3xl border border-dashed border-line bg-white p-6 shadow-card sm:p-10">
          <h2 className="text-2xl font-bold tracking-[-0.025em]">Записей пока нет</h2>
          <p className="mt-3 max-w-2xl text-sm leading-6 text-muted">Выберите сервис и удобное время в каталоге. Заявка появится здесь сразу после отправки.</p>
          <Link className={`${primaryButtonClass} mt-6`} href="/#catalog-results">Найти автосервис</Link>
        </section>
      )}

      {!loading && !unauthorized && (bookings.length > 0 || requests.length > 0) && (
        <div className="mt-6 grid items-start gap-6 xl:grid-cols-2">
          <section className={panelClass} aria-labelledby="my-bookings-title">
            <div className="flex items-center justify-between gap-3">
              <div><p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Подтверждённые</p><h2 className="mt-2 text-2xl font-bold tracking-[-0.03em]" id="my-bookings-title">Бронирования <span className="text-muted">({bookings.length})</span></h2></div>
              <button className={secondaryButtonClass} type="button" onClick={() => void load()} disabled={loading}>Обновить</button>
            </div>
            {bookings.length === 0 ? <p className="mt-5 rounded-2xl border border-dashed border-line bg-canvas p-5 text-sm text-muted">Подтверждённых бронирований пока нет.</p> : (
              <div className="mt-5 grid gap-4">{bookings.map((booking) => <BookingCard item={booking} key={booking.id} />)}</div>
            )}
          </section>
          <section className={panelClass} aria-labelledby="my-requests-title">
            <div><p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">На согласовании</p><h2 className="mt-2 text-2xl font-bold tracking-[-0.03em]" id="my-requests-title">Заявки <span className="text-muted">({requests.length})</span></h2></div>
            {requests.length === 0 ? <p className="mt-5 rounded-2xl border border-dashed border-line bg-canvas p-5 text-sm text-muted">Заявок пока нет.</p> : (
              <div className="mt-5 grid gap-4">{requests.map((request) => <BookingCard item={request} key={request.id} />)}</div>
            )}
          </section>
        </div>
      )}
    </>
  );
}

function BookingCard({ item }: { item: Booking | BookingRequest }) {
  const isBooking = "starts_at" in item;
  const startsAt = isBooking ? item.starts_at : item.agreed_starts_at ?? item.proposed_starts_at ?? item.desired_starts_at;
  const endsAt = isBooking ? item.ends_at : item.agreed_ends_at ?? item.proposed_ends_at ?? item.desired_ends_at;
  const timeZone = item.time_zone || "UTC";
  return (
    <article className="min-w-0 rounded-2xl border border-line bg-white p-4 sm:p-5">
      <div className="flex flex-col gap-3 min-[420px]:flex-row min-[420px]:items-start min-[420px]:justify-between">
        <div className="min-w-0">
          <Link className="break-words text-lg font-bold text-ink underline-offset-4 hover:text-brand hover:underline" href={`/services/${item.auto_service_point_id}`}>{item.service_point_name || "Автосервис"}</Link>
          <p className="mt-1 text-sm font-medium text-muted">{item.service_name || "Услуга сервиса"}</p>
        </div>
        <span className={`inline-flex w-fit shrink-0 items-center rounded-full px-3 py-1 text-xs font-bold ${statusClass(item.status)}`}>{bookingStatusLabel(item.status)}</span>
      </div>
      <p className="mt-4 text-sm font-semibold leading-6">{formatBookingDateTime(startsAt, timeZone)} — {formatBookingDateTime(endsAt, timeZone)}</p>
      {!isBooking && !item.agreed_starts_at && <p className="mt-2 text-xs leading-5 text-muted">{item.proposed_starts_at ? "Сервис предложил это время вместо запрошенного." : "Это желаемое время. Дождитесь подтверждения сервиса."}</p>}
      {item.vehicle_description && <p className="mt-3 break-words text-sm leading-6"><span className="text-muted">Автомобиль:</span> {item.vehicle_description}</p>}
      {item.comment && <p className="mt-3 whitespace-pre-wrap break-words rounded-xl bg-canvas p-3 text-sm leading-6"><strong>Комментарий:</strong> {item.comment}</p>}
      {!isBooking && item.decision_comment && <p className="mt-3 whitespace-pre-wrap break-words rounded-xl bg-canvas p-3 text-sm leading-6"><strong>Ответ сервиса:</strong> {item.decision_comment}</p>}
      {isBooking && item.cancellation_reason && <p className="mt-3 whitespace-pre-wrap break-words rounded-xl bg-canvas p-3 text-sm leading-6"><strong>Причина отмены:</strong> {item.cancellation_reason}</p>}
    </article>
  );
}
