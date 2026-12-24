"use client";

import Image from "next/image";
import { appConfig } from "../../config/app";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState, type ReactNode } from "react";
import {
  formatConsumption,
  formatDate,
  formatLiters,
  formatMoney,
  formatOdometer,
  type FuelEntry,
  type FuelEntryInput,
  type GarageVehicle,
  type GarageVehicleDetail,
  type GarageVehicleInput,
  type GarageVehicleList,
  type MaintenanceEntry,
  type MaintenanceEntryInput,
  type MaintenanceReminder,
  type MaintenanceReminderInput,
} from "../../lib/garage";
import UiIcon from "./ui-icon";

type Editor =
  | { kind: "vehicle"; vehicle?: GarageVehicle }
  | { kind: "entry"; entry?: MaintenanceEntry }
  | { kind: "fuel"; entry?: FuelEntry }
  | { kind: "reminder"; reminder?: MaintenanceReminder }
  | null;

const buttonBaseClass = "inline-flex items-center justify-center gap-2 rounded-xl border px-4 text-center text-sm font-bold no-underline transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:cursor-not-allowed disabled:border-line disabled:bg-line disabled:text-muted";
const primaryButtonClass = `${buttonBaseClass} min-h-12 border-brand bg-brand py-3 text-white hover:border-brand-dark hover:bg-brand-dark`;
const secondaryButtonClass = `${buttonBaseClass} min-h-12 border-line bg-white py-3 text-ink hover:border-brand/30 hover:bg-brand-soft`;
const smallPrimaryButtonClass = `${buttonBaseClass} min-h-11 border-brand bg-brand px-3.5 py-2 text-xs text-white hover:border-brand-dark hover:bg-brand-dark`;
const textButtonClass = "inline-flex min-h-11 w-fit shrink-0 items-center gap-1.5 p-0 text-left text-xs font-bold text-brand underline-offset-4 hover:underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand";
const fieldClass = "grid min-w-0 gap-2 text-sm font-bold text-ink";
const inputClass = "min-h-12 w-full min-w-0 rounded-xl border border-line bg-white px-3.5 py-3 text-sm font-normal text-ink outline-none transition-colors placeholder:text-muted/70 hover:border-brand/30 focus:border-brand focus:ring-2 focus:ring-brand/20";
const panelClass = "min-w-0 rounded-3xl border border-line bg-white p-4 shadow-card sm:p-6";
const sectionIconClass = "inline-flex size-10 shrink-0 items-center justify-center rounded-xl bg-brand-soft text-brand";
const formErrorClass = "rounded-xl border border-brand/15 bg-brand-soft px-3.5 py-3 text-sm leading-6 text-brand-dark";
const vehicleTabToneClasses = {
  active: "border-brand/20 bg-brand-soft text-brand-dark",
  inactive: "border-transparent bg-transparent text-ink hover:bg-canvas",
} as const;
const vehicleIconToneClasses = {
  active: "bg-white text-brand",
  inactive: "bg-canvas text-muted",
} as const;
const reminderToneClasses = {
  active: "border-line bg-canvas",
  overdue: "border-brand/25 bg-brand-soft",
  paused: "border-line bg-canvas opacity-65",
} as const;
const updatedAtFormatter = new Intl.DateTimeFormat(appConfig.regional.locale, {
  day: "numeric",
  month: "long",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  timeZone: appConfig.regional.timeZone,
});
const entriesPluralRules = new Intl.PluralRules(appConfig.regional.locale);

function formatUpdatedAt(value: string | null | undefined): string {
  if (!value) return "Дата обновления не указана";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "Дата обновления не указана" : `Обновлено ${updatedAtFormatter.format(date)}`;
}

function formatEntriesCount(count: number): string {
  const category = entriesPluralRules.select(count);
  const noun = category === "one" ? "запись" : category === "few" ? "записи" : "записей";
  return `${count} ${noun}`;
}

async function apiRequest<T>(path: string, init: RequestInit | undefined, onUnauthorized: () => void): Promise<T> {
  const response = await fetch(path, init);
  const body = await response.json().catch(() => null) as T & { error?: { message?: string } } | null;
  if (response.status === 401) {
    onUnauthorized();
    throw new Error("Нужно войти в аккаунт");
  }
  if (!response.ok || body === null) {
    throw new Error(body?.error?.message || "Не удалось сохранить изменения");
  }
  return body;
}

