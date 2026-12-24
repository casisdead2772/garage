import { ChevronLeft, ChevronRight } from 'lucide-react';
import Link from 'next/link';
import { ClaimStatusLabel, VerificationStatusLabel } from '@/components/status-labels';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { CATEGORY_LABELS, displayName, isPossibleDuplicate, type AutoServicePoint } from '@/lib/auto-service-points';
import { servicesHref, type ServiceFilters } from '@/lib/service-filters';

const PAGE_SIZE = 50;

function PageLink({ href, label, children }: { href: string | null; label: string; children: React.ReactNode }) {
  if (!href) return <Button variant="secondary" size="icon" aria-label={label} disabled>{children}</Button>;
  return <Button asChild variant="secondary" size="icon"><Link href={href} prefetch={false} aria-label={label}>{children}</Link></Button>;
}

/** One list for all widths: stacked cards on a phone, aligned columns on a desktop. */
export function ServiceList({ points, filters, page }: { points: AutoServicePoint[]; filters: ServiceFilters; page: number }) {
  const pageCount = Math.ceil(points.length / PAGE_SIZE);
  const current = Math.min(page, pageCount);
  const start = (current - 1) * PAGE_SIZE;
  const visible = points.slice(start, start + PAGE_SIZE);

  return (
    <>
      <p className="mb-3 text-sm text-muted" role="status">
        Найдено: <strong className="text-ink">{points.length}</strong>
        {pageCount > 1 && `, показаны ${start + 1}–${start + visible.length}`}
      </p>
      <ul className="overflow-hidden rounded-2xl border border-line bg-white">
        {visible.map((point) => (
          <li key={point.id} className="relative grid gap-3 border-b border-line p-4 transition-colors last:border-b-0 hover:bg-canvas sm:px-6 lg:grid-cols-[minmax(0,1fr)_9rem_11rem_19rem] lg:items-center lg:gap-5">
            <div className="min-w-0">
              {/* The link covers the whole row. */}
              <Link className="break-words font-semibold text-ink no-underline after:absolute after:inset-0 hover:text-brand" href={`/services/${point.id}`} prefetch={false}>
                {displayName(point)}
              </Link>
              <p className="mt-1 break-words text-sm text-muted">{point.address || 'Адрес не указан'}</p>
            </div>
            <p className="text-sm">{CATEGORY_LABELS[point.category]}</p>
            <p className="text-sm">
              {point.phone || <span className="text-muted">Нет телефона</span>}
              {!point.website && <span className="mt-1 block text-xs text-muted">Нет сайта</span>}
            </p>
            <div className="flex flex-wrap gap-2">
              <ClaimStatusLabel status={point.claim_status} />
              <VerificationStatusLabel status={point.verification_status} />
              {isPossibleDuplicate(point) && <Badge tone="warning">Возможный дубль</Badge>}
            </div>
          </li>
        ))}
      </ul>
      {pageCount > 1 && (
        <nav className="mt-5 flex items-center justify-center gap-4" aria-label="Страницы списка">
          <PageLink href={current > 1 ? servicesHref(filters, current - 1) : null} label="Предыдущая страница"><ChevronLeft className="size-5" aria-hidden="true" /></PageLink>
          <span className="text-sm font-medium">{current} из {pageCount}</span>
          <PageLink href={current < pageCount ? servicesHref(filters, current + 1) : null} label="Следующая страница"><ChevronRight className="size-5" aria-hidden="true" /></PageLink>
        </nav>
      )}
    </>
  );
}
