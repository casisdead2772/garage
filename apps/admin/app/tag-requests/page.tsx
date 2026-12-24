import type { Metadata } from 'next';
import Link from 'next/link';
import { TagRequestsModeration } from '@/components/tag-requests-moderation';
import { accessToken, apiBaseUrl, currentUser } from '@/lib/auth';
import type { TagRequestList, TagRequestStatus } from '@/lib/tag-requests';

export const metadata: Metadata = {
  title: 'Специализации и марки',
};

const STATUSES: { value: TagRequestStatus; label: string }[] = [
  { value: 'pending', label: 'На проверке' },
  { value: 'verified', label: 'Подтверждённые' },
  { value: 'rejected', label: 'Отклонённые' },
];

export default async function TagRequestsPage({
  searchParams,
}: {
  searchParams: Promise<{ status?: string | string[] }>;
}) {
  const params = await searchParams;
  const requested = Array.isArray(params.status) ? params.status[0] : params.status;
  const status = STATUSES.some((item) => item.value === requested)
    ? requested as TagRequestStatus
    : 'pending';
  const user = await currentUser();

  if (!user) {
    return (
      <section className="empty-state empty-state--large">
        <p className="eyebrow">Защищённый раздел</p>
        <h1 className="page-title">Нужен вход администратора</h1>
        <p>Очередь специализаций и марок содержит данные заявителей и доступна только после аутентификации.</p>
        <Link className="button" href="/login?next=/tag-requests">Войти</Link>
      </section>
    );
  }
  if (!user.roles.includes('admin')) {
    return (
      <section className="error-panel" role="alert">
        <p className="eyebrow">403</p>
        <h1 className="page-title">Недостаточно прав</h1>
        <p>Аккаунт {user.phone} не имеет роли admin. Backend отклонит решения даже при прямом запросе.</p>
      </section>
    );
  }

  let result: TagRequestList | null = null;
  let requestError = '';
  try {
    const token = await accessToken();
    const response = await fetch(`${apiBaseUrl()}/api/v1/admin/tag-requests?status=${status}&limit=100`, {
      headers: { authorization: `Bearer ${token}` },
      cache: 'no-store',
      signal: AbortSignal.timeout(5000),
    });
    if (response.status === 401) {
      requestError = 'Сессия истекла. Войдите повторно.';
    } else if (response.status === 403) {
      requestError = 'API отклонил доступ: требуется роль admin.';
    } else if (!response.ok) {
      requestError = 'API отклонил запрос очереди специализаций и марок.';
    } else {
      result = await response.json() as TagRequestList;
    }
  } catch {
    requestError = 'Не удалось связаться с API.';
  }

  const returnPath = encodeURIComponent(`/tag-requests?status=${status}`);

  return (
    <>
      <div className="page-heading">
        <div>
          <p className="eyebrow">Модерация · {user.phone}</p>
          <h1 className="page-title">Специализации и марки сервисов</h1>
          <p className="page-lead">Проверяйте подтверждения перед публикацией статуса специализации или марки.</p>
        </div>
        <span className="read-only-label">Роль admin</span>
      </div>

      <nav className="status-tabs" aria-label="Статусы специализаций и марок">
        {STATUSES.map((item) => (
          <Link
            key={item.value}
            className={item.value === status ? 'is-active' : ''}
            href={`/tag-requests?status=${item.value}`}
          >
            {item.label}
          </Link>
        ))}
      </nav>

      {requestError ? (
        <section className="error-panel" role="alert">
          <h2>Очередь недоступна</h2>
          <p>{requestError}</p>
          {requestError.includes('Сессия') && (
            <Link className="button" href={`/login?next=${returnPath}`}>Войти снова</Link>
          )}
        </section>
      ) : result ? (
        <>
          <div className="results-summary"><strong>В статусе: {result.total}</strong></div>
          <TagRequestsModeration items={result.items} />
        </>
      ) : null}
    </>
  );
}
