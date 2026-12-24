"use client";

import Link from "next/link";
import { appConfig } from "../../config/app";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { CATEGORY_LABELS, safeExternalUrl } from "../../lib/auto-service-points";
import { servicePointImageUrl } from "../../lib/service-point-image";
import {
  MEMBERSHIP_ROLE_LABELS,
  TAG_STATUS_LABELS,
  serviceDisplayName,
  type CabinetSpecializationTag,
  type CabinetSpecializationTagListResponse,
  type ServicePointListResponse,
  type ServicePointTag,
  type ServicePointTagListResponse,
  type ServiceProfilePoint,
} from "../../lib/service-cabinet";
import VerificationBadge from "./verification-badge";
import OpeningHours from "./opening-hours";
import OpeningHoursEditor, { openingHoursEditorValue, openingHoursPatch } from "./opening-hours-editor";
import ServiceOffersPanel from "./service-offers-panel";
import UiIcon from "./ui-icon";

const primaryButtonClass = "inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-xl border border-brand bg-brand px-5 py-3 text-center text-sm font-bold text-white transition hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:border-line disabled:bg-line disabled:text-muted sm:w-auto";
const secondaryButtonClass = "inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-xl border border-line bg-white px-5 py-3 text-center text-sm font-bold text-ink transition hover:border-brand/30 hover:bg-brand-soft hover:text-brand-dark focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:border-line disabled:bg-line disabled:text-muted sm:w-auto";
const textButtonClass = "inline-flex min-h-11 w-fit items-center justify-center gap-2 rounded-lg px-2 py-2 text-sm font-bold text-brand underline-offset-4 transition hover:bg-brand-soft hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:border-transparent disabled:bg-transparent disabled:text-muted";
const fieldClass = "grid min-w-0 gap-2 text-sm font-semibold text-ink";
const inputClass = "min-h-12 w-full min-w-0 rounded-xl border border-line bg-white px-4 py-3 text-[15px] font-normal leading-6 text-ink outline-none transition placeholder:text-muted/70 hover:border-muted/50 focus:border-brand focus:ring-2 focus:ring-brand/15 disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted";
const noteClass = "text-sm leading-6 text-muted";
const eyebrowClass = "text-xs font-bold uppercase tracking-[0.12em] text-brand";
const errorClass = "rounded-xl border border-brand/15 bg-brand-soft px-4 py-3 text-sm leading-6 text-brand-dark";
const successClass = "rounded-xl border border-success/20 bg-success-soft px-4 py-3 text-sm leading-6 text-success";
const inlineStateClass = "rounded-xl border border-line bg-canvas px-4 py-4 text-sm leading-6 text-muted";
const tagAccentClasses: Record<ServicePointTag["status"], string> = {
  verified: "border-l-success",
  pending: "border-l-amber-500",
  rejected: "border-l-brand",
};
const tagStatusClasses: Record<ServicePointTag["status"], string> = {
  verified: "bg-success-soft text-success",
  pending: "bg-amber-50 text-amber-800",
  rejected: "bg-brand-soft text-brand-dark",
};

class ApiRequestError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
    this.name = "ApiRequestError";
  }
}

type UnauthorizedHandler = () => void;

type ApiSuccess<T> = {
  data: T;
  status: number;
};

async function apiRequest<T>(
  path: string,
  init: RequestInit | undefined,
  onUnauthorized: UnauthorizedHandler,
): Promise<ApiSuccess<T>> {
  let response: Response;
  try {
    response = await fetch(path, init);
  } catch {
    throw new ApiRequestError("Не удалось связаться с сервером. Проверьте соединение и попробуйте ещё раз.", 0);
  }

  const body = await response.json().catch(() => null) as (T & { error?: { message?: string } }) | null;
  if (response.status === 401) {
    onUnauthorized();
    throw new ApiRequestError("Сессия закончилась. Войдите в аккаунт ещё раз.", 401);
  }
  if (!response.ok || body === null) {
    const fallback = response.status === 403
      ? "У вас нет прав для этого действия. Обратитесь к владельцу сервиса."
      : response.status === 409
        ? "Данные уже изменились. Обновите их перед повторной отправкой."
        : "Не удалось выполнить запрос. Попробуйте ещё раз.";
    throw new ApiRequestError(body?.error?.message || fallback, response.status);
  }
  return { data: body, status: response.status };
}

