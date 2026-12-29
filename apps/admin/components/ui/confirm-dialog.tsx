"use client";

import * as Primitive from "@radix-ui/react-alert-dialog";
import type { ReactNode } from "react";
import { Button } from "./button";

export function ConfirmDialog({ trigger, title, description, confirmLabel, cancelLabel = "Отмена", destructive = false, onConfirm }: {
  trigger: ReactNode;
  title: ReactNode;
  description: ReactNode;
  confirmLabel: string;
  cancelLabel?: string;
  destructive?: boolean;
  onConfirm: () => void;
}) {
  return (
    <Primitive.Root>
      <Primitive.Trigger asChild>{trigger}</Primitive.Trigger>
      <Primitive.Portal>
        <Primitive.Overlay className="ui-overlay fixed inset-0 z-[1200] bg-ink/45 backdrop-blur-[2px]" />
        <Primitive.Content className="ui-dialog fixed inset-x-4 bottom-4 z-[1210] rounded-3xl bg-white p-6 text-ink shadow-search outline-none sm:inset-x-auto sm:bottom-auto sm:left-1/2 sm:top-1/2 sm:w-full sm:max-w-md sm:-translate-x-1/2 sm:-translate-y-1/2">
          <Primitive.Title className="text-lg font-bold tracking-[-0.02em]">{title}</Primitive.Title>
          <Primitive.Description className="mt-2 text-sm leading-6 text-muted">{description}</Primitive.Description>
          <div className="mt-6 flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
            <Primitive.Cancel asChild><Button variant="secondary">{cancelLabel}</Button></Primitive.Cancel>
            <Primitive.Action asChild><Button variant={destructive ? "danger" : "primary"} onClick={onConfirm}>{confirmLabel}</Button></Primitive.Action>
          </div>
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive.Root>
  );
}
