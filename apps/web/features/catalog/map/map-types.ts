import type { AutoServicePoint, AutoServicePointCategory } from "@/lib/auto-service-points";

/** Common contract of the OpenStreetMap and Yandex implementations. */
export type ServicesMapProps = {
  points: AutoServicePoint[];
  /** New points are on the way: keep the current markers and view. */
  updating: boolean;
  /** The view is fitted to the points once per value. */
  fitKey: string;
  selected: AutoServicePoint | null;
  /** Grows on every selection, so choosing the same point again brings it back into view. */
  selectionVersion: number;
  /** Point the distances are measured from. */
  origin: { latitude: number; longitude: number } | null;
  onSelect: (id: string) => void;
};

export const MARKER_COLORS: Record<AutoServicePointCategory, string> = {
  car_repair: "#c8202f",
  car_wash: "#1d4ea0",
  tyres: "#8a5a00",
  vehicle_inspection: "#6b3fa0",
  car_detailing: "#18794e",
};

export const ORIGIN_COLOR = "#151b26";
export const SELECTED_ZOOM = 15;
/** Upper limit when fitting, so a single point or a dense group is not shown at the maximum zoom. */
export const MAX_FIT_ZOOM = 14;
