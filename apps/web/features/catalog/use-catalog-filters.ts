"use client";

import { useSearchParams } from "next/navigation";
import { useCallback, useMemo } from "react";
import { EMPTY_FILTERS, parseFilters, serializeFilters, type CatalogFilters } from "./filters";

export type UpdateFilters = (patch: Partial<CatalogFilters>, mode?: "push" | "replace") => void;

/**
 * Filters live in the URL only, so links, Back and Forward always match the screen.
 * Next.js keeps useSearchParams in sync with the native History API without a server request.
 */
export function useCatalogFilters() {
  const searchParams = useSearchParams();
  const key = serializeFilters(parseFilters(new URLSearchParams(searchParams.toString())));
  const filters = useMemo(() => parseFilters(new URLSearchParams(key)), [key]);

  const update = useCallback<UpdateFilters>((patch, mode = "push") => {
    // The address bar is read directly: a render may be a step behind after quick clicks.
    const current = parseFilters(new URLSearchParams(window.location.search));
    let query = serializeFilters({ ...current, ...patch });
    if (query === serializeFilters(current)) return;
    // The view stays; the chosen service and the map position belong to the previous results,
    // unless the results follow the map.
    const shown = new URLSearchParams(window.location.search);
    const kept = new URLSearchParams();
    const keep = (name: string) => { const value = shown.get(name); if (value) kept.set(name, value); };
    if (shown.get("view") === "map") keep("view");
    if (patch.area) keep("point");
    if ({ ...current, ...patch }.area) keep("at");
    if (kept.size > 0) query += `${query && "&"}${kept}`;
    const url = query ? `${window.location.pathname}?${query}` : window.location.pathname;
    if (mode === "push") window.history.pushState(null, "", url);
    else window.history.replaceState(null, "", url);
  }, []);

  const reset = useCallback(() => update(EMPTY_FILTERS), [update]);

  return { filters, key, update, reset };
}

export type MapPosition = { latitude: number; longitude: number; zoom: number };

function parsePosition(value: string | null): MapPosition | null {
  const [latitude, longitude, zoom] = (value ?? "").split(",").map(Number);
  return Math.abs(latitude) <= 90 && Math.abs(longitude) <= 180 && zoom >= 1 && zoom <= 20 ? { latitude, longitude, zoom } : null;
}

/** What the map shows. It is in the URL too, so Back from a service returns to the same place. */
export function useMapUrl() {
  const params = useSearchParams();
  const position = params.get("at");

  const change = useCallback((patch: { view?: "map" | null; point?: string | null; at?: MapPosition }, mode: "push" | "replace" = "replace") => {
    const next = new URLSearchParams(window.location.search);
    for (const name of ["view", "point"] as const) {
      const value = patch[name];
      if (value) next.set(name, value);
      else if (value === null) next.delete(name);
    }
    if (patch.at) next.set("at", `${patch.at.latitude.toFixed(5)},${patch.at.longitude.toFixed(5)},${patch.at.zoom}`);
    const url = next.size > 0 ? `${window.location.pathname}?${next}` : window.location.pathname;
    if (mode === "push") window.history.pushState(null, "", url);
    else window.history.replaceState(null, "", url);
  }, []);

  return {
    view: params.get("view") === "map" ? "map" as const : "list" as const,
    pointId: params.get("point"),
    position: useMemo(() => parsePosition(position), [position]),
    change,
  };
}
