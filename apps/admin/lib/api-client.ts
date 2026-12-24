/** Browser-side client for the /api/* route handlers. */
export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    /** Original API text, usually in English. For branching and logs, not for display. */
    readonly serverMessage = "",
  ) {
    super(message);
    this.name = "ApiError";
  }
}

const STATUS_MESSAGES: Record<number, string> = {
  400: "Проверьте введённые данные и попробуйте ещё раз",
  401: "Нужно войти в аккаунт",
  403: "Недостаточно прав для этого действия",
  404: "Данные не найдены. Возможно, они были удалены",
  409: "Данные уже изменились. Обновите страницу и попробуйте ещё раз",
  413: "Слишком большой объём данных",
  429: "Слишком много попыток. Подождите немного и повторите",
  502: "Нет связи с сервером. Попробуйте ещё раз",
  503: "Сервис временно недоступен. Попробуйте позже",
};

type ApiRequestOptions = Omit<RequestInit, "body"> & {
  /** Sent as JSON. FormData is passed through unchanged. */
  body?: unknown;
  /** Context-specific texts by status, for example { 409: "Это время уже заняли" }. */
  messages?: Partial<Record<number, string>>;
  fallback?: string;
};

export async function apiRequest<T>(path: string, { body, messages, fallback, headers, ...init }: ApiRequestOptions = {}): Promise<T> {
  const isForm = typeof FormData !== "undefined" && body instanceof FormData;
  let response: Response;
  try {
    response = await fetch(path, {
      cache: "no-store",
      ...init,
      headers: body === undefined || isForm ? headers : { "content-type": "application/json", ...headers },
      body: body === undefined ? undefined : isForm ? body : JSON.stringify(body),
    });
  } catch (reason) {
    if (reason instanceof DOMException && reason.name === "AbortError") throw reason;
    throw new ApiError("Нет соединения. Проверьте интернет и попробуйте ещё раз", 0);
  }
  if (response.status === 204) return undefined as T;
  const payload = (await response.json().catch(() => null)) as (T & { error?: { message?: string } }) | null;
  if (!response.ok || payload === null) {
    const serverMessage = payload?.error?.message ?? "";
    const message = messages?.[response.status]
      ?? (/[а-яё]/i.test(serverMessage) ? serverMessage : undefined)
      ?? STATUS_MESSAGES[response.status]
      ?? fallback
      ?? "Что-то пошло не так. Попробуйте ещё раз";
    throw new ApiError(message, response.status, serverMessage);
  }
  return payload;
}

export function errorText(reason: unknown, fallback = "Что-то пошло не так. Попробуйте ещё раз"): string {
  return reason instanceof ApiError ? reason.message : fallback;
}
