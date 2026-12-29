import { formatDate } from "./garage";

export type ReportItem = {
  id: string;
  kind: "labor" | "part";
  title: string;
  work_tag_id: string | null;
  quantity: number;
  unit: string;
  unit_price_minor: number;
  total_minor: number;
  repeat_every_km: number | null;
  repeat_every_months: number | null;
};

export type RecognizedLine = Pick<ReportItem, "kind" | "title" | "work_tag_id" | "quantity" | "unit" | "unit_price_minor"> & {
  confidence: number;
  uncertain: boolean;
};

/** What was read from a photo. Only a draft: a person checks it and sends the report. */
export type Recognition = {
  status: "complete" | "partial" | "unreadable";
  lines: RecognizedLine[];
  total_minor: number | null;
  currency: string;
  odometer_km: number | null;
  recommendations: string;
  /** Fields to check: "odometer", "total", "recommendations". */
  uncertain: string[];
};

export type ReportPhoto = {
  id: string;
  name: string;
  content_type: string;
  size_bytes: number;
  created_at: string;
  /** Sent only to the service. */
  recognition_status?: "none" | Recognition["status"];
  recognition?: Recognition;
};

export type WorkReport = {
  id: string;
  auto_service_point_id: string;
  service_point_name: string;
  document_number: string;
  status: "draft" | "completed";
  version: number;
  booking_id: string | null;
  booking_request_id: string | null;
  customer_name: string;
  customer_phone: string;
  garage_vehicle_id: string | null;
  vehicle_description: string;
  vehicle_plate: string;
  odometer_km: number | null;
  performed_on: string;
  recommendations: string;
  currency: string;
  labor_total_minor: number;
  parts_total_minor: number;
  total_minor: number;
  completed_at: string | null;
  created_at: string;
  updated_at: string;
  /** Empty in lists. */
  items: ReportItem[];
  photos: ReportPhoto[];
};

/** recognition is empty when photos cannot be read, and "demo" when the result is made up. */
export type ServiceReport = WorkReport & { recognition: string };

export type DriverReport = WorkReport & {
  /** Null until the report is added to the garage. */
  garage: {
    entry_id: string;
    vehicle_id: string;
    /** Null after the driver has changed the record. */
    accepted_version: number | null;
    is_deleted: boolean;
  } | null;
};

export type ReportInput = Pick<WorkReport, "version" | "customer_name" | "customer_phone" | "vehicle_description" | "vehicle_plate" | "performed_on" | "odometer_km" | "recommendations" | "total_minor"> & {
  items: Omit<ReportItem, "id" | "total_minor">[];
};

export type AcceptedReport = {
  entry_id: string;
  vehicle_id: string;
  moved: { id: string; title: string; next_due_date: string | null; next_due_odometer_km: number | null; needs_odometer: boolean }[];
  unmatched: {
    item_id: string;
    title: string;
    work_tag_id: string | null;
    repeat_every_km: number | null;
    repeat_every_months: number | null;
    /** Several reminders fit the work. Empty when there is none. */
    candidates: { id: string; title: string }[];
  }[];
};

/** Rounds like the API, which refuses a total that differs from its own. */
export function lineTotal(quantity: number, unitPriceMinor: number): number {
  return Math.floor((Math.round(quantity * 1000) * unitPriceMinor + 500) / 1000);
}

/** The garage has exactly what the service sent last. */
export function isInGarage({ garage, version }: DriverReport): boolean {
  return garage !== null && !garage.is_deleted && garage.accepted_version === version;
}

export function reportTitle(report: WorkReport): string {
  return `Отчёт № ${report.document_number} от ${formatDate(report.performed_on)}`;
}
