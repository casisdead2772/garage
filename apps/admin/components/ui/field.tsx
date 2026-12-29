import type { ComponentProps, ReactNode } from "react";
import { appConfig } from '@/config/app';
import { cn } from '@/lib/cn';
import { formatPhone } from '@/lib/phone';

/** Look of every form control, including the select and date triggers. */
export const controlClass =
  "w-full min-w-0 rounded-xl border border-field bg-white px-3.5 text-base font-normal text-ink outline-none transition placeholder:text-muted hover:border-muted focus:border-plate focus:ring-4 focus:ring-plate/15 disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted aria-invalid:border-danger aria-invalid:focus:border-danger aria-invalid:focus:ring-danger/15 sm:text-sm";

/** Label, control, hint and error. The control must be the only form element inside. */
export function Field({ label, hint, error, className, children }: {
  label: ReactNode;
  hint?: ReactNode;
  error?: ReactNode;
  className?: string;
  children: ReactNode;
}) {
  return (
    <label className={cn("grid min-w-0 content-start gap-2 text-sm font-semibold text-ink", className)}>
      <span>{label}</span>
      {children}
      {hint && <span className="text-xs font-normal leading-5 text-muted">{hint}</span>}
      {error && <span className="text-xs font-medium leading-5 text-danger" role="alert">{error}</span>}
    </label>
  );
}

export function Input({ className, ...props }: ComponentProps<"input">) {
  return <input className={cn(controlClass, 'min-h-12 py-3', className)} {...props} />;
}

export function PhoneInput({ value, onChange, ...props }: ComponentProps<'input'>) {
  return (
    <Input
      {...props}
      type="tel"
      inputMode="tel"
      maxLength={appConfig.regional.phoneMask.length}
      placeholder={props.placeholder ?? appConfig.regional.phoneExample}
      value={typeof value === 'string' ? formatPhone(value) : value}
      onChange={(event) => {
        event.target.value = formatPhone(event.target.value);
        onChange?.(event);
      }}
    />
  );
}

export function Textarea({ className, ...props }: ComponentProps<"textarea">) {
  return <textarea className={cn(controlClass, "min-h-24 resize-y py-3 leading-6", className)} {...props} />;
}

export function NativeSelect({ className, ...props }: ComponentProps<"select">) {
  return <select className={cn(controlClass, "min-h-12 py-3 pr-9", className)} {...props} />;
}
