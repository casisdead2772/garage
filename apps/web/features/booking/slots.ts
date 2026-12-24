import { formatTime, zonedDateKey } from "@/lib/booking-time";
import type { BookingSlot, BookingSlotsResponse } from "@/lib/bookings";

export type SlotDay = { key: string; slots: BookingSlot[] };

/**
 * Groups loaded pages by day in the service zone. When more pages exist, the last day may be cut
 * by the page limit, so it is hidden until loaded in full, unless it is the only day.
 */
export function groupSlotsByDay(pages: BookingSlotsResponse[], timeZone: string, hasMore: boolean): SlotDay[] {
  // Pages overlap: the next one starts at the last loaded time, inclusive.
  const slots = new Map(pages.flatMap((page) => page.items).map((slot) => [slot.starts_at, slot]));
  const days = new Map<string, BookingSlot[]>();
  for (const slot of slots.values()) {
    const key = zonedDateKey(slot.starts_at, timeZone);
    const day = days.get(key);
    if (day) day.push(slot);
    else days.set(key, [slot]);
  }
  const result = Array.from(days, ([key, items]) => ({ key, slots: items }));
  return hasMore && result.length > 1 ? result.slice(0, -1) : result;
}

export function groupSlotsByPeriod(slots: BookingSlot[], timeZone: string): { label: string; slots: BookingSlot[] }[] {
  const hour = (slot: BookingSlot) => Number(formatTime(slot.starts_at, timeZone).slice(0, 2));
  return [
    { label: "Утро", slots: slots.filter((slot) => hour(slot) < 12) },
    { label: "День", slots: slots.filter((slot) => hour(slot) >= 12 && hour(slot) < 18) },
    { label: "Вечер", slots: slots.filter((slot) => hour(slot) >= 18) },
  ].filter((period) => period.slots.length > 0);
}
