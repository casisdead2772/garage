import { getApiHealth, type ApiHealth } from "@/lib/api-health";

const STATUS_COPY: Record<
  ApiHealth["kind"],
  { title: string; detail: string; tone: "ok" | "warn" | "danger" }
> = {
  ok: {
    title: "API и база данных работают",
    detail: "Платформа готова к подключению сервисов.",
    tone: "ok",
  },
  unavailable: {
    title: "База данных временно недоступна",
    detail: "API отвечает, но данные не обслуживаются. Запись откроется после восстановления.",
    tone: "warn",
  },
  error: {
    title: "Не удаётся проверить состояние платформы",
    detail: "Проверка не пройдена: API не отвечает или вернул неожиданный результат.",
    tone: "danger",
  },
};

const REASON_COPY: Record<string, string> = {
  timeout: "Сервер не ответил за отведённое время.",
  network: "Нет соединения с сервером API.",
  "invalid-response": "Сервер вернул ответ в неожиданном формате.",
  "unexpected-status": "Сервер вернул неожиданный код состояния.",
};

const STATUS_DOT_CLASSES = {
  ok: "h-2.5 w-2.5 shrink-0 rounded-full bg-success",
  warn: "h-2.5 w-2.5 shrink-0 rounded-full bg-amber-500",
  danger: "h-2.5 w-2.5 shrink-0 rounded-full bg-brand",
  pending: "h-2.5 w-2.5 shrink-0 animate-pulse rounded-full bg-muted",
} as const;

/** Server Component: состояние readiness API с обработанной сетевой ошибкой. */
export default async function ApiStatus() {
  const health = await getApiHealth();
  const copy = STATUS_COPY[health.kind];
  const reason = health.kind === "error" ? REASON_COPY[health.reason] : undefined;

  return (
    <section className="rounded-2xl border border-line bg-white p-5 font-sans text-ink shadow-sm" aria-labelledby="status-title">
      <div className="flex items-center gap-2.5">
        <span className={STATUS_DOT_CLASSES[copy.tone]} aria-hidden="true" />
        <h2 id="status-title" className="text-sm font-bold">Состояние платформы</h2>
      </div>
      <p className="mt-3 text-sm font-semibold text-ink">{copy.title}</p>
      <p className="mt-1.5 text-sm leading-relaxed text-muted">{reason ?? copy.detail}</p>
    </section>
  );
}

export function ApiStatusFallback() {
  return (
    <section className="rounded-2xl border border-line bg-white p-5 font-sans text-ink shadow-sm" aria-labelledby="status-title">
      <div className="flex items-center gap-2.5">
        <span className={STATUS_DOT_CLASSES.pending} aria-hidden="true" />
        <h2 id="status-title" className="text-sm font-bold">Состояние платформы</h2>
      </div>
      <p className="mt-3 text-sm text-muted" role="status">Проверяем доступность API…</p>
    </section>
  );
}
