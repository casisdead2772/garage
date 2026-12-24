import { Skeleton } from '@/components/ui/states';

/** Placeholder for stacked cards. The label is read by screen readers only. */
export function CardsSkeleton({ count = 3, className = 'h-56' }: { count?: number; className?: string }) {
  return (
    <div className="grid gap-4" role="status">
      <span className="sr-only">Загружаем…</span>
      {Array.from({ length: count }, (_, index) => <Skeleton key={index} className={`rounded-2xl ${className}`} />)}
    </div>
  );
}

export function FormPageSkeleton() {
  return (
    <>
      <Skeleton className="mb-8 mt-12 h-9 w-2/3 max-w-md" />
      <CardsSkeleton className="h-72" />
    </>
  );
}
