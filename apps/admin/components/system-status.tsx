import { Badge, type BadgeTone } from '@/components/ui/badge';
import { formatTime } from '@/lib/format';
import { apiBaseUrl } from '@/lib/session';

const HEALTH_CHECK_TIMEOUT_MS = 3000;

type Health = 'ok' | 'database_down' | 'no_response';

const HEALTH_VIEW: Record<Health, { tone: BadgeTone; label: string; text: string }> = {
  ok: { tone: 'success', label: 'Работает', text: 'API и база данных отвечают.' },
  database_down: { tone: 'danger', label: 'Сбой', text: 'API отвечает, но сообщает о неготовности: проверьте базу данных.' },
  no_response: { tone: 'warning', label: 'Нет ответа', text: 'API не ответил за 3 секунды.' },
};

async function checkHealth(): Promise<Health> {
  try {
    const response = await fetch(`${apiBaseUrl()}/health/ready`, {
      cache: 'no-store',
      signal: AbortSignal.timeout(HEALTH_CHECK_TIMEOUT_MS),
    });
    return response.ok ? 'ok' : 'database_down';
  } catch {
    return 'no_response';
  }
}

/** Never throws: the page must render while the API is down. */
export async function SystemStatus() {
  const { tone, label, text } = HEALTH_VIEW[await checkHealth()];
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-2 text-sm">
      <Badge tone={tone}>{label}</Badge>
      <span>{text}</span>
      <span className="text-muted">Проверено в {formatTime(new Date())}</span>
    </div>
  );
}
