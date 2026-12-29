import { formatOfferPrice } from "@/lib/service-offers";
import type { AreaFilter } from "@/features/catalog/filters";
import type { CatalogItem } from "@/features/catalog/search-types";
import type { MapPosition } from "@/features/catalog/use-catalog-filters";

export type MapMove = {
  position: MapPosition;
  area: AreaFilter;
  /** False when the map was moved by the page: fitted to the results or centred on a service. */
  byUser: boolean;
};

/** Common contract of the OpenStreetMap and Yandex implementations. */
export type ServicesMapProps = {
  points: CatalogItem[];
  /** New points are on the way: keep the current markers and view. */
  updating: boolean;
  /** The view is fitted to the points once per value. Null keeps the view as it is. */
  fitKey: string | null;
  /** Where the map was before leaving the page. Read once, when the map is created. */
  initialPosition: MapPosition | null;
  selected: CatalogItem | null;
  /** The service under the pointer in the list. */
  hoveredId: string | null;
  /** Grows on every selection, so choosing the same point again brings it back into view. */
  selectionVersion: number;
  /** Point the distances are measured from. */
  origin: { latitude: number; longitude: number } | null;
  onSelect: (id: string) => void;
  onMove: (move: MapMove) => void;
};

/** One colour: five of them needed a legend and were hard to tell apart. */
export const MARKER_COLOR = "#1c52b0";
export const SELECTED_MARKER_COLOR = "#c8202f";

export const ORIGIN_COLOR = "#151b26";
export const SELECTED_ZOOM = 15;
/** Upper limit when fitting, so a single point or a dense group is not shown at the maximum zoom. */
export const MAX_FIT_ZOOM = 14;

/** The price of the work that was searched for. Null when there is none to show. */
export function markerPrice(point: CatalogItem): string | null {
  const offer = point.matched_offers[0];
  if (!offer || offer.price_kind === "unknown" || offer.price_minor === null) return null;
  return formatOfferPrice(offer.price_kind === "range" ? { ...offer, price_kind: "from" } : offer);
}
