import { useState } from "react";

/** Form values plus a flag telling whether they differ from what the form opened with. */
export function useDraft<T extends Record<string, string | boolean>>(createInitial: () => T) {
  const [initial] = useState(createInitial);
  const [values, setValues] = useState(initial);
  return {
    values,
    change: (patch: Partial<T>) => setValues((current) => ({ ...current, ...patch })),
    dirty: Object.keys(initial).some((key) => initial[key] !== values[key]),
  };
}

export function optionalNumber(value: string): number | null {
  return value === "" ? null : Number(value);
}

export function minorToInput(minor: number | null | undefined): string {
  return minor === null || minor === undefined ? "" : (minor / 100).toString();
}

export function inputToMinor(value: string): number | null {
  return value === "" ? null : Math.round(Number(value) * 100);
}
