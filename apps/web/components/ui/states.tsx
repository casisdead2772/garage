import { LoaderCircle } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { cn } from "@/lib/cn";

export function Skeleton({ className, ...props }: ComponentProps<"div">) {
  return <div className={cn("animate-pulse rounded-xl bg-line/70", className)} aria-hidden="true" {...props} />;
}

export function Spinner({ label = "Загружаем…", className }: { label?: string; className?: string }) {
  return (
    <p className={cn("flex items-center justify-center gap-2 py-8 text-sm text-muted", className)} role="status">
      <LoaderCircle className="size-5 animate-spin text-brand" aria-hidden="true" />
      {label}
    </p>
  );
}

export function EmptyState({ icon, title, description, action, className }: {
  icon?: ReactNode;
  title: ReactNode;
  description?: ReactNode;
  action?: ReactNode;
  className?: string;
}) {
  return (
    <div className={cn("flex flex-col items-center rounded-2xl border border-dashed border-line bg-canvas/60 px-6 py-10 text-center", className)}>
      {icon && <span className="mb-4 inline-flex size-12 items-center justify-center rounded-2xl bg-brand-soft text-brand" aria-hidden="true">{icon}</span>}
      <p className="text-base font-bold text-ink">{title}</p>
      {description && <p className="mt-2 max-w-md text-sm leading-6 text-muted">{description}</p>}
      {action && <div className="mt-5">{action}</div>}
    </div>
  );
}
