import type { BadgeTone } from "@/components/ui/badge";
import type { AutoServicePoint, OpeningHoursRule } from "./auto-service-points";
import type { ServicePrice, Work } from "./service-offers";

export type BookingService = ServicePrice & {
  id: string;
  work: Work | null;
  name: string;
  description: string;
  duration_minutes: number;
};

/** A free start time. It has no ID: the API works out free time on every read. */
export type BookingSlot = {
  starts_at: string;
  ends_at: string;
};

/** A free day of a service that takes cars by day. */
export type BookingDay = {
  /** YYYY-MM-DD in the zone of the service. */
  date: string;
  starts_at: string;
  drop_off_until: string;
  places_left: number;
};

export type BookingSlotsResponse = {
  items: BookingSlot[];
  days: BookingDay[];
  services: BookingService[];
  time_zone: string;
  /** The usual length of a visit without an offer. */
  slot_duration_minutes: number;
};

/** Shown where a visit has no offer from the price list; its comment describes the work. */
export const OTHER_WORK_LABEL = "Другая работа";

export type BookingSchedule = {
  booking_resource_id: string;
  resource_name: string;
  time_zone: string;
  slot_duration_minutes: number;
  /** Cars served at the same time. */
  posts: number;
  /** False until the service saves its booking hours: clients see no free time. */
  is_enabled: boolean;
  /** What clients can do now, as on the public card. The rules stay while booking is switched off. */
  online_booking: AutoServicePoint["online_booking"];
  /** Same convention as the opening hours of the card. */
  rules: OpeningHoursRule[];
};

/** Booking by day. Without saved settings the API suggests a usual week. */
export type DayBookingSettings = {
  is_enabled: boolean;
  /** Cars per weekday, Monday first. */
  places: number[];
  drop_off_from: string;
  drop_off_until: string;
  /** Whether clients can book by day now; an administrator may forbid online booking. */
  day_booking: boolean;
};

/** What a visit card needs about the service, joined by the API. */
export type BookingServicePoint = {
  service_name: string;
  service_point_name: string;
  time_zone: string;
  service_point_phone: string;
  service_point_address: string;
  service_point_latitude: number;
  service_point_longitude: number;
};

export type Booking = BookingServicePoint & {
  id: string;
  /** A booking by day: the car is left between starts_at and drop_off_until, ends_at is the midnight after the last day. */
  kind: "time" | "day";
  /** Null for a booking by time. */
  drop_off_until: string | null;
  auto_service_point_id: string;
  booking_resource_id: string;
  service_id: string;
  /** Empty when the service added the visit itself. */
  client_id: string;
  /** Empty when the service only keeps the time for itself. */
  customer_name: string;
  customer_phone: string;
  /** Null when no garage car was chosen or it was deleted later. */
  garage_vehicle_id: string | null;
  vehicle_description: string;
  vehicle_plate: string;
  comment: string;
  starts_at: string;
  ends_at: string;
  status: string;
  cancellation_reason: string;
  cancelled_at: string | null;
  version: number;
  created_at: string;
  updated_at: string;
};

export type BookingRequest = BookingServicePoint & {
  id: string;
  auto_service_point_id: string;
  booking_resource_id: string;
  service_id: string;
  client_id: string;
  customer_name: string;
  customer_phone: string;
  /** Null when no garage car was chosen or it was deleted later. */
  garage_vehicle_id: string | null;
  vehicle_description: string;
  vehicle_plate: string;
  comment: string;
  desired_starts_at: string;
  desired_ends_at: string;
  proposed_starts_at: string | null;
  proposed_ends_at: string | null;
  agreed_starts_at: string | null;
  agreed_ends_at: string | null;
  status: string;
  decision_comment: string;
  version: number;
  created_at: string;
  updated_at: string;
};

/** One change of the status or the time of a visit, oldest first. */
export type VisitChange = {
  side: "client" | "service" | "administrator" | "system";
  /** Sent only to the service. */
  actor_name?: string;
  from_status: string;
  to_status: string;
  from_starts_at: string | null;
  from_ends_at: string | null;
  starts_at: string;
  ends_at: string;
  reason: string;
  created_at: string;
};

export type BookingListResponse = {
  items: Booking[];
};

export type BookingRequestListResponse = {
  items: BookingRequest[];
};

export type CustomerFields = {
  customer_name: string;
  customer_phone: string;
  /** Null when no garage car was chosen or it was deleted later. */
  garage_vehicle_id: string | null;
  vehicle_description: string;
  vehicle_plate: string;
  comment: string;
};

const STATUSES: Record<string, { label: string; tone: BadgeTone }> = {
  pending: { label: "Ожидает решения", tone: "neutral" },
  proposed: { label: "Предложено другое время", tone: "warning" },
  confirmed: { label: "Подтверждено", tone: "success" },
  rejected: { label: "Отклонено", tone: "danger" },
  cancelled: { label: "Отменено", tone: "danger" },
  completed: { label: "Завершено", tone: "success" },
  no_show: { label: "Не приехал", tone: "danger" },
};

export function bookingStatus(status: string): { label: string; tone: BadgeTone } {
  return STATUSES[status] ?? { label: status, tone: "neutral" };
}

/** An undecided request: the service can still confirm, reject or propose a time. */
export function isOpenRequest(request: BookingRequest): boolean {
  return request.status === "pending" || request.status === "proposed";
}
