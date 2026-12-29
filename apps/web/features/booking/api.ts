import { apiRequest } from "@/lib/api-client";
import type { VehicleMakeListResponse } from "@/lib/auto-service-points";
import type { Booking, BookingRequest, BookingSlotsResponse, CustomerFields } from "@/lib/bookings";
import type { GarageVehicle, GarageVehicleInput, GarageVehicleList } from "@/lib/garage";

/** The API maximum. Without an explicit limit it silently returns only 100 slots. */
export const SLOT_PAGE_SIZE = 200;
export const SLOT_DAYS = 14;

function slotQuery(from: string | null): URLSearchParams {
  const to = new Date(Date.now() + SLOT_DAYS * 24 * 60 * 60 * 1000).toISOString();
  const query = new URLSearchParams({ to, limit: String(SLOT_PAGE_SIZE) });
  if (from) query.set("from", from);
  return query;
}

const slotsPath = (pointId: string) => `/api/auto-service-points/${encodeURIComponent(pointId)}/slots`;

/** Offers and the time zone; the slot list itself depends on the chosen offer. */
export function fetchBookingServices(pointId: string): Promise<BookingSlotsResponse> {
  return apiRequest(`${slotsPath(pointId)}?limit=1`);
}

/** Start times at which the whole job fits; without an offer it takes one slot. */
export function fetchSlots(pointId: string, serviceId: string, from: string | null): Promise<BookingSlotsResponse> {
  const query = slotQuery(from);
  if (serviceId) query.set("service_id", serviceId);
  return apiRequest(`${slotsPath(pointId)}?${query}`);
}

/** Start times to move an existing booking to; its present time counts as free. */
export function fetchMoveSlots(bookingId: string, from: string | null): Promise<BookingSlotsResponse> {
  return apiRequest(`/api/my/bookings/${encodeURIComponent(bookingId)}/slots?${slotQuery(from)}`);
}

export function fetchGarageVehicles(): Promise<GarageVehicleList> {
  return apiRequest("/api/garage/vehicles");
}

export type BookingInput = CustomerFields & {
  auto_service_point_id: string;
  /** Empty when the comment describes another work. */
  service_id: string;
} & ({ starts_at: string } | { /** A whole day, YYYY-MM-DD. */ date: string });

export type BookingRequestInput = CustomerFields & {
  auto_service_point_id: string;
  /** Empty when the comment describes another work. */
  service_id: string;
  desired_starts_at: string;
  desired_ends_at: string;
};

export function createBooking(input: BookingInput): Promise<Booking> {
  return apiRequest("/api/bookings", { method: "POST", body: input });
}

export function createBookingRequest(input: BookingRequestInput): Promise<BookingRequest> {
  return apiRequest("/api/booking-requests", { method: "POST", body: input });
}

export function fetchVehicleMakes(): Promise<VehicleMakeListResponse> {
  return apiRequest("/api/vehicle-makes");
}

export function saveGarageVehicle(input: GarageVehicleInput): Promise<GarageVehicle> {
  return apiRequest("/api/garage/vehicles", { method: "POST", body: input });
}
