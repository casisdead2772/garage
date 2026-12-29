"use client";

import { useSyncExternalStore } from "react";
import type { OpeningHoursRule } from "@/lib/auto-service-points";
import { cn } from "@/lib/cn";
import { openingState } from "@/lib/opening-state";

const MINUTE = 60_000;

function subscribe(onChange: () => void) {
  const timer = window.setInterval(onChange, 15_000);
  return () => window.clearInterval(timer);
}

/** Open or closed right now, on the service's own clock. Renders nothing without a structured schedule. */
export default function OpenStatus({ rules, timeZone, renderedAt, className }: {
  rules: OpeningHoursRule[] | undefined;
  timeZone: string;
  /** Server render time, used until hydration. */
  renderedAt: number;
  className?: string;
}) {
  const minute = useSyncExternalStore(
    subscribe,
    () => Math.floor(Date.now() / MINUTE),
    () => Math.floor(renderedAt / MINUTE),
  );
  const state = openingState(rules, timeZone, minute * MINUTE);
  if (!state) return null;

  const tone = !state.open ? "text-muted" : state.closingSoon ? "text-warning" : "text-success";
  return (
    <span className={cn("inline-flex items-center gap-2 font-semibold", tone, className)}>
      <span className={cn("size-2 shrink-0 rounded-full", state.open ? "bg-current" : "border-2 border-current")} aria-hidden="true" />
      {state.label}
    </span>
  );
}
