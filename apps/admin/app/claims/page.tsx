import type { Metadata } from 'next';
import { Suspense } from 'react';
import { AccessNotice } from '@/components/access-notice';
import { ClaimsModeration } from '@/components/claims-moderation';
import { PageHeader } from '@/components/page-header';
import { CardsSkeleton } from '@/components/skeletons';
import { StatusTabs } from '@/components/status-tabs';
import { loadAdminQueue } from '@/lib/admin-queue';
import { adminAccess } from '@/lib/auth';
import type { Claim, ClaimStatus } from '@/lib/claims';

export const metadata: Metadata = {
  title: 'Заявки на владение',
};

const TABS: { value: ClaimStatus; label: string }[] = [
  { value: 'pending', label: 'На проверке' },
  { value: 'approved', label: 'Одобренные' },
  { value: 'rejected', label: 'Отклонённые' },
];

async function ClaimsQueue({ status }: { status: ClaimStatus }) {
  const nextPath = `/claims?status=${status}`;
  const access = await adminAccess();
  if (access.status !== 'admin') return <AccessNotice access={access} nextPath={nextPath} />;
  const queue = await loadAdminQueue<Claim>('claims', status, access.token);
  if (queue.status !== 'ok') return <AccessNotice access={queue} nextPath={nextPath} />;
  return <ClaimsModeration items={queue.items} total={queue.total} status={status} />;
}

export default async function ClaimsPage({ searchParams }: { searchParams: Promise<{ status?: string | string[] }> }) {
  const { status: requested } = await searchParams;
  const status = TABS.find((tab) => tab.value === requested)?.value ?? 'pending';

  return (
    <>
      <PageHeader title="Заявки на владение" description="Проверьте, что заявитель действительно представляет сервис. Владелец сможет менять карточку." />
      <StatusTabs path="/claims" label="Статусы заявок" tabs={TABS} current={status} />
      <Suspense key={status} fallback={<CardsSkeleton />}>
        <ClaimsQueue status={status} />
      </Suspense>
    </>
  );
}