export default function GarageApp() {
  const router = useRouter();
  const unauthorized = useCallback(() => router.push("/login?next=%2Fgarage"), [router]);
  const [vehicles, setVehicles] = useState<GarageVehicle[]>([]);
  const [selectedId, setSelectedId] = useState("");
  const [detail, setDetail] = useState<GarageVehicleDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [editor, setEditor] = useState<Editor>(null);

  const loadVehicles = useCallback(async (preferredId?: string) => {
    const result = await apiRequest<GarageVehicleList>("/api/garage/vehicles", undefined, unauthorized);
    setVehicles(result.items);
    setSelectedId((current) => {
      if (preferredId && result.items.some((item) => item.id === preferredId)) return preferredId;
      if (result.items.some((item) => item.id === current)) return current;
      return result.items[0]?.id ?? "";
    });
    return result;
  }, [unauthorized]);

  const loadDetail = useCallback(async (id: string) => {
    try {
      const result = await apiRequest<GarageVehicleDetail>(`/api/garage/vehicles/${id}`, undefined, unauthorized);
      setDetail(result);
      setError("");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Не удалось загрузить автомобиль");
    }
  }, [unauthorized]);

  useEffect(() => {
    apiRequest<GarageVehicleList>("/api/garage/vehicles", undefined, unauthorized)
      .then((result) => {
        setVehicles(result.items);
        setSelectedId(result.items[0]?.id ?? "");
        setError("");
      })
      .catch((reason: unknown) => setError(reason instanceof Error ? reason.message : "Не удалось загрузить гараж"))
      .finally(() => setLoading(false));
  }, [unauthorized]);

  useEffect(() => {
    if (!selectedId) return;
    let cancelled = false;
    apiRequest<GarageVehicleDetail>(`/api/garage/vehicles/${selectedId}`, undefined, unauthorized)
      .then((result) => {
        if (!cancelled) {
          setDetail(result);
          setError("");
        }
      })
      .catch((reason: unknown) => {
        if (!cancelled) setError(reason instanceof Error ? reason.message : "Не удалось загрузить автомобиль");
      });
    return () => { cancelled = true; };
  }, [selectedId, unauthorized]);

  async function vehicleSaved(vehicle: GarageVehicle) {
    setEditor(null);
    await loadVehicles(vehicle.id);
    await loadDetail(vehicle.id);
  }

  async function maintenanceSaved() {
    if (!selectedId) return;
    setEditor(null);
    await Promise.all([loadVehicles(selectedId), loadDetail(selectedId)]);
  }

  if (loading) {
    return (
      <div className="grid min-h-80 place-items-center rounded-3xl border border-line bg-white p-8 text-center shadow-card" role="status">
        <div className="grid justify-items-center gap-4">
          <span className="size-10 animate-spin rounded-full border-2 border-brand-soft border-t-brand" aria-hidden="true" />
          <p className="text-sm font-medium text-muted">Загружаем ваш гараж…</p>
        </div>
      </div>
    );
  }

  return (
    <>
      <header className="flex flex-col gap-5 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Личный кабинет</p>
          <h1 className="mt-2 text-3xl font-extrabold tracking-[-0.04em] sm:text-4xl">Мой гараж</h1>
          <p className="mt-2 max-w-2xl text-sm leading-6 text-muted sm:text-base">История обслуживания, расходы и следующие сроки — по каждому автомобилю.</p>
        </div>
        {detail && detail.id === selectedId && (
          <button className={`${primaryButtonClass} w-full shrink-0 sm:w-auto`} type="button" onClick={() => setEditor({ kind: "entry" })}>
            <UiIcon name="plus" size={18} />Добавить запись
          </button>
        )}
      </header>

      {error && <p className={`${formErrorClass} mt-5`} role="alert">{error}</p>}

      {vehicles.length === 0 ? (
        <section className="mx-auto mt-6 grid max-w-3xl justify-items-center rounded-3xl border border-line bg-white px-5 py-12 text-center shadow-card sm:px-10 sm:py-16">
          <span className="mb-5 inline-flex size-16 items-center justify-center rounded-2xl bg-brand-soft text-brand"><UiIcon name="car" size={34} /></span>
          <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Начните с автомобиля</p>
          <h2 className="mt-3 text-2xl font-extrabold tracking-[-0.03em] sm:text-3xl">Здесь появится история вашего автомобиля</h2>
          <p className="mt-3 max-w-xl text-sm leading-6 text-muted">Добавьте марку, модель и пробег. Затем запишите первое ТО — хоть замену масла, хоть ремонт подвески.</p>
          <button className={`${primaryButtonClass} mt-6 w-full sm:w-auto`} type="button" onClick={() => setEditor({ kind: "vehicle" })}><UiIcon name="plus" size={18} />Добавить автомобиль</button>
        </section>
      ) : (
        <div className="mt-6 grid items-start gap-4 lg:grid-cols-[16.5rem_minmax(0,1fr)]">
          <aside className="min-w-0 rounded-3xl border border-line bg-white p-4 shadow-card lg:sticky lg:top-4" aria-label="Мои автомобили">
            <div className="flex items-center justify-between gap-3">
              <h2 className="text-base font-extrabold">Автомобили</h2>
              <span className="inline-flex min-h-7 items-center rounded-full bg-canvas px-2.5 text-xs font-bold text-muted">{vehicles.length}</span>
            </div>
            <div className="mt-4 flex gap-2 overflow-x-auto pb-2 lg:grid lg:overflow-visible lg:pb-0">
              {vehicles.map((vehicle) => {
                const tone = selectedId === vehicle.id ? "active" : "inactive";
                return (
                  <button
                    className={`grid w-full min-w-60 grid-cols-[2.625rem_minmax(0,1fr)] items-center gap-3 rounded-2xl border p-3 text-left transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand lg:min-w-0 ${vehicleTabToneClasses[tone]}`}
                    type="button"
                    key={vehicle.id}
                    onClick={() => setSelectedId(vehicle.id)}
                    aria-pressed={selectedId === vehicle.id}
                  >
                    <span className={`inline-flex size-11 items-center justify-center rounded-xl ${vehicleIconToneClasses[tone]}`}><UiIcon name="car" size={23} /></span>
                    <span className="min-w-0">
                      <strong className="block truncate text-sm">{vehicle.make} {vehicle.model}</strong>
                      <small className="mt-1 block truncate text-[0.7rem] leading-4 text-muted">{vehicle.model_year ?? "Год не указан"} · {vehicle.current_odometer_km === null ? "Пробег не указан" : formatOdometer(vehicle.current_odometer_km)}</small>
                    </span>
                  </button>
                );
              })}
            </div>
            <button className={`${secondaryButtonClass} mt-3 w-full border-dashed`} type="button" onClick={() => setEditor({ kind: "vehicle" })}>
              <UiIcon name="plus" size={18} />Добавить автомобиль
            </button>
            <p className="mt-4 hidden border-t border-line pt-4 text-xs leading-5 text-muted lg:block">Данные видны только в вашем аккаунте.</p>
          </aside>

          <section className="min-w-0" aria-live="polite">
            {!detail || detail.id !== selectedId ? (
              <div className="grid min-h-80 place-items-center rounded-3xl border border-line bg-white p-8 text-center shadow-card" role="status">
                <div className="grid justify-items-center gap-4">
                  <span className="size-9 animate-spin rounded-full border-2 border-brand-soft border-t-brand" aria-hidden="true" />
                  <p className="text-sm text-muted">Загружаем историю…</p>
                </div>
              </div>
            ) : (
              <>
                <header className="relative isolate min-h-64 overflow-hidden rounded-3xl bg-[#272326] p-5 text-white shadow-card sm:p-7">
                  <div className="relative z-10 flex h-full flex-col lg:pr-64">
                    <div className="flex flex-col gap-4 min-[420px]:flex-row min-[420px]:items-start min-[420px]:justify-between">
                      <div className="min-w-0">
                        <p className="break-words text-xs font-bold uppercase tracking-[0.12em] text-white/60">{detail.license_plate || "Номер не указан"}</p>
                        <h2 className="mt-2 break-words text-2xl font-extrabold tracking-[-0.035em] sm:text-3xl">{detail.make} {detail.model}</h2>
                        <p className="mt-2 text-sm leading-6 text-white/65">{detail.model_year === null ? "Год не указан" : `${detail.model_year} год`} · {detail.current_odometer_km === null ? "Пробег не указан" : formatOdometer(detail.current_odometer_km)}</p>
                      </div>
                      <button className="inline-flex min-h-11 w-fit shrink-0 items-center justify-center gap-2 rounded-xl border border-white/20 bg-white/10 px-3.5 py-2 text-xs font-bold text-white transition-colors hover:bg-white/20 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white" type="button" onClick={() => setEditor({ kind: "vehicle", vehicle: detail })}><UiIcon name="edit" size={15} />Изменить</button>
                    </div>
                    {detail.notes && <p className="mt-5 whitespace-pre-wrap break-words border-t border-white/15 pt-4 text-sm leading-6 text-white/65">{detail.notes}</p>}
                    <p className="mt-auto flex items-center gap-2 pt-6 text-xs font-medium leading-5 text-white/55"><UiIcon name="history" size={17} /><time dateTime={detail.updated_at}>{formatUpdatedAt(detail.updated_at)}</time></p>
                  </div>
                  <Image className="pointer-events-none absolute -bottom-5 right-1 z-[1] hidden h-60 w-auto max-w-none object-contain object-bottom lg:block" src="/passat-mascot.webp" width={900} height={784} sizes="240px" loading="eager" alt="" />
                  <span className="pointer-events-none absolute -bottom-16 -right-12 z-0 size-56 rounded-full bg-brand/20 blur-2xl" aria-hidden="true" />
                </header>

                <dl className="mt-4 grid gap-3 sm:grid-cols-3" aria-label="Сводка выбранного автомобиля">
                  <div className="min-w-0 rounded-2xl border border-line bg-white p-4 shadow-card sm:p-5">
                    <dt className="text-xs font-medium text-muted">Расходы на обслуживание</dt>
                    <dd className="mt-2 break-words text-xl font-extrabold tracking-[-0.03em]">{formatMoney(detail.total_cost_minor)}</dd>
                    <dd className="mt-2 text-xs leading-5 text-muted">{formatEntriesCount(detail.entries_count)} · сумма по записям с указанной стоимостью</dd>
                  </div>
                  <div className="min-w-0 rounded-2xl border border-line bg-white p-4 shadow-card sm:p-5">
                    <dt className="text-xs font-medium text-muted">Средний расход топлива</dt>
                    <dd className={`mt-2 break-words font-extrabold tracking-[-0.03em] ${detail.fuel_stats.average_consumption_l_100km === null ? "text-base leading-7" : "text-xl"}`}>
                      {detail.fuel_stats.average_consumption_l_100km === null ? "Недостаточно данных" : formatConsumption(detail.fuel_stats.average_consumption_l_100km)}
                    </dd>
                    <dd className="mt-2 text-xs leading-5 text-muted">{detail.fuel_stats.average_consumption_l_100km === null ? "Нужны два полных бака и пробег между ними" : "По участкам между полными баками"}</dd>
                  </div>
                  <div className="min-w-0 rounded-2xl border border-line bg-white p-4 shadow-card sm:p-5">
                    <dt className="text-xs font-medium text-muted">Пробег в расчёте расхода</dt>
                    <dd className="mt-2 break-words text-xl font-extrabold tracking-[-0.03em]">{formatOdometer(detail.fuel_stats.tracked_distance_km)}</dd>
                    <dd className="mt-2 text-xs leading-5 text-muted">{detail.fuel_stats.tracked_distance_km === 0 ? "Пока нет участков между полными баками" : "Сумма участков между полными заправками"}</dd>
                  </div>
                </dl>

                <div className="mt-4 grid items-start gap-4 xl:grid-cols-2">
                  <section className={panelClass}>
                      <div className="flex flex-wrap items-center justify-between gap-3">
                        <div className="flex min-w-0 items-center gap-3">
                          <span className={sectionIconClass}><UiIcon name="calendar" size={20} /></span>
                          <div><p className="text-[0.68rem] font-bold uppercase tracking-[0.1em] text-brand">План обслуживания</p><h3 className="mt-1 text-xl font-extrabold tracking-[-0.025em]">Следующие работы</h3></div>
                        </div>
                        <div className="flex shrink-0 items-center gap-2">
                          <span className="inline-flex min-h-7 items-center rounded-full bg-brand-soft px-3 text-xs font-bold text-brand-dark">{detail.reminders.filter((item) => item.is_active).length} активных</span>
                          <button className={smallPrimaryButtonClass} type="button" onClick={() => setEditor({ kind: "reminder" })}><UiIcon name="plus" size={16} />Добавить</button>
                        </div>
                      </div>
                      {detail.reminders.length === 0 ? (
                        <div className="mt-5 rounded-2xl border border-dashed border-line bg-canvas/60 p-4 text-sm leading-6 text-muted">
                          <p>Напомним о работе по дате или пробегу. Добавлять выполненное ТО необязательно.</p>
                          <button className={`${textButtonClass} mt-2`} type="button" onClick={() => setEditor({ kind: "reminder" })}>Добавить первое напоминание</button>
                        </div>
                      ) : (
                        <div className="mt-5 grid gap-3">
                          {detail.reminders.map((reminder) => {
                            const tone = !reminder.is_active ? "paused" : reminder.is_overdue ? "overdue" : "active";
                            return (
                              <article className={`min-w-0 rounded-2xl border p-4 ${reminderToneClasses[tone]}`} key={reminder.id}>
                                <div className="flex items-start justify-between gap-3">
                                  <h4 className="m-0 break-words text-sm font-extrabold leading-5">{reminder.title}</h4>
                                  <button className={textButtonClass} type="button" onClick={() => setEditor({ kind: "reminder", reminder })}><UiIcon name="edit" size={15} />Изменить</button>
                                </div>
                                {!reminder.is_active ? (
                                  <p className="mt-3 text-sm text-muted">Напоминание отключено.</p>
                                ) : (
                                  <div className="mt-3 grid gap-1.5">
                                    {reminder.next_due_odometer_km !== null && (
                                      <p className="text-sm font-bold">На {formatOdometer(reminder.next_due_odometer_km)}</p>
                                    )}
                                    {reminder.next_due_date && <p className="text-sm font-bold">До {formatDate(reminder.next_due_date)}</p>}
                                    {reminder.remaining_km !== null && (
                                      <p className={reminder.remaining_km < 0 ? "mt-1 text-xs font-bold text-brand-dark" : "mt-1 text-xs text-muted"}>
                                        {reminder.remaining_km < 0
                                          ? `Пробег превышен на ${formatOdometer(Math.abs(reminder.remaining_km))}`
                                          : `Осталось ${formatOdometer(reminder.remaining_km)}`}
                                      </p>
                                    )}
                                  </div>
                                )}
                                <small className="mt-3 block text-xs leading-5 text-muted">
                                  {reminder.repeat_every_km || reminder.repeat_every_months
                                    ? `Повтор: ${[reminder.repeat_every_km ? `каждые ${formatOdometer(reminder.repeat_every_km)}` : "", reminder.repeat_every_months ? `каждые ${reminder.repeat_every_months} мес.` : ""].filter(Boolean).join(" или ")}`
                                    : "Один раз, без повтора"}
                                </small>
                              </article>
                            );
                          })}
                        </div>
                      )}
                    </section>

                    <section className={panelClass}>
                      <div className="flex flex-wrap items-center justify-between gap-3">
                        <div className="flex min-w-0 items-center gap-3">
                          <span className={sectionIconClass}><UiIcon name="history" size={20} /></span>
                          <div><p className="text-[0.68rem] font-bold uppercase tracking-[0.1em] text-brand">Журнал</p><h3 className="mt-1 text-xl font-extrabold tracking-[-0.025em]">История работ</h3></div>
                        </div>
                        <button className={smallPrimaryButtonClass} type="button" onClick={() => setEditor({ kind: "entry" })}><UiIcon name="plus" size={16} />Добавить ТО</button>
                      </div>
                      {detail.entries.length === 0 ? (
                        <div className="mt-5 rounded-2xl border border-dashed border-line bg-canvas/60 p-4 text-sm leading-6 text-muted">
                          <p>Пока нет записей. Сохраните последнее обслуживание, чтобы начать историю.</p>
                          <button className={`${textButtonClass} mt-2`} type="button" onClick={() => setEditor({ kind: "entry" })}>Добавить первую запись</button>
                        </div>
                      ) : (
                        <ol className="mt-5 list-none">
                          {detail.entries.map((entry) => (
                            <li className="group relative grid grid-cols-[1rem_minmax(0,1fr)] gap-3 pb-5 before:absolute before:bottom-0 before:left-[0.375rem] before:top-4 before:w-px before:bg-line last:pb-0 last:before:hidden" key={entry.id}>
                              <div className="relative z-10 mt-1 size-3 rounded-full border-[3px] border-white bg-brand shadow-[0_0_0_1px_#efbdc1]" aria-hidden="true" />
                              <div className="min-w-0 border-b border-line pb-5 group-last:border-b-0 group-last:pb-0">
                                <div className="flex flex-col gap-2 min-[420px]:flex-row min-[420px]:items-start min-[420px]:justify-between">
                                  <div className="min-w-0"><h4 className="m-0 break-words text-sm font-extrabold leading-5">{entry.title}</h4><p className="mt-1 text-xs leading-5 text-muted">{formatDate(entry.performed_on)} · {formatOdometer(entry.odometer_km)}</p></div>
                                  <strong className="shrink-0 text-sm">{formatMoney(entry.cost_minor)}</strong>
                                </div>
                                {entry.notes && <p className="my-3 whitespace-pre-wrap break-words text-sm leading-6 text-muted">{entry.notes}</p>}
                                <button className={`${textButtonClass} mt-2`} type="button" onClick={() => setEditor({ kind: "entry", entry })}><UiIcon name="edit" size={15} />Редактировать запись</button>
                              </div>
                            </li>
                          ))}
                        </ol>
                      )}
                  </section>
                </div>

                <section className={`${panelClass} mt-4`}>
                    <div className="flex flex-wrap items-center justify-between gap-3">
                      <div className="flex min-w-0 items-center gap-3">
                        <span className={sectionIconClass}><UiIcon name="fuel" size={20} /></span>
                        <div><p className="text-[0.68rem] font-bold uppercase tracking-[0.1em] text-brand">Заправки</p><h3 className="mt-1 text-xl font-extrabold tracking-[-0.025em]">Топливо и расход</h3></div>
                      </div>
                      <button className={smallPrimaryButtonClass} type="button" onClick={() => setEditor({ kind: "fuel" })}><UiIcon name="plus" size={16} />Добавить заправку</button>
                    </div>
                    <dl className="mt-5 grid gap-2 sm:grid-cols-3">
                      <div className="min-w-0 rounded-xl bg-canvas p-3"><dt className="text-[0.7rem] leading-4 text-muted">Последний расход</dt><dd className="mt-1.5 break-words text-sm font-extrabold">{detail.fuel_stats.latest_consumption_l_100km === null ? "Недостаточно данных" : formatConsumption(detail.fuel_stats.latest_consumption_l_100km)}</dd></div>
                      <div className="min-w-0 rounded-xl bg-canvas p-3"><dt className="text-[0.7rem] leading-4 text-muted">Средний расход</dt><dd className="mt-1.5 break-words text-sm font-extrabold">{detail.fuel_stats.average_consumption_l_100km === null ? "Недостаточно данных" : formatConsumption(detail.fuel_stats.average_consumption_l_100km)}</dd></div>
                      <div className="min-w-0 rounded-xl bg-canvas p-3"><dt className="text-[0.7rem] leading-4 text-muted">Всего топлива</dt><dd className="mt-1.5 break-words text-sm font-extrabold">{formatLiters(detail.fuel_stats.total_liters)}</dd><small className="mt-1 block text-[0.7rem] text-muted">{formatMoney(detail.fuel_stats.total_cost_minor)}</small></div>
                    </dl>
                    <p className="mt-3 text-xs leading-5 text-muted">Для расчёта нужны два полных бака с возрастающим пробегом. Неполные заправки между ними учитываются автоматически.</p>
                    {detail.fuel_entries.length === 0 ? (
                      <div className="mt-5 rounded-2xl border border-dashed border-line bg-canvas/60 p-4 text-sm leading-6 text-muted">
                        <p>Заправок пока нет. Для расчёта расхода добавьте два полных бака с возрастающим пробегом.</p>
                        <button className={`${textButtonClass} mt-2`} type="button" onClick={() => setEditor({ kind: "fuel" })}>Добавить первую заправку</button>
                      </div>
                    ) : (
                      <ol className="mt-5 grid list-none items-start gap-3 lg:grid-cols-2 2xl:grid-cols-3">
                        {detail.fuel_entries.map((entry) => (
                          <li className="min-w-0 rounded-2xl border border-line p-4" key={entry.id}>
                            <div className="flex flex-col gap-2 min-[420px]:flex-row min-[420px]:items-start min-[420px]:justify-between">
                              <div className="min-w-0"><h4 className="m-0 break-words text-sm font-extrabold leading-5">{formatLiters(entry.liters)} · {entry.full_tank ? "полный бак" : "неполный бак"}</h4><p className="mt-1 break-words text-xs leading-5 text-muted">{formatDate(entry.fueled_on)} · {formatOdometer(entry.odometer_km)}{entry.station ? ` · ${entry.station}` : ""}</p></div>
                              <strong className="shrink-0 text-sm">{formatMoney(entry.cost_minor)}</strong>
                            </div>
                            <div className="mt-3 flex flex-wrap items-center gap-2">
                              <span className={entry.consumption_l_100km !== null ? "inline-flex min-h-7 items-center rounded-full bg-success-soft px-2.5 text-xs font-extrabold text-success" : "inline-flex min-h-7 items-center rounded-full bg-canvas px-2.5 text-xs font-medium text-muted"}>
                                {entry.consumption_l_100km !== null ? formatConsumption(entry.consumption_l_100km) : entry.full_tank ? "Ждём следующий полный бак" : "Учтётся в следующем расчёте"}
                              </span>
                              {entry.distance_from_previous_full_km !== null && <small className="text-xs text-muted">за {formatOdometer(entry.distance_from_previous_full_km)}</small>}
                            </div>
                            {entry.notes && <p className="my-3 whitespace-pre-wrap break-words text-sm leading-6 text-muted">{entry.notes}</p>}
                            <button className={`${textButtonClass} mt-2`} type="button" onClick={() => setEditor({ kind: "fuel", entry })}><UiIcon name="edit" size={15} />Редактировать заправку</button>
                          </li>
                        ))}
                      </ol>
                    )}
                </section>
              </>
            )}
          </section>
        </div>
      )}

      {editor?.kind === "vehicle" && (
        <Modal title={editor.vehicle ? "Изменить автомобиль" : "Добавить автомобиль"} onClose={() => setEditor(null)}>
          <VehicleForm vehicle={editor.vehicle} onSaved={vehicleSaved} onCancel={() => setEditor(null)} onUnauthorized={unauthorized} />
        </Modal>
      )}
      {editor?.kind === "entry" && detail && (
        <Modal title={editor.entry ? "Изменить запись" : "Добавить обслуживание"} onClose={() => setEditor(null)} wide>
          <EntryForm vehicle={detail} reminders={detail.reminders} entry={editor.entry} onSaved={maintenanceSaved} onCancel={() => setEditor(null)} onUnauthorized={unauthorized} />
        </Modal>
      )}
      {editor?.kind === "fuel" && detail && (
        <Modal title={editor.entry ? "Изменить заправку" : "Добавить заправку"} onClose={() => setEditor(null)} wide>
          <FuelForm vehicle={detail} entry={editor.entry} onSaved={maintenanceSaved} onCancel={() => setEditor(null)} onUnauthorized={unauthorized} />
        </Modal>
      )}
      {editor?.kind === "reminder" && detail && (
        <Modal title={editor.reminder ? "Настроить напоминание" : "Добавить напоминание"} onClose={() => setEditor(null)}>
          <ReminderForm vehicleId={detail.id} reminder={editor.reminder} onSaved={maintenanceSaved} onCancel={() => setEditor(null)} onUnauthorized={unauthorized} />
        </Modal>
      )}
    </>
  );
}

