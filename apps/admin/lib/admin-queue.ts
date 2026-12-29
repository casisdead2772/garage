import { apiBaseUrl } from './session';

/** The API returns at most 100 requests and has no cursor for the queues. */
const QUEUE_LIMIT = 100;

export type QueueResult<T> =
  | { status: 'ok'; items: T[]; total: number }
  | { status: 'anonymous' }
  | { status: 'unavailable' };

export async function loadAdminQueue<T>(
  queue: 'claims' | 'tag-requests' | 'appeals',
  requestStatus: string,
  token: string,
  limit = QUEUE_LIMIT,
): Promise<QueueResult<T>> {
  try {
    const params = new URLSearchParams({ status: requestStatus, limit: String(limit) });
    const response = await fetch(`${apiBaseUrl()}/api/v1/admin/${queue}?${params}`, {
      headers: { authorization: `Bearer ${token}` },
      cache: 'no-store',
      signal: AbortSignal.timeout(5000),
    });
    if (response.status === 401) return { status: 'anonymous' };
    if (!response.ok) return { status: 'unavailable' };
    const { items, total } = (await response.json()) as { items: T[]; total: number };
    return { status: 'ok', items, total };
  } catch {
    return { status: 'unavailable' };
  }
}
