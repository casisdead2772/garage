import { useQuery } from "@tanstack/react-query";
import { ApiError, apiRequest } from "@/lib/api-client";
import type { AcceptedReport, DriverReport, Recognition, ReportInput, ReportPhoto, ServiceReport, WorkReport } from "@/lib/reports";

const pointReports = (pointId: string) => `/api/service/points/${encodeURIComponent(pointId)}/work-reports`;
const pointReport = (pointId: string, id: string) => `${pointReports(pointId)}/${encodeURIComponent(id)}`;
const myReport = (id: string) => `/api/my/work-reports/${encodeURIComponent(id)}`;

const CHANGED = { 409: "Отчёт уже изменили в другом окне. Обновите страницу" };

export const reportKeys = {
  list: (pointId: string) => ["reports", pointId, "list"] as const,
  detail: (pointId: string, id: string) => ["reports", pointId, id] as const,
  mine: ["my-reports"] as const,
  myDetail: (id: string) => ["my-reports", id] as const,
};

export type NewReport =
  | { booking_id: string }
  | { booking_request_id: string }
  | Pick<WorkReport, "customer_name" | "customer_phone" | "vehicle_description" | "vehicle_plate">;

/** Returns the report that the visit already has, or a new draft. */
export function openReport(pointId: string, body: NewReport): Promise<ServiceReport> {
  return apiRequest(pointReports(pointId), {
    method: "POST", body,
    messages: { 409: "Отчёт можно сделать только по подтверждённой записи в день визита или позже" },
  });
}

export function fetchReports(pointId: string): Promise<{ items: WorkReport[] }> {
  return apiRequest(pointReports(pointId), { fallback: "Не удалось загрузить отчёты" });
}

export function fetchReport(pointId: string, id: string): Promise<ServiceReport> {
  return apiRequest(pointReport(pointId, id), { messages: { 404: "Отчёт не найден или у вас нет доступа к этому сервису" } });
}

export function saveReport(pointId: string, id: string, body: ReportInput): Promise<ServiceReport> {
  return apiRequest(pointReport(pointId, id), { method: "PUT", body, messages: CHANGED });
}

export function sendReport(pointId: string, id: string, body: ReportInput): Promise<ServiceReport> {
  return apiRequest(`${pointReport(pointId, id)}/send`, {
    method: "POST", body,
    messages: { 409: "Отчёт или запись уже изменили в другом окне. Обновите страницу" },
  });
}

/** A link for a customer without an account. Each call makes a new one; earlier links keep working. */
export function shareReport(pointId: string, id: string): Promise<{ token: string; expires_at: string }> {
  return apiRequest(`${pointReport(pointId, id)}/share`, { method: "POST" });
}

export function deleteReport(pointId: string, id: string): Promise<void> {
  return apiRequest(pointReport(pointId, id), { method: "DELETE" });
}

export function uploadPhoto(pointId: string, id: string, file: File): Promise<ReportPhoto> {
  const body = new FormData();
  body.append("file", file);
  return apiRequest(`${pointReport(pointId, id)}/photos`, {
    method: "POST", body,
    messages: { 409: "К отчёту можно приложить не больше 10 фото", 413: "Файл больше 10 МБ", 415: "Подходят только фото JPEG или PNG и файлы PDF" },
  });
}

export function deletePhoto(pointId: string, id: string, photoId: string): Promise<void> {
  return apiRequest(`${pointReport(pointId, id)}/photos/${encodeURIComponent(photoId)}`, { method: "DELETE" });
}

export function recognizePhoto(pointId: string, id: string, photoId: string): Promise<Recognition> {
  return apiRequest(`${pointReport(pointId, id)}/photos/${encodeURIComponent(photoId)}/recognize`, {
    method: "POST",
    messages: { 503: "Распознавание сейчас недоступно. Заполните отчёт вручную" },
    fallback: "Не удалось распознать фото. Заполните отчёт вручную",
  });
}

export const servicePhotoUrl = (pointId: string, id: string) => (photoId: string) => `${pointReport(pointId, id)}/photos/${encodeURIComponent(photoId)}`;
export const myPhotoUrl = (id: string) => (photoId: string) => `${myReport(id)}/photos/${encodeURIComponent(photoId)}`;

/** Reports for the driver, also those made without a booking and found by the phone. */
export function useMyReports() {
  // Personal data is dropped from the cache on leave, so another account never sees it.
  return useQuery({ queryKey: reportKeys.mine, queryFn: () => apiRequest<{ items: DriverReport[] }>("/api/my/work-reports"), gcTime: 0 });
}

export function fetchMyReport(id: string): Promise<DriverReport> {
  return apiRequest(myReport(id), { messages: { 404: "Отчёт не найден. Возможно, он отправлен на другой номер телефона" } });
}

export type ReminderChoice = { item_id: string; reminder_id: string };

export function acceptReport(id: string, body: { version: number; vehicle_id: string; reminders: ReminderChoice[] }): Promise<AcceptedReport> {
  return apiRequest(`${myReport(id)}/accept`, {
    method: "POST", body,
    messages: { 409: "Сервис изменил отчёт, или он уже добавлен к другой машине. Обновите страницу", 404: "Машина или напоминание не найдены. Обновите страницу" },
  });
}

export const isNotFound = (error: unknown) => error instanceof ApiError && error.status === 404;
