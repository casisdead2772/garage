import type { Metadata } from 'next';
import Link from 'next/link';
import { ClaimsModeration } from '@/components/claims-moderation';
import { accessToken, apiBaseUrl, currentUser } from '@/lib/auth';
import type { ClaimList, ClaimStatus } from '@/lib/claims';

export const metadata: Metadata = {
  title: 'Заявки на владение',
};

const STATUSES: { value: ClaimStatus; label: string }[] = [
  { value: 'pending', label: 'На проверке' },
  { value: 'approved', label: 'Одобренные' },
  { value: 'rejected', label: 'Отклонённые' },
];

export default async function ClaimsPage({ searchParams }: { searchParams: Promise<{ status?: string | string[] }> }) {
  const params = await searchParams;
  const requested = Array.isArray(params.status) ? params.status[0] : params.status;
  const status = STATUSES.some((item) => item.value === requested) ? requested as ClaimStatus : 'pending';
  const user = await currentUser();

  if (!user) {
    return (
      <section className="empty-state empty-state--large">
        <p className="eyebrow">Защищённый раздел</p>
        <h1 className="page-title">Нужен вход администратора</h1>
        <p>Очередь содержит персональные данные заявителей и доступна только после аутентификации.</p>
        <Link className="button" href="/login?next=/claims">Войти</Link>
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

  let result: ClaimList | null = null;
  let requestError = '';
  try {
    const token = await accessToken();
    const response = await fetch(`${apiBaseUrl()}/api/v1/admin/claims?status=${status}&limit=100`, {
      headers: { authorization: `Bearer ${token}` },
      cache: 'no-store',
      signal: AbortSignal.timeout(5000),
    });
    if (response.status === 401) {
      requestError = 'Сессия истекла. Войдите повторно.';
    } else if (!response.ok) {
      requestError = 'API отклонил запрос очереди.';
    } else {
      result = await response.json() as ClaimList;
    }
  } catch {
    requestError = 'Не удалось связаться с API.';
  }

  return (
    <>
      <div className="page-heading">
        <div>
          <p className="eyebrow">Модерация · {user.phone}</p>
          <h1 className="page-title">Заявки на управление карточкой</h1>
          <p className="page-lead">Решение меняет владельца только в одной транзакции и сохраняется в аудите.</p>
        </div>
        <span className="read-only-label">Роль admin</span>
      </div>

      <nav className="status-tabs" aria-label="Статусы заявок">
        {STATUSES.map((item) => (
          <Link key={item.value} className={item.value === status ? 'is-active' : ''} href={`/claims?status=${item.value}`}>
            {item.label}
          </Link>
        ))}
      </nav>

      {requestError ? (
        <section className="error-panel" role="alert">
          <h2>Очередь недоступна</h2>
          <p>{requestError}</p>
          {requestError.includes('Сессия') && <Link className="button" href="/login?next=/claims">Войти снова</Link>}
        </section>
      ) : result ? (
        <>
          <div className="results-summary"><strong>В статусе: {result.total}</strong></div>
          <ClaimsModeration items={result.items} />
        </>
      ) : null}
    </>
  );
}
