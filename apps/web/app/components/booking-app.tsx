"use client";

import Link from "next/link";
import { appConfig } from "../../config/app";
import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import type { AutoServicePoint } from "../../lib/auto-service-points";
import type { GarageVehicle, GarageVehicleList } from "../../lib/garage";
import { workLevelLabel } from "../../lib/service-offers";
import {
  bookingDateKey,
  bookingTimePeriod,
  formatBookingDate,
  formatBookingDateTime,
  formatBookingDay,
  formatBookingTime,
  formatServicePrice,
  localDateTimeToRfc3339,
  type Booking,
  type BookingRequest,
  type BookingService,
  type BookingSlot,
  type BookingSlotsResponse,
  type BookingTimePeriod,
  type CustomerFields,
} from "../../lib/bookings";

const fieldClass = "grid min-w-0 gap-2 text-sm font-semibold text-ink";
const inputClass = "min-h-12 w-full min-w-0 rounded-xl border border-line bg-white px-4 py-3 text-[15px] font-normal leading-6 text-ink outline-none transition placeholder:text-muted/70 hover:border-muted/50 focus:border-brand focus:ring-4 focus:ring-brand/10 disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted";
const primaryButtonClass = "inline-flex min-h-12 items-center justify-center rounded-xl border border-brand bg-brand px-5 py-3 text-center text-sm font-bold text-white no-underline transition hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/20 disabled:cursor-not-allowed disabled:border-line disabled:bg-line disabled:text-muted";
const secondaryButtonClass = "inline-flex min-h-11 items-center justify-center rounded-xl border border-line bg-white px-4 py-2.5 text-center text-sm font-bold text-ink no-underline transition hover:border-brand/30 hover:bg-brand-soft hover:text-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/15 disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted";
const errorClass = "rounded-xl border border-brand/15 bg-brand-soft px-4 py-3 text-sm leading-6 text-brand-dark";
const noteClass = "text-sm leading-6 text-muted";
const timePeriods: { key: BookingTimePeriod; label: string }[] = [
  { key: "morning", label: "Утро" },
  { key: "day", label: "День" },
  { key: "evening", label: "Вечер" },
];
const customVehicleOption = "custom";
const noVehicleOption = "none";

function formatVehicleDescription(vehicle: GarageVehicle): string {
  return [
    vehicle.make.trim(),
    vehicle.model.trim(),
    vehicle.model_year === null ? "" : String(vehicle.model_year),
    vehicle.license_plate.trim(),
  ].filter(Boolean).join(" ");
}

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
          ? "Выбранное время уже недоступно."
          : "Не удалось выполнить запрос. Попробуйте ещё раз.";
    throw new ApiRequestError(body?.error?.message || fallback, response.status);
  }
  return body;
}

type BookingMode = "slots" | "request";
type CreationSuccess =
  | { kind: "booking"; value: Booking }
  | { kind: "request"; value: BookingRequest };

