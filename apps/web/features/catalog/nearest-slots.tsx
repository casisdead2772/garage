"use client";

import { useQueries, useQuery } from "@tanstack/react-query";
import { CalendarCheck } from "lucide-react";
import { appConfig } from "@/config/app";
import { apiRequest } from "@/lib/api-client";
import { formatTime, resolveTimeZone, zonedDateKey } from "@/lib/booking-time";
import type { CatalogItem, CatalogPage } from "./search-types";

export type NearestSlot = {
  auto_service_point_id: string;
  starts_at: string;
  ends_at: string;
  time_zone: string;
  /** "day": the car can be left on that day without choosing an hour. */
  kind: "time" | "day";
  drop_off_until: string | null;
};

const STALE_MS = 60_000;
const DAY_MS = 24 * 60 * 60_000;
/** One long job must not hide the free time of the other services on the page. */
const MAX_SHARED_MINUTES = 240;

function nearestQuery(items: CatalogItem[]) {
  const ids = items.filter((item) => item.online_booking === "slots" || item.online_booking === "both" || item.day_booking).map((item) => item.id);
  // The longest of the offers on the cards, so that the time shown suits every one of them.
  const minutes = Math.max(0, ...items.map((item) => item.matched_offers[0]?.duration_minutes ?? 0));
  const params = new URLSearchParams({ ids: ids.join(",") });
  if (minutes > 0 && minutes <= MAX_SHARED_MINUTES) params.set("duration_minutes", String(minutes));
  const search = params.toString();
  return {
    queryKey: ["catalog", "nearest", search],
    queryFn: ({ signal }: { signal: AbortSignal }) => apiRequest<{ items: NearestSlot[] }>(`/api/auto-service-points/nearest-slots?${search}`, { signal }),
    enabled: ids.length > 0,
    staleTime: STALE_MS,
  };
}

/** One request for each loaded page. Without an answer the cards simply do not show the time. */
export function useNearestSlots(pages: CatalogPage[]): Map<string, NearestSlot> {
  return useQueries({
    queries: pages.map((page) => nearestQuery(page.items)),
    combine: (results) => new Map(results.flatMap(({ data }) => data?.items ?? []).map((slot) => [slot.auto_service_point_id, slot])),
  });
}

/** The service chosen on the map may be outside the loaded pages. */
export function useNearestSlot(item: CatalogItem | null): NearestSlot | undefined {
  return useQuery(nearestQuery(item ? [item] : [])).data?.items[0];
}

function dayLabel(value: string, timeZone: string): string {
  const now = Date.now();
  const date = zonedDateKey(value, timeZone);
  if (date === zonedDateKey(new Date(now).toISOString(), timeZone)) return "сегодня";
  if (date === zonedDateKey(new Date(now + DAY_MS).toISOString(), timeZone)) return "завтра";
  return new Intl.DateTimeFormat(appConfig.regional.locale, { weekday: "short", day: "numeric", month: "long", timeZone }).format(new Date(value));
}

export function NearestSlotText({ slot }: { slot: NearestSlot }) {
  const timeZone = resolveTimeZone(slot.time_zone, appConfig.regional.timeZone);
  const day = dayLabel(slot.starts_at, timeZone);
  return (
    <p className="mt-1 flex items-start gap-1.5 text-sm leading-6 text-ink">
      <CalendarCheck className="mt-1 size-4 shrink-0 text-brand" aria-hidden="true" />
      <span>{slot.kind === "day" ? `Ближайший день: ${day}` : `Ближайшее время: ${day}, ${formatTime(slot.starts_at, timeZone)}`}</span>
    </p>
  );
}
