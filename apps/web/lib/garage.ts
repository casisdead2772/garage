import { appConfig } from "@/config/app";

export type GarageVehicle = {
  id: string;
  make: string;
  model: string;
  model_year: number | null;
  license_plate: string;
  current_odometer_km: number | null;
  notes: string;
  entries_count: number;
  total_cost_minor: number;
  currency: string;
  created_at: string;
  updated_at: string;
  make_tag_id: string | null;
  vin: string;
  /** Works and documents whose time has come. */
  overdue_count: number;
};

export type GarageVehicleList = {
  items: GarageVehicle[];
  total_cost_minor: number;
  currency: string;
};

export type GarageFile = {
  id: string;
  name: string;
  content_type: string;
  size_bytes: number;
  created_at: string;
};

export type MaintenanceEntry = {
  id: string;
  vehicle_id: string;
  reminder_id: string | null;
  title: string;
  performed_on: string;
  /** Null when the mileage of the work is unknown. */
  odometer_km: number | null;
  cost_minor: number | null;
  currency: string;
  notes: string;
  created_at: string;
  updated_at: string;
  work_tag_id: string | null;
  /** Every reminder this work moved; reminder_id is the first of them. */
  reminder_ids: string[];
  files: GarageFile[];
  /** The service report that the record came from. */
  work_order_id: string | null;
  /** The facts are still the ones from that report. */
  service_confirmed: boolean;
};

export type MaintenanceReminder = {
  id: string;
  vehicle_id: string;
  title: string;
  repeat_every_km: number | null;
  repeat_every_months: number | null;
  is_active: boolean;
  last_performed_on: string | null;
  last_odometer_km: number | null;
  next_due_date: string | null;
  next_due_odometer_km: number | null;
  remaining_km: number | null;
  is_overdue: boolean;
  created_at: string;
  updated_at: string;
  work_tag_id: string | null;
  last_entry_id: string | null;
  /** The last work has no mileage, so the due mileage did not move. */
  needs_odometer: boolean;
};

export type FuelEntry = {
  id: string;
  vehicle_id: string;
  fueled_on: string;
  odometer_km: number;
  liters: number;
  cost_minor: number | null;
  currency: string;
  full_tank: boolean;
  station: string;
  notes: string;
  distance_from_previous_full_km: number | null;
  consumption_l_100km: number | null;
  created_at: string;
  updated_at: string;
  missed_previous: boolean;
  possible_missed_refuel: boolean;
  files: GarageFile[];
};

export type FuelStats = {
  total_liters: number;
  total_cost_minor: number;
  currency: string;
  tracked_distance_km: number;
  latest_consumption_l_100km: number | null;
  average_consumption_l_100km: number | null;
};

export type GarageDocumentKind = "insurance" | "inspection" | "registration" | "other";

export type GarageDocument = {
  id: string;
  vehicle_id: string;
  kind: GarageDocumentKind;
  title: string;
  expires_on: string | null;
  notes: string;
  files: GarageFile[];
  created_at: string;
  updated_at: string;
};

export type GarageCosts = {
  currency: string;
  this_year_minor: number;
  /** Only months with costs, the latest first. Months are YYYY-MM. */
  by_month: { month: string; maintenance_minor: number; fuel_minor: number }[];
  /** "fuel", a group of works or "other", the largest first. */
  by_type: { type: string; amount_minor: number }[];
  per_km_minor: number | null;
  distance_km: number;
  unpriced_count: number;
};

export type GarageVehicleDetail = GarageVehicle & {
  odometer_updated_on: string | null;
  /** A guess from the average. Always show it as one. */
  odometer_estimate: { odometer_km: number; daily_km: number; based_on_days: number } | null;
  costs: GarageCosts;
  documents: GarageDocument[];
  entries: MaintenanceEntry[];
  reminders: MaintenanceReminder[];
  fuel_entries: FuelEntry[];
  fuel_stats: FuelStats;
};

export type GarageVehicleInput = {
  make: string;
  model: string;
  model_year: number | null;
  license_plate: string;
  current_odometer_km: number | null;
  notes: string;
  make_tag_id?: string | null;
  vin?: string;
};

