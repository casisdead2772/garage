import { useCallback, useState } from "react";
import { useLeaveWarning, type CabinetSection, type ReportDirty } from "./unsaved-changes";

/** Leave warning for a page whose forms report unsaved input. */
export function useSectionDirty(): ReportDirty {
  const [dirty, setDirty] = useState<Partial<Record<CabinetSection, boolean>>>({});
  useLeaveWarning(Object.values(dirty).some(Boolean));
  return useCallback((section, value) => setDirty((current) => ({ ...current, [section]: value })), []);
}
