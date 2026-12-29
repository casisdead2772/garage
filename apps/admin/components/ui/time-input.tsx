"use client";

import { Clock } from "lucide-react";
import { useState, type ComponentProps, type KeyboardEvent } from "react";
import { cn } from "@/lib/cn";
import { Input } from "./field";
import { Popover, PopoverAnchor, PopoverContent, PopoverTrigger } from "./popover";

const STEP_MINUTES = 30;
const TIMES = Array.from({ length: (24 * 60) / STEP_MINUTES }, (_, index) => {
  const minutes = index * STEP_MINUTES;
  return `${String(Math.floor(minutes / 60)).padStart(2, "0")}:${String(minutes % 60).padStart(2, "0")}`;
});

const isTime = (value: string) => /^([01]\d|2[0-3]):[0-5]\d$/.test(value);

/** Completes short input: "9" is 09:00, "930" is 09:30. Empty when it is not a time. */
function completeTime(raw: string): string {
  const match = /^(\d{1,2}):?(\d{2})?$/.exec(raw);
  const time = match ? `${(match[1] ?? "").padStart(2, "0")}:${match[2] ?? "00"}` : "";
  return isTime(time) ? time : "";
}

function TimeList({ value, onPick }: { value: string; onPick: (time: string) => void }) {
  // The nearest earlier step stands in for a time that is not in the list.
  const start = TIMES.findLast((time) => time <= value) ?? "09:00";

  function move(event: KeyboardEvent<HTMLDivElement>) {
    const items = [...event.currentTarget.querySelectorAll<HTMLElement>("[role=option]")];
    const index = items.indexOf(document.activeElement as HTMLElement);
    const next = { ArrowDown: index + 1, ArrowUp: index - 1, Home: 0, End: items.length - 1 }[event.key];
    if (next === undefined) return;
    event.preventDefault();
    items[Math.max(0, Math.min(items.length - 1, next))]?.focus();
  }

  return (
    <div className="max-h-64 overflow-y-auto overscroll-contain p-1.5" role="listbox" aria-label="Время" onKeyDown={move}>
      {TIMES.map((time) => (
        <button
          key={time}
          ref={time === start ? (node) => node?.scrollIntoView({ block: "center" }) : undefined}
          data-start={time === start || undefined}
          type="button"
          role="option"
          aria-selected={time === value}
          tabIndex={time === start ? 0 : -1}
          className="block min-h-9 w-full pointer-coarse:min-h-11 rounded-lg px-3 text-center text-sm tabular-nums outline-none hover:bg-canvas focus:bg-canvas aria-selected:bg-brand aria-selected:font-semibold aria-selected:text-white"
          onClick={() => onPick(time)}
        >
          {time}
        </button>
      ))}
    </div>
  );
}

/** Time as HH:mm, typed or picked from a list. Reports an empty string while the text is not a time. */
export function TimeInput({ value, onValueChange, className, disabled, ...props }: Omit<ComponentProps<"input">, "value" | "onChange" | "type"> & {
  value: string;
  onValueChange: (value: string) => void;
}) {
  // Holds the text only while it is being typed.
  const [draft, setDraft] = useState<string | null>(null);
  const [open, setOpen] = useState(false);

  function emit(next: string) {
    if (next !== value) onValueChange(next);
  }

  function type(raw: string) {
    const text = raw.replace(/[^\d:]/g, "").slice(0, 5);
    const next = /^\d{4}$/.test(text) ? `${text.slice(0, 2)}:${text.slice(2)}` : text;
    setDraft(next);
    emit(isTime(next) ? next : "");
  }

  function finish() {
    if (draft === null) return;
    emit(completeTime(draft));
    setDraft(null);
  }

  return (
    <Popover open={open} onOpenChange={setOpen} modal>
      <PopoverAnchor asChild>
        <span className={cn("relative block min-w-0", className)}>
          <Input
            {...props}
            className="pl-3 pr-9"
            type="text"
            inputMode="numeric"
            autoComplete="off"
            placeholder="ЧЧ:ММ"
            value={draft ?? value}
            disabled={disabled}
            onChange={(event) => type(event.target.value)}
            onBlur={finish}
            onKeyDown={(event) => {
              if (event.key === "Enter") finish();
              if (event.key === "ArrowDown") {
                event.preventDefault();
                finish();
                setOpen(true);
              }
            }}
          />
          <PopoverTrigger
            className="absolute inset-y-0 right-0 grid w-9 place-items-center rounded-r-xl text-muted transition-colors hover:text-ink disabled:opacity-50"
            type="button"
            tabIndex={-1}
            disabled={disabled}
            aria-label="Выбрать время из списка"
          >
            <Clock className="size-4" aria-hidden="true" />
          </PopoverTrigger>
        </span>
      </PopoverAnchor>
      <PopoverContent
        className="w-[max(7rem,var(--radix-popover-trigger-width))]"
        onOpenAutoFocus={(event) => {
          event.preventDefault();
          (event.currentTarget as HTMLElement).querySelector<HTMLElement>("[data-start]")?.focus();
        }}
      >
        <TimeList value={value} onPick={(time) => { setDraft(null); emit(time); setOpen(false); }} />
      </PopoverContent>
    </Popover>
  );
}
