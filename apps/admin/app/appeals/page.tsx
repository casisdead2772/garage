import type { Metadata } from 'next';
import { Suspense } from 'react';
import { AccessNotice } from '@/components/access-notice';
import { AppealsModeration } from '@/components/appeals-moderation';
import { PageHeader } from '@/components/page-header';
import { CardsSkeleton } from '@/components/skeletons';
import { StatusTabs } from '@/components/status-tabs';
import { loadAdminQueue } from '@/lib/admin-queue';
import type { Appeal, AppealTab } from '@/lib/appeals';
import { adminAccess } from '@/lib/auth';

export const metadata: Metadata = {
  title: 'Обращения о владении',
};

const TABS: { value: AppealTab; label: string }[] = [
  { value: 'open', label: 'Открытые' },
  { value: 'approved', label: 'Переданные' },
  { value: 'declined', label: 'Отклонённые' },
];

async function AppealsQueue({ tab }: { tab: AppealTab }) {
  const nextPath = `/appeals?status=${tab}`;
  const access = await adminAccess();
  if (access.status !== 'admin') return <AccessNotice access={access} nextPath={nextPath} />;
  const queue = await loadAdminQueue<Appeal>('appeals', tab, access.token);
  if (queue.status !== 'ok') return <AccessNotice access={queue} nextPath={nextPath} />;
  return <AppealsModeration items={queue.items} total={queue.total} tab={tab} />;
}

export default async function AppealsPage({ searchParams }: { searchParams: Promise<{ status?: string | string[] }> }) {
  const { status: requested } = await searchParams;
  const tab = TABS.find((item) => item.value === requested)?.value ?? 'open';

  return (
    <>
      <PageHeader title="Обращения о владении" description="Люди без доступа к номеру сервиса присылают документы. Владелец меняется только вашим решением." />
      <StatusTabs path="/appeals" label="Статусы обращений" tabs={TABS} current={tab} />
      <Suspense key={tab} fallback={<CardsSkeleton />}>
        <AppealsQueue tab={tab} />
      </Suspense>
    </>
  );
}