export type MaintenanceEntryInput = {
  title: string;
  performed_on: string;
  odometer_km: number | null;
  cost_minor: number | null;
  notes: string;
  reminder_id: string | null;
  repeat_every_km: number | null;
  repeat_every_months: number | null;
  work_tag_id: string | null;
};

export type MaintenanceReminderInput = {
  title: string;
  repeat_every_km: number | null;
  repeat_every_months: number | null;
  next_due_date: string | null;
  next_due_odometer_km: number | null;
  is_active: boolean;
  work_tag_id: string | null;
};

export type GarageDocumentInput = {
  kind: GarageDocumentKind;
  title: string;
  expires_on: string | null;
  notes: string;
};

export type HistoryShareFields = { show_plate: boolean; show_vin: boolean; show_prices: boolean; show_notes: boolean };

export type HistoryShare = HistoryShareFields & {
  id: string;
  expires_at: string;
  created_at: string;
  /** Present only in the answer to the creation. */
  token?: string;
};

/** What a buyer sees. Hidden fields are absent. */
export type SharedHistory = {
  make: string;
  model: string;
  model_year: number | null;
  odometer_km: number | null;
  currency: string;
  show: HistoryShareFields;
  expires_at: string;
  license_plate?: string;
  vin?: string;
  entries: { title: string; performed_on: string; odometer_km: number | null; cost_minor?: number; notes?: string; service_confirmed: boolean }[];
};

export type DeletedGarageItem = {
  kind: "vehicle" | "entry" | "fuel_entry" | "reminder" | "document" | "file";
  id: string;
  title: string;
  deleted_at: string;
  restore_until: string;
};

export type FuelEntryInput = {
  fueled_on: string;
  odometer_km: number;
  liters: number;
  cost_minor: number | null;
  full_tank: boolean;
  station: string;
  notes: string;
  missed_previous: boolean;
};

export function formatMoney(minor: number | null, currency: string = appConfig.regional.currency): string {
  if (minor === null) return "Цена не указана";
  return `${(minor / 100).toLocaleString(appConfig.regional.locale, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} ${currency}`;
}

export function formatOdometer(value: number): string {
  return `${value.toLocaleString(appConfig.regional.locale)} км`;
}

export function formatLiters(value: number): string {
  return `${value.toLocaleString(appConfig.regional.locale, { maximumFractionDigits: 3 })} л`;
}

export function formatConsumption(value: number): string {
  return `${value.toLocaleString(appConfig.regional.locale, { minimumFractionDigits: 1, maximumFractionDigits: 1 })} л/100 км`;
}

const dateFormatter = new Intl.DateTimeFormat(appConfig.regional.locale, { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" });

/** Formats a calendar date (YYYY-MM-DD) without shifting it between time zones. */
export function formatDate(value: string): string {
  return dateFormatter.format(new Date(`${value}T00:00:00Z`));
}

/** Calendar date of a moment in the configured regional time zone, for example of an expiry time. */
export function formatDay(value: string): string {
  return formatDate(todayInRegion(new Date(value)));
}

/** Moves a calendar date by months; the 31st becomes the last day of a shorter month. */
export function addMonths(value: string, months: number): string {
  const [year, month, day] = value.split("-").map(Number);
  const lastDay = new Date(Date.UTC(year, month + months, 0)).getUTCDate();
  return new Date(Date.UTC(year, month - 1 + months, Math.min(day, lastDay))).toISOString().slice(0, 10);
}

/** Current calendar date (YYYY-MM-DD) in the configured regional time zone. */
export function todayInRegion(now: Date = new Date()): string {
  const parts = new Intl.DateTimeFormat("en", { year: "numeric", month: "2-digit", day: "2-digit", timeZone: appConfig.regional.timeZone }).formatToParts(now);
  const part = (type: Intl.DateTimeFormatPartTypes) => parts.find((item) => item.type === type)?.value ?? "";
  return `${part("year")}-${part("month")}-${part("day")}`;
}

const pluralRules = new Intl.PluralRules(appConfig.regional.locale);

export function formatCount(count: number, one: string, few: string, many: string): string {
  const category = pluralRules.select(count);
  return `${count.toLocaleString(appConfig.regional.locale)} ${category === "one" ? one : category === "few" ? few : many}`;
}
