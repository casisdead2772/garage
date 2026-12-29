import type { ServiceProfilePoint } from "@/lib/service-cabinet";
import { hoursDraft, hoursPatch, sameHours, type HoursDraft } from "./hours/hours-draft";

export type ProfileDraft = {
  phone: string;
  website: string;
  description: string;
  hours: HoursDraft;
};
export type ProfileField = keyof ProfileDraft;

const PROFILE_FIELDS: ProfileField[] = ["phone", "website", "hours", "description"];

export const PROFILE_FIELD_LABELS: Record<ProfileField, string> = {
  phone: "телефон",
  website: "сайт",
  hours: "часы работы",
  description: "описание",
};

export function profileDraft(point: ServiceProfilePoint): ProfileDraft {
  return {
    phone: point.phone ?? "",
    website: point.website ?? "",
    description: point.description ?? "",
    hours: hoursDraft(point),
  };
}

function sameField(left: ProfileDraft, right: ProfileDraft, field: ProfileField): boolean {
  return field === "hours" ? sameHours(left.hours, right.hours) : left[field].trim() === right[field].trim();
}

export function sameProfile(left: ProfileDraft, right: ProfileDraft): boolean {
  return PROFILE_FIELDS.every((field) => sameField(left, right, field));
}

/**
 * Moves unsaved edits onto a newer version of the point. Edited fields stay,
 * the rest take the new values. `conflicts` are fields changed on both sides.
 */
export function rebaseProfile(draft: ProfileDraft, base: ProfileDraft, next: ProfileDraft) {
  const edited = PROFILE_FIELDS.filter((field) => !sameField(draft, base, field));
  const pick = <F extends ProfileField>(field: F): ProfileDraft[F] => edited.includes(field) ? draft[field] : next[field];
  return {
    draft: { phone: pick("phone"), website: pick("website"), description: pick("description"), hours: pick("hours") },
    conflicts: edited.filter((field) => !sameField(base, next, field) && !sameField(draft, next, field)),
  };
}

export type ProfilePart = "contacts" | "hours";

/** Each page sends only its own fields. */
export function profilePatch(draft: ProfileDraft, updatedAt: string, part: ProfilePart) {
  if (part === "hours") return { updated_at: updatedAt, ...hoursPatch(draft.hours) };
  return {
    updated_at: updatedAt,
    phone: draft.phone.trim(),
    website: draft.website.trim(),
    description: draft.description.trim(),
  };
}

/** The same normalization and E.164 check as in the API. An empty phone removes the value. */
export function isValidPhone(value: string): boolean {
  const normalized = value.trim().replace(/[ \-().]/g, "").replace(/^00/, "+");
  return normalized === "" || /^\+[1-9]\d{7,14}$/.test(normalized);
}

export function withProtocol(value: string): string {
  const trimmed = value.trim();
  return !trimmed || /^[a-z][a-z\d+.-]*:/i.test(trimmed) ? trimmed : `https://${trimmed}`;
}
