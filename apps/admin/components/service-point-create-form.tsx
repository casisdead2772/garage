'use client';

import { useRouter } from 'next/navigation';
import { useState } from 'react';
import {
  CATEGORY_LABELS,
  PRICE_CATEGORY_LABELS,
  type AutoServicePoint,
} from '@/lib/auto-service-points';

type ApiError = { error?: { message?: string }; message?: string };

export function ServicePointCreateForm() {
  const router = useRouter();
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  async function create(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const data = new FormData(form);
    const value = (field: string) => String(data.get(field) ?? '').trim();
    const payload: Record<string, unknown> = {
      name: value('name'),
      name_ru: value('name_ru'),
      category: value('category'),
      brand: value('brand'),
      phone: value('phone'),
      website: value('website'),
      description: value('description'),
      price_category: value('price_category'),
      address: value('address'),
      city: value('city'),
      time_zone: value('time_zone'),
      latitude: Number(value('latitude')),
      longitude: Number(value('longitude')),
    };
    if (value('opening_hours')) payload.opening_hours = value('opening_hours');

    setSaving(true);
    setError('');
    try {
      const response = await fetch('/api/services', {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify(payload),
      });
      if (response.status === 401) {
        router.push('/login?next=/services/new');
        return;
      }
      const body = await response.json().catch(() => null) as AutoServicePoint | ApiError | null;
      if (!response.ok) {
        const apiError = body as ApiError | null;
        throw new Error(apiError?.error?.message || apiError?.message || 'Не удалось создать карточку.');
      }
      const point = body as AutoServicePoint;
      router.push(`/services/${encodeURIComponent(point.id)}`);
      router.refresh();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось создать карточку.');
    } finally {
      setSaving(false);
    }
  }

  return (
    <form className="detail-grid service-edit-form" onSubmit={create}>
      {error && <p className="form-error service-edit-form__message" role="alert">{error}</p>}
      <section className="panel">
        <div className="panel__heading">
          <h2 className="section-title">Основные данные</h2>
          <span className="read-only-label">Обязательные поля отмечены *</span>
        </div>
        <div className="form-grid">
          <label className="form-field"><span>Название в источнике *</span><input name="name" required maxLength={300} disabled={saving} /></label>
          <label className="form-field"><span>Название на русском</span><input name="name_ru" maxLength={300} disabled={saving} /></label>
          <label className="form-field"><span>Категория *</span>
            <select name="category" required disabled={saving}>
              {Object.entries(CATEGORY_LABELS).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
            </select>
          </label>
          <label className="form-field"><span>Бренд</span><input name="brand" disabled={saving} /></label>
          <label className="form-field"><span>Описание</span><textarea name="description" rows={5} maxLength={5000} disabled={saving} /></label>
          <label className="form-field"><span>Адрес *</span><input name="address" required maxLength={500} disabled={saving} /></label>
          <label className="form-field"><span>Город</span><input name="city" defaultValue="Город" maxLength={100} disabled={saving} /></label>
          <label className="form-field"><span>Широта *</span><input name="latitude" type="number" step="any" min="-90" max="90" required disabled={saving} /></label>
          <label className="form-field"><span>Долгота *</span><input name="longitude" type="number" step="any" min="-180" max="180" required disabled={saving} /></label>
          <label className="form-field"><span>Часовой пояс</span><input name="time_zone" defaultValue="UTC" required disabled={saving} /></label>
        </div>
      </section>

      <section className="panel">
        <h2 className="section-title">Контакты и часы</h2>
        <div className="form-grid">
          <label className="form-field"><span>Телефон</span><input name="phone" type="tel" maxLength={64} disabled={saving} /></label>
          <label className="form-field"><span>Сайт</span><input name="website" type="url" maxLength={2048} placeholder="https://" disabled={saving} /></label>
          <label className="form-field"><span>Часы работы текстом</span><textarea name="opening_hours" rows={3} maxLength={1000} disabled={saving} /></label>
          <label className="form-field"><span>Ценовая категория</span>
            <select name="price_category" defaultValue="" disabled={saving}>
              <option value="">Не указана</option>
              {Object.entries(PRICE_CATEGORY_LABELS).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
            </select>
          </label>
        </div>
        <p className="panel-note">После создания structured-часы и главное фото можно настроить в карточке сервиса.</p>
      </section>

      <div className="form-actions service-edit-form__actions">
        <p className="muted">Карточка создаётся активной со статусами «Нет владельца» и «Не проверено».</p>
        <button className="button" type="submit" disabled={saving}>{saving ? 'Создаём…' : 'Создать карточку'}</button>
      </div>
    </form>
  );
}
