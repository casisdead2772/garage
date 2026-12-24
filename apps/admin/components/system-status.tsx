import { appConfig } from '@/config/app';

const HEALTH_CHECK_TIMEOUT_MS = 3000;

type HealthResult =
  | { kind: 'ok'; database: string; checkedAt: Date }
  | { kind: 'unavailable'; database: string; checkedAt: Date }
  | { kind: 'error'; checkedAt: Date };

function apiBaseUrl(): string {
  return appConfig.api.internalUrl.replace(/\/+$/, '');
}

/** Показываем только origin без учётных данных — адрес может быть внутренним. */
function safeApiOrigin(url: string): string {
  try {
    const parsed = new URL(url);
    return parsed.port ? `${parsed.hostname}:${parsed.port}` : parsed.hostname;
  } catch {
    return 'внутренний адрес';
  }
}

async function checkHealth(): Promise<HealthResult> {
  const checkedAt = new Date();

  try {
    const response = await fetch(`${apiBaseUrl()}/health/ready`, {
      cache: 'no-store',
      signal: AbortSignal.timeout(HEALTH_CHECK_TIMEOUT_MS),
    });

    const body: unknown = await response.json().catch(() => null);
    const database =
      typeof body === 'object' &&
      body !== null &&
      'database' in body &&
      typeof body.database === 'string'
        ? body.database
        : 'unknown';

    if (response.status === 200) {
      return { kind: 'ok', database, checkedAt };
    }

    return { kind: 'unavailable', database, checkedAt };
  } catch {
    return { kind: 'error', checkedAt };
  }
}

function formatTime(date: Date): string {
  return date.toLocaleTimeString(appConfig.regional.locale, { hour12: false });
}

/**
 * Серверный компонент: запрашивает /health/ready внутреннего API
 * при каждом рендере (без кэша) и отражает контракт:
 * 200 {"status":"ok","database":"up"} / 503 {"status":"unavailable","database":"down"}.
 * Любая ошибка сети, таймаут или неожиданный формат — в graceful-состояние,
 * компонент никогда не падает вместе со страницей.
 */
export async function SystemStatus() {
  const health = await checkHealth();
  const origin = safeApiOrigin(apiBaseUrl());
  const checkedAt = formatTime(health.checkedAt);

  if (health.kind === 'ok') {
    return (
      <div className="status-card" role="status">
        <p className="status-line">
          <span className="status-badge status-badge-ok">Работает</span>
          <span className="status-text">
            API ({origin}) доступен, база данных —{' '}
            {health.database === 'up' ? 'в порядке' : health.database}.
          </span>
        </p>
        <p className="status-meta">Проверено в {checkedAt}</p>
      </div>
    );
  }

  if (health.kind === 'unavailable') {
    return (
      <div className="status-card" role="status">
        <p className="status-line">
          <span className="status-badge status-badge-down">Недоступно</span>
          <span className="status-text">
            API ({origin}) отвечает с ошибкой: база данных —{' '}
            {health.database === 'down' ? 'недоступна' : health.database}.
          </span>
        </p>
        <p className="status-meta">Проверено в {checkedAt}</p>
      </div>
    );
  }

  return (
    <div className="status-card" role="status">
      <p className="status-line">
        <span className="status-badge status-badge-unknown">Нет ответа</span>
        <span className="status-text">
          Не удалось получить статус API ({origin}): сервис не отвечает или
          проверка завершилась по таймауту. Данные на странице могут быть
          неактуальны.
        </span>
      </p>
      <p className="status-meta">Проверено в {checkedAt}</p>
    </div>
  );
}
