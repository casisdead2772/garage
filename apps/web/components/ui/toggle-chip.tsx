import type { ComponentProps } from "react";
import { cn } from "@/lib/cn";

export function ToggleChip({ pressed, className, ...props }: ComponentProps<"button"> & { pressed: boolean }) {
  return (
    <button
      type="button"
      aria-pressed={pressed}
      className={cn("inline-flex min-h-11 items-center gap-1.5 rounded-full border px-3.5 py-2 text-sm font-medium transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-plate focus-visible:ring-offset-2 disabled:opacity-55", pressed ? "border-brand bg-brand text-white hover:bg-brand-dark" : "border-line bg-white text-ink hover:border-brand/30 hover:bg-brand-soft", className)}
      {...props}
    />
  );
}
