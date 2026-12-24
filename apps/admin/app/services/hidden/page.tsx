import { EyeOff } from 'lucide-react';
import type { Metadata } from 'next';
import Link from 'next/link';
import { AccessNotice } from '@/components/access-notice';
import { Breadcrumbs } from '@/components/breadcrumbs';
import { PageHeader } from '@/components/page-header';
import { ClaimStatusLabel } from '@/components/status-labels';
import { EmptyState } from '@/components/ui/states';
import { adminAccess } from '@/lib/auth';
import { formatDateTime } from '@/lib/format';
import { listHiddenPoints } from '@/lib/load-admin-point';

export const metadata: Metadata = {
  title: 'Скрытые сервисы',
};

export default async function HiddenServicesPage() {
  const access = await adminAccess();
  if (access.status !== 'admin') return <AccessNotice access={access} nextPath="/services/hidden" />;
  const points = await listHiddenPoints(access.token);

  return (
    <>
      <Breadcrumbs current="Скрытые" />
      <PageHeader title="Скрытые сервисы" description="Их нет в каталоге и поиске. Чтобы вернуть сервис, откройте карточку и включите показ." />
      {points.length === 0 ? (
        <EmptyState icon={<EyeOff className="size-6" />} title="Скрытых сервисов нет" description="Скрыть закрывшийся сервис можно в его карточке." />
      ) : (
        <ul className="overflow-hidden rounded-2xl border border-line bg-white">
          {points.map((point) => (
            <li key={point.id} className="relative flex flex-wrap items-center gap-3 border-b border-line p-4 transition-colors last:border-b-0 hover:bg-canvas sm:px-6">
              <div className="min-w-0 flex-1 basis-60">
                <Link className="break-words font-semibold text-ink no-underline after:absolute after:inset-0 hover:text-brand" href={`/services/${point.id}`} prefetch={false}>
                  {point.name_ru || point.name}
                </Link>
                <p className="mt-1 break-words text-sm text-muted">{point.address || 'Адрес не указан'}</p>
              </div>
              <p className="text-sm text-muted">Изменена {formatDateTime(point.updated_at)}</p>
              <ClaimStatusLabel status={point.claim_status} />
            </li>
          ))}
        </ul>
      )}
    </>
  );
}
