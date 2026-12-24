'use client';

import { FileText } from 'lucide-react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useState } from 'react';
import { toast } from 'sonner';
import { DetailList } from '@/components/detail-list';
import { ModerationDecision, type Decision } from '@/components/moderation-decision';
import { ModerationQueue } from '@/components/moderation-queue';
import { RequestError } from '@/components/request-error';
import { Alert } from '@/components/ui/alert';
import { Badge, type BadgeTone } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { apiRequest } from '@/lib/api-client';
import { APPEAL_STATUS_LABELS, type Appeal, type AppealStatus, type AppealTab } from '@/lib/appeals';
import { formatDateTime } from '@/lib/format';

const TONES: Record<AppealStatus, BadgeTone> = { sent: 'warning', under_review: 'warning', approved: 'success', declined: 'danger' };

const REASONS = [
  'Документы не подтверждают связь с сервисом',
  'Документы не читаются, отправьте их ещё раз',
  'Текущий владелец подтвердил свои права',
];

const EVENT_LABELS: Record<string, string> = {
  sent: 'Обращение отправлено',
  owner_asked: 'Владельца попросили ответить',
  owner_responded: 'Владелец ответил',
  under_review: 'Взято в работу',
  approved: 'Сервис передан',
  declined: 'Обращение отклонено',
  created: 'Создал карточку',
  claimed_by_phone: 'Подтвердил владение кодом',
  claim_approved: 'Назначен владельцем по заявке',
  invited: 'Приглашение отправлено',
  invitation_revoked: 'Приглашение отменено',
  joined: 'Принял приглашение',
  role_changed: 'Роль изменена',
  removed: 'Доступ закрыт',
  left: 'Отказался от доступа',
  ownership_received: 'Получил сервис по обращению',
  ownership_lost: 'Перестал быть владельцем',
};

const ROLE_LABELS: Record<string, string> = { owner: 'владелец', manager: 'менеджер', staff: 'сотрудник' };

function formatSize(bytes: number): string {
  return bytes < 1024 * 1024 ? `${Math.max(1, Math.round(bytes / 1024))} КБ` : `${(bytes / 1024 / 1024).toFixed(1)} МБ`;
}

function History({ title, events }: { title: string; events: Appeal['history'] }) {
  if (events.length === 0) return null;
  return (
    <details className="rounded-xl border border-line px-4">
      <summary className="flex min-h-11 cursor-pointer items-center text-sm font-semibold">{title}</summary>
      <ol className="grid gap-3 pb-4 text-sm">
        {events.map((event, index) => (
          <li key={index}>
            <p>{EVENT_LABELS[event.event] ?? event.event}{event.role && `, ${ROLE_LABELS[event.role] ?? event.role}`}{event.actor && `: ${event.actor}`}</p>
            {event.comment && <p className="break-words text-muted">{event.comment}</p>}
            <p className="text-xs text-muted">{formatDateTime(event.created_at)}</p>
          </li>
        ))}
      </ol>
    </details>
  );
}

function OwnerSide({ appeal }: { appeal: Appeal }) {
  if (appeal.owner_phones.length === 0) return <Alert tone="info">Сейчас у сервиса нет владельца.</Alert>;
  const phones = appeal.owner_phones.join(', ');
  if (appeal.owner_response) return <Alert tone="info" title={`Владелец ${phones} ответил`}><p className="whitespace-pre-line break-words">{appeal.owner_response}</p></Alert>;
  if (!appeal.owner_deadline) return null;
  return (
    <Alert tone="warning" title={`Владелец ${phones} пока не ответил`}>
      {appeal.can_approve ? 'Время на ответ вышло, можно решать.' : `Передать сервис можно после его ответа или после ${formatDateTime(appeal.owner_deadline)}.`}
    </Alert>
  );
}

