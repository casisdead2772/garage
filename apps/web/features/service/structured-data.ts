import {
  displayName,
  formatAddress,
  safeExternalUrl,
  type AutoServicePoint,
  type AutoServicePointCategory,
} from "@/lib/auto-service-points";
import { servicePointImageUrl } from "@/lib/service-point-image";
import { siteUrl } from "@/lib/site-url";

/** All of these are LocalBusiness subtypes in schema.org. */
const BUSINESS_TYPES: Record<AutoServicePointCategory, string> = {
  car_repair: "AutoRepair",
  car_wash: "AutoWash",
  tyres: "TireShop",
  vehicle_inspection: "AutomotiveBusiness",
  car_detailing: "AutomotiveBusiness",
};
const DAYS = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"];

export function serviceImageUrl(point: AutoServicePoint): string | undefined {
  const image = servicePointImageUrl(point.image_url);
  return image ? siteUrl(image) : undefined;
}

/** JSON-LD for the service page, with known facts only. JSON.stringify drops undefined fields. */
export function serviceJsonLd(point: AutoServicePoint): string {
  const openingHours = (point.opening_hours_rules ?? []).flatMap((rule) => rule.is_closed || !rule.opens_at || !rule.closes_at ? [] : [{
    "@type": "OpeningHoursSpecification",
    dayOfWeek: `https://schema.org/${DAYS[rule.weekday]}`,
    opens: rule.opens_at,
    // schema.org has no "24:00": the end of the day is written as 23:59.
    closes: rule.closes_at === "00:00" ? "23:59" : rule.closes_at,
  }]);
  const url = siteUrl(`/services/${point.id}`);
  const data = {
    "@context": "https://schema.org",
    "@type": BUSINESS_TYPES[point.category],
    "@id": url,
    url,
    name: displayName(point),
    description: point.description || undefined,
    image: serviceImageUrl(point),
    telephone: point.phone || undefined,
    address: point.address || point.city ? {
      "@type": "PostalAddress",
      streetAddress: point.address ? formatAddress(point.address) : undefined,
      addressLocality: point.city || undefined,
    } : undefined,
    geo: { "@type": "GeoCoordinates", latitude: point.latitude, longitude: point.longitude },
    openingHoursSpecification: openingHours.length > 0 ? openingHours : undefined,
    sameAs: safeExternalUrl(point.website) ?? undefined,
  };
  // Escaped so that owner-provided text cannot close the script element.
  return JSON.stringify(data).replace(/</g, "\\u003c");
}
