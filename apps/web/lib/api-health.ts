import { appConfig } from "../config/app";


const HEALTH_PATH = "/health/ready";
const HEALTH_TIMEOUT_MS = 3000;

export type HealthErrorReason =
  | "timeout"
  | "network"
  | "invalid-response"
  | "unexpected-status";

/**
 * Дискриминированный итог проверки /health/ready.
 * Никогда не бросает исключений — страница не должна падать
 * из-за недоступности API.
 */
export type ApiHealth =
  | { kind: "ok" }
  | { kind: "unavailable"; database: "down" | "unknown" }
  | { kind: "error"; reason: HealthErrorReason };

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function isTimeoutError(error: unknown): boolean {
  // Проверка по имени/сообщению, а не instanceof: в среде Next
  // fetch-обёртки ошибки могут приходить из другого реалма, через cause
  // или как отказ fetch при обрыве преррендера (PPR) — во всех случаях
  // причина одна: API не ответил за отведённое время.
  const current = error as { name?: unknown; cause?: unknown } | null;
  if (typeof current !== "object" || current === null) {
    return false;
  }
  if (current.name === "TimeoutError" || current.name === "AbortError") {
    return true;
  }
  const message =
    typeof (current as { message?: unknown }).message === "string"
      ? ((current as { message: string }).message ?? "")
      : "";
  if (message.includes("prerendering, fetch() rejects")) {
    return true;
  }
  const cause = current.cause as { name?: unknown } | null;
  return (
    typeof cause === "object" &&
    cause !== null &&
    (cause.name === "TimeoutError" || cause.name === "AbortError")
  );
}

/**
 * Запрашивает readiness-эндпоинт API.
 *
 * Контракт:
 * - 200 {"status":"ok","database":"up"}             → ok
 * - 503 {"status":"unavailable","database":"down"}  → unavailable
 * - всё остальное (сеть, таймаут, невалидный JSON,
 *   неожиданный статус)                            → error
 */
export async function getApiHealth(): Promise<ApiHealth> {
  const baseUrl = appConfig.api.internalUrl.replace(/\/+$/, "");
  const url = `${baseUrl}${HEALTH_PATH}`;

  let response: Response;
  try {
    response = await fetch(url, {
      cache: "no-store",
      signal: AbortSignal.timeout(HEALTH_TIMEOUT_MS),
    });
  } catch (error: unknown) {
    const reason: HealthErrorReason = isTimeoutError(error)
      ? "timeout"
      : "network";
    console.warn(`[api-health] запрос ${HEALTH_PATH} не выполнен: ${reason}`);
    return { kind: "error", reason };
  }

  let payload: unknown;
  try {
    payload = await response.json();
  } catch {
    console.warn(
      `[api-health] некорректный JSON в ответе ${HEALTH_PATH} (HTTP ${response.status})`,
    );
    return { kind: "error", reason: "invalid-response" };
  }

  if (!isRecord(payload)) {
    return { kind: "error", reason: "invalid-response" };
  }

  const { status, database } = payload;

  if (response.status === 200 && status === "ok" && database === "up") {
    return { kind: "ok" };
  }

  if (response.status === 503 && status === "unavailable") {
    return {
      kind: "unavailable",
      database: database === "down" ? "down" : "unknown",
    };
  }

  console.warn(
    `[api-health] неожиданный ответ ${HEALTH_PATH}: HTTP ${response.status}`,
  );
  return { kind: "error", reason: "unexpected-status" };
}
