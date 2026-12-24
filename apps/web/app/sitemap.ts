import type { MetadataRoute } from "next";
import { connection } from "next/server";
import { listPointsForSitemap } from "@/lib/server-api";
import { siteUrl } from "@/lib/site-url";

const SITEMAP_URL_LIMIT = 50_000;

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  // Generated per request, so the production build does not need the API.
  await connection();
  const pages = [{ url: siteUrl("/") }, { url: siteUrl("/for-business") }];
  const points = await listPointsForSitemap(SITEMAP_URL_LIMIT - pages.length);
  return [...pages, ...points.map((point) => ({ url: siteUrl(`/services/${point.id}`), lastModified: point.updated_at }))];
}
