"use client";

import * as Primitive from "@radix-ui/react-popover";
import type { ComponentProps } from "react";
import { cn } from "@/lib/cn";

export const Popover = Primitive.Root;
export const PopoverTrigger = Primitive.Trigger;
export const PopoverAnchor = Primitive.Anchor;

/** Shared look of every floating panel: select lists, the calendar, time lists. */
export const popoverClass =
  "ui-popover z-[1300] rounded-2xl border border-line bg-white text-ink shadow-popover outline-none";

export function PopoverContent({ className, align = "start", sideOffset = 6, ...props }: ComponentProps<typeof Primitive.Content>) {
  return (
    <Primitive.Portal>
      <Primitive.Content className={cn(popoverClass, className)} align={align} sideOffset={sideOffset} collisionPadding={12} {...props} />
    </Primitive.Portal>
  );
}
