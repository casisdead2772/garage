import { DateTimePicker } from "@/components/ui/date-picker";
import { Field } from "@/components/ui/field";
import { addMinutesToInput } from "@/lib/booking-time";

/** The wished start in the service zone. The end follows from the length of the job. */
export function StartField({ value, minutes, error, disabled, onChange }: {
  value: string;
  /** Null until the job is known. */
  minutes: number | null;
  error?: string;
  disabled?: boolean;
  onChange: (value: string) => void;
}) {
  const end = minutes ? addMinutesToInput(value, minutes) : "";
  return (
    <Field
      className="sm:max-w-sm"
      label="Когда вам удобно"
      hint={end && `Работа займёт время примерно до ${end.slice(11)}`}
      error={error}
    >
      <DateTimePicker data-field="startsAt" aria-label="Когда вам удобно, дата" timeLabel="Когда вам удобно, время" value={value} aria-invalid={Boolean(error)} disabled={disabled} onValueChange={onChange} />
    </Field>
  );
}