function Modal({ title, onClose, children, wide = false }: { title: string; onClose: () => void; children: ReactNode; wide?: boolean }) {
  useEffect(() => {
    function closeOnEscape(event: KeyboardEvent) {
      if (event.key === "Escape") onClose();
    }
    document.addEventListener("keydown", closeOnEscape);
    return () => document.removeEventListener("keydown", closeOnEscape);
  }, [onClose]);

  return (
    <div className="fixed inset-0 z-[2000] flex items-end justify-center overflow-y-auto bg-ink/60 p-0 backdrop-blur-sm sm:items-center sm:p-6" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
      <section className={`${wide ? "sm:max-w-[47.5rem]" : "sm:max-w-[35.625rem]"} max-h-[92dvh] w-full overflow-y-auto rounded-t-3xl bg-white p-5 shadow-search sm:max-h-[calc(100dvh-3rem)] sm:rounded-3xl sm:p-6`} role="dialog" aria-modal="true" aria-labelledby="garage-modal-title">
        <div className="mb-6 flex items-center justify-between gap-4"><h2 className="text-2xl font-extrabold tracking-[-0.03em]" id="garage-modal-title">{title}</h2><button className="inline-flex size-11 shrink-0 items-center justify-center rounded-full border border-line bg-white text-muted transition-colors hover:border-brand/30 hover:bg-brand-soft hover:text-brand focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand" type="button" onClick={onClose} aria-label="Закрыть"><UiIcon name="close" size={20} /></button></div>
        {children}
      </section>
    </div>
  );
}

