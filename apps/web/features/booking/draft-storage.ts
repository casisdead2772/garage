import type { VehicleDraft } from "./vehicle-picker";

export type BookingDraft = { serviceId: string; name: string; phone: string; comment: string; vehicle: VehicleDraft | null };

const key = (pointId: string) => `booking-draft:${pointId}`;

/** What was typed survives a reload or a look at the service page, until the tab is closed. */
export function readDraft(pointId: string): BookingDraft | null {
  try {
    const draft = JSON.parse(sessionStorage.getItem(key(pointId)) ?? "null") as Partial<BookingDraft> | null;
    return draft && [draft.serviceId, draft.name, draft.phone, draft.comment].every((value) => typeof value === "string") ? draft as BookingDraft : null;
  } catch {
    return null;
  }
}

export function saveDraft(pointId: string, draft: BookingDraft | null) {
  try {
    if (draft) sessionStorage.setItem(key(pointId), JSON.stringify(draft));
    else sessionStorage.removeItem(key(pointId));
  } catch {
    // Storage may be switched off; the form works without it.
  }
}
