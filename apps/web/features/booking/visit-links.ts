import type { Booking, BookingRequest } from "@/lib/bookings";

export function routeUrl(item: Booking | BookingRequest): string {
  return `https://yandex.ru/maps/?rtext=~${item.service_point_latitude},${item.service_point_longitude}`;
}

export function phoneUrl(phone: string): string {
  return `tel:${phone.replace(/[^+\d]/g, "")}`;
}

const escapeText = (value: string) => value.replace(/[\\;,]/g, "\\$&").replace(/\r?\n/g, "\\n");
const stamp = (value: string | number) => new Date(value).toISOString().replace(/[-:]|\.\d{3}/g, "");

/** Splits by 75 bytes as the calendar format requires, never inside a character. */
function fold(line: string): string {
  const encoder = new TextEncoder();
  const lines = [""];
  let size = 0;
  for (const char of line) {
    const bytes = encoder.encode(char).length;
    if (size + bytes > 74) {
      lines.push(" ");
      size = 1;
    }
    lines[lines.length - 1] += char;
    size += bytes;
  }
  return lines.join("\r\n");
}

export function calendarFile(item: Booking | BookingRequest, startsAt: string, endsAt: string): string {
  return [
    "BEGIN:VCALENDAR",
    "VERSION:2.0",
    "PRODID:-//Garage//Booking//RU",
    "BEGIN:VEVENT",
    // The same UID and a growing SEQUENCE let the calendar replace a moved visit.
    `UID:${item.id}@garage`,
    `SEQUENCE:${item.version}`,
    `DTSTAMP:${stamp(item.updated_at)}`,
    `DTSTART:${stamp(startsAt)}`,
    `DTEND:${stamp(endsAt)}`,
    `SUMMARY:${escapeText(`${item.service_name || "Автосервис"}: ${item.service_point_name}`)}`,
    `LOCATION:${escapeText(item.service_point_address)}`,
    `DESCRIPTION:${escapeText([item.vehicle_description, item.vehicle_plate, item.service_point_phone].filter(Boolean).join("\n"))}`,
    "END:VEVENT",
    "END:VCALENDAR",
    "",
  ].map(fold).join("\r\n");
}

export function downloadCalendar(item: Booking | BookingRequest, startsAt: string, endsAt: string) {
  const url = URL.createObjectURL(new Blob([calendarFile(item, startsAt, endsAt)], { type: "text/calendar;charset=utf-8" }));
  const link = document.createElement("a");
  link.href = url;
  link.download = "zapis.ics";
  link.click();
  URL.revokeObjectURL(url);
}
