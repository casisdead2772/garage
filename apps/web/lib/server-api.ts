import { cache } from "react";
import { appConfig } from "@/config/app";
import type { CatalogPage, PopularWork } from "@/features/catalog/search-types";
import type { AutoServicePoint, AutoServicePointListResponse } from "@/lib/auto-service-points";

const API_TIMEOUT_MS = 5000;
const CATALOG_TIMEOUT_MS = 3000;
const SITEMAP_REVALIDATE_SECONDS = 3600;

function apiUrl(path: string): string {
  return `${appConfig.api.internalUrl.replace(/\/+$/, "")}${path}`;
}

/** Deduplicated per request: metadata and the page ask for the same point. A malformed id is "not found". */
export const getAutoServicePoint = cache(async (id: string): Promise<AutoServicePoint | null> => {
  const response = await fetch(
    apiUrl(`/api/v1/auto-service-points/${encodeURIComponent(id)}`),
    { cache: "no-store", signal: AbortSignal.timeout(API_TIMEOUT_MS) },
  );
  if (response.status === 404 || response.status === 400) return null;
  if (!response.ok) throw new Error("Auto service point request failed");
  return (await response.json()) as AutoServicePoint;
});

/** First catalog page for the server render. Null lets the browser load it and show its own error state. */
export async function getCatalogPage(query: string, limit: number): Promise<CatalogPage | null> {
  const params = new URLSearchParams(query);
  params.set("limit", String(limit));
  try {
    const response = await fetch(apiUrl(`/api/v1/auto-service-points?${params}`), {
      cache: "no-store",
      signal: AbortSignal.timeout(CATALOG_TIMEOUT_MS),
    });
    return response.ok ? ((await response.json()) as CatalogPage) : null;
  } catch {
    return null;
  }
}

/** The most common works that at least one service offers. */
export async function getPopularWorks(limit: number): Promise<PopularWork[]> {
  try {
    const response = await fetch(apiUrl("/api/v1/dictionary/works"), { cache: "no-store", signal: AbortSignal.timeout(CATALOG_TIMEOUT_MS) });
    if (!response.ok) return [];
    const { items } = (await response.json()) as { items: (PopularWork & { sort_order: number; services_count: number })[] };
    return items
      .filter((work) => work.services_count > 0)
      .sort((a, b) => a.sort_order - b.sort_order)
      .slice(0, limit)
      .map(({ slug, name_ru }) => ({ slug, name_ru }));
  } catch {
    return [];
  }
}

type SitemapPoint = Pick<AutoServicePoint, "id" | "updated_at">;

/** All points for the sitemap, up to max. Returns what was loaded if the API fails midway. */
export async function listPointsForSitemap(max: number): Promise<SitemapPoint[]> {
  const points: SitemapPoint[] = [];
  let cursor: string | null = null;
  try {
    do {
      const params = new URLSearchParams({ limit: "500" });
      if (cursor) params.set("cursor", cursor);
      const response = await fetch(apiUrl(`/api/v1/auto-service-points?${params}`), {
        next: { revalidate: SITEMAP_REVALIDATE_SECONDS },
        signal: AbortSignal.timeout(API_TIMEOUT_MS),
      });
      if (!response.ok) break;
      const page = (await response.json()) as AutoServicePointListResponse;
      points.push(...page.items.map(({ id, updated_at }) => ({ id, updated_at })));
      cursor = page.next_cursor;
    } while (cursor && points.length < max);
  } catch {
    // The API is unavailable: the sitemap still lists the static pages.
  }
  return points.slice(0, max);
}

/** Request time, passed to client components so that hydration sees the same clock. */
export const renderTime = cache((): number => Date.now());
