import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { AccessNotice } from '@/components/access-notice';
import { Breadcrumbs } from '@/components/breadcrumbs';
import { DetailList } from '@/components/detail-list';
import { PageHeader } from '@/components/page-header';
import { ServicePointEditor } from '@/components/service-point/service-point-editor';
import { ClaimStatusLabel, VerificationStatusLabel } from '@/components/status-labels';
import { Alert } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Card, SectionHeader } from '@/components/ui/card';
import { adminAccess } from '@/lib/auth';
import { CATEGORY_LABELS, isPossibleDuplicate } from '@/lib/auto-service-points';
import { externalUrl } from '@/lib/external-url';
import { formatDateTime } from '@/lib/format';
import { loadAdminPoint } from '@/lib/load-admin-point';

export const metadata: Metadata = {
  title: 'Карточка сервиса',
};

export default async function ServiceDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const access = await adminAccess();
  if (access.status !== 'admin') return <AccessNotice access={access} nextPath={`/services/${id}`} />;
  const page = await loadAdminPoint(id, access.token);
  if (!page) notFound();
  const { point, sources } = page;
  const name = point.name_ru || point.name;

  return (
    <>
      <Breadcrumbs current={name} />
      <PageHeader
        title={name}
        description={`${CATEGORY_LABELS[point.category]}, ${point.city}`}
        action={(
          <div className="flex flex-wrap gap-2">
            {!point.is_active && <Badge tone="danger">Скрыта</Badge>}
            <ClaimStatusLabel status={point.claim_status} />
            <VerificationStatusLabel status={point.verification_status} />
          </div>
        )}
      />

      <div className="grid gap-5">
        {isPossibleDuplicate(point) && (
          <Alert tone="warning" title="Возможный дубль">Сверьте адрес и телефон с похожими карточками. Лишнюю можно скрыть.</Alert>
        )}
        <ServicePointEditor key={point.id} page={page} />
        <Card>
          <SectionHeader title="Источник данных" description="Только для чтения." className="mb-5" />
          <div className="grid gap-5">
            {sources.map((source) => {
              const url = externalUrl(source.url);
              return (
                <DetailList key={`${source.source}/${source.external_id}`} className="sm:grid-cols-3" items={[
                  { label: 'Источник', value: source.attribution || source.source },
                  { label: 'Лицензия', value: source.license || '—' },
                  { label: 'Получено', value: formatDateTime(source.retrieved_at) },
                  ...(url ? [{ label: 'Ссылка', value: <a className="font-semibold text-brand" href={url} target="_blank" rel="noreferrer">Открыть исходную запись</a> }] : []),
                ]} />
              );
            })}
            <DetailList className="sm:grid-cols-3" items={[
              { label: 'ID', value: <span className="break-all">{point.id}</span> },
              { label: 'Создана', value: formatDateTime(point.created_at) },
              { label: 'Изменена на момент открытия', value: formatDateTime(point.updated_at) },
            ]} />
          </div>
        </Card>
      </div>
    </>
  );
}
