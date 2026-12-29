import type { ReactNode } from 'react';

export function DetailList({ items, className = 'sm:grid-cols-2' }: {
  items: readonly { label: string; value: ReactNode }[];
  className?: string;
}) {
  return (
    <dl className={`grid gap-4 ${className}`}>
      {items.map(({ label, value }) => (
        <div key={label} className="min-w-0">
          <dt className="text-xs font-medium text-muted">{label}</dt>
          <dd className="mt-1 whitespace-pre-line break-words text-sm font-medium leading-6 text-ink">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
