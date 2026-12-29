import type { ComponentProps, ReactNode } from "react";
import { cn } from "@/lib/cn";

export function Card({ className, ...props }: ComponentProps<"section">) {
  return <section className={cn("min-w-0 rounded-2xl border border-line bg-white p-5 sm:p-6", className)} {...props} />;
}

export function SectionHeader({ title, description, eyebrow, icon, action, className, as: Heading = "h2" }: {
  title: ReactNode;
  description?: ReactNode;
  eyebrow?: ReactNode;
  icon?: ReactNode;
  action?: ReactNode;
  className?: string;
  as?: "h1" | "h2" | "h3";
}) {
  return (
    <div className={cn("flex flex-wrap items-start justify-between gap-4", className)}>
      <div className="flex min-w-0 items-start gap-3">
        {icon && <span className="inline-flex size-10 shrink-0 items-center justify-center rounded-xl bg-brand-soft text-brand" aria-hidden="true">{icon}</span>}
        <div className="min-w-0">
          {eyebrow && <p className="mb-1 text-sm font-semibold text-brand">{eyebrow}</p>}
          <Heading className={cn("font-bold tracking-[-0.025em] text-ink", Heading === "h1" ? "text-3xl sm:text-4xl" : Heading === "h2" ? "text-xl" : "text-base")}>{title}</Heading>
          {description && <p className="mt-1.5 max-w-2xl text-sm leading-6 text-muted">{description}</p>}
        </div>
      </div>
      {action}
    </div>
  );
}
