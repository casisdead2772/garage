'use client';

import { ExternalLink } from 'lucide-react';
import Link from 'next/link';
import { toast } from 'sonner';
import { DetailList } from '@/components/detail-list';
import { ModerationDecision, type Decision } from '@/components/moderation-decision';
import { ModerationQueue } from '@/components/moderation-queue';
import { TagRequestStatusLabel } from '@/components/status-labels';
import { Card } from '@/components/ui/card';
import { apiRequest } from '@/lib/api-client';
import { externalUrl } from '@/lib/external-url';
import { formatDateTime } from '@/lib/format';
import type { TagRequest, TagRequestStatus } from '@/lib/tag-requests';

const REASONS = [
  'Ссылка не открывается',
  'По ссылке нет подтверждения',
  'Подтверждение относится к другому сервису',
];

function tagKind(tag: TagRequest['tag']): string {
  if (tag.kind === 'vehicle_make') return 'Марка';
  return tag.level === 'specialized' ? 'Профильная работа' : 'Базовая работа';
}

function TagRequestCard({ item, onDecided }: { item: TagRequest; onDecided: () => void }) {
  const tagName = item.tag.name_ru || item.tag.slug;
  const evidenceUrl = externalUrl(item.evidence.url);
  const requester = item.requester ? [item.requester.display_name, item.requester.phone].filter(Boolean).join(', ') : '';

  async function decide(decision: Decision, reason: string) {
    const path = `/api/tag-requests/${encodeURIComponent(item.point.id)}/${encodeURIComponent(item.tag.id)}/${decision}`;
    await apiRequest<TagRequest>(path, {
      method: 'POST',
      body: decision === 'reject' ? { reason } : {},
      messages: { 409: 'Заявку уже рассмотрели, или сервис либо тег отключён. Обновите очередь.' },
    });
    toast.success(decision === 'approve' ? `Подтверждено: ${tagName}` : `Отклонено: ${tagName}`);
    onDecided();
  }

  return (
    <Card>
      <div className="mb-5 flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <h2 className="break-words text-lg font-bold tracking-[-0.02em]">{tagName}</h2>
          <p className="mt-1 text-sm text-muted">
            {tagKind(item.tag)} для{' '}
            <Link className="font-semibold text-brand" href={`/services/${item.point.id}`} prefetch={false}>{item.point.name || 'сервиса без названия'}</Link>
          </p>
        </div>
        <TagRequestStatusLabel status={item.status} />
      </div>
      <DetailList
        className="sm:grid-cols-3"
        items={[
          {
            label: 'Подтверждение',
            value: evidenceUrl ? (
              <a className="inline-flex min-h-11 items-center gap-2 text-brand" href={evidenceUrl} target="_blank" rel="noreferrer">
                Открыть {new URL(evidenceUrl).hostname}<ExternalLink className="size-4 shrink-0" aria-hidden="true" />
              </a>
            ) : item.evidence.url || 'Ссылки нет',
          },
          { label: 'Заявитель', value: requester || '—' },
          { label: 'Создана', value: formatDateTime(item.created_at) },
          ...(item.evidence.comment ? [{ label: 'Комментарий заявителя', value: item.evidence.comment }] : []),
          ...(item.rejection_reason ? [{ label: 'Причина отклонения', value: item.rejection_reason }] : []),
          ...(item.verified_at ? [{ label: 'Рассмотрена', value: formatDateTime(item.verified_at) }] : []),
        ]}
      />
      {item.status === 'pending' && (
        <ModerationDecision approveLabel="Подтвердить" reasonRequired reasonTemplates={REASONS} onDecide={decide} />
      )}
    </Card>
  );
}

export function TagRequestsModeration({ items, total, status }: { items: TagRequest[]; total: number; status: TagRequestStatus }) {
  return (
    <ModerationQueue
      items={items}
      total={total}
      pending={status === 'pending'}
      emptyText="Заявки отправляют владельцы сервисов из своего кабинета."
      // A rejected request can be sent again for the same point and tag, with a new creation time.
      getKey={(item) => `${item.point.id}:${item.tag.id}:${item.created_at}`}
      RequestCard={TagRequestCard}
    />
  );
}
