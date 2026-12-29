import { apiRequest } from "@/lib/api-client";
import type { Booking, BookingListResponse, BookingRequest, BookingRequestListResponse, BookingSchedule, DayBookingSettings, VisitChange } from "@/lib/bookings";
import type { ServicePointListResponse } from "@/lib/service-cabinet";

type VisitChangeList = { items: VisitChange[] };

/** Every request of the service side. The API checks membership of the point on each call. */
const pointPath = (pointId: string) => `/api/service/points/${encodeURIComponent(pointId)}`;

export const serviceBookingKeys = {
  points: ["service-bookings", "points"] as const,
  requests: (pointId: string) => ["service-bookings", pointId, "requests"] as const,
  bookings: (pointId: string) => ["service-bookings", pointId, "bookings"] as const,
  history: (pointId: string, id: string, version: number) => ["service-bookings", pointId, "history", id, version] as const,
  dayBooking: (pointId: string) => ["service-bookings", pointId, "day-booking"] as const,
  schedule: (pointId: string) => ["service-bookings", pointId, "schedule"] as const,
};

export function fetchPoints(): Promise<ServicePointListResponse> {
  return apiRequest("/api/service/points");
}

export function fetchRequests(pointId: string): Promise<BookingRequestListResponse> {
  return apiRequest(`${pointPath(pointId)}/booking-requests`);
}

export function fetchBookings(pointId: string): Promise<BookingListResponse> {
  return apiRequest(`${pointPath(pointId)}/bookings`);
}

export function fetchSchedule(pointId: string): Promise<BookingSchedule> {
  return apiRequest(`${pointPath(pointId)}/booking-schedule`);
}

export type BookingScheduleInput = Omit<BookingSchedule, "resource_name" | "is_enabled" | "online_booking">;

export function saveSchedule(pointId: string, input: BookingScheduleInput): Promise<BookingSchedule> {
  return apiRequest(`${pointPath(pointId)}/booking-schedule`, { method: "PUT", body: input });
}

export function fetchDayBooking(pointId: string): Promise<DayBookingSettings> {
  return apiRequest(`${pointPath(pointId)}/day-booking`);
}

export function saveDayBooking(pointId: string, input: Omit<DayBookingSettings, "day_booking">): Promise<DayBookingSettings> {
  return apiRequest(`${pointPath(pointId)}/day-booking`, { method: "PUT", body: input });
}

/** Closes the time for new bookings; existing ones and the saved hours stay. */
export function deleteSchedule(pointId: string): Promise<BookingSchedule> {
  return apiRequest(`${pointPath(pointId)}/booking-schedule`, { method: "DELETE" });
}

export function fetchChanges(kind: "bookings" | "booking-requests", { auto_service_point_id: pointId, id }: Booking | BookingRequest): Promise<VisitChangeList> {
  return apiRequest(`${pointPath(pointId)}/${kind}/${encodeURIComponent(id)}/history`);
}

export type RequestAction =
  | { action: "confirm"; body: Record<string, never> }
  | { action: "reject" | "cancel"; body: { decision_comment: string } }
  | { action: "propose-time"; body: { starts_at: string; ends_at: string; decision_comment: string } };

/** The version makes the API refuse a decision taken on an outdated page. */
export function sendRequestAction({ auto_service_point_id: pointId, id, version }: BookingRequest, { action, body }: RequestAction): Promise<BookingRequest> {
  return apiRequest(`${pointPath(pointId)}/booking-requests/${encodeURIComponent(id)}/${action}`, { method: "POST", body: { ...body, version } });
}

export function cancelBooking({ auto_service_point_id: pointId, id, version }: Booking, reason: string): Promise<Booking> {
  return apiRequest(`${pointPath(pointId)}/bookings/${encodeURIComponent(id)}/cancel`, { method: "POST", body: { reason, version } });
}

/** The day when a car left for a day should be ready, YYYY-MM-DD. */
export function setReadyDay({ auto_service_point_id: pointId, id, version }: Booking, lastDay: string): Promise<Booking> {
  return apiRequest(`${pointPath(pointId)}/bookings/${encodeURIComponent(id)}/days`, { method: "POST", body: { last_day: lastDay, version } });
}

export type NewVisit = {
  service_id: string;
  /** Either a start time or a date for a visit by day. */
  starts_at?: string;
  date?: string;
  duration_minutes: number;
  customer_name: string;
  customer_phone: string;
  vehicle_description: string;
  vehicle_plate: string;
  comment: string;
};

/** A visit that the service adds itself, for example after a call. */
export function createVisit(pointId: string, body: NewVisit): Promise<Booking> {
  return apiRequest(`${pointPath(pointId)}/bookings`, {
    method: "POST", body,
    messages: { 409: "Это время уже занято. Выберите другое", 400: "Проверьте время, имя и телефон" },
  });
}

export type VisitRef = { kind: "bookings" | "booking-requests"; id: string; version: number };

export function closeVisit(pointId: string, { kind, id, version }: VisitRef, action: "complete" | "no-show"): Promise<unknown> {
  return apiRequest(`${pointPath(pointId)}/${kind}/${encodeURIComponent(id)}/${action}`, {
    method: "POST", body: { version },
    messages: { 409: "Запись уже изменили в другом окне. Список обновлён" },
  });
}
