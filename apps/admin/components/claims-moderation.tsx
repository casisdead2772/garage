'use client';

import Link from 'next/link';
import { toast } from 'sonner';
import { DetailList } from '@/components/detail-list';
import { ModerationDecision, type Decision } from '@/components/moderation-decision';
import { ModerationQueue } from '@/components/moderation-queue';
import { ClaimRequestStatusLabel } from '@/components/status-labels';
import { Card } from '@/components/ui/card';
import { apiRequest } from '@/lib/api-client';
import type { Claim, ClaimStatus } from '@/lib/claims';
import { formatDateTime } from '@/lib/format';

const METHOD_LABELS: Record<Claim['verification_method'], string> = {
  company_phone: 'Телефон компании',
  document: 'Документ',
  manual: 'Ручная проверка',
  phone_code: 'Код на номер сервиса',
};

const REASONS = [
  'Не удалось подтвердить связь с компанией',
  'Телефон заявителя не совпадает с телефоном компании',
  'Выбрана не та карточка сервиса',
];

function ClaimCard({ item: claim, onDecided }: { item: Claim; onDecided: () => void }) {
  async function decide(decision: Decision, comment: string) {
    await apiRequest<Claim>(`/api/claims/${encodeURIComponent(claim.id)}/${decision}`, {
      method: 'POST',
      body: { version: claim.version, comment },
      messages: { 409: 'Заявку уже рассмотрели, или у сервиса появился владелец. Обновите очередь.' },
    });
    toast.success(decision === 'approve' ? `Владелец назначен: ${claim.point_name}` : `Заявка отклонена: ${claim.point_name}`);
    onDecided();
  }

  return (
    <Card>
      <div className="mb-5 flex flex-wrap items-start justify-between gap-3">
        <h2 className="min-w-0 break-words text-lg font-bold tracking-[-0.02em]">
          <Link className="text-ink underline-offset-4 hover:text-brand hover:underline" href={`/services/${claim.auto_service_point_id}`} prefetch={false}>
            {claim.point_name}
          </Link>
        </h2>
        <ClaimRequestStatusLabel status={claim.status} />
      </div>
      <DetailList
        className="sm:grid-cols-3"
        items={[
          { label: 'Заявитель', value: <a className="text-brand" href={`tel:${claim.requester_phone}`}>{claim.requester_phone}</a> },
          { label: 'Способ проверки', value: METHOD_LABELS[claim.verification_method] },
          { label: 'Создана', value: formatDateTime(claim.created_at) },
          ...(claim.requester_comment ? [{ label: 'Комментарий заявителя', value: claim.requester_comment }] : []),
          ...(claim.decision_comment ? [{ label: 'Комментарий к решению', value: claim.decision_comment }] : []),
          ...(claim.decided_at ? [{ label: 'Рассмотрена', value: formatDateTime(claim.decided_at) }] : []),
        ]}
      />
      {claim.status === 'pending' && (
        <ModerationDecision
          approveLabel="Назначить владельцем"
          approveConfirm={{
            title: 'Назначить владельца?',
            description: `${claim.requester_phone} получит управление карточкой «${claim.point_name}», а карточка станет проверенной. Отменить это в панели нельзя.`,
          }}
          reasonRequired={false}
          reasonTemplates={REASONS}
          onDecide={decide}
        />
      )}
    </Card>
  );
}

export function ClaimsModeration({ items, total, status }: { items: Claim[]; total: number; status: ClaimStatus }) {
  return (
    <ModerationQueue
      items={items}
      total={total}
      pending={status === 'pending'}
      emptyText="Заявки приходят из публичных карточек сервисов."
      getKey={(claim) => claim.id}
      RequestCard={ClaimCard}
    />
  );
}
