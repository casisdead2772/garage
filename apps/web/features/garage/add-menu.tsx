"use client";

import { useRef, useState } from "react";
import { FileText, Fuel, Gauge, Plus, Wrench } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import type { SectionProps } from "./editor";

const items = [
  { kind: "entry", icon: Wrench, label: "Работу или ремонт" },
  { kind: "fuel", icon: Fuel, label: "Заправку" },
  { kind: "odometer", icon: Gauge, label: "Пробег" },
  { kind: "document", icon: FileText, label: "Документ" },
] as const;

export function AddMenu({ vehicle, onEdit }: SectionProps) {
  const [open, setOpen] = useState(false);
  const trigger = useRef<HTMLButtonElement>(null);
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild><Button ref={trigger}><Plus className="size-4" aria-hidden="true" />Добавить</Button></PopoverTrigger>
      <PopoverContent className="w-64 p-1.5" aria-label="Что добавить" onCloseAutoFocus={(event) => event.preventDefault()}>
        <ul>
          {items.map(({ kind, icon: Icon, label }) => (
            <li key={kind}>
              <button
                className="flex min-h-11 w-full items-center gap-3 rounded-lg px-3 text-left text-sm font-semibold hover:bg-canvas focus-visible:bg-canvas focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-inset focus-visible:ring-edge"
                type="button"
                onClick={() => {
                  setOpen(false);
                  // The form returns focus to what was focused before it, and this item is about to disappear.
                  trigger.current?.focus();
                  onEdit({ kind, vehicle });
                }}
              >
                <Icon className="size-4 text-muted" aria-hidden="true" />{label}
              </button>
            </li>
          ))}
        </ul>
      </PopoverContent>
    </Popover>
  );
}
