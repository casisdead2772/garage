import { appConfig } from "../config/app";
import { formatOfferPrice, type ServicePrice, type Work } from "./service-offers";

export type BookingService = ServicePrice & {
  id: string;
  work: Work | null;
  name: string;
  description: string;
  duration_minutes: number;
};

export type BookingSlot = {
  id: string;
  booking_resource_id: string;
  resource_name: string;
  starts_at: string;
  ends_at: string;
};

export type BookingSlotsResponse = {
  items: BookingSlot[];
  services: BookingService[];
  time_zone: string;
};

export type BookingScheduleRule = {
  weekday: number;
  is_closed: boolean;
  opens_at: string | null;
  closes_at: string | null;
};

export type BookingSchedule = {
  booking_resource_id: string;
  resource_name: string;
  time_zone: string;
  slot_duration_minutes: number;
  rules: BookingScheduleRule[];
};

export type Booking = {
  id: string;
  auto_service_point_id: string;
  booking_resource_id: string;
  slot_id: string;
  service_id: string;
  service_name?: string;
  service_point_name?: string;
  time_zone?: string;
  client_id: string;
  customer_name: string;
  customer_phone: string;
  vehicle_description: string;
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

export type BookingRequest = {
  id: string;
  auto_service_point_id: string;
  booking_resource_id: string;
  service_id: string;
  service_name?: string;
  service_point_name?: string;
  time_zone?: string;
  client_id: string;
  customer_name: string;
  customer_phone: string;
  vehicle_description: string;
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

export type BookingListResponse = {
  items: Booking[];
};

export type BookingRequestListResponse = {
  items: BookingRequest[];
};

export type CustomerFields = {
  customer_name: string;
  customer_phone: string;
  vehicle_description: string;
  comment: string;
};

export function formatBookingDateTime(value: string, timeZone = "UTC"): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat(appConfig.regional.locale, {
    day: "numeric",
    month: "long",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    timeZone,
  }).format(date);
}

export function bookingDateKey(value: string, timeZone: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  try {
    const parts = new Intl.DateTimeFormat("en-US", {
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
      timeZone,
    }).formatToParts(date);
    const values = Object.fromEntries(parts.map((part) => [part.type, part.value]));
    return `${values.year}-${values.month}-${values.day}`;
  } catch {
    return "";
  }
}

export function formatBookingDate(value: string, timeZone = "UTC"): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat(appConfig.regional.locale, {
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone,
  }).format(date);
}

export function formatBookingDay(value: string, timeZone: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat(appConfig.regional.locale, {
    weekday: "short",
    day: "numeric",
    month: "short",
    timeZone,
  }).format(date);
}

export function formatBookingTime(value: string, timeZone: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat(appConfig.regional.locale, {
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
    timeZone,
  }).format(date);
}

export type BookingTimePeriod = "morning" | "day" | "evening";

export function bookingTimePeriod(value: string, timeZone: string): BookingTimePeriod {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "day";
  try {
    const hour = Number(new Intl.DateTimeFormat("en-US", {
      hour: "2-digit",
      hourCycle: "h23",
      timeZone,
    }).format(date));
    if (hour < 12) return "morning";
    if (hour < 18) return "day";
    return "evening";
  } catch {
    return "day";
  }
}

export function formatBookingSlot(slot: BookingSlot, timeZone: string): string {
  const startsAt = new Date(slot.starts_at);
  const endsAt = new Date(slot.ends_at);
  if (Number.isNaN(startsAt.getTime()) || Number.isNaN(endsAt.getTime())) {
    return `${slot.starts_at} — ${slot.ends_at}`;
  }
  const day = new Intl.DateTimeFormat(appConfig.regional.locale, {
    weekday: "short",
    day: "numeric",
    month: "long",
    timeZone,
  }).format(startsAt);
  const time = new Intl.DateTimeFormat(appConfig.regional.locale, {
    hour: "2-digit",
    minute: "2-digit",
    timeZone,
  }).format(startsAt);
  const end = new Intl.DateTimeFormat(appConfig.regional.locale, {
    hour: "2-digit",
    minute: "2-digit",
    timeZone,
  }).format(endsAt);
  return `${day}, ${time}–${end}`;
}

export function formatServicePrice(service: BookingService): string {
  return formatOfferPrice(service);
}

export function localDateTimeToRfc3339(value: string): string | null {
  if (!value) return null;
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? null : date.toISOString();
}

export function bookingStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    pending: "Ожидает решения",
    proposed: "Предложено другое время",
    confirmed: "Подтверждено",
    rejected: "Отклонено",
    cancelled: "Отменено",
    completed: "Завершено",
    no_show: "Клиент не пришёл",
  };
  return labels[status] ?? status;
}
