import type { Metadata } from "next";
import SiteFooter from "@/app/components/site-footer";
import SiteHeader from "@/app/components/site-header";
import { appConfig } from "@/config/app";
import { Catalog } from "@/features/catalog/catalog";
import { parseFilters, serializeFilters, toSearchParams } from "@/features/catalog/filters";
import { CATALOG_PAGE_SIZE } from "@/features/catalog/page-size";
import { currentUser } from "@/lib/auth";
import { getCatalogPage, getPopularWorks, renderTime } from "@/lib/server-api";
import { siteUrl } from "@/lib/site-url";

const title = `Автосервисы, мойки и шиномонтаж в городе — ${appConfig.domain}`;
const description = "Каталог автосервисов на карте: часы работы, адреса, телефоны, виды работ и онлайн-запись.";

export const metadata: Metadata = {
  title: { absolute: title },
  description,
  // Filtered views are the same catalog, so they share one canonical address.
  alternates: { canonical: siteUrl("/") },
  openGraph: {
    type: "website",
    url: siteUrl("/"),
    siteName: appConfig.domain,
    locale: appConfig.regional.mapLocale,
    title,
    description,
    images: [{ url: siteUrl("/icons/pasat-icon-512.png"), width: 512, height: 512 }],
  },
};

const POPULAR_WORKS = 8;

export default async function Home({ searchParams }: PageProps<"/">) {
  const key = serializeFilters(parseFilters(toSearchParams(await searchParams)));
  const [page, user, popularWorks] = await Promise.all([getCatalogPage(key, CATALOG_PAGE_SIZE), currentUser(), getPopularWorks(POPULAR_WORKS)]);

  return (
    <>
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-screen bg-canvas text-ink">
        <Catalog initial={page && { key, page }} renderedAt={renderTime()} loggedIn={Boolean(user)} popularWorks={popularWorks} />
      </main>
      <SiteFooter loggedIn={Boolean(user)} />
    </>
  );
}
