"use client";

import { CalendarDays, ChevronLeft, ChevronRight } from "lucide-react";
import { useId, useState, type ChangeEvent } from "react";
import { DayPicker, type DropdownProps } from "react-day-picker";
import { ru } from "react-day-picker/locale/ru";
import { appConfig } from "@/config/app";
import { cn } from "@/lib/cn";
import { Button } from "./button";
import { controlClass } from "./field";
import { Popover, PopoverContent, PopoverTrigger } from "./popover";
import { Select } from "./select";
import { TimeInput } from "./time-input";

// Values are plain calendar dates (YYYY-MM-DD); Date objects only live inside the calendar.
function toDate(value: string | undefined): Date | undefined {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value ?? "");
  return match ? new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3])) : undefined;
}

function toValue(date: Date): string {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}-${String(date.getDate()).padStart(2, "0")}`;
}

const dateFormat = new Intl.DateTimeFormat(appConfig.regional.locale, { day: "numeric", month: "short", year: "numeric" });
const formatValue = (date: Date) => dateFormat.format(date).replace(/\s*г\.$/, "");

function CalendarDropdown({ value, options = [], onChange, "aria-label": label }: DropdownProps) {
  return (
    <Select
      className="min-h-9 w-auto rounded-lg border-transparent px-2.5 py-1 text-sm font-semibold hover:bg-canvas sm:text-sm"
      aria-label={label}
      value={String(value)}
      options={options.map((option) => ({ value: String(option.value), label: option.label, disabled: option.disabled }))}
      onValueChange={(next) => onChange?.({ target: { value: next } } as ChangeEvent<HTMLSelectElement>)}
    />
  );
}

const navButton = "grid size-9 pointer-coarse:size-11 place-items-center rounded-lg text-muted transition-colors hover:bg-canvas hover:text-ink aria-disabled:pointer-events-none aria-disabled:opacity-35";

function Calendar({ value, min, max, clearable, onPick }: {
  value: string;
  min?: string;
  max?: string;
  clearable: boolean;
  onPick: (value: string) => void;
}) {
  const [now] = useState(() => new Date());
  const today = toValue(now);
  const selected = toDate(value);
  const from = toDate(min);
  const to = toDate(max);
  const todayAllowed = (!min || today >= min) && (!max || today <= max);

  return (
    <div className="p-3">
      <DayPicker
        mode="single"
        required
        locale={ru}
        selected={selected}
        onSelect={(date) => onPick(toValue(date))}
        defaultMonth={selected ?? (to && to < now ? to : from && from > now ? from : now)}
        startMonth={from ?? new Date(now.getFullYear() - 40, 0)}
        endMonth={to ?? new Date(now.getFullYear() + 10, 11)}
        disabled={[...(from ? [{ before: from }] : []), ...(to ? [{ after: to }] : [])]}
        captionLayout="dropdown"
        showOutsideDays
        labels={{
          labelNext: () => "Следующий месяц",
          labelPrevious: () => "Предыдущий месяц",
          labelMonthDropdown: () => "Месяц",
          labelYearDropdown: () => "Год",
        }}
        components={{
          Dropdown: CalendarDropdown,
          Chevron: ({ orientation }) => orientation === "left"
            ? <ChevronLeft className="size-4" aria-hidden="true" />
            : <ChevronRight className="size-4" aria-hidden="true" />,
        }}
        classNames={{
          months: "relative",
          month_caption: "flex h-9 items-center pr-20 pointer-coarse:h-11 pointer-coarse:pr-24",
          dropdowns: "flex items-center",
          nav: "absolute right-0 top-0 z-10 flex",
          button_previous: navButton,
          button_next: navButton,
          month_grid: "mt-2 border-collapse",
          weekday: "size-10 pointer-coarse:min-[360px]:size-11 pointer-coarse:min-[360px]:size-11 text-xs font-medium text-muted",
          day: "size-10 pointer-coarse:min-[360px]:size-11 p-0 text-center",
          day_button: "grid size-10 pointer-coarse:min-[360px]:size-11 place-items-center rounded-lg text-sm tabular-nums outline-none transition-colors hover:bg-canvas focus-visible:ring-2 focus-visible:ring-plate disabled:pointer-events-none",
          today: "[&>button]:font-bold [&>button]:text-brand",
          selected: "[&>button]:!bg-brand [&>button]:font-semibold [&>button]:!text-white",
          outside: "text-muted/60",
          disabled: "opacity-35",
        }}
      />
      {(todayAllowed || (clearable && value)) && (
        <div className="mt-2 flex justify-between border-t border-line pt-2">
          {todayAllowed && <Button variant="ghost" size="sm" onClick={() => onPick(today)}>Сегодня</Button>}
          {clearable && value && <Button className="ml-auto" variant="ghost" size="sm" onClick={() => onPick("")}>Очистить</Button>}
        </div>
      )}
    </div>
  );
}

type PickerProps = {
  value: string;
  onValueChange: (value: string) => void;
  /** First and last allowed day, YYYY-MM-DD. */
  min?: string;
  max?: string;
  disabled?: boolean;
  "aria-invalid"?: boolean;
  "data-field"?: string;
  "aria-label"?: string;
};

/** Calendar date as YYYY-MM-DD, or an empty string. */
export function DatePicker({ value, onValueChange, min, max, clearable = false, disabled, className, ...props }: PickerProps & {
  clearable?: boolean;
  className?: string;
}) {
  const [open, setOpen] = useState(false);
  const textId = useId();
  const date = toDate(value);
  return (
    <Popover open={open} onOpenChange={setOpen} modal>
      <PopoverTrigger
        type="button"
        disabled={disabled}
        aria-describedby={textId}
        className={cn(controlClass, "flex min-h-12 items-center justify-between gap-2 py-2.5 text-left data-[state=open]:border-plate data-[state=open]:ring-4 data-[state=open]:ring-plate/15", className)}
        {...props}
      >
        <span className={cn("min-w-0 truncate", !date && "text-muted")} id={textId}>{date ? formatValue(date) : "Выберите дату"}</span>
        <CalendarDays className="size-4 shrink-0 text-muted" aria-hidden="true" />
      </PopoverTrigger>
      <PopoverContent
        onOpenAutoFocus={(event) => {
          // The day grid has one tabbable day: the selected one, today or the first allowed.
          const day = (event.currentTarget as HTMLElement).querySelector<HTMLElement>("[role=grid] button[tabindex='0']");
          if (!day) return;
          event.preventDefault();
          day.focus();
        }}
      >
        <Calendar value={value} min={min} max={max} clearable={clearable} onPick={(next) => { onValueChange(next); setOpen(false); }} />
      </PopoverContent>
    </Popover>
  );
}

/**
 * Wall-clock time as YYYY-MM-DDTHH:mm. Until both parts are filled the value is incomplete
 * ("2026-05-04T"), which the booking-time helpers treat as invalid.
 */
export function DateTimePicker({ value, onValueChange, timeLabel, ...props }: PickerProps & { timeLabel: string }) {
  const [date = "", time = ""] = value.split("T");
  const change = (nextDate: string, nextTime: string) => onValueChange(nextDate || nextTime ? `${nextDate}T${nextTime}` : "");
  return (
    <span className="grid grid-cols-[minmax(0,1fr)_7rem] gap-2">
      <DatePicker aria-label="Дата" {...props} value={date} onValueChange={(next) => change(next, time)} />
      <TimeInput value={time} onValueChange={(next) => change(date, next)} disabled={props.disabled} aria-label={timeLabel} aria-invalid={props["aria-invalid"]} />
    </span>
  );
}
