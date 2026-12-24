import { appConfig } from "../config/app";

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
};

export type GarageVehicleList = {
  items: GarageVehicle[];
  total_cost_minor: number;
  currency: string;
};

export type MaintenanceEntry = {
  id: string;
  vehicle_id: string;
  reminder_id: string | null;
  title: string;
  performed_on: string;
  odometer_km: number;
  cost_minor: number | null;
  currency: string;
  notes: string;
  created_at: string;
  updated_at: string;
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
};

export type FuelStats = {
  total_liters: number;
  total_cost_minor: number;
  currency: string;
  tracked_distance_km: number;
  latest_consumption_l_100km: number | null;
  average_consumption_l_100km: number | null;
};

export type GarageVehicleDetail = GarageVehicle & {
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
};

export type MaintenanceEntryInput = {
  title: string;
  performed_on: string;
  odometer_km: number;
  cost_minor: number | null;
  notes: string;
  reminder_id: string | null;
  repeat_every_km: number | null;
  repeat_every_months: number | null;
};

export type MaintenanceReminderInput = {
  title: string;
  repeat_every_km: number | null;
  repeat_every_months: number | null;
  next_due_date: string | null;
  next_due_odometer_km: number | null;
  is_active: boolean;
};

export type FuelEntryInput = {
  fueled_on: string;
  odometer_km: number;
  liters: number;
  cost_minor: number | null;
  full_tank: boolean;
  station: string;
  notes: string;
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

export function formatDate(value: string): string {
  return new Intl.DateTimeFormat(appConfig.regional.locale, { day: "numeric", month: "long", year: "numeric" }).format(
    new Date(`${value}T12:00:00`),
  );
}
