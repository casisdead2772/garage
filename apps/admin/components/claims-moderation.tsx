'use client';

import Link from 'next/link';
import { appConfig } from '@/config/app';
import { useRouter } from 'next/navigation';
import { useState } from 'react';
import type { Claim } from '@/lib/claims';

const METHOD_LABELS = {
  company_phone: 'Телефон компании',
  document: 'Документ',
  manual: 'Ручная проверка',
} as const;

function formatDate(value: string): string {
  return new Intl.DateTimeFormat(appConfig.regional.locale, {
    dateStyle: 'medium', timeStyle: 'short', timeZone: 'UTC',
  }).format(new Date(value));
}

export function ClaimsModeration({ items }: { items: Claim[] }) {
  const router = useRouter();
  const [comments, setComments] = useState<Record<string, string>>({});
  const [action, setAction] = useState('');
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');

  async function decide(claim: Claim, decision: 'approve' | 'reject') {
    setAction(`${claim.id}:${decision}`);
    setError('');
    setNotice('');
    try {
      const response = await fetch(`/api/claims/${claim.id}/${decision}`, {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ version: claim.version, comment: comments[claim.id] ?? '' }),
      });
      if (response.status === 401) {
        router.push('/login?next=/claims');
        return;
      }
      const body = await response.json().catch(() => null) as { error?: { message?: string } } | null;
      if (!response.ok) throw new Error(body?.error?.message || 'Не удалось сохранить решение');
      setNotice(decision === 'approve' ? 'Заявка одобрена, владелец назначен.' : 'Заявка отклонена.');
      router.refresh();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось сохранить решение');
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
          <p>Новые заявки появятся здесь после отправки из публичной карточки сервиса.</p>
        </section>
      )}
      <div className="claims-list">
        {items.map((claim) => (
          <article className="claim-item" key={claim.id}>
            <div className="claim-item__heading">
              <div>
                <p className="eyebrow">{METHOD_LABELS[claim.verification_method]}</p>
                <h2><Link href={`/services/${claim.auto_service_point_id}`}>{claim.point_name}</Link></h2>
                <p className="record-id">{claim.id}</p>
              </div>
              <span className={`status-pill status-pill--${claim.status}`}>{claim.status}</span>
            </div>
            <dl className="claim-meta">
              <div><dt>Заявитель</dt><dd>{claim.requester_phone}</dd></div>
              <div><dt>Создана</dt><dd>{formatDate(claim.created_at)}</dd></div>
              <div><dt>Версия</dt><dd>{claim.version}</dd></div>
            </dl>
            {claim.requester_comment && <p className="claim-comment">{claim.requester_comment}</p>}
            {claim.decision_comment && <p className="claim-decision"><strong>Решение:</strong> {claim.decision_comment}</p>}
            {claim.status === 'pending' && (
              <div className="decision-form">
                <label className="form-field">
                  <span>Комментарий к решению</span>
                  <textarea
                    value={comments[claim.id] ?? ''}
                    onChange={(event) => setComments((current) => ({ ...current, [claim.id]: event.target.value }))}
                    maxLength={2000}
                    rows={3}
                    placeholder="Что проверено и почему заявка одобрена или отклонена"
                  />
                </label>
                <div className="decision-actions">
                  <button className="button" type="button" disabled={Boolean(action)}
                    onClick={() => decide(claim, 'approve')}>
                    {action === `${claim.id}:approve` ? 'Сохраняем…' : 'Одобрить'}
                  </button>
                  <button className="button button--danger" type="button" disabled={Boolean(action)}
                    onClick={() => decide(claim, 'reject')}>
                    {action === `${claim.id}:reject` ? 'Сохраняем…' : 'Отклонить'}
                  </button>
                </div>
              </div>
            )}
          </article>
        ))}
      </div>
    </>
  );
}
