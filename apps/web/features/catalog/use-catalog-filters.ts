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
    const query = serializeFilters({ ...current, ...patch });
    if (query === serializeFilters(current)) return;
    const url = query ? `${window.location.pathname}?${query}` : window.location.pathname;
    if (mode === "push") window.history.pushState(null, "", url);
    else window.history.replaceState(null, "", url);
  }, []);

  const reset = useCallback(() => update(EMPTY_FILTERS), [update]);

  return { filters, key, update, reset };
}