function VehicleForm({ vehicle, onSaved, onCancel, onUnauthorized }: { vehicle?: GarageVehicle; onSaved: (vehicle: GarageVehicle) => Promise<void>; onCancel: () => void; onUnauthorized: () => void }) {
  const [make, setMake] = useState(vehicle?.make ?? "");
  const [model, setModel] = useState(vehicle?.model ?? "");
  const [year, setYear] = useState(vehicle?.model_year?.toString() ?? "");
  const [plate, setPlate] = useState(vehicle?.license_plate ?? "");
  const [odometer, setOdometer] = useState(vehicle?.current_odometer_km?.toString() ?? "");
  const [notes, setNotes] = useState(vehicle?.notes ?? "");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    const currentOdometer = odometer ? Number(odometer) : null;
    const modelYear = year ? Number(year) : null;
    if (currentOdometer !== null && (!Number.isInteger(currentOdometer) || currentOdometer < 0) || modelYear !== null && !Number.isInteger(modelYear)) {
      setError("Проверьте год и пробег");
      return;
    }
    const input: GarageVehicleInput = { make: make.trim(), model: model.trim(), model_year: modelYear, license_plate: plate.trim(), current_odometer_km: currentOdometer, notes: notes.trim() };
    setSaving(true);
    setError("");
    try {
      const result = await apiRequest<GarageVehicle>(vehicle ? `/api/garage/vehicles/${vehicle.id}` : "/api/garage/vehicles", {
        method: vehicle ? "PATCH" : "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify(input),
      }, onUnauthorized);
      await onSaved(result);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Не удалось сохранить автомобиль");
    } finally {
      setSaving(false);
    }
  }

  return (
    <form className="grid gap-4" onSubmit={submit}>
      <div className="grid gap-4 sm:grid-cols-2">
        <label className={fieldClass}><span>Марка</span><input className={inputClass} value={make} onChange={(event) => setMake(event.target.value)} maxLength={80} placeholder="Volkswagen" required autoFocus /></label>
        <label className={fieldClass}><span>Модель</span><input className={inputClass} value={model} onChange={(event) => setModel(event.target.value)} maxLength={120} placeholder="Passat B3" required /></label>
        <label className={fieldClass}><span>Год выпуска</span><input className={inputClass} type="number" value={year} onChange={(event) => setYear(event.target.value)} min={1900} max={2200} placeholder="1991" /></label>
        <label className={fieldClass}><span>Госномер</span><input className={inputClass} value={plate} onChange={(event) => setPlate(event.target.value)} maxLength={32} placeholder="1234 AB-7" /></label>
      </div>
      <label className={fieldClass}><span>Текущий пробег, км <span className="font-normal text-muted">(необязательно)</span></span><input className={inputClass} type="number" value={odometer} onChange={(event) => setOdometer(event.target.value)} min={0} max={2000000} step={1} placeholder="Можно указать позже" /></label>
      <label className={fieldClass}><span>Заметки об автомобиле</span><textarea className={`${inputClass} min-h-28 resize-y`} value={notes} onChange={(event) => setNotes(event.target.value)} maxLength={5000} rows={4} placeholder="Двигатель, комплектация, особенности, что важно помнить" /></label>
      {error && <p className={formErrorClass} role="alert">{error}</p>}
      <div className="flex flex-col-reverse gap-3 border-t border-line pt-4 sm:flex-row sm:justify-end"><button className={`${secondaryButtonClass} w-full sm:w-auto`} type="button" onClick={onCancel}>Отмена</button><button className={`${primaryButtonClass} w-full sm:w-auto`} type="submit" disabled={saving}>{saving ? "Сохраняем…" : "Сохранить"}</button></div>
    </form>
  );
}