function errorText(reason: unknown): string {
  return reason instanceof Error ? reason.message : "Не удалось выполнить запрос. Попробуйте ещё раз.";
}

const ALLOWED_PHOTO_TYPES = new Set(["image/jpeg", "image/png", "image/webp"]);
const MAX_PHOTO_SIZE = 5 * 1024 * 1024;

type ProfileDraft = {
  phone: string;
  website: string;
  description: string;
};

function profileDraft(point: ServiceProfilePoint): ProfileDraft {
  return {
    phone: point.phone ?? "",
    website: point.website ?? "",
    description: point.description ?? "",
  };
}

function ProfileForm({
  point,
  onSaved,
  onConflict,
  onUnauthorized,
}: {
  point: ServiceProfilePoint;
  onSaved: (point: ServiceProfilePoint) => void;
  onConflict: () => Promise<ServiceProfilePoint | null>;
  onUnauthorized: UnauthorizedHandler;
}) {
  const [draft, setDraft] = useState<ProfileDraft>(() => profileDraft(point));
  const [hours, setHours] = useState(() => openingHoursEditorValue(point));
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [photoUploading, setPhotoUploading] = useState(false);
  const [photoError, setPhotoError] = useState("");
  const [photoNotice, setPhotoNotice] = useState("");
  const photoInputRef = useRef<HTMLInputElement>(null);
  const imageUrl = servicePointImageUrl(point.image_url);

  function update(field: keyof ProfileDraft, value: string) {
    setDraft((current) => ({ ...current, [field]: value }));
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (photoUploading) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      const { data } = await apiRequest<ServiceProfilePoint>(`/api/service/points/${encodeURIComponent(point.id)}`, {
        method: "PATCH",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({
          updated_at: point.updated_at,
          phone: draft.phone.trim(),
          website: draft.website.trim(),
          ...openingHoursPatch(hours),
          description: draft.description.trim(),
        }),
      }, onUnauthorized);
      setDraft(profileDraft(data));
      setHours(openingHoursEditorValue(data));
      onSaved(data);
      setNotice("Изменения сохранены. В форме показаны актуальные данные карточки.");
    } catch (reason) {
      if (reason instanceof ApiRequestError && reason.status === 409) {
        const actual = await onConflict();
        if (actual) {
          setDraft(profileDraft(actual));
          setHours(openingHoursEditorValue(actual));
        }
        setError(actual
          ? "Карточка изменилась в другом окне. Актуальные данные загружены — проверьте их перед повторным сохранением."
          : "Карточка изменилась в другом окне. Не удалось загрузить актуальные данные, повторите попытку позже.");
      } else {
        setError(errorText(reason));
      }
    } finally {
      setSaving(false);
    }
  }

  async function uploadPhoto() {
    const file = photoInputRef.current?.files?.[0];
    setPhotoError("");
    setPhotoNotice("");
    if (!file) {
      setPhotoError("Выберите фото для загрузки.");
      return;
    }
    if (!ALLOWED_PHOTO_TYPES.has(file.type)) {
      setPhotoError("Поддерживаются только изображения JPEG, PNG и WebP.");
      return;
    }
    if (file.size > MAX_PHOTO_SIZE) {
      setPhotoError("Размер фото не должен превышать 5 МиБ.");
      return;
    }

    const body = new FormData();
    body.append("updated_at", point.updated_at);
    body.append("photo", file);
    setPhotoUploading(true);
    try {
      const { data } = await apiRequest<ServiceProfilePoint>(`/api/service/points/${encodeURIComponent(point.id)}/photo`, {
        method: "POST",
        body,
      }, onUnauthorized);
      onSaved(data);
      setPhotoNotice("Главное фото обновлено.");
      if (photoInputRef.current) photoInputRef.current.value = "";
    } catch (reason) {
      if (reason instanceof ApiRequestError && reason.status === 409) {
        const actual = await onConflict();
        if (actual) {
          setDraft(profileDraft(actual));
          setHours(openingHoursEditorValue(actual));
        }
        setPhotoError(actual
          ? "Карточка изменилась в другом окне. Актуальные данные загружены — повторите загрузку фото."
          : "Карточка изменилась в другом окне. Обновите кабинет и повторите загрузку фото.");
      } else {
        setPhotoError(errorText(reason));
      }
    } finally {
      setPhotoUploading(false);
    }
  }

  return (
    <form className="mt-6 grid gap-5" onSubmit={submit}>
      <section className="grid gap-5 rounded-2xl border border-line bg-canvas/60 p-4 sm:grid-cols-[180px_minmax(0,1fr)] sm:p-5" aria-labelledby={`photo-${point.id}`}>
        <div className="flex min-h-44 items-center justify-center overflow-hidden rounded-xl border border-line bg-white text-center sm:min-h-52">
          {imageUrl ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img className="h-44 w-full object-cover sm:h-52" src={imageUrl} alt={`Фото ${serviceDisplayName(point)}`} />
          ) : (
            <div className="grid justify-items-center gap-3 p-5 text-sm leading-6 text-muted">
              <span className="inline-flex size-11 items-center justify-center rounded-xl bg-brand-soft text-brand">
                <UiIcon name="car" size={22} />
              </span>
              <p>Главное фото ещё не добавлено.</p>
            </div>
          )}
        </div>
        <div className="grid min-w-0 content-start gap-3">
          <h4 className="text-base font-bold text-ink" id={`photo-${point.id}`}>Главное фото</h4>
          <label className={fieldClass}>
            <span>Заменить фото</span>
            <input
              className={`${inputClass} file:mr-4 file:rounded-lg file:border-0 file:bg-brand-soft file:px-3 file:py-2 file:text-sm file:font-semibold file:text-brand-dark hover:file:bg-brand-soft/70`}
              ref={photoInputRef}
              type="file"
              accept="image/jpeg,image/png,image/webp,.jpg,.jpeg,.png,.webp"
              disabled={saving || photoUploading}
              onChange={() => { setPhotoError(""); setPhotoNotice(""); }}
            />
          </label>
          <p className={noteClass}>JPEG, PNG или WebP, не более 5 МиБ.</p>
          {photoError && <p className={errorClass} role="alert">{photoError}</p>}
          {photoNotice && <p className={successClass} role="status">{photoNotice}</p>}
          <button className={secondaryButtonClass} type="button" onClick={uploadPhoto} disabled={saving || photoUploading}>
            <UiIcon name="edit" size={17} />
            {photoUploading ? "Загружаем…" : "Загрузить фото"}
          </button>
        </div>
      </section>
      <div className="grid gap-4 sm:grid-cols-2">
        <label className={fieldClass}>
          <span>Телефон</span>
          <input
            className={inputClass}
            type="tel"
            value={draft.phone}
            onChange={(event) => update("phone", event.target.value)}
            placeholder={appConfig.regional.phoneExample}
            autoComplete="tel"
            disabled={saving}
          />
        </label>
        <label className={fieldClass}>
          <span>Сайт</span>
          <input
            className={inputClass}
            type="url"
            value={draft.website}
            onChange={(event) => update("website", event.target.value)}
            placeholder={`https://${appConfig.domain}`}
            maxLength={2048}
            autoComplete="url"
            disabled={saving}
          />
        </label>
      </div>
      <OpeningHoursEditor value={hours} onChange={setHours} disabled={saving} />
      <label className={fieldClass}>
        <span>Описание</span>
        <textarea
          className={`${inputClass} min-h-32 resize-y`}
          value={draft.description}
          onChange={(event) => update("description", event.target.value)}
          placeholder="Расскажите, какие работы выполняет сервис"
          maxLength={5000}
          rows={5}
          disabled={saving}
        />
      </label>
      <p className={noteClass}>Оставьте поле пустым, чтобы удалить опубликованное значение.</p>
      {error && <p className={errorClass} role="alert">{error}</p>}
      {notice && <p className={successClass} role="status">{notice}</p>}
      <button className={primaryButtonClass} type="submit" disabled={saving || photoUploading}>
        <UiIcon name="edit" size={17} />
        {saving ? "Сохраняем…" : "Сохранить изменения"}
      </button>
    </form>
  );
}

