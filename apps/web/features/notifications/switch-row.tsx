import type { ReactNode } from "react";

export function SwitchRow({ label, hint, checked, disabled, onChange }: {
  label: ReactNode;
  hint?: ReactNode;
  checked: boolean;
  disabled?: boolean;
  onChange: (checked: boolean) => void;
}) {
  return (
    <label className="flex min-h-12 cursor-pointer items-center justify-between gap-4 py-3 text-sm">
      <span className="min-w-0">
        <span className="font-semibold text-ink">{label}</span>
        {hint && <span className="mt-0.5 block leading-5 text-muted">{hint}</span>}
      </span>
      <input className="shrink-0" type="checkbox" role="switch" checked={checked} disabled={disabled} onChange={(event) => onChange(event.target.checked)} />
    </label>
  );
}