function EntryForm({ vehicle, reminders, entry, onSaved, onCancel, onUnauthorized }: { vehicle: GarageVehicle; reminders: MaintenanceReminder[]; entry?: MaintenanceEntry; onSaved: () => Promise<void>; onCancel: () => void; onUnauthorized: () => void }) {
  const linkedReminder = reminders.find((item) => item.id === entry?.reminder_id);
  const [title, setTitle] = useState(entry?.title ?? "");
  const [performedOn, setPerformedOn] = useState(entry?.performed_on ?? new Date().toISOString().slice(0, 10));
  const [odometer, setOdometer] = useState(entry?.odometer_km.toString() ?? vehicle.current_odometer_km?.toString() ?? "");
  const [cost, setCost] = useState(entry?.cost_minor === null || entry?.cost_minor === undefined ? "" : (entry.cost_minor / 100).toString());
  const [notes, setNotes] = useState(entry?.notes ?? "");
  const [reminderSelection, setReminderSelection] = useState(entry?.reminder_id ?? "");
  const [repeatKm, setRepeatKm] = useState(linkedReminder?.repeat_every_km?.toString() ?? "");
  const [repeatMonths, setRepeatMonths] = useState(linkedReminder?.repeat_every_months?.toString() ?? "");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  function selectReminder(value: string) {
    setReminderSelection(value);
    const selected = reminders.find((item) => item.id === value);
    setRepeatKm(selected?.repeat_every_km?.toString() ?? (value === "new" ? "8000" : ""));
    setRepeatMonths(selected?.repeat_every_months?.toString() ?? "");
  }

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    const odometerValue = Number(odometer);
    const costValue = cost ? Number(cost) : null;
    const kmValue = reminderSelection && repeatKm ? Number(repeatKm) : null;
    const monthsValue = reminderSelection && repeatMonths ? Number(repeatMonths) : null;
    if (!Number.isInteger(odometerValue) || odometerValue < 0 || costValue !== null && (!Number.isFinite(costValue) || costValue < 0)) {
      setError("Проверьте пробег и стоимость");
      return;
    }
    if (reminderSelection && kmValue === null && monthsValue === null) {
      setError("Укажите периодичность в километрах или месяцах");
      return;
    }
    const input: MaintenanceEntryInput = {
      title: title.trim(),
      performed_on: performedOn,
      odometer_km: odometerValue,
      cost_minor: costValue === null ? null : Math.round(costValue * 100),
      notes: notes.trim(),
      reminder_id: reminderSelection && reminderSelection !== "new" ? reminderSelection : null,
      repeat_every_km: kmValue,
      repeat_every_months: monthsValue,
    };
    setSaving(true);
    setError("");
    try {
      await apiRequest<MaintenanceEntry>(entry ? `/api/garage/entries/${entry.id}` : `/api/garage/vehicles/${vehicle.id}/entries`, {
        method: entry ? "PATCH" : "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify(input),
      }, onUnauthorized);
      await onSaved();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Не удалось сохранить запись");
    } finally {
      setSaving(false);
    }
  }

  return (
    <form className="grid gap-4" onSubmit={submit}>
      <label className={fieldClass}><span>Что сделали</span><input className={inputClass} value={title} onChange={(event) => setTitle(event.target.value)} maxLength={200} placeholder="Замена моторного масла" required autoFocus /></label>
      <div className="grid gap-4 sm:grid-cols-2 md:grid-cols-3">
        <label className={fieldClass}><span>Дата</span><input className={inputClass} type="date" value={performedOn} onChange={(event) => setPerformedOn(event.target.value)} required /></label>
        <label className={fieldClass}><span>Пробег, км</span><input className={inputClass} type="number" value={odometer} onChange={(event) => setOdometer(event.target.value)} min={0} max={2000000} required /></label>
        <label className={fieldClass}><span>Стоимость, {appConfig.regional.currency}</span><input className={inputClass} type="number" value={cost} onChange={(event) => setCost(event.target.value)} min={0} step="0.01" placeholder="180.00" /></label>
      </div>
      <label className={fieldClass}><span>Заметка</span><textarea className={`${inputClass} min-h-28 resize-y`} value={notes} onChange={(event) => setNotes(event.target.value)} maxLength={10000} rows={4} placeholder="Масло, фильтры, запчасти, где делали и что учесть в следующий раз" /></label>
      <fieldset className="m-0 grid gap-4 rounded-2xl border border-line bg-canvas p-4">
        <legend className="px-2 text-sm font-extrabold">Следующее обслуживание</legend>
        <label className={fieldClass}><span>Напоминание</span><select className={inputClass} value={reminderSelection} onChange={(event) => selectReminder(event.target.value)}><option value="">Не нужно</option><option value="new">Создать новое</option>{reminders.map((reminder) => <option value={reminder.id} key={reminder.id}>Обновить: {reminder.title}</option>)}</select></label>
        {reminderSelection && (
          <div className="grid gap-4 sm:grid-cols-2">
            <label className={fieldClass}><span>Через, км</span><input className={inputClass} type="number" value={repeatKm} onChange={(event) => setRepeatKm(event.target.value)} min={1} max={2000000} placeholder="8000" /></label>
            <label className={fieldClass}><span>Или через, месяцев</span><input className={inputClass} type="number" value={repeatMonths} onChange={(event) => setRepeatMonths(event.target.value)} min={1} max={240} placeholder="12" /></label>
          </div>
        )}
        <p className="text-xs leading-5 text-muted">Можно заполнить одно или оба поля. Новая связанная запись перенесёт следующий срок.</p>
      </fieldset>
      {error && <p className={formErrorClass} role="alert">{error}</p>}
      <div className="flex flex-col-reverse gap-3 border-t border-line pt-4 sm:flex-row sm:justify-end"><button className={`${secondaryButtonClass} w-full sm:w-auto`} type="button" onClick={onCancel}>Отмена</button><button className={`${primaryButtonClass} w-full sm:w-auto`} type="submit" disabled={saving}>{saving ? "Сохраняем…" : "Сохранить запись"}</button></div>
    </form>
  );
}

