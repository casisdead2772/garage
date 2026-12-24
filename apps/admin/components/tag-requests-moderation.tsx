'use client';

import Link from 'next/link';
import { appConfig } from '@/config/app';
import { useRouter } from 'next/navigation';
import { useState } from 'react';
import {
  TAG_REQUEST_STATUS_LABELS,
  type TagRequest,
} from '@/lib/tag-requests';

type ApiError = { error?: { message?: string }; message?: string };

function requestKey(item: TagRequest): string {
  return `${item.point.id}:${item.tag.id}`;
}

function formatDate(value: string): string {
  return new Intl.DateTimeFormat(appConfig.regional.locale, {
    dateStyle: 'medium', timeStyle: 'short', timeZone: 'UTC',
  }).format(new Date(value));
}

function externalUrl(value: string): string | null {
  try {
    const url = new URL(value);
    return url.protocol === 'http:' || url.protocol === 'https:' ? url.href : null;
  } catch {
    return null;
  }
}

export function TagRequestsModeration({ items }: { items: TagRequest[] }) {
  const router = useRouter();
  const [reasons, setReasons] = useState<Record<string, string>>({});
  const [action, setAction] = useState('');
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');

  async function decide(item: TagRequest, decision: 'approve' | 'reject') {
    const key = requestKey(item);
    const reason = (reasons[key] ?? '').trim();
    if (decision === 'reject' && !reason) {
      setError('Укажите причину отклонения специализации или марки.');
      setNotice('');
      return;
    }

    setAction(`${key}:${decision}`);
    setError('');
    setNotice('');
    try {
      const response = await fetch(
        `/api/tag-requests/${encodeURIComponent(item.point.id)}/${encodeURIComponent(item.tag.id)}/${decision}`,
        {
          method: 'POST',
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify(decision === 'reject' ? { reason } : {}),
        },
      );
      if (response.status === 401) {
        router.push('/login?next=/tag-requests');
        return;
      }
      const body = await response.json().catch(() => null) as ApiError | null;
      if (response.status === 403) {
        throw new Error(body?.error?.message || body?.message || 'Недостаточно прав: требуется роль admin.');
      }
      if (!response.ok) {
        throw new Error(body?.error?.message || body?.message || 'Не удалось сохранить решение.');
      }
      setNotice(decision === 'approve' ? 'Специализация или марка подтверждена.' : 'Специализация или марка отклонена.');
      router.refresh();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось сохранить решение.');
    } finally {
      setAction('');
    }
  }

  return (
    <>
      {error && <p className="form-error" role="alert">{error}</p>}
      {notice && <p className="success-message" role="status">{notice}</p>}
      {items.length === 0 && (
        <section className="empty-state">
          <h2>В этом статусе заявок нет</h2>
          <p>Выберите другой статус или дождитесь новых заявок на подтверждение специализации или марки.</p>
        </section>
      )}
      <div className="claims-list">
        {items.map((item) => {
          const key = requestKey(item);
          const evidenceUrl = externalUrl(item.evidence.url);
          const tagName = item.tag.name_ru || item.tag.slug || item.tag.id;
          const tagKind = item.tag.kind === 'vehicle_make'
            ? 'Марка'
            : item.tag.level === 'specialized' ? 'Профильная работа' : 'Базовая работа';
          const requesterName = item.requester
            ? [item.requester.display_name, item.requester.phone].filter(Boolean).join(' · ')
            : '';
          return (
            <article className="claim-item" key={key}>
              <div className="claim-item__heading">
                <div>
                  <p className="eyebrow">{tagKind}: {tagName}</p>
                  <h2>
                    <Link href={`/services/${item.point.id}`}>{item.point.name || item.point.id}</Link>
                  </h2>
                  <p className="record-id">point_id: {item.point.id} · tag_id: {item.tag.id}</p>
                </div>
                <span className={`status-pill status-pill--${item.status}`}>
                  {TAG_REQUEST_STATUS_LABELS[item.status]}
                </span>
              </div>
              <dl className="claim-meta">
                <div><dt>Заявитель</dt><dd>{requesterName || item.requester?.id || '—'}</dd></div>
                <div><dt>Тег</dt><dd>{tagName}</dd></div>
                <div><dt>Создана</dt><dd>{formatDate(item.created_at)}</dd></div>
              </dl>
              <div className="claim-comment">
                <strong>Подтверждение: </strong>
                {evidenceUrl ? (
                  <a href={evidenceUrl} target="_blank" rel="noreferrer">Открыть evidence URL</a>
                ) : item.evidence.url || 'URL не указан'}
                {item.evidence.comment && <p className="evidence-comment">{item.evidence.comment}</p>}
              </div>
              {item.rejection_reason && (
                <p className="claim-decision"><strong>Причина отклонения:</strong> {item.rejection_reason}</p>
              )}
              {item.status === 'pending' && (
                <div className="decision-form">
                  <label className="form-field">
                    <span>Причина отклонения *</span>
                    <textarea
                      value={reasons[key] ?? ''}
                      onChange={(event) => setReasons((current) => ({ ...current, [key]: event.target.value }))}
                      maxLength={2000}
                      rows={3}
                      placeholder="Обязательна только при отклонении"
                      disabled={Boolean(action)}
                    />
                  </label>
                  <div className="decision-actions">
                    <button className="button" type="button" disabled={Boolean(action)}
                      onClick={() => decide(item, 'approve')}>
                      {action === `${key}:approve` ? 'Сохраняем…' : 'Подтвердить'}
                    </button>
                    <button className="button button--danger" type="button" disabled={Boolean(action)}
                      onClick={() => decide(item, 'reject')}>
                      {action === `${key}:reject` ? 'Сохраняем…' : 'Отклонить'}
                    </button>
                  </div>
                </div>
              )}
            </article>
          );
        })}
      </div>
    </>
  );
}
