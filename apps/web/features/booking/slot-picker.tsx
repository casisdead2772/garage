"use client";

import { formatDate, formatDay, formatTime } from "@/lib/booking-time";
import type { BookingSlot } from "@/lib/bookings";
import { cn } from "@/lib/cn";
import { choiceClass } from "./choice";
import { groupSlotsByPeriod, type SlotDay } from "./slots";

export function SlotPicker({ days, dayKey, startsAt, timeZone, error, disabled, onDayChange, onSlotChange }: {
  days: SlotDay[];
  dayKey: string;
  startsAt: string;
  timeZone: string;
  error?: string;
  disabled: boolean;
  onDayChange: (key: string) => void;
  onSlotChange: (slot: BookingSlot) => void;
}) {
  const activeSlots = days.find((day) => day.key === dayKey)?.slots ?? [];

  return (
    <div className="grid min-w-0 gap-5">
      <fieldset className="min-w-0" disabled={disabled}>
        <legend className="text-sm font-semibold text-ink">День</legend>
        <div className="-mx-1 mt-2 flex gap-2 overflow-x-auto px-1 py-1 lg:mx-0 lg:grid lg:grid-cols-8 lg:px-0">
          {days.map((day) => {
            const { weekday, date } = formatDay(day.slots[0].starts_at, timeZone);
            return (
              <label className="relative shrink-0 cursor-pointer" key={day.key}>
                <input
                  className="peer sr-only"
                  type="radio"
                  name="booking-day"
                  value={day.key}
                  checked={day.key === dayKey}
                  aria-label={`${formatDate(day.slots[0].starts_at, timeZone)}, свободно: ${day.slots.length}`}
                  onChange={() => onDayChange(day.key)}
                />
                <span className={cn(choiceClass, "flex min-h-20 w-20 flex-col lg:w-auto items-center justify-center px-2 py-2 text-center")}>
                  <span className="text-xs capitalize text-muted">{weekday}</span>
                  <strong className="text-sm text-ink">{date}</strong>
                  <span className="mt-0.5 text-[11px] text-muted">{day.slots.length} своб.</span>
                </span>
              </label>
            );
          })}
        </div>
      </fieldset>
      <div className="grid min-w-0 gap-4" data-field="slot">
        {groupSlotsByPeriod(activeSlots, timeZone).map((period) => (
          <fieldset className="min-w-0" disabled={disabled} key={period.label}>
            <legend className="text-sm font-semibold text-ink">{period.label}</legend>
            <div className="mt-2 grid grid-cols-3 gap-2 min-[420px]:grid-cols-4 sm:grid-cols-6 lg:grid-cols-8">
              {period.slots.map((slot) => (
                <label className="relative min-w-0 cursor-pointer" key={slot.starts_at}>
                  <input
                    className="peer sr-only"
                    type="radio"
                    name="booking-slot"
                    value={slot.starts_at}
                    checked={slot.starts_at === startsAt}
                    onChange={() => onSlotChange(slot)}
                  />
                  <span className={cn(choiceClass, "flex min-h-12 flex-col items-center justify-center px-2 py-2 text-center text-sm font-bold text-ink")}>
                    {formatTime(slot.starts_at, timeZone)}
                  </span>
                </label>
              ))}
            </div>
          </fieldset>
        ))}
      </div>
      {error && <p className="text-sm font-medium text-danger" role="alert">{error}</p>}
    </div>
  );
}
