import { DateTimePicker } from "@/components/ui/date-picker";
import { Field } from "@/components/ui/field";

/** Two date and time pickers whose values are wall-clock time in the service zone, not the device zone. */
export function IntervalFields({ startsAt, endsAt, errors, disabled, onStartChange, onEndChange }: {
  startsAt: string;
  endsAt: string;
  errors: { startsAt?: string; endsAt?: string };
  disabled?: boolean;
  onStartChange: (value: string) => void;
  onEndChange: (value: string) => void;
}) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <Field label="Начало" error={errors.startsAt}>
        <DateTimePicker data-field="startsAt" aria-label="Начало, дата" timeLabel="Начало, время" value={startsAt} aria-invalid={Boolean(errors.startsAt)} disabled={disabled} onValueChange={onStartChange} />
      </Field>
      <Field label="Окончание" error={errors.endsAt}>
        <DateTimePicker data-field="endsAt" aria-label="Окончание, дата" timeLabel="Окончание, время" value={endsAt} aria-invalid={Boolean(errors.endsAt)} disabled={disabled} onValueChange={onEndChange} />
      </Field>
    </div>
  );
}
