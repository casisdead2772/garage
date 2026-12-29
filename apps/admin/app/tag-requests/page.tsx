import type { Metadata } from 'next';
import { Suspense } from 'react';
import { AccessNotice } from '@/components/access-notice';
import { PageHeader } from '@/components/page-header';
import { CardsSkeleton } from '@/components/skeletons';
import { StatusTabs } from '@/components/status-tabs';
import { TagRequestsModeration } from '@/components/tag-requests-moderation';
import { loadAdminQueue } from '@/lib/admin-queue';
import { adminAccess } from '@/lib/auth';
import type { TagRequest, TagRequestStatus } from '@/lib/tag-requests';

export const metadata: Metadata = {
  title: 'Специализации и марки',
};

const TABS: { value: TagRequestStatus; label: string }[] = [
  { value: 'pending', label: 'На проверке' },
  { value: 'verified', label: 'Подтверждённые' },
  { value: 'rejected', label: 'Отклонённые' },
];

async function TagRequestsQueue({ status }: { status: TagRequestStatus }) {
  const nextPath = `/tag-requests?status=${status}`;
  const access = await adminAccess();
  if (access.status !== 'admin') return <AccessNotice access={access} nextPath={nextPath} />;
  const queue = await loadAdminQueue<TagRequest>('tag-requests', status, access.token);
  if (queue.status !== 'ok') return <AccessNotice access={queue} nextPath={nextPath} />;
  return <TagRequestsModeration items={queue.items} total={queue.total} status={status} />;
}

export default async function TagRequestsPage({ searchParams }: { searchParams: Promise<{ status?: string | string[] }> }) {
  const { status: requested } = await searchParams;
  const status = TABS.find((tab) => tab.value === requested)?.value ?? 'pending';

  return (
    <>
      <PageHeader title="Специализации и марки" description="Откройте ссылку и проверьте, что сервис действительно выполняет эти работы или обслуживает эту марку." />
      <StatusTabs path="/tag-requests" label="Статусы специализаций и марок" tabs={TABS} current={status} />
      <Suspense key={status} fallback={<CardsSkeleton />}>
        <TagRequestsQueue status={status} />
      </Suspense>
    </>
  );
}