export default function BookingApp({ point }: { point: AutoServicePoint }) {
  const slotsEnabled = point.booking_mode === "slots" || point.booking_mode === "both";
  const requestEnabled = point.booking_mode === "request" || point.booking_mode === "both";
  const [mode, setMode] = useState<BookingMode>(slotsEnabled ? "slots" : "request");
  const [slots, setSlots] = useState<BookingSlot[]>([]);
  const [services, setServices] = useState<BookingService[]>([]);
  const [timeZone, setTimeZone] = useState(point.time_zone || "UTC");
  const [slotsLoading, setSlotsLoading] = useState(point.booking_mode !== "none");
  const [loadError, setLoadError] = useState("");
  const [selectedDate, setSelectedDate] = useState("");
  const [selectedSlotId, setSelectedSlotId] = useState("");
  const [serviceId, setServiceId] = useState("");
  const [desiredStartsAt, setDesiredStartsAt] = useState("");
  const [desiredEndsAt, setDesiredEndsAt] = useState("");
  const [customer, setCustomer] = useState<CustomerFields>({
    customer_name: "",
    customer_phone: "",
    vehicle_description: "",
    comment: "",
  });
  const [garageVehicles, setGarageVehicles] = useState<GarageVehicle[] | null>(null);
  const [garageLoading, setGarageLoading] = useState(true);
  const [selectedVehicleId, setSelectedVehicleId] = useState(customVehicleOption);
  const [customVehicleDescription, setCustomVehicleDescription] = useState("");
  const customVehicleEdited = useRef(false);
  const [submitting, setSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState("");
  const [success, setSuccess] = useState<CreationSuccess | null>(null);

  const loadSlots = useCallback(async (): Promise<boolean> => {
    setSlotsLoading(true);
    const from = new Date();
    const to = new Date(from.getTime() + 14 * 24 * 60 * 60 * 1000);
    const query = new URLSearchParams({ from: from.toISOString(), to: to.toISOString() });
    try {
      const result = await apiRequest<BookingSlotsResponse>(
        `/api/auto-service-points/${encodeURIComponent(point.id)}/slots?${query.toString()}`,
      );
      const nextTimeZone = result.time_zone || point.time_zone || "UTC";
      const availableDates = Array.from(new Set(
        result.items.map((slot) => bookingDateKey(slot.starts_at, nextTimeZone)).filter(Boolean),
      ));
      setSlots(result.items);
      setServices(result.services);
      setTimeZone(nextTimeZone);
      setServiceId((current) => result.services.some((service) => service.id === current)
        ? current
        : result.services[0]?.id ?? "");
      setSelectedDate((current) => availableDates.includes(current) ? current : availableDates[0] ?? "");
      setSelectedSlotId((current) => result.items.some((slot) => slot.id === current) ? current : "");
      setLoadError("");
      return true;
    } catch (reason) {
      setLoadError(reason instanceof Error ? reason.message : "Не удалось загрузить услуги и время");
      return false;
    } finally {
      setSlotsLoading(false);
    }
  }, [point.id, point.time_zone]);

  useEffect(() => {
    if (point.booking_mode === "none") return;
    void Promise.resolve().then(loadSlots);
  }, [loadSlots, point.booking_mode]);

  useEffect(() => {
    let active = true;

    async function loadGarageVehicles() {
      try {
        const response = await fetch("/api/garage/vehicles", {
          headers: { accept: "application/json" },
        });
        if (!response.ok) return;
        const result = await response.json() as GarageVehicleList;
        if (!active) return;

        const vehicles = result.items;
        setGarageVehicles(vehicles);
        if (!customVehicleEdited.current) {
          const defaultVehicle = vehicles[0];
          setSelectedVehicleId(defaultVehicle?.id ?? customVehicleOption);
          setCustomer((current) => ({
            ...current,
            vehicle_description: defaultVehicle ? formatVehicleDescription(defaultVehicle) : current.vehicle_description,
          }));
        }
      } catch {
        // Гараж необязателен: при любой ошибке остаётся обычное текстовое поле.
      } finally {
        if (active) setGarageLoading(false);
      }
    }

    void loadGarageVehicles();
    return () => { active = false; };
  }, []);

  function updateCustomer(field: keyof CustomerFields, value: string) {
    setCustomer((current) => ({ ...current, [field]: value }));
    setSubmitError("");
  }

  function updateCustomVehicleDescription(value: string) {
    customVehicleEdited.current = true;
    setCustomVehicleDescription(value);
    updateCustomer("vehicle_description", value);
  }

  function selectVehicle(value: string) {
    setSelectedVehicleId(value);
    setSubmitError("");
    if (value === noVehicleOption) {
      updateCustomer("vehicle_description", "");
    } else if (value === customVehicleOption) {
      updateCustomer("vehicle_description", customVehicleDescription);
    } else {
      const vehicle = garageVehicles?.find((item) => item.id === value);
      if (vehicle) updateCustomer("vehicle_description", formatVehicleDescription(vehicle));
    }
  }

  function changeMode(nextMode: BookingMode) {
    setMode(nextMode);
    setSubmitError("");
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitError("");

    const customerInput = {
      customer_name: customer.customer_name.trim(),
      customer_phone: customer.customer_phone.trim(),
      vehicle_description: customer.vehicle_description.trim(),
      comment: customer.comment.trim(),
    };
    let path: string;
    let payload: Record<string, string>;

    if (mode === "slots") {
      if (!selectedSlotId) {
        setSubmitError("Выберите доступный слот.");
        return;
      }
      path = "/api/bookings";
      payload = { slot_id: selectedSlotId, service_id: serviceId, ...customerInput };
    } else {
      const startsAt = localDateTimeToRfc3339(desiredStartsAt);
      const endsAt = localDateTimeToRfc3339(desiredEndsAt);
      if (!startsAt || !endsAt) {
        setSubmitError("Укажите корректные дату и время начала и окончания.");
        return;
      }
      if (new Date(endsAt) <= new Date(startsAt)) {
        setSubmitError("Время окончания должно быть позже времени начала.");
        return;
      }
      path = "/api/booking-requests";
      payload = {
        auto_service_point_id: point.id,
        service_id: serviceId,
        desired_starts_at: startsAt,
        desired_ends_at: endsAt,
        ...customerInput,
      };
    }

    if (!serviceId) {
      setSubmitError("Выберите услугу.");
      return;
    }

    setSubmitting(true);
    try {
      if (mode === "slots") {
        const booking = await apiRequest<Booking>(path, {
          method: "POST",
          headers: { "content-type": "application/json" },
          body: JSON.stringify(payload),
        });
        setSuccess({ kind: "booking", value: booking });
      } else {
        const request = await apiRequest<BookingRequest>(path, {
          method: "POST",
          headers: { "content-type": "application/json" },
          body: JSON.stringify(payload),
        });
        setSuccess({ kind: "request", value: request });
      }
    } catch (reason) {
      if (reason instanceof ApiRequestError && reason.status === 409 && mode === "slots") {
        setSelectedSlotId("");
        const refreshed = await loadSlots();
        setSubmitError(refreshed
          ? "Это время уже занято. Список доступных слотов обновлён — выберите другое время."
          : "Это время уже занято. Не удалось обновить слоты автоматически — нажмите «Обновить время» и выберите другой слот.");
      } else if (reason instanceof ApiRequestError && reason.status === 409) {
        setSubmitError("Этот интервал нельзя сейчас согласовать. Измените желаемое время перед повторной отправкой.");
      } else {
        setSubmitError(reason instanceof Error ? reason.message : "Не удалось отправить запись");
      }
    } finally {
      setSubmitting(false);
    }
  }

  if (point.booking_mode === "none") {
    return (
      <section className="mt-7 rounded-3xl border border-dashed border-line bg-white p-6 text-center shadow-card sm:p-10">
        <h2 className="text-2xl font-bold tracking-[-0.025em]">Онлайн-запись пока недоступна</h2>
        <p className="mt-3 text-sm leading-6 text-muted">Вернитесь в карточку сервиса и используйте указанные там контакты.</p>
        <Link className={`${secondaryButtonClass} mt-6`} href={`/services/${point.id}`}>Вернуться в карточку</Link>
      </section>
    );
  }

  if (success) {
    const isBooking = success.kind === "booking";
    const startsAt = isBooking ? success.value.starts_at : success.value.desired_starts_at;
    const endsAt = isBooking ? success.value.ends_at : success.value.desired_ends_at;
    return (
      <section className="mt-7 rounded-3xl border border-success/20 bg-white p-6 shadow-card sm:p-9" role="status">
        <span className="inline-flex size-12 items-center justify-center rounded-full bg-success-soft text-2xl text-success" aria-hidden="true">✓</span>
        <p className="mt-5 text-xs font-bold uppercase tracking-[0.12em] text-success">{isBooking ? "Запись подтверждена" : "Заявка отправлена"}</p>
        <h2 className="mt-2 text-2xl font-bold tracking-[-0.03em] sm:text-3xl">
          {isBooking ? "Время забронировано" : "Сервис получил ваше желаемое время"}
        </h2>
        <p className="mt-4 text-sm leading-6 text-muted">
          {formatBookingDateTime(startsAt, timeZone)} — {formatBookingDateTime(endsAt, timeZone)}
        </p>
        <p className="mt-2 break-all text-xs leading-5 text-muted">Номер: {success.value.id}</p>
        {!isBooking && <p className="mt-4 rounded-2xl bg-canvas p-4 text-sm leading-6 text-muted">Это ещё не подтверждённая бронь. Сервис может подтвердить заявку, отклонить её или предложить другое время.</p>}
        <div className="mt-7 flex flex-col gap-3 sm:flex-row">
          <Link className={primaryButtonClass} href="/local/bookings">Открыть мои записи</Link>
          <button className={secondaryButtonClass} type="button" onClick={() => {
            const defaultVehicle = garageVehicles?.[0];
            customVehicleEdited.current = false;
            setSelectedVehicleId(defaultVehicle?.id ?? customVehicleOption);
            setCustomVehicleDescription("");
            setSuccess(null);
            setSelectedSlotId("");
            setDesiredStartsAt("");
            setDesiredEndsAt("");
            setCustomer({
              customer_name: "",
              customer_phone: "",
              vehicle_description: defaultVehicle ? formatVehicleDescription(defaultVehicle) : "",
              comment: "",
            });
            if (isBooking) void loadSlots();
          }}>Создать ещё одну запись</button>
        </div>
      </section>
    );
  }

  const selectedService = services.find((service) => service.id === serviceId);
  const dateOptions = Array.from(new Set(
    slots.map((slot) => bookingDateKey(slot.starts_at, timeZone)).filter(Boolean),
  )).map((date) => ({
    date,
    slots: slots.filter((slot) => bookingDateKey(slot.starts_at, timeZone) === date),
  }));
  const activeDate = dateOptions.some((option) => option.date === selectedDate)
    ? selectedDate
    : dateOptions[0]?.date ?? "";
  const activeDateOption = dateOptions.find((option) => option.date === activeDate);
  const selectedDaySlots = activeDateOption?.slots ?? [];
  const selectedSlot = slots.find((slot) => slot.id === selectedSlotId);
  const formUnavailable = slotsLoading || Boolean(loadError) || services.length === 0;

  return (
    <section className="mt-7 min-w-0 overflow-hidden rounded-3xl border border-line bg-white shadow-card">
      <div className="border-b border-line p-5 sm:p-7">
        <h2 className="text-xl font-bold tracking-[-0.025em] sm:text-2xl">Как хотите записаться?</h2>
        {slotsEnabled && requestEnabled ? (
          <div className="mt-5 grid min-w-0 grid-cols-[minmax(0,1fr)_minmax(0,1fr)] gap-2 rounded-2xl bg-canvas p-1.5" role="tablist" aria-label="Режим записи">
            <button
              className={`min-h-11 min-w-0 whitespace-normal break-words rounded-xl px-2 py-2 text-sm font-bold transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand ${mode === "slots" ? "bg-white text-brand-dark shadow-sm" : "text-muted hover:text-ink"}`}
              type="button"
              role="tab"
              id="booking-slots-tab"
              aria-selected={mode === "slots"}
              aria-controls="booking-mode-panel"
              onClick={() => changeMode("slots")}
              disabled={submitting}
            >Выбрать слот</button>
            <button
              className={`min-h-11 min-w-0 whitespace-normal break-words rounded-xl px-2 py-2 text-sm font-bold transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand ${mode === "request" ? "bg-white text-brand-dark shadow-sm" : "text-muted hover:text-ink"}`}
              type="button"
              role="tab"
              id="booking-request-tab"
              aria-selected={mode === "request"}
              aria-controls="booking-mode-panel"
              onClick={() => changeMode("request")}
              disabled={submitting}
            >Оставить заявку</button>
          </div>
        ) : (
          <p className="mt-2 text-sm leading-6 text-muted">{slotsEnabled ? "Выберите свободное время из расписания." : "Укажите желаемое время — сервис согласует заявку."}</p>
        )}
      </div>

      <form className="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-6 p-5 sm:p-7" onSubmit={submit}>
        <div className="min-w-0">
          <label className={fieldClass}>
            <span>Услуга</span>
            <select
              className={inputClass}
              value={serviceId}
              onChange={(event) => { setServiceId(event.target.value); setSubmitError(""); }}
              required
              disabled={submitting || formUnavailable}
            >
              <option value="">Выберите услугу</option>
              {services.map((service) => (
                <option value={service.id} key={service.id}>
                  {service.work ? `${service.work.name_ru} · ${workLevelLabel(service.work.level)} · ` : ""}{service.name} · {service.duration_minutes} мин · {formatServicePrice(service)}
                </option>
              ))}
            </select>
          </label>
          {selectedService?.description && <p className={`${noteClass} mt-2`}>{selectedService.description}</p>}
          {selectedService && (
            <div className={`${noteClass} mt-2`}>
              {selectedService.work && <p className="font-semibold text-brand-dark">{workLevelLabel(selectedService.work.level)}: {selectedService.work.name_ru}</p>}
              <p className={selectedService.work ? "mt-1" : undefined}>{selectedService.price_includes === "labor_and_parts" ? "Работа и запчасти" : "Только работа"}. Ориентировочная цена до осмотра или диагностики.</p>
              {selectedService.price_conditions && <p className="mt-1"><strong className="font-semibold text-ink">Условия:</strong> {selectedService.price_conditions}</p>}
            </div>
          )}
          {slotsLoading && <p className={`${noteClass} mt-3`} role="status">Загружаем услуги и доступное время…</p>}
          {loadError && (
            <div className={`${errorClass} mt-3`} role="alert">
              <p>{loadError}</p>
              <button className="mt-2 inline-flex min-h-10 items-center font-bold underline underline-offset-4" type="button" onClick={() => void loadSlots()} disabled={slotsLoading}>Повторить загрузку</button>
            </div>
          )}
          {!slotsLoading && !loadError && services.length === 0 && (
            <p className="mt-3 rounded-xl border border-dashed border-line bg-canvas px-4 py-3 text-sm leading-6 text-muted">Сервис ещё не опубликовал услуги, поэтому онлайн-запись сейчас невозможна.</p>
          )}
        </div>

        <div
          className="min-w-0"
          role="tabpanel"
          id="booking-mode-panel"
          aria-labelledby={mode === "slots" ? "booking-slots-tab" : "booking-request-tab"}
        >
          {mode === "slots" ? (
            <div className="min-w-0" aria-busy={slotsLoading}>
              <div className="flex flex-wrap items-center justify-between gap-3">
                <p className="text-sm font-semibold text-ink">Дата и время <span className="font-normal text-muted">({timeZone})</span></p>
                <button className="inline-flex min-h-10 items-center rounded-lg px-2 text-sm font-bold text-brand underline-offset-4 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand" type="button" onClick={() => void loadSlots()} disabled={slotsLoading || submitting}>Обновить время</button>
              </div>
              {!slotsLoading && !loadError && slots.length === 0 && (
                <p className="mt-3 rounded-2xl border border-dashed border-line bg-canvas p-5 text-sm leading-6 text-muted">На ближайшие 14 дней свободных слотов нет. Обновите расписание позже или оставьте заявку{requestEnabled ? " в соседней вкладке" : " по телефону сервиса"}.</p>
              )}
              {dateOptions.length > 0 && (
                <fieldset className="m-0 mt-4 min-w-0 border-0 p-0" disabled={submitting || formUnavailable}>
                  <legend className="text-sm font-semibold text-ink">1. Выберите день</legend>
                  <div className="-mx-1 mt-3 max-w-full overflow-x-auto px-1 pb-2 [contain:inline-size]">
                    <div className="flex w-max min-w-full gap-2">
                      {dateOptions.map((option) => {
                        const firstSlot = option.slots[0];
                        return (
                          <label className="w-[104px] shrink-0 cursor-pointer" key={option.date}>
                            <input
                              className="peer sr-only"
                              type="radio"
                              name="booking-date"
                              value={option.date}
                              checked={activeDate === option.date}
                              aria-label={formatBookingDate(firstSlot.starts_at, timeZone)}
                              onChange={() => {
                                setSelectedDate(option.date);
                                setSelectedSlotId("");
                                setSubmitError("");
                              }}
                              required
                            />
                            <span className="flex min-h-[76px] flex-col items-center justify-center rounded-2xl border border-line bg-white px-2 py-3 text-center transition peer-hover:border-brand/40 peer-focus-visible:ring-4 peer-focus-visible:ring-brand/15 peer-checked:border-brand peer-checked:bg-brand-soft peer-checked:text-brand-dark peer-checked:ring-1 peer-checked:ring-brand">
                              <strong className="text-sm capitalize">{formatBookingDay(firstSlot.starts_at, timeZone)}</strong>
                              <span className="mt-1 text-xs text-muted">{option.slots.length} свободно</span>
                            </span>
                          </label>
                        );
                      })}
                    </div>
                  </div>
                </fieldset>
              )}
              {selectedDaySlots.length > 0 && (
                <div className="mt-5 grid gap-5">
                  {timePeriods.map((period) => {
                    const periodSlots = selectedDaySlots.filter((slot) => bookingTimePeriod(slot.starts_at, timeZone) === period.key);
                    if (periodSlots.length === 0) return null;
                    return (
                      <fieldset className="m-0 min-w-0 border-0 p-0" disabled={submitting || formUnavailable} key={period.key}>
                        <legend className="text-sm font-semibold text-ink">{period.label}</legend>
                        <div className="mt-3 grid grid-cols-2 gap-2 min-[420px]:grid-cols-3 sm:grid-cols-4 lg:grid-cols-5">
                          {periodSlots.map((slot) => (
                            <label className="min-w-0 cursor-pointer" key={slot.id}>
                              <input
                                className="peer sr-only"
                                type="radio"
                                name="booking-slot"
                                value={slot.id}
                                checked={selectedSlotId === slot.id}
                                aria-label={`${formatBookingTime(slot.starts_at, timeZone)}, ${slot.resource_name || "Рабочий пост"}`}
                                onChange={() => { setSelectedSlotId(slot.id); setSubmitError(""); }}
                                required
                              />
                              <span className="flex min-h-[76px] min-w-0 flex-col items-center justify-center rounded-2xl border border-line bg-white px-2 py-3 text-center transition peer-hover:border-brand/40 peer-hover:bg-brand-soft/40 peer-focus-visible:ring-4 peer-focus-visible:ring-brand/15 peer-checked:border-brand peer-checked:bg-brand-soft peer-checked:text-brand-dark peer-checked:ring-1 peer-checked:ring-brand">
                                <strong className="text-lg leading-6 tracking-[-0.02em]">{formatBookingTime(slot.starts_at, timeZone)}</strong>
                                <span className="mt-1 line-clamp-2 break-words text-[11px] leading-4 text-muted">{slot.resource_name || "Рабочий пост"}</span>
                              </span>
                            </label>
                          ))}
                        </div>
                      </fieldset>
                    );
                  })}
                </div>
              )}
              {activeDateOption && (
                <div className="mt-6 rounded-2xl border border-line bg-canvas p-4" aria-live="polite">
                  <p className="text-xs font-bold uppercase tracking-[0.1em] text-muted">Ваша запись</p>
                  <p className="mt-2 font-bold text-ink">{selectedService?.name ?? "Выберите услугу"}</p>
                  <p className="mt-1 text-sm leading-6 text-muted">
                    {formatBookingDate(activeDateOption.slots[0].starts_at, timeZone)}
                    {selectedSlot ? ` · ${formatBookingTime(selectedSlot.starts_at, timeZone)}–${formatBookingTime(selectedSlot.ends_at, timeZone)}` : " · выберите время"}
                  </p>
                  <p className="mt-1 text-sm leading-6 text-muted">
                    {selectedSlot ? selectedSlot.resource_name || "Рабочий пост" : "Ресурс появится после выбора времени"}
                    {selectedService ? ` · ${selectedService.duration_minutes} мин · ${formatServicePrice(selectedService)}` : ""}
                  </p>
                </div>
              )}
            </div>
          ) : (
            <fieldset className="m-0 grid gap-4 border-0 p-0" disabled={submitting || formUnavailable}>
              <legend className="mb-2 text-sm font-semibold text-ink">Желаемый интервал</legend>
              <div className="grid gap-4 sm:grid-cols-2">
                <label className={fieldClass}>
                  <span>Дата и время начала</span>
                  <input className={inputClass} type="datetime-local" value={desiredStartsAt} onChange={(event) => { setDesiredStartsAt(event.target.value); setSubmitError(""); }} required />
                </label>
                <label className={fieldClass}>
                  <span>Дата и время окончания</span>
                  <input className={inputClass} type="datetime-local" value={desiredEndsAt} onChange={(event) => { setDesiredEndsAt(event.target.value); setSubmitError(""); }} required />
                </label>
              </div>
              <p className={noteClass}>Укажите местное время своего устройства. Перед отправкой оно будет преобразовано в RFC3339.</p>
            </fieldset>
          )}
        </div>

        <div className="grid gap-4 border-t border-line pt-6 sm:grid-cols-2">
          <label className={fieldClass}>
            <span>Ваше имя</span>
            <input className={inputClass} value={customer.customer_name} onChange={(event) => updateCustomer("customer_name", event.target.value)} autoComplete="name" maxLength={200} placeholder="Иван" required disabled={submitting} />
          </label>
          <label className={fieldClass}>
            <span>Телефон</span>
            <input className={inputClass} type="tel" value={customer.customer_phone} onChange={(event) => updateCustomer("customer_phone", event.target.value)} autoComplete="tel" maxLength={64} placeholder={appConfig.regional.phoneExample} required disabled={submitting} />
          </label>
          {garageVehicles === null ? (
            <label className={`${fieldClass} sm:col-span-2`}>
              <span>Автомобиль <span className="font-normal text-muted">(необязательно)</span></span>
              <input
                className={inputClass}
                value={customer.vehicle_description}
                onChange={(event) => updateCustomVehicleDescription(event.target.value)}
                maxLength={500}
                placeholder="Volkswagen Passat B3, 1991"
                disabled={submitting}
                aria-describedby={garageLoading ? "booking-garage-loading" : undefined}
              />
              {garageLoading && <span className={`${noteClass} font-normal`} id="booking-garage-loading" role="status">Загружаем автомобили из гаража…</span>}
            </label>
          ) : (
            <div className="grid gap-4 sm:col-span-2">
              <label className={fieldClass}>
                <span>Автомобиль <span className="font-normal text-muted">(необязательно)</span></span>
                <select
                  className={inputClass}
                  value={selectedVehicleId}
                  onChange={(event) => selectVehicle(event.target.value)}
                  disabled={submitting}
                  aria-describedby="booking-vehicle-hint"
                >
                  {garageVehicles.map((vehicle) => (
                    <option value={vehicle.id} key={vehicle.id}>{formatVehicleDescription(vehicle)}</option>
                  ))}
                  <option value={customVehicleOption}>Другой автомобиль</option>
                  <option value={noVehicleOption}>Без автомобиля</option>
                </select>
              </label>
              <p className={noteClass} id="booking-vehicle-hint">Выберите автомобиль из гаража, укажите другой или оставьте описание пустым.</p>
              {selectedVehicleId === customVehicleOption && (
                <label className={fieldClass}>
                  <span>Описание другого автомобиля <span className="font-normal text-muted">(необязательно)</span></span>
                  <input
                    className={inputClass}
                    value={customer.vehicle_description}
                    onChange={(event) => updateCustomVehicleDescription(event.target.value)}
                    maxLength={500}
                    placeholder="Volkswagen Passat B3, 1991"
                    disabled={submitting}
                  />
                </label>
              )}
            </div>
          )}
          <label className={`${fieldClass} sm:col-span-2`}>
            <span>Комментарий <span className="font-normal text-muted">(необязательно)</span></span>
            <textarea className={`${inputClass} min-h-28 resize-y`} value={customer.comment} onChange={(event) => updateCustomer("comment", event.target.value)} maxLength={2000} rows={4} placeholder="Опишите проблему или пожелания к записи" disabled={submitting} />
          </label>
        </div>

        {submitError && <p className={errorClass} role="alert">{submitError}</p>}
        <button className={`${primaryButtonClass} w-full`} type="submit" disabled={submitting || formUnavailable || mode === "slots" && slots.length === 0}>
          {submitting ? "Отправляем…" : mode === "slots" ? "Забронировать выбранное время" : "Отправить заявку сервису"}
        </button>
      </form>
    </section>
  );
}