function FuelForm({ vehicle, entry, onSaved, onCancel, onUnauthorized }: { vehicle: GarageVehicle; entry?: FuelEntry; onSaved: () => Promise<void>; onCancel: () => void; onUnauthorized: () => void }) {
  const [fueledOn, setFueledOn] = useState(entry?.fueled_on ?? new Date().toISOString().slice(0, 10));
  const [odometer, setOdometer] = useState(entry?.odometer_km.toString() ?? vehicle.current_odometer_km?.toString() ?? "");
  const [liters, setLiters] = useState(entry?.liters.toString() ?? "");
  const [cost, setCost] = useState(entry?.cost_minor === null || entry?.cost_minor === undefined ? "" : (entry.cost_minor / 100).toString());
  const [fullTank, setFullTank] = useState(entry?.full_tank ?? true);
  const [station, setStation] = useState(entry?.station ?? "");
  const [notes, setNotes] = useState(entry?.notes ?? "");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    const odometerValue = Number(odometer);
    const litersValue = Number(liters);
    const costValue = cost ? Number(cost) : null;
    if (!Number.isInteger(odometerValue) || odometerValue < 0 || !Number.isFinite(litersValue) || litersValue <= 0 || costValue !== null && (!Number.isFinite(costValue) || costValue < 0)) {
      setError("Проверьте пробег, литры и стоимость");
      return;
    }
    const input: FuelEntryInput = {
      fueled_on: fueledOn,
      odometer_km: odometerValue,
      liters: litersValue,
      cost_minor: costValue === null ? null : Math.round(costValue * 100),
      full_tank: fullTank,
      station: station.trim(),
      notes: notes.trim(),
    };
    setSaving(true);
    setError("");
    try {
      await apiRequest<FuelEntry>(entry ? `/api/garage/fuel-entries/${entry.id}` : `/api/garage/vehicles/${vehicle.id}/fuel-entries`, {
        method: entry ? "PATCH" : "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify(input),
      }, onUnauthorized);
      await onSaved();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Не удалось сохранить заправку");
    } finally {
      setSaving(false);
    }
  }

  return (
    <form className="grid gap-4" onSubmit={submit}>
      <div className="grid gap-4 sm:grid-cols-2 md:grid-cols-3">
        <label className={fieldClass}><span>Дата заправки</span><input className={inputClass} type="date" value={fueledOn} onChange={(event) => setFueledOn(event.target.value)} required /></label>
        <label className={fieldClass}><span>Пробег при заправке, км</span><input className={inputClass} type="number" value={odometer} onChange={(event) => setOdometer(event.target.value)} min={0} max={2000000} placeholder="248500" required autoFocus /></label>
        <label className={fieldClass}><span>Литры</span><input className={inputClass} type="number" value={liters} onChange={(event) => setLiters(event.target.value)} min={0.001} max={2000} step="0.001" placeholder="42.5" required /></label>
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        <label className={fieldClass}><span>Стоимость, {appConfig.regional.currency}</span><input className={inputClass} type="number" value={cost} onChange={(event) => setCost(event.target.value)} min={0} step="0.01" placeholder="105.00" /></label>
        <label className={fieldClass}><span>АЗС</span><input className={inputClass} value={station} onChange={(event) => setStation(event.target.value)} maxLength={200} placeholder="Название или адрес заправки" /></label>
      </div>
      <label className="flex min-h-11 w-fit cursor-pointer items-center gap-3 text-sm font-medium"><input className="size-5 shrink-0 accent-brand focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand" type="checkbox" checked={fullTank} onChange={(event) => setFullTank(event.target.checked)} /><span>Залит полный бак</span></label>
      <p className="-mt-2 text-xs leading-5 text-muted">Для расчёта расхода отметьте полный бак. После следующей полной заправки появятся л/100 км за пройденный участок.</p>
      <label className={fieldClass}><span>Заметка</span><textarea className={`${inputClass} min-h-24 resize-y`} value={notes} onChange={(event) => setNotes(event.target.value)} maxLength={10000} rows={3} placeholder="Марка топлива, особенности поездок, чек" /></label>
      {error && <p className={formErrorClass} role="alert">{error}</p>}
      <div className="flex flex-col-reverse gap-3 border-t border-line pt-4 sm:flex-row sm:justify-end"><button className={`${secondaryButtonClass} w-full sm:w-auto`} type="button" onClick={onCancel}>Отмена</button><button className={`${primaryButtonClass} w-full sm:w-auto`} type="submit" disabled={saving}>{saving ? "Сохраняем…" : "Сохранить заправку"}</button></div>
    </form>
  );
}

