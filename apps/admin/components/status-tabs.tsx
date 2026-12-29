import Link from 'next/link';
import { cn } from '@/lib/cn';

export function StatusTabs({ path, label, tabs, current }: {
  path: string;
  label: string;
  tabs: readonly { value: string; label: string }[];
  current: string;
}) {
  return (
    <nav className="mb-6 flex gap-1 overflow-x-auto rounded-2xl border border-line bg-white p-1 sm:w-fit" aria-label={label}>
      {tabs.map((tab) => (
        <Link
          key={tab.value}
          href={`${path}?status=${tab.value}`}
          prefetch={false}
          aria-current={tab.value === current ? 'page' : undefined}
          className={cn(
            'inline-flex min-h-11 flex-1 items-center justify-center whitespace-nowrap rounded-xl px-3 text-sm font-semibold no-underline transition-colors sm:px-5',
            tab.value === current ? 'bg-brand-soft text-brand-dark' : 'text-muted hover:bg-canvas hover:text-ink',
          )}
        >
          {tab.label}
        </Link>
      ))}
    </nav>
  );
}
