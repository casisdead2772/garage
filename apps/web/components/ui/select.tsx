"use client";

import * as Primitive from "@radix-ui/react-select";
import { Check, ChevronDown, ChevronUp } from "lucide-react";
import { useState } from "react";
import { cn } from "@/lib/cn";
import { controlClass } from "./field";
import { popoverClass } from "./popover";

export type SelectOption = { value: string; label: string; disabled?: boolean };
export type SelectGroup = { label: string; options: SelectOption[] };

// Radix reserves the empty string for "nothing chosen", while our filters use it as a real option.
const EMPTY = "__empty__";

function Item({ option }: { option: SelectOption }) {
  return (
    <Primitive.Item
      className="relative flex min-h-10 pointer-coarse:min-h-11 cursor-pointer select-none items-center rounded-lg py-2 pl-3 pr-9 text-sm leading-5 outline-none data-[disabled]:cursor-not-allowed data-[highlighted]:bg-canvas data-[state=checked]:font-semibold data-[disabled]:opacity-45"
      value={option.value || EMPTY}
      disabled={option.disabled}
    >
      <Primitive.ItemText>{option.label}</Primitive.ItemText>
      <Primitive.ItemIndicator className="absolute right-3 text-brand"><Check className="size-4" aria-hidden="true" /></Primitive.ItemIndicator>
    </Primitive.Item>
  );
}

/** Pass value and onValueChange, or name and defaultValue for a plain form. */
export function Select({ options, value, defaultValue = "", onValueChange, name, placeholder, required, disabled, className, ...props }: {
  options: readonly (SelectOption | SelectGroup)[];
  value?: string;
  defaultValue?: string;
  onValueChange?: (value: string) => void;
  name?: string;
  /** Shown while the value matches no option. */
  placeholder?: string;
  required?: boolean;
  disabled?: boolean;
  className?: string;
  "aria-label"?: string;
  "aria-invalid"?: boolean;
  "data-field"?: string;
}) {
  const [own, setOwn] = useState(defaultValue);
  const current = value ?? own;
  const flat = options.flatMap((option) => "options" in option ? option.options : [option]);
  const known = flat.some((option) => option.value === current);

  function change(next: string) {
    const selected = next === EMPTY ? "" : next;
    // Radix also reports an empty value when its hidden select loses an option.
    if (!flat.some((option) => option.value === selected)) return;
    setOwn(selected);
    onValueChange?.(selected);
  }

  return (
    <Primitive.Root value={known ? current || EMPTY : ""} onValueChange={change} disabled={disabled} required={required}>
      <Primitive.Trigger className={cn(controlClass, "group flex min-h-12 items-center justify-between gap-2 py-2.5 text-left data-[placeholder]:text-muted data-[state=open]:border-plate data-[state=open]:ring-4 data-[state=open]:ring-plate/15", className)} {...props}>
        <span className="min-w-0 truncate"><Primitive.Value placeholder={placeholder} /></span>
        <ChevronDown className="size-4 shrink-0 text-muted transition-transform group-data-[state=open]:rotate-180" aria-hidden="true" />
      </Primitive.Trigger>
      {name && <input type="hidden" name={name} value={current} disabled={disabled} />}
      <Primitive.Portal>
        <Primitive.Content
          className={cn(popoverClass, "max-h-[min(22rem,var(--radix-select-content-available-height))] min-w-[var(--radix-select-trigger-width)] max-w-[calc(100vw-1.5rem)] overflow-hidden")}
          position="popper"
          sideOffset={6}
          collisionPadding={12}
        >
          <Primitive.ScrollUpButton className="grid h-7 place-items-center text-muted"><ChevronUp className="size-4" aria-hidden="true" /></Primitive.ScrollUpButton>
          <Primitive.Viewport className="p-1.5">
            {options.map((option) => "options" in option ? (
              option.options.length > 0 && (
                <Primitive.Group key={option.label}>
                  <Primitive.Label className="px-3 pb-1 pt-3 text-xs font-semibold text-muted">{option.label}</Primitive.Label>
                  {option.options.map((item) => <Item option={item} key={item.value} />)}
                </Primitive.Group>
              )
            ) : <Item option={option} key={option.value} />)}
          </Primitive.Viewport>
          <Primitive.ScrollDownButton className="grid h-7 place-items-center text-muted"><ChevronDown className="size-4" aria-hidden="true" /></Primitive.ScrollDownButton>
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive.Root>
  );
}
