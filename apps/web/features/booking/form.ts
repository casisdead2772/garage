import { ApiError, errorText } from "@/lib/api-client";
import type { GarageVehicle } from "@/lib/garage";

export type BookingMode = "day" | "slots" | "request";
export type BookingField = "service" | "day" | "slot" | "startsAt" | "name" | "phone" | "comment";
export type BookingErrors = Partial<Record<BookingField, string>>;

/** Same rule as the API: E.164 after removing usual separators, 00 is accepted instead of +. */
export function isValidPhone(raw: string): boolean {
  const phone = raw.trim().replace(/[ \-().]/g, "").replace(/^00/, "+");
  return /^\+[1-9]\d{7,14}$/.test(phone);
}

/** The car without its plate: the plate is a separate field. */
export function vehicleName(vehicle: GarageVehicle): string {
  return [vehicle.make, vehicle.model, vehicle.model_year]
    .map((part) => String(part ?? "").trim())
    .filter(Boolean)
    .join(" ");
}

export function vehicleLabel(vehicle: GarageVehicle): string {
  const plate = vehicle.license_plate.trim();
  return plate ? `${vehicleName(vehicle)}, ${plate}` : vehicleName(vehicle);
}

export function needsLogin(error: unknown): boolean {
  return error instanceof ApiError && error.status === 401;
}

/** 409: taken by someone else. 404: the slot has started or was removed by a schedule change. */
export function isSlotGone(error: unknown): boolean {
  return error instanceof ApiError && (error.status === 409 || error.status === 404);
}

export function submitErrorText(error: unknown, mode: BookingMode): string {
  if (isSlotGone(error)) {
    if (mode === "day") return "Этот день уже занят. Выберите другой: остальные данные сохранены.";
    return mode === "slots"
      ? "Это время уже недоступно. Выберите другое: остальные данные сохранены."
      : "Сервис не может принять заявку с такими данными. Обновите страницу или измените услугу и время.";
  }
  // The request may have been saved although the answer was lost, so do not invite a blind retry.
  if (error instanceof ApiError && (error.status === 0 || error.status >= 500)) {
    return "Ответ сервера не получен, но запись могла сохраниться. Прежде чем отправлять ещё раз, проверьте «Мои записи» или уточните у сервиса.";
  }
  return errorText(error);
}
