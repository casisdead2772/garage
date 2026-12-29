import { formatCount, formatOdometer, type MaintenanceReminder } from "@/lib/garage";

export const SOON_DAYS = 30;
const SOON_KM = 1000;
const DAY_MS = 86_400_000;

export type ReminderStatus = "overdue" | "soon" | "planned" | "done" | "paused";
export type PlannedReminder = { reminder: MaintenanceReminder; status: ReminderStatus; daysLeft: number | null };

const statusOrder: Record<ReminderStatus, number> = { overdue: 0, soon: 1, planned: 2, done: 3, paused: 4 };

export function daysUntil(date: string, today: string): number {
  return Math.round((Date.parse(date) - Date.parse(today)) / DAY_MS);
}

function planReminder(reminder: MaintenanceReminder, today: string): PlannedReminder {
  const daysLeft = reminder.next_due_date === null ? null : daysUntil(reminder.next_due_date, today);
  const isSoon = daysLeft !== null && daysLeft <= SOON_DAYS || reminder.remaining_km !== null && reminder.remaining_km <= SOON_KM;
  // A reminder without repeat has nothing to wait for once its work is recorded.
  const isDone = reminder.last_performed_on !== null && reminder.next_due_date === null && reminder.next_due_odometer_km === null;
  const status = !reminder.is_active ? "paused" : isDone ? "done" : reminder.is_overdue ? "overdue" : isSoon ? "soon" : "planned";
  return { reminder, status, daysLeft };
}

/** Lower is more urgent. Days and kilometres are compared as shares of their "soon" thresholds. */
function urgency({ reminder, daysLeft }: PlannedReminder): number {
  return Math.min(
    daysLeft === null ? Number.MAX_VALUE : daysLeft / SOON_DAYS,
    reminder.remaining_km === null ? Number.MAX_VALUE : reminder.remaining_km / SOON_KM,
  );
}

export function planReminders(reminders: MaintenanceReminder[], today: string): PlannedReminder[] {
  return reminders
    .map((reminder) => planReminder(reminder, today))
    .sort((a, b) => statusOrder[a.status] - statusOrder[b.status] || urgency(a) - urgency(b));
}

/** One line for the summary of the car: what is due and when. */
export function describeDue({ reminder, status, daysLeft }: PlannedReminder): string {
  // One reached limit is enough: "in 365 days" next to an exceeded mileage would only confuse.
  const relevant = (left: number | null): left is number => left !== null && (status !== "overdue" || left <= 0);
  return [
    relevant(daysLeft) && describeDaysLeft(daysLeft),
    relevant(reminder.remaining_km) && describeKmLeft(reminder.remaining_km),
  ].filter(Boolean).join(", ") || (reminder.next_due_odometer_km === null ? "" : `на ${formatOdometer(reminder.next_due_odometer_km)}`);
}

export function describeDaysLeft(days: number): string {
  if (days === 0) return "сегодня";
  const count = formatCount(Math.abs(days), "день", "дня", "дней");
  return days < 0 ? `просрочено на ${count}` : `через ${count}`;
}

export function describeKmLeft(km: number): string {
  return km < 0 ? `пробег превышен на ${formatOdometer(-km)}` : `осталось ${formatOdometer(km)}`;
}

export function describeRepeat({ repeat_every_km: km, repeat_every_months: months }: MaintenanceReminder): string {
  const parts = [km && formatOdometer(km), months && `${months} мес.`].filter(Boolean);
  return parts.length === 0 ? "Без повтора" : `Повтор каждые ${parts.join(" или ")}`;
}
