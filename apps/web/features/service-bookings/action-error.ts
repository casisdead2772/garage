import { ApiError, errorText } from "@/lib/api-client";

export function isConflict(error: unknown): boolean {
  return error instanceof ApiError && error.status === 409;
}

export function actionErrorText(error: unknown): string {
  if (error instanceof ApiError) {
    // One status covers a busy resource and a changed record; only the API text tells them apart.
    if (/no booking resource|no longer available/i.test(error.serverMessage)) {
      return "На это время нет свободного поста. Предложите клиенту другое время.";
    }
    if (/already started/i.test(error.serverMessage)) return "Визит уже начался, отменить его нельзя.";
    if (error.status === 409) return "Запись уже изменили в другом окне. Список обновлён, проверьте статус.";
    if (/must be in the future/i.test(error.serverMessage)) return "Это время уже прошло. Предложите клиенту другое время.";
  }
  return errorText(error);
}
