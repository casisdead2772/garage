"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";
import { appConfig } from "../../config/app";
import {
  formatOfferDuration,
  formatOfferPrice,
  minorToPriceInput,
  priceIncludesLabel,
  priceInputToMinor,
  workLevelLabel,
  type ServiceOffer,
  type ServiceOfferListResponse,
  type ServicePriceIncludes,
  type ServicePriceKind,
} from "../../lib/service-offers";
import type { CabinetSpecializationTag } from "../../lib/service-cabinet";
import UiIcon from "./ui-icon";

const fieldClass = "grid min-w-0 gap-2 text-sm font-semibold text-ink";
const inputClass = "min-h-12 w-full min-w-0 rounded-xl border border-line bg-white px-4 py-3 text-[15px] font-normal leading-6 text-ink outline-none transition placeholder:text-muted/70 hover:border-muted/50 focus:border-brand focus:ring-2 focus:ring-brand/15 disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted";
const primaryButtonClass = "inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-xl border border-brand bg-brand px-5 py-3 text-sm font-bold text-white transition hover:bg-brand-dark focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:border-line disabled:bg-line disabled:text-muted sm:w-auto";
const secondaryButtonClass = "inline-flex min-h-11 w-full items-center justify-center gap-2 rounded-xl border border-line bg-white px-4 py-2.5 text-sm font-bold text-ink transition hover:border-brand/30 hover:bg-brand-soft focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted sm:w-auto";
const errorClass = "rounded-xl border border-brand/15 bg-brand-soft px-4 py-3 text-sm leading-6 text-brand-dark";
const successClass = "rounded-xl border border-success/20 bg-success-soft px-4 py-3 text-sm leading-6 text-success";
const noteClass = "text-sm leading-6 text-muted";

class OfferRequestError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
    this.name = "OfferRequestError";
  }
}

async function offerRequest<T>(path: string, init: RequestInit | undefined, onUnauthorized: () => void): Promise<T> {
  let response: Response;
  try {
    response = await fetch(path, init);
  } catch {
    throw new OfferRequestError("Не удалось связаться с сервером. Проверьте соединение и попробуйте ещё раз.", 0);
  }
  const body = await response.json().catch(() => null) as (T & { error?: { message?: string } }) | null;
  if (response.status === 401) onUnauthorized();
  if (!response.ok || body === null) {
    throw new OfferRequestError(body?.error?.message || "Не удалось выполнить запрос. Попробуйте ещё раз.", response.status);
  }
  return body;
}

type OfferDraft = {
  workId: string;
  name: string;
  description: string;
  duration: string;
  priceKind: ServicePriceKind;
  priceFrom: string;
  priceTo: string;
  priceIncludes: ServicePriceIncludes;
  priceConditions: string;
  isActive: boolean;
};

function emptyDraft(): OfferDraft {
  return {
    workId: "", name: "", description: "", duration: "60", priceKind: "unknown",
    priceFrom: "", priceTo: "", priceIncludes: "labor", priceConditions: "", isActive: true,
  };
}

function offerDraft(offer: ServiceOffer): OfferDraft {
  return {
    workId: offer.work?.id ?? "",
    name: offer.name,
    description: offer.description,
    duration: offer.duration_minutes.toString(),
    priceKind: offer.price_kind,
    priceFrom: minorToPriceInput(offer.price_minor),
    priceTo: minorToPriceInput(offer.price_to_minor),
    priceIncludes: offer.price_includes,
    priceConditions: offer.price_conditions,
    isActive: offer.is_active,
  };
}