function AppealCard({ item: appeal, onDecided }: { item: Appeal; onDecided: () => void }) {
  const router = useRouter();
  const [taking, setTaking] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const open = appeal.status === 'sent' || appeal.status === 'under_review';
  const path = `/api/appeals/${encodeURIComponent(appeal.id)}`;

  async function decide(decision: Decision, comment: string) {
    await apiRequest(`${path}/${decision === 'approve' ? 'approve' : 'decline'}`, {
      method: 'POST',
      body: { version: appeal.version, comment },
      messages: { 409: 'Обращение изменилось, или у владельца ещё есть время ответить. Обновите очередь.' },
    });
    toast.success(decision === 'approve' ? `Сервис передан: ${appeal.point_name}` : `Обращение отклонено: ${appeal.point_name}`);
    onDecided();
  }

  async function take() {
    setTaking(true);
    setError(null);
    try {
      await apiRequest(`${path}/review`, { method: 'POST', body: { version: appeal.version, comment: '' } });
      router.refresh();
    } catch (reason) {
      setError(reason);
    } finally {
      setTaking(false);
    }
  }

  return (
    <Card>
      <div className="mb-5 flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <h2 className="break-words text-lg font-bold tracking-[-0.02em]">
            <Link className="text-ink underline-offset-4 hover:text-brand hover:underline" href={`/services/${appeal.point_id}`} prefetch={false}>{appeal.point_name}</Link>
          </h2>
          <p className="mt-1 text-sm text-muted">{appeal.point_address}</p>
        </div>
        <Badge tone={TONES[appeal.status]}>{APPEAL_STATUS_LABELS[appeal.status]}</Badge>
      </div>
      <div className="grid gap-5">
        <DetailList className="sm:grid-cols-3" items={[
          { label: 'Заявитель', value: <a className="text-brand" href={`tel:${appeal.applicant_phone}`}>{appeal.applicant_phone}</a> },
          { label: 'Кем работает', value: appeal.position },
          { label: 'Отправлено', value: formatDateTime(appeal.created_at) },
          ...(appeal.decided_at ? [{ label: 'Решение принято', value: formatDateTime(appeal.decided_at) }] : []),
        ]} />
        <DetailList className="" items={[
          { label: 'Что пишет заявитель', value: appeal.comment },
          ...(appeal.decision_comment ? [{ label: 'Комментарий к решению', value: appeal.decision_comment }] : []),
        ]} />
        <div>
          <p className="mb-2 text-xs font-medium text-muted">Документы</p>
          {appeal.documents.length === 0 && <p className="text-sm">Удалены: их храним 90 дней после решения.</p>}
          <ul className="grid gap-2 sm:grid-cols-2">
            {appeal.documents.map((document) => (
              <li key={document.id}>
                <a className="flex min-h-12 items-center gap-3 rounded-xl border border-line px-4 py-2 text-sm font-semibold text-ink no-underline hover:border-brand/30"
                  href={`${path}/documents/${encodeURIComponent(document.id)}`} download>
                  <FileText className="size-5 shrink-0 text-brand" aria-hidden="true" />
                  <span className="min-w-0 flex-1 truncate">{document.name}</span>
                  <span className="font-normal text-muted">{formatSize(document.size_bytes)}</span>
                </a>
              </li>
            ))}
          </ul>
        </div>
        {open && <OwnerSide appeal={appeal} />}
        <History title="История обращения" events={appeal.history} />
        <History title="История доступа к сервису" events={appeal.access_history} />
        {error !== null && <RequestError error={error} conflictAction={<Button variant="secondary" size="sm" className="min-h-11" onClick={() => router.refresh()}>Обновить очередь</Button>} />}
        {appeal.status === 'sent' && <Button variant="secondary" className="w-full sm:w-fit" loading={taking} onClick={take}>Взять в работу</Button>}
      </div>
      {open && (
        <ModerationDecision
          approveLabel="Передать сервис"
          approveDisabled={!appeal.can_approve}
          approveConfirm={{
            title: 'Передать сервис заявителю?',
            description: `${appeal.applicant_phone} станет владельцем «${appeal.point_name}».${appeal.owner_phones.length > 0 ? ` ${appeal.owner_phones.join(', ')} потеряет доступ.` : ''} Менеджеры и сотрудники останутся.`,
          }}
          reasonRequired
          reasonHint="Укажите причину, её увидит заявитель"
          reasonTemplates={REASONS}
          onDecide={decide}
        />
      )}
    </Card>
  );
}

export function AppealsModeration({ items, total, tab }: { items: Appeal[]; total: number; tab: AppealTab }) {
  return (
    <ModerationQueue
      items={items}
      total={total}
      pending={tab === 'open'}
      emptyText="Обращения приходят от людей, у которых нет доступа к номеру сервиса."
      getKey={(appeal) => appeal.id}
      RequestCard={AppealCard}
    />
  );
}
