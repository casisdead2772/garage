import {
  createHoursDraft,
  hoursPatch,
  validateWeek,
  type HoursDraft,
  type OpeningHoursRule,
} from './opening-hours';

const PROFILE_FIELDS = [
  'name', 'name_ru', 'category', 'brand', 'phone', 'website', 'description', 'price_category',
] as const;

type ProfileField = (typeof PROFILE_FIELDS)[number];
type LocationField = 'address' | 'city' | 'time_zone' | 'latitude' | 'longitude';

export type ProfileFields = Record<ProfileField, string>;
export type LocationFields = Record<LocationField, string>;
export type FieldErrors = Partial<Record<ProfileField | LocationField | 'hours', string>>;

export interface ServicePointDraft {
  fields: ProfileFields;
  hours: HoursDraft;
}

export type ServicePointPatch = Partial<ProfileFields> & { opening_hours?: string; opening_hours_rules?: OpeningHoursRule[] };

/** Only what the administrator changed, so an old value the API no longer accepts does not block other edits. */
export function buildPatch(original: ServicePointDraft, draft: ServicePointDraft): ServicePointPatch {
  const patch: ServicePointPatch = {};
  for (const field of PROFILE_FIELDS) {
    const value = draft.fields[field].trim();
    if (value !== original.fields[field].trim()) patch[field] = value;
  }
  return { ...patch, ...hoursPatch(original.hours, draft.hours) };
}

export function isPhone(value: string): boolean {
  return /^\+[1-9]\d{7,14}$/.test(value.replace(/[ ().-]/g, '').replace(/^00/, '+'));
}

export function isWebsite(value: string): boolean {
  if (/\s/.test(value)) return false;
  try {
    const url = new URL(value);
    return (url.protocol === 'http:' || url.protocol === 'https:') && !url.username && !url.password;
  } catch {
    return false;
  }
}

/** Checks only the fields present in the patch. */
export function validatePatch(patch: ServicePointPatch, draft: ServicePointDraft): FieldErrors {
  const errors: FieldErrors = {};
  if (patch.name === '') errors.name = 'Укажите название';
  if (patch.phone && !isPhone(patch.phone)) errors.phone = 'Нужен международный формат: + и код страны';
  if (patch.website && !isWebsite(patch.website)) errors.website = 'Нужен полный адрес, например https://example.com';
  const hours = patch.opening_hours_rules ? validateWeek(draft.hours.days) : '';
  if (hours) errors.hours = hours;
  return errors;
}

export function parseCoordinate(value: string, limit: number): number | null {
  const text = value.trim().replace(',', '.');
  if (!/^-?\d+(\.\d+)?$/.test(text)) return null;
  const number = Number(text);
  return Math.abs(number) <= limit ? number : null;
}

/** Splits a pair copied from a map, for example "52.2297, 21.0122". */
export function parseCoordinatePair(value: string): Pick<LocationFields, 'latitude' | 'longitude'> | null {
  const match = /^\s*(-?\d+\.\d+)[,;\s]+(-?\d+\.\d+)\s*$/.exec(value);
  return match?.[1] && match[2] ? { latitude: match[1], longitude: match[2] } : null;
}

export function validateLocation(location: LocationFields): FieldErrors {
  const errors: FieldErrors = {};
  if (!location.address.trim()) errors.address = 'Укажите адрес';
  if (!location.city.trim()) errors.city = 'Укажите город';
  if (parseCoordinate(location.latitude, 90) === null) errors.latitude = 'Число от -90 до 90';
  if (parseCoordinate(location.longitude, 180) === null) errors.longitude = 'Число от -180 до 180';
  if (!isTimeZone(location.time_zone.trim())) errors.time_zone = TIME_ZONE_PROBLEM;
  return errors;
}

export const TIME_ZONE_PROBLEM = 'Название из базы IANA, например Europe/Warsaw';

export function isTimeZone(value: string): boolean {
  try {
    if (!value) return false;
    new Intl.DateTimeFormat('en', { timeZone: value });
    return true;
  } catch {
    return false;
  }
}

export function buildCreatePayload(draft: ServicePointDraft, location: LocationFields) {
  const fields = Object.fromEntries(PROFILE_FIELDS.map((field) => [field, draft.fields[field].trim()]));
  const hours = hoursPatch(createHoursDraft('', []), draft.hours);
  return {
    ...fields,
    ...hours,
    address: location.address.trim(),
    city: location.city.trim(),
    time_zone: location.time_zone.trim(),
    latitude: parseCoordinate(location.latitude, 90),
    longitude: parseCoordinate(location.longitude, 180),
  };
}
