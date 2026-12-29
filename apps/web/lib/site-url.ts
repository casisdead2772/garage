import { appConfig } from "@/config/app";

/** Absolute public URL for canonical links, Open Graph, the sitemap and structured data. */
export function siteUrl(path = "/"): string {
  return new URL(path, `https://${appConfig.domain}`).href;
}
