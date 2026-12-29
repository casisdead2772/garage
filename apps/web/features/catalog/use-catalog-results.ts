"use client";

import { keepPreviousData, useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { apiRequest } from "@/lib/api-client";
import type { TagListResponse } from "@/lib/auto-service-points";
import { CATALOG_PAGE_SIZE } from "./page-size";
import { serializeFilters, type CatalogFilters } from "./filters";
import type { CatalogItem, CatalogPage } from "./search-types";

/** The most the API returns at once. */
const MAP_POINT_LIMIT = 1000;
const DICTIONARY_STALE_MS = 10 * 60_000;

function fetchPoints(filtersKey: string, limit: number, cursor: string | null, signal: AbortSignal) {
  const params = new URLSearchParams(filtersKey);
  params.set("limit", String(limit));
  if (cursor) params.set("cursor", cursor);
  return apiRequest<CatalogPage>(`/api/auto-service-points?${params}`, {
    signal,
    messages: { 400: "Каталог не принял такие фильтры. Измените или сбросьте их" },
  });
}

export type InitialCatalogPage = {
  key: string;
  page: CatalogPage;
};

export function useCatalogList(filtersKey: string, initial: InitialCatalogPage | null, renderedAt: number) {
  const query = useInfiniteQuery({
    queryKey: ["catalog", "list", filtersKey],
    queryFn: ({ pageParam, signal }) => fetchPoints(filtersKey, CATALOG_PAGE_SIZE, pageParam, signal),
    initialPageParam: null as string | null,
    getNextPageParam: (page) => page.next_cursor,
    initialData: initial?.key === filtersKey ? { pages: [initial.page], pageParams: [null] } : undefined,
    initialDataUpdatedAt: renderedAt,
    placeholderData: keepPreviousData,
  });

  // Ranking can shift between page requests, so a point may come twice.
  const items = useMemo(() => {
    const byId = new Map<string, CatalogItem>();
    for (const page of query.data?.pages ?? []) for (const item of page.items) if (!byId.has(item.id)) byId.set(item.id, item);
    return [...byId.values()];
  }, [query.data]);

  return { query, items, first: query.data?.pages[0], total: query.data?.pages[0]?.total ?? 0 };
}

/**
 * The list is paged, but the map must show every match. When the first page is not the whole result,
 * the rest is requested separately, and only while the map is on screen. The list may follow the visible
 * part of the map; the map itself always has the services around it, so moving it shows them at once.
 */
export function useMapPoints({ filters, active, list }: {
  filters: CatalogFilters;
  active: boolean;
  list: ReturnType<typeof useCatalogList>;
}) {
  // Checked by data, not by status: a failed "load more" keeps the pages already loaded.
  const firstPage = list.query.isPlaceholderData ? undefined : list.query.data?.pages[0];
  const incomplete = filters.area !== null || Boolean(firstPage?.next_cursor);
  const filtersKey = serializeFilters({ ...filters, area: null });
  const query = useQuery({
    queryKey: ["catalog", "map", filtersKey],
    queryFn: ({ signal }) => fetchPoints(filtersKey, MAP_POINT_LIMIT, null, signal),
    enabled: active && incomplete,
  });

  const all = incomplete ? query.data?.items : undefined;
  const points = useMemo(() => {
    if (!all) return list.items;
    const known = new Set(all.map((point) => point.id));
    const extra = list.items.filter((point) => !known.has(point.id));
    return extra.length > 0 ? [...all, ...extra] : all;
  }, [all, list.items]);

  return {
    points,
    /** Points of the current filters are still on the way; the map keeps the previous ones. */
    updating: firstPage || filters.area ? incomplete && query.isPending : !list.query.isError,
    total: all ? query.data?.total ?? 0 : list.total,
    failed: incomplete && query.isError,
    retry: query.refetch,
  };
}

/** Names of works and vehicle makes. Loaded when the panel opens or when a selected slug needs a name. */
export function useCatalogDictionary(name: "specialization-tags" | "vehicle-makes", enabled: boolean) {
  return useQuery({
    queryKey: ["catalog", name],
    queryFn: ({ signal }) => apiRequest<TagListResponse>(`/api/${name}`, { signal }),
    staleTime: DICTIONARY_STALE_MS,
    enabled,
  });
}
