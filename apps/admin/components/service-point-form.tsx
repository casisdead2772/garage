'use client';

import { useRouter } from 'next/navigation';
import { useRef, useState } from 'react';
import {
  CATEGORY_LABELS,
  PRICE_CATEGORY_LABELS,
  type AutoServicePoint,
} from '@/lib/auto-service-points';
import { servicePointImageUrl } from '@/lib/service-point-image';
import {
  WEEKDAYS,
  rulesForWeekday,
  type OpeningHoursRule,
  type OpeningHoursWeekday,
} from '@/lib/opening-hours';

const BOOKING_MODE_LABELS = {
  none: 'Не настроена',
  slots: 'Слоты',
  request: 'Заявки',
  both: 'Слоты и заявки',
} as const;

type ApiError = { error?: { message?: string }; message?: string };

const ALLOWED_PHOTO_TYPES = new Set(['image/jpeg', 'image/png', 'image/webp']);
const MAX_PHOTO_SIZE = 5 * 1024 * 1024;

type IntervalDraft = {
  id: string;
  opens_at: string;
  closes_at: string;
};

type DayDraft = {
  weekday: OpeningHoursWeekday;
  is_closed: boolean;
  intervals: IntervalDraft[];
};

function createWeeklyDraft(rules: OpeningHoursRule[]): DayDraft[] {
  return WEEKDAYS.map(({ weekday }) => {
    const dayRules = rulesForWeekday(rules, weekday);
    const isClosed = dayRules.length === 0 || dayRules.some((rule) => rule.is_closed);
    return {
      weekday,
      is_closed: isClosed,
      intervals: isClosed ? [] : dayRules.map((rule, index) => ({
        id: `${weekday}-${index}`,
        opens_at: rule.opens_at ?? '',
        closes_at: rule.closes_at ?? '',
      })),
    };
  });
}

function validateWeeklyDraft(days: DayDraft[]): string {
  for (const day of days) {
    if (day.is_closed) continue;
    const label = WEEKDAYS[day.weekday]?.full ?? 'День';
    if (day.intervals.length === 0) {
      return `${label}: добавьте интервал или отметьте выходной.`;
    }
    if (day.intervals.some((interval) => !interval.opens_at || !interval.closes_at)) {
      return `${label}: заполните время начала и окончания каждого интервала.`;
    }
  }
  return '';
}

function weeklyDraftPayload(days: DayDraft[]): OpeningHoursRule[] {
  return days.flatMap((day): OpeningHoursRule[] => {
    if (day.is_closed) {
      return [{ weekday: day.weekday, is_closed: true, opens_at: null, closes_at: null }];
    }
    return day.intervals.map((interval) => ({
      weekday: day.weekday,
      is_closed: false,
      opens_at: interval.opens_at,
      closes_at: interval.closes_at,
    }));
  });
}

