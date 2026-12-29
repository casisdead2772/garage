import type { ComponentProps } from "react";
import { appConfig } from "@/config/app";
import { cn } from "@/lib/cn";

/** Registration plate: a white field with the blue country strip. */
export function Plate({ size = "md", className, children, ...props }: ComponentProps<"span"> & { size?: "md" | "lg" }) {
  return (
    <span className={cn("inline-flex max-w-full items-stretch overflow-hidden border-ink bg-white text-ink", size === "lg" ? "rounded-xl border-4" : "rounded-md border-2", className)} {...props}>
      <span className={cn("flex items-end bg-plate font-bold leading-none text-white", size === "lg" ? "px-3 pb-2 text-lg" : "px-1.5 pb-0.5 text-[10px]")} aria-hidden="true">{appConfig.regional.countryCode}</span>
      <span className={cn("min-w-0 break-words font-bold tracking-wide", size === "lg" ? "px-6 py-2 text-6xl leading-tight" : "px-2.5 py-0.5 text-lg leading-7")}>{children}</span>
    </span>
  );
}
