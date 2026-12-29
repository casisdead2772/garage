import type { Metadata } from 'next';
import { Suspense } from 'react';
import { AccessNotice } from '@/components/access-notice';
import { PageHeader } from '@/components/page-header';
import { CardsSkeleton } from '@/components/skeletons';
import { StatusTabs } from '@/components/status-tabs';
import { TagAliases } from '@/components/tag-aliases';
import { adminAccess } from '@/lib/auth';
import { loadAliasTags, type AliasTagKind } from '@/lib/tag-aliases';

export const metadata: Metadata = {
  title: 'Слова для поиска',
};

const TABS: { value: AliasTagKind; label: string }[] = [
  { value: 'specialization', label: 'Работы' },
  { value: 'vehicle_make', label: 'Марки' },
];

async function AliasList({ kind }: { kind: AliasTagKind }) {
  const nextPath = `/synonyms?status=${kind}`;
  const access = await adminAccess();
  if (access.status !== 'admin') return <AccessNotice access={access} nextPath={nextPath} />;
  const tags = await loadAliasTags(access.token);
  if (tags.status !== 'ok') return <AccessNotice access={tags} nextPath={nextPath} />;
  return <TagAliases tags={tags.items.filter((tag) => tag.kind === kind)} />;
}

export default async function SynonymsPage({ searchParams }: { searchParams: Promise<{ status?: string | string[] }> }) {
  const { status: requested } = await searchParams;
  const kind = TABS.find((tab) => tab.value === requested)?.value ?? 'specialization';

  return (
    <>
      <PageHeader title="Слова для поиска" description="Как ещё люди называют работы и марки. Регистр, ё и небольшие опечатки поиск учитывает сам." />
      <StatusTabs path="/synonyms" label="Работы или марки" tabs={TABS} current={kind} />
      <Suspense key={kind} fallback={<CardsSkeleton />}>
        <AliasList kind={kind} />
      </Suspense>
    </>
  );
}
