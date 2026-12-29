import { ArrowRight, ServerOff } from 'lucide-react';
import Link from 'next/link';
import { Suspense } from 'react';
import { PageHeader } from '@/components/page-header';
import { RetryButton } from '@/components/retry-button';
import { CardsSkeleton } from '@/components/skeletons';
import { SystemStatus } from '@/components/system-status';
import { Card, SectionHeader } from '@/components/ui/card';
import { EmptyState } from '@/components/ui/states';
import { loadAdminQueue } from '@/lib/admin-queue';
import {
  CATEGORY_LABELS,
  isPossibleDuplicate,
  listAutoServicePoints,
  type AutoServicePoint,
} from '@/lib/auto-service-points';
import { adminAccess } from '@/lib/auth';

const linkRow = 'flex min-h-12 items-center justify-between gap-4 rounded-xl px-3 text-sm font-medium text-ink no-underline transition-colors hover:bg-canvas';

/** Shown to administrators only; everyone else sees the public catalog figures. */
async function ModerationSummary() {
  const access = await adminAccess();
  if (access.status !== 'admin') return null;
  const [appeals, claims, tags] = await Promise.all([
    loadAdminQueue('appeals', 'open', access.token, 1),
    loadAdminQueue('claims', 'pending', access.token, 1),
    loadAdminQueue('tag-requests', 'pending', access.token, 1),
  ]);
  const queues = [
    { href: '/appeals', label: 'Обращения о владении', queue: appeals },
    { href: '/claims', label: 'Заявки на владение', queue: claims },
    { href: '/tag-requests', label: 'Специализации и марки', queue: tags },
  ];
  return (
    <Card>
      <SectionHeader title="Ждут решения" className="mb-3" />
      <ul className="-mx-3">
        {queues.map(({ href, label, queue }) => (
          <li key={href}>
            <Link className={linkRow} href={href} prefetch={false}>
              {label}
              <strong>{queue.status === 'ok' ? queue.total : 'нет данных'}</strong>
            </Link>
          </li>
        ))}
      </ul>
    </Card>
  );
}

async function CatalogSummary() {
  let points: AutoServicePoint[];
  try {
    // Shorter than the container healthcheck, which requests this page.
    points = await listAutoServicePoints({}, 4000);
  } catch {
    return (
      <EmptyState icon={<ServerOff className="size-6" />} title="Данные каталога недоступны"
        description="Сервер не ответил вовремя или вернул ошибку." action={<RetryButton />} />
    );
  }

  const count = (matches: (point: AutoServicePoint) => boolean) => points.filter(matches).length;
  const metrics = [
    { label: 'Всего сервисов', value: points.length, href: '/services' },
    { label: 'С телефоном', value: count((point) => Boolean(point.phone)), href: '/services?has_phone=true' },
    { label: 'Проверено', value: count((point) => point.verification_status === 'verified'), href: '/services?verification=verified' },
    { label: 'С владельцем', value: count((point) => point.claim_status === 'claimed'), href: '/services?claim=claimed' },
  ];

  return (
    <div className="grid gap-5">
      <ul className="grid grid-cols-2 gap-3 sm:gap-5 lg:grid-cols-4">
        {metrics.map(({ label, value, href }) => (
          <li key={label}>
            <Link className="block h-full rounded-2xl border border-line bg-white p-5 text-ink no-underline transition-colors hover:border-brand/30" href={href} prefetch={false}>
              <span className="block text-sm text-muted">{label}</span>
              <strong className="mt-2 block text-3xl font-bold tracking-[-0.03em]">{value}</strong>
            </Link>
          </li>
        ))}
      </ul>
      <div className="grid gap-5 lg:grid-cols-2">
        <Card>
          <SectionHeader title="По категориям" className="mb-3" />
          <ul className="-mx-3">
            {Object.entries(CATEGORY_LABELS).map(([category, label]) => (
              <li key={category}>
                <Link className={linkRow} href={`/services?category=${category}`} prefetch={false}>
                  {label}
                  <strong>{count((point) => point.category === category)}</strong>
                </Link>
              </li>
            ))}
          </ul>
        </Card>
        <Card>
          <SectionHeader title="Возможные дубли" description="Автоматически карточки не объединяются, каждое совпадение проверяют вручную." />
          <p className="mt-5 text-4xl font-bold tracking-[-0.03em]">{count(isPossibleDuplicate)}</p>
          <Link className="mt-3 inline-flex min-h-11 items-center gap-2 text-sm font-semibold text-brand" href="/services?duplicates=only" prefetch={false}>
            Показать карточки<ArrowRight className="size-4" aria-hidden="true" />
          </Link>
        </Card>
      </div>
    </div>
  );
}

/** The container healthcheck expects 200 here without a session and with the API down. */
export default function DashboardPage() {
  return (
    <>
      <PageHeader title="Дашборд" />
      <div className="grid gap-5">
        <Suspense fallback={null}><ModerationSummary /></Suspense>
        <Suspense fallback={<CardsSkeleton count={2} className="h-40" />}><CatalogSummary /></Suspense>
        <Card>
          <SectionHeader title="Состояние системы" className="mb-4" />
          <Suspense fallback={<CardsSkeleton count={1} className="h-12" />}><SystemStatus /></Suspense>
        </Card>
      </div>
    </>
  );
}