function ReminderForm({ vehicleId, reminder, onSaved, onCancel, onUnauthorized }: { vehicleId: string; reminder?: MaintenanceReminder; onSaved: () => Promise<void>; onCancel: () => void; onUnauthorized: () => void }) {
  const [title, setTitle] = useState(reminder?.title ?? "");
  const [dueDate, setDueDate] = useState(reminder?.next_due_date ?? "");
  const [dueOdometer, setDueOdometer] = useState(reminder?.next_due_odometer_km?.toString() ?? "");
  const [repeatKm, setRepeatKm] = useState(reminder?.repeat_every_km?.toString() ?? "");
  const [repeatMonths, setRepeatMonths] = useState(reminder?.repeat_every_months?.toString() ?? "");
  const [active, setActive] = useState(reminder?.is_active ?? true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    if (!dueDate && !dueOdometer) {
      setError("Укажите дату или пробег следующего обслуживания");
      return;
    }
    const input: MaintenanceReminderInput = {
      title: title.trim(),
      next_due_date: dueDate || null,
      next_due_odometer_km: dueOdometer ? Number(dueOdometer) : null,
      repeat_every_km: repeatKm ? Number(repeatKm) : null,
      repeat_every_months: repeatMonths ? Number(repeatMonths) : null,
      is_active: active,
    };
    setSaving(true);
    setError("");
    try {
      await apiRequest<MaintenanceReminder>(reminder ? `/api/garage/reminders/${reminder.id}` : `/api/garage/vehicles/${vehicleId}/reminders`, {
        method: reminder ? "PATCH" : "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify(input),
      }, onUnauthorized);
      await onSaved();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Не удалось сохранить напоминание");
    } finally {
      setSaving(false);
    }
  }

  return (
    <form className="grid gap-4" onSubmit={submit}>
      <label className={fieldClass}><span>О чём напомнить</span><input className={inputClass} value={title} onChange={(event) => setTitle(event.target.value)} maxLength={200} placeholder="Заменить моторное масло" required autoFocus /></label>
      <fieldset className="m-0 grid gap-4 rounded-2xl border border-line bg-canvas p-4">
        <legend className="px-2 text-sm font-extrabold">Когда</legend>
        <div className="grid gap-4 sm:grid-cols-2">
          <label className={fieldClass}><span>Дата</span><input className={inputClass} type="date" value={dueDate} onChange={(event) => setDueDate(event.target.value)} /></label>
          <label className={fieldClass}><span>На пробеге, км</span><input className={inputClass} type="number" value={dueOdometer} onChange={(event) => setDueOdometer(event.target.value)} min={0} max={2000000} placeholder="258500" /></label>
        </div>
        <p className="text-xs leading-5 text-muted">Заполните одно или оба поля. Запись о выполненном ТО не нужна.</p>
      </fieldset>
      <fieldset className="m-0 grid gap-4 rounded-2xl border border-line p-4">
        <legend className="px-2 text-sm font-extrabold">Повтор <span className="font-normal text-muted">(необязательно)</span></legend>
        <div className="grid gap-4 sm:grid-cols-2">
          <label className={fieldClass}><span>Каждые, км</span><input className={inputClass} type="number" value={repeatKm} onChange={(event) => setRepeatKm(event.target.value)} min={1} max={2000000} placeholder="8000" /></label>
          <label className={fieldClass}><span>Каждые, месяцев</span><input className={inputClass} type="number" value={repeatMonths} onChange={(event) => setRepeatMonths(event.target.value)} min={1} max={240} placeholder="12" /></label>
        </div>
        <p className="text-xs leading-5 text-muted">После добавления связанной записи о ТО следующий срок будет рассчитан от неё.</p>
      </fieldset>
      <label className="flex min-h-11 w-fit cursor-pointer items-center gap-3 text-sm font-medium"><input className="size-5 shrink-0 accent-brand focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand" type="checkbox" checked={active} onChange={(event) => setActive(event.target.checked)} /><span>Показывать среди активных напоминаний</span></label>
      {error && <p className={formErrorClass} role="alert">{error}</p>}
      <div className="flex flex-col-reverse gap-3 border-t border-line pt-4 sm:flex-row sm:justify-end"><button className={`${secondaryButtonClass} w-full sm:w-auto`} type="button" onClick={onCancel}>Отмена</button><button className={`${primaryButtonClass} w-full sm:w-auto`} type="submit" disabled={saving}>{saving ? "Сохраняем…" : reminder ? "Сохранить" : "Добавить напоминание"}</button></div>
    </form>
  );
}
