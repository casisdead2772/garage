import { ChevronRight } from 'lucide-react';
import Link from 'next/link';

/** Path from the services list to the current page. */
export function Breadcrumbs({ current }: { current: string }) {
  return (
    <nav className="mb-3 flex min-w-0 items-center gap-2 text-sm text-muted" aria-label="Хлебные крошки">
      <Link className="inline-flex min-h-11 items-center font-semibold text-brand no-underline hover:underline" href="/services" prefetch={false}>Сервисы</Link>
      <ChevronRight className="size-4 shrink-0" aria-hidden="true" />
      <span className="truncate" aria-current="page">{current}</span>
    </nav>
  );
}
