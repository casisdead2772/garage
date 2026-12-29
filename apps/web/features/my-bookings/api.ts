import { ApiError, apiRequest, errorText } from "@/lib/api-client";
import type { Booking, BookingListResponse, BookingRequest, BookingRequestListResponse, VisitChange } from "@/lib/bookings";
import type { Visit } from "./visits";

export const myBookingsKey = ["my-bookings"] as const;

export async function fetchMyBookings() {
  const [bookings, requests] = await Promise.all([
    apiRequest<BookingListResponse>("/api/my/bookings"),
    apiRequest<BookingRequestListResponse>("/api/my/booking-requests"),
  ]);
  return { bookings: bookings.items, requests: requests.items };
}

const visitPath = ({ kind, item }: Visit) => `/api/my/${kind === "booking" ? "bookings" : "booking-requests"}/${encodeURIComponent(item.id)}`;

export function fetchVisitChanges(visit: Visit): Promise<{ items: VisitChange[] }> {
  return apiRequest(`${visitPath(visit)}/history`);
}

export type VisitAction =
  | { type: "accept" }
  | { type: "cancel" }
  | { type: "move"; body: { starts_at: string } | { date: string } | { desired_starts_at: string; desired_ends_at: string } };

/** The version makes the API refuse a decision taken on an outdated page. */
export function sendVisitAction(visit: Visit, action: VisitAction): Promise<Booking | BookingRequest> {
  return apiRequest(`${visitPath(visit)}/${action.type}`, {
    method: "POST",
    body: { version: visit.item.version, ...(action.type === "move" ? action.body : {}) },
  });
}

export function isConflict(error: unknown): boolean {
  return error instanceof ApiError && error.status === 409;
}

export function visitErrorText(error: unknown): string {
  if (error instanceof ApiError) {
    if (/day is no longer available/i.test(error.serverMessage)) return "Этот день уже занят. Выберите другой.";
    if (/no booking resource|no longer available|does not fit|slot not found/i.test(error.serverMessage)) return "Это время уже занято. Выберите другое.";
    if (/already started/i.test(error.serverMessage)) return "Визит уже начался, перенести или отменить его нельзя.";
    if (/must be in the future/i.test(error.serverMessage)) return "Это время уже прошло. Выберите другое.";
    if (error.status === 409) return "Запись только что изменилась. Мы обновили страницу, проверьте время ещё раз.";
  }
  return errorText(error);
}