export default function ServiceOffersPanel({
  pointId,
  canEdit,
  works,
  worksLoading,
  worksError,
  onReloadWorks,
  onUnauthorized,
}: {
  pointId: string;
  canEdit: boolean;
  works: CabinetSpecializationTag[];
  worksLoading: boolean;
  worksError: string;
  onReloadWorks: () => void;
  onUnauthorized: () => void;
}) {
  const [items, setItems] = useState<ServiceOffer[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [reloadIndex, setReloadIndex] = useState(0);
  const [draft, setDraft] = useState<OfferDraft>(emptyDraft);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [formOpen, setFormOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [notice, setNotice] = useState("");
  const activeWorks = works.filter((work) => work.is_active && work.kind === "specialization");

  const requestOffers = useCallback(async () => {
    const data = await offerRequest<ServiceOfferListResponse>(
      `/api/service/points/${encodeURIComponent(pointId)}/services`,
      undefined,
      onUnauthorized,
    );
    return data.items;
  }, [onUnauthorized, pointId]);

  const loadOffers = useCallback(async () => {
    const nextItems = await requestOffers();
    setItems(nextItems);
    setLoadError("");
    return nextItems;
  }, [requestOffers]);

  useEffect(() => {
    let cancelled = false;
    requestOffers()
      .then((nextItems) => {
        if (cancelled) return;
        setItems(nextItems);
        setLoadError("");
      })
      .catch((reason: unknown) => {
        if (!cancelled) setLoadError(reason instanceof Error ? reason.message : "Не удалось загрузить услуги");
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => { cancelled = true; };
  }, [reloadIndex, requestOffers]);

  function update<K extends keyof OfferDraft>(field: K, value: OfferDraft[K]) {
    setDraft((current) => ({ ...current, [field]: value }));
    setFormError("");
  }

  function changeWork(workId: string) {
    setDraft((current) => {
      const work = activeWorks.find((item) => item.id === workId);
      return {
        ...current,
        workId,
        name: current.name.trim() ? current.name : work?.name_ru ?? current.name,
      };
    });
    setFormError("");
  }

  function changePriceKind(priceKind: ServicePriceKind) {
    setDraft((current) => ({
      ...current,
      priceKind,
      priceFrom: priceKind === "unknown" ? "" : current.priceFrom,
      priceTo: priceKind === "range" ? current.priceTo : "",
    }));
    setFormError("");
  }

  function openCreate() {
    setEditingId(null);
    setDraft(emptyDraft());
    setFormOpen(true);
    setFormError("");
    setNotice("");
  }

  function openEdit(offer: ServiceOffer) {
    setEditingId(offer.id);
    setDraft(offerDraft(offer));
    setFormOpen(true);
    setFormError("");
    setNotice("");
  }

  async function reload() {
    setLoading(true);
    setReloadIndex((value) => value + 1);
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!draft.workId) {
      setFormError("Выберите базовую или профильную работу перед сохранением услуги.");
      return;
    }
    const duration = Number(draft.duration);
    if (!Number.isInteger(duration) || duration < 1 || duration > 10080) {
      setFormError("Укажите длительность от 1 до 10080 минут.");
      return;
    }
    const priceFrom = priceInputToMinor(draft.priceFrom);
    const priceTo = priceInputToMinor(draft.priceTo);
    if (priceFrom === undefined || priceTo === undefined) {
      setFormError("Цена должна быть неотрицательным числом с не более чем двумя знаками после запятой.");
      return;
    }
    if (draft.priceKind === "unknown" && (priceFrom !== null || priceTo !== null)) {
      setFormError("Для варианта «Стоимость уточняется» оставьте поля цены пустыми.");
      return;
    }
    if ((draft.priceKind === "exact" || draft.priceKind === "from") && (priceFrom === null || priceTo !== null)) {
      setFormError("Укажите одну сумму без верхней границы.");
      return;
    }
    if (draft.priceKind === "range" && (priceFrom === null || priceTo === null || priceTo < priceFrom)) {
      setFormError("Для диапазона укажите обе суммы; верхняя граница не должна быть меньше нижней.");
      return;
    }

    const current = items.find((item) => item.id === editingId);
    const payload = {
      work_id: draft.workId,
      name: draft.name.trim(),
      description: draft.description.trim(),
      duration_minutes: duration,
      price_kind: draft.priceKind,
      price_minor: draft.priceKind === "unknown" ? null : priceFrom,
      price_to_minor: draft.priceKind === "range" ? priceTo : null,
      currency: appConfig.regional.currency,
      price_includes: draft.priceIncludes,
      price_conditions: draft.priceConditions.trim(),
      is_active: draft.isActive,
      ...(current ? { updated_at: current.updated_at } : {}),
    };
    setSaving(true);
    setFormError("");
    setNotice("");
    try {
      const saved = await offerRequest<ServiceOffer>(
        current
          ? `/api/service/points/${encodeURIComponent(pointId)}/services/${encodeURIComponent(current.id)}`
          : `/api/service/points/${encodeURIComponent(pointId)}/services`,
        {
          method: current ? "PUT" : "POST",
          headers: { "content-type": "application/json" },
          body: JSON.stringify(payload),
        },
        onUnauthorized,
      );
      setItems((existing) => current
        ? existing.map((item) => item.id === saved.id ? saved : item)
        : [...existing, saved].sort((left, right) => left.name.localeCompare(right.name, appConfig.regional.locale)));
      setFormOpen(false);
      setEditingId(null);
      setNotice(current ? "Услуга и цена обновлены." : "Услуга добавлена в карточку.");
    } catch (reason) {
      if (reason instanceof OfferRequestError && reason.status === 409) {
        try {
          await loadOffers();
          setFormOpen(false);
          setFormError("Данные услуги изменились в другом окне. Список обновлён — проверьте его перед повторным редактированием.");
        } catch {
          setFormError("Данные услуги изменились. Обновите страницу перед повторным редактированием.");
        }
      } else {
        setFormError(reason instanceof Error ? reason.message : "Не удалось сохранить услугу");
      }
    } finally {
      setSaving(false);
    }
  }

  return (
    <section className="border-t border-line bg-white p-4 sm:p-6 lg:p-8" aria-labelledby={`offers-${pointId}`}>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Предложения для клиентов</p>
          <h3 className="mt-2 text-xl font-bold tracking-[-0.025em] text-ink" id={`offers-${pointId}`}>Услуги и ориентировочные цены</h3>
          <p className={`${noteClass} mt-2 max-w-3xl`}>Активные услуги видны в публичной карточке и доступны при онлайн-записи. Цена остаётся ориентиром до осмотра или диагностики.</p>
        </div>
        {canEdit && !formOpen && (
          <button className={primaryButtonClass} type="button" onClick={openCreate}>
            <UiIcon name="plus" size={17} /> Добавить услугу
          </button>
        )}
      </div>

      {notice && <p className={`${successClass} mt-5`} role="status">{notice}</p>}
      {loadError && (
        <div className={`${errorClass} mt-5`} role="alert">
          <p>{loadError}</p>
          <button className="mt-2 min-h-10 font-bold underline underline-offset-4" type="button" onClick={() => void reload()}>Повторить</button>
        </div>
      )}
      {loading && <p className={`${noteClass} mt-5`} role="status">Загружаем услуги и цены…</p>}
      {!loading && !loadError && items.length === 0 && <p className="mt-5 rounded-xl border border-dashed border-line bg-canvas p-4 text-sm leading-6 text-muted">Услуги пока не добавлены.</p>}

      {items.length > 0 && (
        <ul className="mt-5 grid list-none gap-3">
          {items.map((offer) => (
            <li className="rounded-2xl border border-line bg-canvas/50 p-4" key={offer.id}>
              <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-2">
                    <h4 className="break-words text-base font-bold text-ink">{offer.name}</h4>
                    {!offer.is_active && <span className="rounded-full bg-line px-2.5 py-1 text-xs font-bold text-muted">Скрыта</span>}
                  </div>
                  {offer.work ? (
                    <p className="mt-1 text-xs font-semibold text-brand-dark">{workLevelLabel(offer.work.level)}: {offer.work.name_ru}</p>
                  ) : (
                    <p className="mt-1 text-xs font-semibold text-amber-800">Работа не указана — выберите её перед сохранением</p>
                  )}
                  <p className={`${noteClass} mt-1`}>{formatOfferDuration(offer.duration_minutes)} · {priceIncludesLabel(offer.price_includes)}</p>
                </div>
                <p className="shrink-0 text-base font-bold text-brand-dark">{formatOfferPrice(offer)}</p>
              </div>
              {offer.description && <p className={`${noteClass} mt-3 whitespace-pre-wrap`}>{offer.description}</p>}
              {offer.price_conditions && <p className={`${noteClass} mt-2`}><strong className="font-semibold text-ink">Условия:</strong> {offer.price_conditions}</p>}
              {canEdit && <button className={`${secondaryButtonClass} mt-4`} type="button" onClick={() => openEdit(offer)}><UiIcon name="edit" size={16} /> Редактировать</button>}
            </li>
          ))}
        </ul>
      )}

      {canEdit && formOpen && (
        <form className="mt-6 grid gap-5 rounded-2xl border border-line bg-canvas p-4 sm:p-6" onSubmit={submit}>
          <h4 className="text-lg font-bold text-ink">{editingId ? "Редактирование услуги" : "Новая услуга"}</h4>
          {editingId && !items.find((item) => item.id === editingId)?.work && (
            <p className={noteClass}>Это старое предложение без связи со справочником. Выберите работу: сохранение без неё недоступно.</p>
          )}
          <label className={fieldClass}>
            <span>Работа из справочника</span>
            <select
              className={inputClass}
              value={draft.workId}
              onChange={(event) => changeWork(event.target.value)}
              required
              disabled={saving || worksLoading || Boolean(worksError)}
            >
              <option value="">Выберите работу</option>
              {(["basic", "specialized"] as const).map((level) => (
                <optgroup label={level === "basic" ? "Базовые работы" : "Профильные работы"} key={level}>
                  {activeWorks.filter((work) => work.level === level).map((work) => (
                    <option value={work.id} key={work.id}>{work.name_ru}</option>
                  ))}
                </optgroup>
              ))}
            </select>
          </label>
          {worksLoading && <p className={noteClass} role="status">Загружаем справочник работ…</p>}
          {worksError && (
            <div className={errorClass} role="alert">
              <p>{worksError}</p>
              <button className="mt-2 min-h-10 font-bold underline underline-offset-4" type="button" onClick={onReloadWorks}>Повторить</button>
            </div>
          )}
          {!worksLoading && !worksError && activeWorks.length === 0 && (
            <p className={noteClass}>Активных работ в справочнике пока нет. Сохранение услуги недоступно.</p>
          )}
          <div className="grid gap-4 sm:grid-cols-2">
            <label className={fieldClass}>
              <span>Название</span>
              <input className={inputClass} value={draft.name} onChange={(event) => update("name", event.target.value)} maxLength={120} required disabled={saving} placeholder="Например, замена тормозных колодок" />
            </label>
            <label className={fieldClass}>
              <span>Длительность, минут</span>
              <input className={inputClass} type="number" min={1} max={10080} step={1} value={draft.duration} onChange={(event) => update("duration", event.target.value)} required disabled={saving} />
            </label>
          </div>
          <label className={fieldClass}>
            <span>Описание</span>
            <textarea className={`${inputClass} min-h-24 resize-y`} value={draft.description} onChange={(event) => update("description", event.target.value)} maxLength={2000} rows={3} disabled={saving} placeholder="Что входит в услугу и для каких автомобилей она подходит" />
          </label>
          <div className="grid gap-4 sm:grid-cols-2">
            <label className={fieldClass}>
              <span>Формат цены</span>
              <select className={inputClass} value={draft.priceKind} onChange={(event) => changePriceKind(event.target.value as ServicePriceKind)} disabled={saving}>
                <option value="unknown">Стоимость уточняется</option>
                <option value="exact">Точная цена</option>
                <option value="from">Цена «от»</option>
                <option value="range">Диапазон</option>
              </select>
            </label>
            <label className={fieldClass}>
              <span>Что входит</span>
              <select className={inputClass} value={draft.priceIncludes} onChange={(event) => update("priceIncludes", event.target.value as ServicePriceIncludes)} disabled={saving}>
                <option value="labor">Только работа</option>
                <option value="labor_and_parts">Работа и запчасти</option>
              </select>
            </label>
          </div>
          {draft.priceKind !== "unknown" && (
            <div className="grid gap-4 sm:grid-cols-2">
              <label className={fieldClass}>
                <span>{draft.priceKind === "range" ? `Цена от, ${appConfig.regional.currency}` : `Цена, ${appConfig.regional.currency}`}</span>
                <input className={inputClass} type="text" inputMode="decimal" value={draft.priceFrom} onChange={(event) => update("priceFrom", event.target.value)} required disabled={saving} placeholder="120 или 120,50" />
              </label>
              {draft.priceKind === "range" && (
                <label className={fieldClass}>
                  <span>Цена до, {appConfig.regional.currency}</span>
                  <input className={inputClass} type="text" inputMode="decimal" value={draft.priceTo} onChange={(event) => update("priceTo", event.target.value)} required disabled={saving} placeholder="180" />
                </label>
              )}
            </div>
          )}
          <label className={fieldClass}>
            <span>Условия цены</span>
            <textarea className={`${inputClass} min-h-20 resize-y`} value={draft.priceConditions} onChange={(event) => update("priceConditions", event.target.value)} maxLength={500} rows={2} disabled={saving} placeholder="Например, зависит от состояния крепежа и сложности доступа" />
          </label>
          <label className="flex min-h-11 items-center gap-3 text-sm font-semibold text-ink">
            <input className="size-5 accent-brand" type="checkbox" checked={draft.isActive} onChange={(event) => update("isActive", event.target.checked)} disabled={saving} />
            Показывать услугу клиентам и при записи
          </label>
          {formError && <p className={errorClass} role="alert">{formError}</p>}
          <div className="flex flex-col gap-3 sm:flex-row">
            <button className={primaryButtonClass} type="submit" disabled={saving || worksLoading || Boolean(worksError) || activeWorks.length === 0}>{saving ? "Сохраняем…" : "Сохранить услугу"}</button>
            <button className={secondaryButtonClass} type="button" disabled={saving} onClick={() => { setFormOpen(false); setEditingId(null); setFormError(""); }}>Отмена</button>
          </div>
        </form>
      )}
    </section>
  );
}
