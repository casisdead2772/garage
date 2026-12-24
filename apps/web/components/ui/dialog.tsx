"use client";

import * as Primitive from "@radix-ui/react-dialog";
import { X } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "@/lib/cn";

type OverlayProps = {
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  /** Optional trigger element; omit it when the dialog is controlled. */
  trigger?: ReactNode;
  title: ReactNode;
  description?: ReactNode;
  footer?: ReactNode;
  className?: string;
  children?: ReactNode;
};

const overlay = "ui-overlay fixed inset-0 z-[1200] bg-ink/45 backdrop-blur-[2px]";

function Header({ title, description }: Pick<OverlayProps, "title" | "description">) {
  return (
    <header className="flex items-start justify-between gap-4 border-b border-line px-5 py-4 sm:px-6">
      <div className="min-w-0 self-center">
        <Primitive.Title className="text-lg font-bold tracking-[-0.02em] text-ink">{title}</Primitive.Title>
        {description && <Primitive.Description className="mt-1 text-sm leading-6 text-muted">{description}</Primitive.Description>}
      </div>
      <Primitive.Close className="-mr-2 inline-flex size-11 shrink-0 items-center justify-center rounded-xl text-muted transition hover:bg-canvas hover:text-ink" aria-label="Закрыть">
        <X className="size-5" aria-hidden="true" />
      </Primitive.Close>
    </header>
  );
}

/** Centered modal; becomes a bottom sheet on small screens. */
export function Dialog({ open, onOpenChange, trigger, title, description, footer, className, children }: OverlayProps) {
  return (
    <Primitive.Root open={open} onOpenChange={onOpenChange}>
      {trigger && <Primitive.Trigger asChild>{trigger}</Primitive.Trigger>}
      <Primitive.Portal>
        <Primitive.Overlay className={overlay} />
        <Primitive.Content
          className={cn("ui-dialog fixed inset-x-0 bottom-0 z-[1210] flex max-h-[92dvh] flex-col overflow-hidden rounded-t-3xl bg-white text-ink shadow-search outline-none sm:inset-x-auto sm:bottom-auto sm:left-1/2 sm:top-1/2 sm:w-[calc(100%-3rem)] sm:max-w-xl sm:-translate-x-1/2 sm:-translate-y-1/2 sm:rounded-3xl", className)}
          {...(description ? {} : { "aria-describedby": undefined })}
        >
          <Header title={title} description={description} />
          <div className="min-h-0 flex-1 overflow-y-auto px-5 py-5 sm:px-6">{children}</div>
          {footer && <footer className="flex flex-wrap justify-end gap-3 border-t border-line px-5 py-4 sm:px-6">{footer}</footer>}
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive.Root>
  );
}

export function Sheet({ open, onOpenChange, trigger, title, description, footer, side = "right", className, children }: OverlayProps & { side?: "left" | "right" }) {
  return (
    <Primitive.Root open={open} onOpenChange={onOpenChange}>
      {trigger && <Primitive.Trigger asChild>{trigger}</Primitive.Trigger>}
      <Primitive.Portal>
        <Primitive.Overlay className={overlay} />
        <Primitive.Content
          className={cn("fixed inset-y-0 z-[1210] flex w-[min(24rem,calc(100%-2.5rem))] flex-col bg-white text-ink shadow-search outline-none", side === "right" ? "ui-sheet-right right-0" : "ui-sheet-left left-0", className)}
          {...(description ? {} : { "aria-describedby": undefined })}
        >
          <Header title={title} description={description} />
          <div className="min-h-0 flex-1 overflow-y-auto p-5">{children}</div>
          {footer && <footer className="flex gap-3 border-t border-line p-5">{footer}</footer>}
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive.Root>
  );
}

export const DialogClose = Primitive.Close;
