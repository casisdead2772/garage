import type { MetadataRoute } from "next";
import { siteUrl } from "@/lib/site-url";

export default function robots(): MetadataRoute.Robots {
  return {
    rules: {
      userAgent: "*",
      allow: ["/", "/api/service-point-images/"],
      disallow: ["/api/", "/bookings", "/cabinet", "/garage", "/local/", "/favorites", "/login", "/notifications", "/reports", "/services/*/booking", "/services/*/claim"],
    },
    sitemap: siteUrl("/sitemap.xml"),
  };
}