function SpecializationPanel({
  pointId,
  canEdit,
  availableTags,
  availableTagsLoading,
  availableTagsError,
  onReloadAvailableTags,
  onUnauthorized,
}: {
  pointId: string;
  canEdit: boolean;
  availableTags: CabinetSpecializationTag[];
  availableTagsLoading: boolean;
  availableTagsError: string;
  onReloadAvailableTags: () => void;
  onUnauthorized: UnauthorizedHandler;
}) {
  const [items, setItems] = useState<ServicePointTag[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [reloadIndex, setReloadIndex] = useState(0);
  const [tagId, setTagId] = useState("");
  const [url, setUrl] = useState("");
  const [comment, setComment] = useState("");
  const [saving, setSaving] = useState(false);
  const [submitError, setSubmitError] = useState("");
  const [notice, setNotice] = useState("");

  const requestTags = useCallback(async (): Promise<ServicePointTag[]> => {
    const { data } = await apiRequest<ServicePointTagListResponse>(
      `/api/service/points/${encodeURIComponent(pointId)}/tags`,
      undefined,
      onUnauthorized,
    );
    return data.items;
  }, [onUnauthorized, pointId]);

  const loadTags = useCallback(async (): Promise<ServicePointTag[] | null> => {
    setLoading(true);
    try {
      const nextItems = await requestTags();
      setItems(nextItems);
      setLoadError("");
      return nextItems;
    } catch (reason) {
      setLoadError(errorText(reason));
      return null;
    } finally {
      setLoading(false);
    }
  }, [requestTags]);

  useEffect(() => {
    let cancelled = false;
    requestTags()
      .then((nextItems) => {
        if (cancelled) return;
        setItems(nextItems);
        setLoadError("");
      })
      .catch((reason: unknown) => {
        if (!cancelled) setLoadError(errorText(reason));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => { cancelled = true; };
  }, [reloadIndex, requestTags]);

  function retryTags() {
    setLoading(true);
    setReloadIndex((value) => value + 1);
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setSubmitError("");
    setNotice("");
    try {
      const { data, status } = await apiRequest<ServicePointTag>(
        `/api/service/points/${encodeURIComponent(pointId)}/tags`,
        {
          method: "POST",
          headers: { "content-type": "application/json" },
          body: JSON.stringify({ tag_id: tagId, evidence: { url: url.trim(), comment: comment.trim() } }),
        },
        onUnauthorized,
      );
      setItems((current) => [...current.filter((item) => item.tag.id !== data.tag.id), data]);
      setTagId("");
      setUrl("");
      setComment("");
      setNotice(status === 200 && data.status === "pending"
        ? "Эта заявка уже находится на проверке. Показана существующая заявка, дубль не создан."
        : "Специализация или марка отправлена на проверку. Статус появится в списке ниже.");
    } catch (reason) {
      if (reason instanceof ApiRequestError && reason.status === 409) {
        setTagId("");
        const actual = await loadTags();
        setSubmitError(actual
          ? "Статус специализации уже изменился. Список обновлён — проверьте его перед новой заявкой."
          : "Статус специализации уже изменился, но список обновить не удалось. Повторите загрузку позже.");
      } else {
        setSubmitError(errorText(reason));
      }
    } finally {
      setSaving(false);
    }
  }

  return (
    <section className="min-w-0 rounded-2xl border border-line bg-white p-4 sm:p-5" aria-labelledby={`tags-${pointId}`}>
      <div className="flex flex-col gap-3 min-[420px]:flex-row min-[420px]:items-start min-[420px]:justify-between">
        <div>
          <p className={eyebrowClass}>Экспертиза сервиса</p>
          <h3 className="mt-2 text-xl font-bold tracking-[-0.025em] text-ink" id={`tags-${pointId}`}>Специализации и марки</h3>
        </div>
        <button
          className={textButtonClass}
          type="button"
          onClick={retryTags}
          disabled={loading}
        >
          <UiIcon name="history" size={16} />
          Обновить статусы
        </button>
      </div>

      {loading && items.length === 0 && (
        <div className={`${inlineStateClass} mt-5 flex items-center gap-3`} role="status">
          <span className="size-2 animate-pulse rounded-full bg-brand" aria-hidden="true" />
          Загружаем специализации и марки…
        </div>
      )}
      {loadError && (
        <div className={`${errorClass} mt-5`} role="alert">
          <p>{loadError}</p>
          <button className={`${textButtonClass} mt-1`} type="button" onClick={retryTags}>Повторить</button>
        </div>
      )}
      {!loading && !loadError && items.length === 0 && (
        <p className={`${inlineStateClass} mt-5`}>Специализации и марки ещё не добавлены. Отправьте первую заявку с подтверждением.</p>
      )}
      {items.length > 0 && (
        <ul className="mt-5 grid list-none gap-3">
          {items.map((item) => {
            const evidenceUrl = safeExternalUrl(item.evidence.url ?? "");
            return (
              <li className={`min-w-0 rounded-xl border border-line border-l-4 bg-white p-4 ${tagAccentClasses[item.status]}`} key={item.tag.id}>
                <div className="flex flex-col gap-3 min-[420px]:flex-row min-[420px]:items-start min-[420px]:justify-between">
                  <strong className="text-sm leading-6 text-ink">{item.tag.name_ru}</strong>
                  <span className={`inline-flex w-fit shrink-0 items-center rounded-full px-2.5 py-1 text-xs font-bold ${tagStatusClasses[item.status]}`}>{TAG_STATUS_LABELS[item.status]}</span>
                </div>
                {(evidenceUrl || item.evidence.comment) && (
                  <div className="mt-3 break-words text-sm leading-6 text-muted">
                    {evidenceUrl && <a className="mb-1 inline-block font-semibold text-brand underline-offset-4 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand" href={evidenceUrl} target="_blank" rel="noreferrer">Открыть доказательство</a>}
                    {item.evidence.comment && <p className="whitespace-pre-wrap">{item.evidence.comment}</p>}
                  </div>
                )}
                {item.status === "rejected" && item.rejection_reason && (
                  <p className="mt-3 break-words rounded-lg bg-brand-soft p-3 text-sm leading-6 text-brand-dark"><strong>Причина отклонения:</strong> {item.rejection_reason}</p>
                )}
                {item.status === "pending" && <p className={`${noteClass} mt-2`}>Заявка ожидает решения администратора.</p>}
              </li>
            );
          })}
        </ul>
      )}

      {canEdit ? (
        <form className="mt-6 grid gap-4 rounded-2xl bg-canvas p-4 sm:p-5" onSubmit={submit}>
          <div className="flex items-center gap-3">
            <span className="inline-flex size-9 items-center justify-center rounded-xl bg-brand-soft text-brand">
              <UiIcon name="plus" size={18} />
            </span>
            <h4 className="text-base font-bold text-ink">Запросить специализацию или марку</h4>
          </div>
          <label className={fieldClass}>
            <span>Специализация или марка</span>
            <select className={inputClass} value={tagId} onChange={(event) => setTagId(event.target.value)} required disabled={saving || availableTagsLoading || Boolean(availableTagsError)}>
              <option value="">Выберите специализацию или марку</option>
              {(["specialization", "vehicle_make"] as const).map((kind) => (
                <optgroup label={kind === "specialization" ? "Виды работ" : "Марки автомобилей"} key={kind}>
                  {availableTags.filter((tag) => tag.is_active && tag.kind === kind).map((tag) => {
                    const status = items.find((item) => item.tag.id === tag.id)?.status;
                    return (
                      <option value={tag.id} key={tag.id} disabled={status === "verified"}>
                        {tag.name_ru}{status ? ` — ${TAG_STATUS_LABELS[status].replace(/^[^ ]+ /, "")}` : ""}
                      </option>
                    );
                  })}
                </optgroup>
              ))}
            </select>
          </label>
          {availableTagsLoading && <p className={noteClass} role="status">Загружаем доступные специализации и марки…</p>}
          {availableTagsError && (
            <div className={errorClass} role="alert">
              <p>{availableTagsError}</p>
              <button className={`${textButtonClass} mt-1`} type="button" onClick={onReloadAvailableTags}>Повторить</button>
            </div>
          )}
          {!availableTagsLoading && !availableTagsError && availableTags.length === 0 && (
            <p className={noteClass}>Сейчас нет активных специализаций и марок для заявки.</p>
          )}
          <label className={fieldClass}>
            <span>URL доказательства</span>
            <input
              className={inputClass}
              type="url"
              value={url}
              onChange={(event) => setUrl(event.target.value)}
              placeholder={`https://${appConfig.domain}/certificate`}
              maxLength={2048}
              required
              disabled={saving}
            />
          </label>
          <label className={fieldClass}>
            <span>Комментарий</span>
            <textarea
              className={`${inputClass} min-h-28 resize-y`}
              value={comment}
              onChange={(event) => setComment(event.target.value)}
              placeholder="Кратко опишите, что подтверждает документ"
              minLength={3}
              maxLength={2000}
              rows={4}
              required
              disabled={saving}
            />
          </label>
          {submitError && <p className={errorClass} role="alert">{submitError}</p>}
          {notice && <p className={successClass} role="status">{notice}</p>}
          <button className={secondaryButtonClass} type="submit" disabled={saving || availableTagsLoading || Boolean(availableTagsError) || availableTags.length === 0}>
            <UiIcon name="plus" size={17} />
            {saving ? "Отправляем…" : "Отправить на проверку"}
          </button>
          <p className={noteClass}>Повтор pending-заявки не создаёт дубль. Отклонённую специализацию или марку можно отправить снова с новым доказательством.</p>
        </form>
      ) : null}
    </section>
  );
}

function ServicePointCard({
  initialPoint,
  availableTags,
  availableTagsLoading,
  availableTagsError,
  onReloadAvailableTags,
  onUnauthorized,
}: {
  initialPoint: ServiceProfilePoint;
  availableTags: CabinetSpecializationTag[];
  availableTagsLoading: boolean;
  availableTagsError: string;
  onReloadAvailableTags: () => void;
  onUnauthorized: UnauthorizedHandler;
}) {
  const [point, setPoint] = useState(initialPoint);
  const canEdit = point.membership_role === "owner" || point.membership_role === "manager" || point.membership_role === "staff";

  async function refreshPoint(): Promise<ServiceProfilePoint | null> {
    try {
      const { data } = await apiRequest<ServiceProfilePoint>(
        `/api/service/points/${encodeURIComponent(point.id)}`,
        undefined,
        onUnauthorized,
      );
      setPoint(data);
      return data;
    } catch {
      return null;
    }
  }

  return (
    <article className="min-w-0 overflow-hidden rounded-3xl border border-line bg-white shadow-card">
      <header className="flex flex-col gap-5 p-5 sm:p-6 md:flex-row md:items-start md:justify-between lg:p-8">
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-2">
            <span className="inline-flex min-h-7 items-center rounded-full bg-canvas px-3 py-1 text-xs font-semibold text-muted">{CATEGORY_LABELS[point.category]}</span>
            {point.verification_status === "verified" && <VerificationBadge />}
            {!point.is_active && <span className="inline-flex min-h-7 items-center rounded-full bg-amber-50 px-3 py-1 text-xs font-bold text-amber-800">Не опубликована</span>}
          </div>
          <h2 className="mt-4 break-words text-2xl font-bold leading-tight tracking-[-0.03em] text-ink sm:text-3xl">{serviceDisplayName(point)}</h2>
          <p className="mt-2 text-sm leading-6 text-muted">{point.address || point.city}</p>
        </div>
        <div className="flex shrink-0 flex-col items-start gap-2 text-sm md:items-end">
          <span className="inline-flex items-center gap-2 rounded-full bg-brand-soft px-3 py-1.5 text-xs font-bold text-brand-dark">
            <UiIcon name="wrench" size={15} />
            {MEMBERSHIP_ROLE_LABELS[point.membership_role]}
          </span>
          {point.is_active && (
            <Link className="inline-flex min-h-11 items-center rounded-lg px-2 font-semibold text-brand underline-offset-4 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand focus-visible:ring-offset-2" href={`/services/${point.id}`}>
              Открыть публичную карточку
            </Link>
          )}
        </div>
      </header>

      <div className="grid gap-5 border-t border-line bg-canvas/40 p-4 sm:p-6 xl:grid-cols-[minmax(0,1.15fr)_minmax(0,0.85fr)]">
        <section className="min-w-0 rounded-2xl border border-line bg-white p-4 sm:p-5" aria-labelledby={`profile-${point.id}`}>
          <div className="flex items-start gap-3">
            <span className="mt-0.5 inline-flex size-10 shrink-0 items-center justify-center rounded-xl bg-brand-soft text-brand">
              <UiIcon name="edit" size={19} />
            </span>
            <div>
              <p className={eyebrowClass}>Публичные данные</p>
              <h3 className="mt-2 text-xl font-bold tracking-[-0.025em] text-ink" id={`profile-${point.id}`}>Контакты и описание</h3>
            </div>
          </div>
          {canEdit ? (
            <ProfileForm point={point} onSaved={setPoint} onConflict={refreshPoint} onUnauthorized={onUnauthorized} />
          ) : (
            <div className="mt-6">
              <dl className="grid gap-5">
                <div className="grid gap-1"><dt className="text-xs font-semibold uppercase tracking-wide text-muted">Телефон</dt><dd className="break-words text-sm leading-6 text-ink">{point.phone || "Не указан"}</dd></div>
                <div className="grid gap-1"><dt className="text-xs font-semibold uppercase tracking-wide text-muted">Сайт</dt><dd className="break-words text-sm leading-6 text-ink">{point.website || "Не указан"}</dd></div>
                <div className="grid gap-2">
                  <dt className="text-xs font-semibold uppercase tracking-wide text-muted">Часы работы</dt>
                  <dd className="break-words text-sm leading-6 text-ink"><OpeningHours openingHours={point.opening_hours} rules={point.opening_hours_rules} fallback="Не указаны" shortLabels /></dd>
                </div>
                <div className="grid gap-1"><dt className="text-xs font-semibold uppercase tracking-wide text-muted">Описание</dt><dd className="whitespace-pre-wrap break-words text-sm leading-6 text-ink">{point.description || "Не добавлено"}</dd></div>
              </dl>
            </div>
          )}
        </section>

        <SpecializationPanel
          pointId={point.id}
          canEdit={canEdit}
          availableTags={availableTags}
          availableTagsLoading={availableTagsLoading}
          availableTagsError={availableTagsError}
          onReloadAvailableTags={onReloadAvailableTags}
          onUnauthorized={onUnauthorized}
        />
      </div>
      <ServiceOffersPanel
        pointId={point.id}
        canEdit={canEdit}
        works={availableTags}
        worksLoading={availableTagsLoading}
        worksError={availableTagsError}
        onReloadWorks={onReloadAvailableTags}
        onUnauthorized={onUnauthorized}
      />
    </article>
  );
}

export default function CabinetApp() {
  const router = useRouter();
  const onUnauthorized = useCallback(() => router.replace("/login?next=%2Fcabinet"), [router]);
  const [points, setPoints] = useState<ServiceProfilePoint[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [reloadIndex, setReloadIndex] = useState(0);
  const [availableTags, setAvailableTags] = useState<CabinetSpecializationTag[]>([]);
  const [availableTagsLoading, setAvailableTagsLoading] = useState(true);
  const [availableTagsError, setAvailableTagsError] = useState("");
  const [availableTagsReloadIndex, setAvailableTagsReloadIndex] = useState(0);

  useEffect(() => {
    let cancelled = false;
    apiRequest<ServicePointListResponse>("/api/service/points", undefined, onUnauthorized)
      .then(({ data }) => {
        if (cancelled) return;
        setPoints(data.items);
        setError("");
      })
      .catch((reason: unknown) => {
        if (!cancelled) setError(errorText(reason));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => { cancelled = true; };
  }, [onUnauthorized, reloadIndex]);

  useEffect(() => {
    let cancelled = false;
    Promise.all([
      apiRequest<CabinetSpecializationTagListResponse>("/api/service/specialization-tags", undefined, onUnauthorized),
      apiRequest<CabinetSpecializationTagListResponse>("/api/service/vehicle-makes", undefined, onUnauthorized),
    ])
      .then(([specializations, makes]) => {
        if (cancelled) return;
        setAvailableTags([...specializations.data.items, ...makes.data.items]);
        setAvailableTagsError("");
      })
      .catch((reason: unknown) => {
        if (!cancelled) setAvailableTagsError(errorText(reason));
      })
      .finally(() => {
        if (!cancelled) setAvailableTagsLoading(false);
      });
    return () => { cancelled = true; };
  }, [availableTagsReloadIndex, onUnauthorized]);

  function reloadAvailableTags() {
    setAvailableTagsLoading(true);
    setAvailableTagsReloadIndex((value) => value + 1);
  }

  return (
    <>
      <section className="relative flex flex-col gap-6 overflow-hidden rounded-[28px] border border-line bg-white p-6 shadow-card sm:p-8 md:flex-row md:items-center md:justify-between lg:p-10">
        <div className="absolute -right-16 -top-24 size-64 rounded-full bg-brand-soft/70" aria-hidden="true" />
        <div className="relative max-w-3xl">
          <p className={eyebrowClass}>Управление точками обслуживания</p>
          <h1 className="mt-3 text-4xl font-bold leading-[1.08] tracking-[-0.045em] text-ink sm:text-5xl">Кабинет сервиса</h1>
          <p className="mt-4 max-w-2xl text-base leading-7 text-muted">Актуальные контакты помогают клиентам выбрать вас, а подтверждённые специализации — найти нужную услугу.</p>
        </div>
        <div className="relative flex items-center gap-4 rounded-2xl border border-brand/10 bg-brand-soft px-5 py-4 text-brand-deep md:w-48 md:shrink-0 md:flex-col md:items-start" aria-label={`Доступно карточек: ${points.length}`}>
          <strong className="text-3xl font-bold leading-none tracking-[-0.04em]">{loading ? "—" : points.length}</strong>
          <span className="text-sm font-semibold leading-5">{points.length === 1 ? "карточка доступна" : "карточек доступно"}</span>
        </div>
      </section>

      {loading && (
        <div className="mt-6 flex items-center justify-center gap-3 rounded-3xl border border-line bg-white px-6 py-10 text-sm text-muted shadow-card" role="status">
          <span className="size-2 animate-pulse rounded-full bg-brand" aria-hidden="true" />
          Загружаем ваши сервисы…
        </div>
      )}
      {!loading && error && (
        <div className="mt-6 grid justify-items-start gap-4 rounded-3xl border border-brand/20 bg-white p-6 shadow-card sm:p-8" role="alert">
          <span className="inline-flex size-11 items-center justify-center rounded-xl bg-brand-soft text-brand">
            <UiIcon name="history" size={21} />
          </span>
          <h2 className="text-xl font-bold text-ink">Не удалось загрузить кабинет</h2>
          <p className="max-w-2xl text-sm leading-6 text-muted">{error}</p>
          <button className={primaryButtonClass} type="button" onClick={() => { setLoading(true); setReloadIndex((value) => value + 1); }}>
            <UiIcon name="history" size={17} />
            Повторить
          </button>
        </div>
      )}
      {!loading && !error && points.length === 0 && (
        <section className="mt-6 grid justify-items-start gap-4 rounded-3xl border border-line bg-white p-6 shadow-card sm:p-10">
          <span className="inline-flex size-12 items-center justify-center rounded-2xl bg-brand-soft text-brand">
            <UiIcon name="car" size={25} />
          </span>
          <h2 className="text-2xl font-bold tracking-[-0.025em] text-ink">У вас пока нет доступных карточек</h2>
          <p className="max-w-2xl text-sm leading-6 text-muted">Найдите свой сервис в каталоге и отправьте заявку на управление. Карточка появится здесь после подтверждения.</p>
          <Link className={`${primaryButtonClass} mt-2 no-underline`} href="/for-business">Как подключить сервис</Link>
        </section>
      )}
      {!loading && !error && points.length > 0 && (
        <div className="mt-6 grid gap-6">
          {points.map((point) => (
            <ServicePointCard
              key={`${point.id}:${point.updated_at}`}
              initialPoint={point}
              availableTags={availableTags}
              availableTagsLoading={availableTagsLoading}
              availableTagsError={availableTagsError}
              onReloadAvailableTags={reloadAvailableTags}
              onUnauthorized={onUnauthorized}
            />
          ))}
        </div>
      )}
    </>
  );
}