export function ServicePointForm({ point }: { point: AutoServicePoint }) {
  const router = useRouter();
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [conflict, setConflict] = useState(false);
  const [notice, setNotice] = useState('');
  const [photoPoint, setPhotoPoint] = useState(point);
  const [photoUploading, setPhotoUploading] = useState(false);
  const [photoError, setPhotoError] = useState('');
  const [photoNotice, setPhotoNotice] = useState('');
  const [photoConflict, setPhotoConflict] = useState(false);
  const [hoursMode, setHoursMode] = useState<'structured' | 'raw'>(
    point.opening_hours_rules.length > 0 ? 'structured' : 'raw',
  );
  const [rawHours, setRawHours] = useState(point.opening_hours);
  const [weeklyDays, setWeeklyDays] = useState(() => createWeeklyDraft(point.opening_hours_rules));
  const nextIntervalId = useRef(0);
  const photoInputRef = useRef<HTMLInputElement>(null);
  const imageUrl = servicePointImageUrl(photoPoint.image_url);

  function newInterval(): IntervalDraft {
    nextIntervalId.current += 1;
    return { id: `new-${nextIntervalId.current}`, opens_at: '', closes_at: '' };
  }

  function updateDay(weekday: OpeningHoursWeekday, update: (day: DayDraft) => DayDraft) {
    setWeeklyDays((current) => current.map((day) => day.weekday === weekday ? update(day) : day));
  }

  function updateInterval(
    weekday: OpeningHoursWeekday,
    id: string,
    field: 'opens_at' | 'closes_at',
    value: string,
  ) {
    updateDay(weekday, (day) => ({
      ...day,
      intervals: day.intervals.map((interval) => interval.id === id ? { ...interval, [field]: value } : interval),
    }));
  }

  function fillTwentyFourSeven() {
    setWeeklyDays(WEEKDAYS.map(({ weekday }) => ({
      weekday,
      is_closed: false,
      intervals: [{ ...newInterval(), opens_at: '00:00', closes_at: '00:00' }],
    })));
  }

  async function save(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (photoUploading) return;
    const data = new FormData(event.currentTarget);
    const value = (field: string) => String(data.get(field) ?? '').trim();
    const name = value('name');
    if (!name) {
      setError('Название в источнике не может быть пустым.');
      setNotice('');
      return;
    }
    const hoursError = hoursMode === 'structured' ? validateWeeklyDraft(weeklyDays) : '';
    if (hoursError) {
      setError(hoursError);
      setNotice('');
      return;
    }
    const payload: Record<string, unknown> = {
      updated_at: photoPoint.updated_at,
      name,
      name_ru: value('name_ru'),
      category: value('category'),
      brand: value('brand'),
      phone: value('phone'),
      website: value('website'),
      description: value('description'),
      price_category: value('price_category'),
    };
    if (hoursMode === 'structured') {
      payload.opening_hours_rules = weeklyDraftPayload(weeklyDays);
    } else {
      payload.opening_hours = rawHours.trim();
    }

    setSaving(true);
    setError('');
    setConflict(false);
    setNotice('');
    try {
      const response = await fetch(`/api/services/${encodeURIComponent(point.id)}`, {
        method: 'PATCH',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify(payload),
      });
      if (response.status === 401) {
        router.push(`/login?next=${encodeURIComponent(`/services/${point.id}`)}`);
        return;
      }
      if (response.status === 409) {
        setConflict(true);
        setError('Карточка изменилась в другом окне. Обновите её, чтобы увидеть актуальные данные и продолжить редактирование.');
        return;
      }
      const body = await response.json().catch(() => null) as (AutoServicePoint & ApiError) | null;
      if (response.status === 403) {
        throw new Error(body?.error?.message || body?.message || 'Недостаточно прав: требуется роль admin.');
      }
      if (!response.ok || !body) {
        throw new Error(body?.error?.message || body?.message || 'Не удалось сохранить карточку.');
      }
      setPhotoPoint(body);
      setNotice('Изменения сохранены.');
      router.refresh();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось сохранить карточку.');
    } finally {
      setSaving(false);
    }
  }

  async function uploadPhoto() {
    const file = photoInputRef.current?.files?.[0];
    setPhotoError('');
    setPhotoNotice('');
    setPhotoConflict(false);
    if (!file) {
      setPhotoError('Выберите фото для загрузки.');
      return;
    }
    if (!ALLOWED_PHOTO_TYPES.has(file.type)) {
      setPhotoError('Поддерживаются только изображения JPEG, PNG и WebP.');
      return;
    }
    if (file.size > MAX_PHOTO_SIZE) {
      setPhotoError('Размер фото не должен превышать 5 МиБ.');
      return;
    }

    const body = new FormData();
    body.append('updated_at', photoPoint.updated_at);
    body.append('photo', file);
    setPhotoUploading(true);
    try {
      const response = await fetch(`/api/services/${encodeURIComponent(photoPoint.id)}/photo`, {
        method: 'POST',
        body,
      });
      if (response.status === 401) {
        router.push(`/login?next=${encodeURIComponent(`/services/${photoPoint.id}`)}`);
        return;
      }
      const result = await response.json().catch(() => null) as (AutoServicePoint & ApiError) | null;
      if (response.status === 409) {
        setPhotoConflict(true);
        throw new Error(result?.error?.message || 'Карточка изменилась в другом окне. Обновите её перед повторной загрузкой фото.');
      }
      if (!response.ok || !result) {
        throw new Error(result?.error?.message || result?.message || 'Не удалось загрузить фото.');
      }
      setPhotoPoint(result);
      setPhotoNotice('Главное фото обновлено.');
      if (photoInputRef.current) photoInputRef.current.value = '';
      router.refresh();
    } catch (reason) {
      setPhotoError(reason instanceof Error ? reason.message : 'Не удалось загрузить фото.');
    } finally {
      setPhotoUploading(false);
    }
  }

  return (
    <form className="detail-grid service-edit-form" onSubmit={save}>
      {error && (
        <div className="form-error service-edit-form__message" role="alert">
          <p>{error}</p>
          {conflict && (
            <button className="button button--secondary service-edit-form__reload" type="button"
              onClick={() => window.location.reload()}>
              Обновить карточку
            </button>
          )}
        </div>
      )}
      {notice && <p className="success-message service-edit-form__message" role="status">{notice}</p>}

      <section className="panel service-point-photo-panel" aria-labelledby="service-point-photo-title">
        <div className="service-point-photo__preview">
          {imageUrl ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img src={imageUrl} alt="Главное фото сервиса" />
          ) : (
            <p>Главное фото ещё не добавлено.</p>
          )}
        </div>
        <div className="service-point-photo__controls">
          <h2 className="section-title" id="service-point-photo-title">Главное фото</h2>
          <label className="form-field">
            <span>Заменить фото</span>
            <input
              ref={photoInputRef}
              type="file"
              accept="image/jpeg,image/png,image/webp,.jpg,.jpeg,.png,.webp"
              disabled={saving || photoUploading}
              onChange={() => { setPhotoError(''); setPhotoNotice(''); setPhotoConflict(false); }}
            />
          </label>
          <p className="panel-note">JPEG, PNG или WebP, не более 5 МиБ.</p>
          {photoError && (
            <div className="form-error" role="alert">
              <p>{photoError}</p>
              {photoConflict && (
                <button className="button button--secondary service-edit-form__reload" type="button"
                  onClick={() => window.location.reload()}>
                  Обновить карточку
                </button>
              )}
            </div>
          )}
          {photoNotice && <p className="success-message" role="status">{photoNotice}</p>}
          <button className="button button--secondary" type="button" onClick={uploadPhoto} disabled={saving || photoUploading}>
            {photoUploading ? 'Загружаем…' : 'Загрузить фото'}
          </button>
        </div>
      </section>

      <section className="panel">
        <div className="panel__heading">
          <h2 className="section-title">Основные данные</h2>
          <span className="read-only-label">Редактируется</span>
        </div>
        <div className="form-grid">
          <label className="form-field">
            <span>Название в источнике *</span>
            <input name="name" defaultValue={point.name} required disabled={saving} />
          </label>
          <label className="form-field">
            <span>Название на русском</span>
            <input name="name_ru" defaultValue={point.name_ru} disabled={saving} />
          </label>
          <label className="form-field">
            <span>Категория</span>
            <select name="category" defaultValue={point.category} required disabled={saving}>
              {Object.entries(CATEGORY_LABELS).map(([value, label]) => (
                <option key={value} value={value}>{label}</option>
              ))}
            </select>
          </label>
          <label className="form-field">
            <span>Бренд</span>
            <input name="brand" defaultValue={point.brand} disabled={saving} />
          </label>
          <label className="form-field">
            <span>Описание</span>
            <textarea name="description" defaultValue={point.description} rows={5} maxLength={5000} disabled={saving} />
          </label>
        </div>
        <dl className="detail-list service-readonly-fields">
          <div><dt>Адрес</dt><dd>{point.address || '—'}</dd></div>
          <div><dt>Координаты</dt><dd>{point.latitude.toFixed(6)}, {point.longitude.toFixed(6)}</dd></div>
          <div><dt>Часовой пояс</dt><dd>{point.time_zone}</dd></div>
        </dl>
      </section>

      <section className="panel">
        <h2 className="section-title">Контакты и запись</h2>
        <div className="form-grid">
          <label className="form-field">
            <span>Телефон</span>
            <input name="phone" type="tel" defaultValue={point.phone} maxLength={64} disabled={saving} />
          </label>
          <label className="form-field">
            <span>Сайт</span>
            <input name="website" type="url" defaultValue={point.website} maxLength={2048} placeholder="https://" disabled={saving} />
          </label>
          <div className="form-field opening-hours-field">
            <span>Часы работы</span>
            <div className="opening-hours-toolbar">
              <div className="opening-hours-mode" role="group" aria-label="Формат часов работы">
                <button type="button" className={hoursMode === 'structured' ? 'is-active' : ''}
                  aria-pressed={hoursMode === 'structured'} disabled={saving}
                  onClick={() => setHoursMode('structured')}>
                  По дням недели
                </button>
                <button type="button" className={hoursMode === 'raw' ? 'is-active' : ''}
                  aria-pressed={hoursMode === 'raw'} disabled={saving}
                  onClick={() => setHoursMode('raw')}>
                  Текстом
                </button>
              </div>
              {hoursMode === 'structured' && (
                <button className="button button--secondary opening-hours-preset" type="button"
                  disabled={saving} onClick={fillTwentyFourSeven}>
                  Заполнить 24/7
                </button>
              )}
            </div>
            <p className="opening-hours-note">
              При переключении черновики сохраняются. При сохранении отправляется только выбранный режим.
            </p>
            {hoursMode === 'raw' ? (
              <textarea
                name="opening_hours"
                aria-label="Часы работы в текстовом формате"
                value={rawHours}
                onChange={(event) => setRawHours(event.target.value)}
                rows={3}
                maxLength={1000}
                disabled={saving}
              />
            ) : (
              <div className="opening-hours-week">
                {weeklyDays.map((day) => {
                  const labels = WEEKDAYS[day.weekday];
                  return (
                    <div className="opening-hours-day" key={day.weekday}>
                      <div className="opening-hours-day__heading">
                        <span className="opening-hours-day__name" aria-label={labels?.full}>{labels?.short}</span>
                        <label className="checkbox-field opening-hours-day__closed">
                          <input
                            type="checkbox"
                            checked={day.is_closed}
                            disabled={saving}
                            onChange={(event) => {
                              const isClosed = event.target.checked;
                              const intervals = !isClosed && day.intervals.length === 0
                                ? [newInterval()]
                                : day.intervals;
                              updateDay(day.weekday, (current) => ({ ...current, is_closed: isClosed, intervals }));
                            }}
                          />
                          Выходной
                        </label>
                      </div>
                      {!day.is_closed && (
                        <div className="opening-hours-day__intervals">
                          {day.intervals.map((interval, index) => (
                            <div className="opening-hours-interval" key={interval.id}>
                              <input
                                type="time"
                                aria-label={`${labels?.full}, начало интервала ${index + 1}`}
                                value={interval.opens_at}
                                required
                                disabled={saving}
                                onChange={(event) => updateInterval(day.weekday, interval.id, 'opens_at', event.target.value)}
                              />
                              <span aria-hidden="true">—</span>
                              <input
                                type="time"
                                aria-label={`${labels?.full}, окончание интервала ${index + 1}`}
                                value={interval.closes_at}
                                required
                                disabled={saving}
                                onChange={(event) => updateInterval(day.weekday, interval.id, 'closes_at', event.target.value)}
                              />
                              <button
                                className="opening-hours-interval__remove"
                                type="button"
                                aria-label={`${labels?.full}: удалить интервал ${index + 1}`}
                                disabled={saving}
                                onClick={() => updateDay(day.weekday, (current) => ({
                                  ...current,
                                  intervals: current.intervals.filter((item) => item.id !== interval.id),
                                }))}
                              >
                                ×
                              </button>
                            </div>
                          ))}
                          <button className="button button--secondary opening-hours-add" type="button"
                            disabled={saving}
                            onClick={() => {
                              const interval = newInterval();
                              updateDay(day.weekday, (current) => ({
                                ...current,
                                intervals: [...current.intervals, interval],
                              }));
                            }}>
                            + Интервал
                          </button>
                        </div>
                      )}
                    </div>
                  );
                })}
                <p className="opening-hours-note">
                  00:00–00:00 — круглосуточно. Интервал 22:00–02:00 означает работу через полночь.
                </p>
              </div>
            )}
          </div>
          <label className="form-field">
            <span>Ценовая категория</span>
            <select name="price_category" defaultValue={point.price_category} disabled={saving}>
              <option value="">Не указана</option>
              {Object.entries(PRICE_CATEGORY_LABELS).map(([value, label]) => (
                <option key={value} value={value}>{label}</option>
              ))}
            </select>
          </label>
        </div>
        <dl className="detail-list service-readonly-fields">
          <div><dt>Онлайн-запись</dt><dd>{BOOKING_MODE_LABELS[point.booking_mode]}</dd></div>
        </dl>
      </section>

      <div className="form-actions service-edit-form__actions">
        <p className="muted">Пустые необязательные поля будут очищены.</p>
        <button className="button" type="submit" disabled={saving || conflict || photoUploading}>
          {saving ? 'Сохраняем…' : 'Сохранить изменения'}
        </button>
      </div>
    </form>
  );
}
