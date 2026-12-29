"use client";

import { useState, type FormEvent } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { Field, Textarea } from "@/components/ui/field";
import { IntervalFields } from "@/features/booking/interval-fields";
import { parseZonedInterval, toZonedInput } from "@/lib/booking-time";
import type { BookingRequest } from "@/lib/bookings";

export type Proposal = { starts_at: string; ends_at: string; decision_comment: string };

type ProposeFormProps = {
  request: BookingRequest;
  timeZone: string;
  pending: boolean;
  error: string | null;
  onSubmit: (proposal: Proposal) => void;
};

export function ProposeDialog({ open, onOpenChange, ...form }: ProposeFormProps & { open: boolean; onOpenChange: (open: boolean) => void }) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange} title="Предложить другое время" description={`Часовой пояс: ${form.timeZone}`}>
      <ProposeForm {...form} />
    </Dialog>
  );
}

function ProposeForm({ request, timeZone, pending, error, onSubmit }: ProposeFormProps) {
  const [startsAt, setStartsAt] = useState(() => toZonedInput(request.proposed_starts_at ?? request.desired_starts_at, timeZone));
  const [endsAt, setEndsAt] = useState(() => toZonedInput(request.proposed_ends_at ?? request.desired_ends_at, timeZone));
  const [comment, setComment] = useState("");
  const [errors, setErrors] = useState<{ startsAt?: string; endsAt?: string }>({});

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const interval = parseZonedInterval(startsAt, endsAt, timeZone);
    if (!interval.ok) {
      setErrors({ [interval.field]: interval.message });
      return;
    }
    onSubmit({ starts_at: interval.startsAt, ends_at: interval.endsAt, decision_comment: comment.trim() });
  }

  return (
    <form className="grid gap-4" onSubmit={submit} noValidate>
      <IntervalFields
        startsAt={startsAt}
        endsAt={endsAt}
        errors={errors}
        disabled={pending}
        onStartChange={(value) => { setStartsAt(value); setErrors({}); }}
        onEndChange={(value) => { setEndsAt(value); setErrors({}); }}
      />
      <Field label={<>Комментарий <span className="font-normal text-muted">(необязательно)</span></>} hint="Клиент увидит этот текст в своих записях">
        <Textarea value={comment} maxLength={2000} rows={3} disabled={pending} onChange={(event) => setComment(event.target.value)} />
      </Field>
      {error && <Alert>{error}</Alert>}
      <Button type="submit" loading={pending}>Отправить предложение</Button>
    </form>
  );
}
