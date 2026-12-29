"use client";

import { useQuery } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { Field, Textarea } from "@/components/ui/field";
import { ToggleChip } from "@/components/ui/toggle-chip";
import { fetchSlots } from "@/features/booking/api";
import { IntervalFields } from "@/features/booking/interval-fields";
import { formatInterval, parseZonedInterval, toZonedInput } from "@/lib/booking-time";
import type { BookingRequest } from "@/lib/bookings";

export type Proposal = { starts_at: string; ends_at: string; decision_comment: string };

const SUGGESTED = 6;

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

  const length = Date.parse(request.desired_ends_at) - Date.parse(request.desired_starts_at);
  const slots = useQuery({
    queryKey: ["propose-slots", request.auto_service_point_id, request.service_id],
    queryFn: () => fetchSlots(request.auto_service_point_id, request.service_id, null),
    gcTime: 0,
  }).data?.items ?? [];
  // The nearest free time to what the client asked for.
  const wished = Date.parse(request.desired_starts_at);
  const suggested = slots.filter((slot) => Date.parse(slot.starts_at) !== wished)
    .sort((a, b) => Math.abs(Date.parse(a.starts_at) - wished) - Math.abs(Date.parse(b.starts_at) - wished))
    .slice(0, SUGGESTED).sort((a, b) => Date.parse(a.starts_at) - Date.parse(b.starts_at));

  function choose(start: string, end: string) {
    // The client asked for a longer visit than the usual one.
    const ends = Math.max(Date.parse(end), Date.parse(start) + length);
    setStartsAt(toZonedInput(start, timeZone));
    setEndsAt(toZonedInput(ends, timeZone));
    setErrors({});
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const interval = parseZonedInterval(startsAt, endsAt, timeZone);
    if (!interval.ok) {
      setErrors({ [interval.field]: interval.message });
      return;
    }
    if (Date.parse(interval.startsAt) === wished && Date.parse(interval.endsAt) === Date.parse(request.desired_ends_at)) {
      setErrors({ startsAt: "Клиент и так просит это время. Выберите другое или подтвердите заявку" });
      return;
    }
    onSubmit({ starts_at: interval.startsAt, ends_at: interval.endsAt, decision_comment: comment.trim() });
  }

  return (
    <form className="grid gap-4" onSubmit={submit} noValidate>
      {suggested.length > 0 && (
        <div>
          <p className="text-sm font-semibold">Ближайшее свободное</p>
          <div className="mt-2 flex flex-wrap gap-2">
            {suggested.map((slot) => <ToggleChip className="min-h-11" pressed={startsAt === toZonedInput(slot.starts_at, timeZone)} disabled={pending} onClick={() => choose(slot.starts_at, slot.ends_at)} key={slot.starts_at}>{formatInterval(slot.starts_at, slot.ends_at, timeZone)}</ToggleChip>)}
          </div>
        </div>
      )}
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
