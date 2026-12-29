"use client";

import { useState, type FormEvent } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog, DialogClose } from "@/components/ui/dialog";
import { Field, Textarea } from "@/components/ui/field";

type ReasonDialogProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description: string;
  submitLabel: string;
  required?: boolean;
  pending: boolean;
  error: string | null;
  onSubmit: (reason: string) => void;
};

/** Confirms a negative decision and collects the text the client will see. */
export function ReasonDialog({ open, onOpenChange, title, description, ...form }: ReasonDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange} title={title} description={description}>
      <ReasonForm {...form} />
    </Dialog>
  );
}

function ReasonForm({ submitLabel, required, pending, error, onSubmit }: Omit<ReasonDialogProps, "open" | "onOpenChange" | "title" | "description">) {
  const [reason, setReason] = useState("");
  const [missing, setMissing] = useState(false);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (required && !reason.trim()) {
      setMissing(true);
      return;
    }
    onSubmit(reason.trim());
  }

  return (
    <form className="grid gap-4" onSubmit={submit} noValidate>
      <Field
        label={required ? "Причина" : <>Причина <span className="font-normal text-muted">(необязательно)</span></>}
        hint="Клиент увидит этот текст в своих записях"
        error={missing && "Укажите причину"}
      >
        <Textarea value={reason} maxLength={2000} rows={4} aria-invalid={missing} disabled={pending} onChange={(event) => { setReason(event.target.value); setMissing(false); }} />
      </Field>
      {error && <Alert>{error}</Alert>}
      <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
        <DialogClose asChild><Button variant="secondary" disabled={pending}>Не менять</Button></DialogClose>
        <Button type="submit" variant="danger" loading={pending}>{submitLabel}</Button>
      </div>
    </form>
  );
}
