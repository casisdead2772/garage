import type { Metadata } from 'next';
import Link from 'next/link';
import { ClaimStatusLabel, VerificationStatusLabel } from '@/components/status-labels';
import {
  CATEGORY_LABELS,
  CLAIM_STATUS_LABELS,
  VERIFICATION_STATUS_LABELS,
  displayName,
  listAutoServicePoints,
  type AutoServicePointCategory,
  type ClaimStatus,
  type VerificationStatus,
} from '@/lib/auto-service-points';

export const metadata: Metadata = {
  title: 'Сервисы',
};

function one(value: string | string[] | undefined): string {
  return Array.isArray(value) ? value[0] ?? '' : value ?? '';
}

export default async function ServicesPage({ searchParams }: PageProps<'/services'>) {
  const params = await searchParams;
  const query = one(params.q).trim();
  const rawCategory = one(params.category);
  const category = Object.hasOwn(CATEGORY_LABELS, rawCategory)
    ? rawCategory as AutoServicePointCategory
    : '';
  const rawClaim = one(params.claim);
  const claim = Object.hasOwn(CLAIM_STATUS_LABELS, rawClaim) ? rawClaim as ClaimStatus : '';
  const rawVerification = one(params.verification);
  const verification = Object.hasOwn(VERIFICATION_STATUS_LABELS, rawVerification)
    ? rawVerification as VerificationStatus
    : '';
  const duplicates = one(params.duplicates);
  const hasPhone = one(params.has_phone) === 'true';

  let result: Awaited<ReturnType<typeof listAutoServicePoints>> | null = null;
  try {
    result = await listAutoServicePoints({
      query,
      category,
      hasPhone,
      excludeDuplicates: duplicates === 'hide',
    });
  } catch {
    result = null;
  }

  const items = (result?.items ?? []).filter((point) => {
    if (claim && point.claim_status !== claim) return false;
    if (verification && point.verification_status !== verification) return false;
    if (duplicates === 'only' && !point.quality_flags.includes('possible_duplicate')) return false;
    return true;
  });

  return (
    <>
      <div className="page-heading">
        <div>
          <p className="eyebrow">Каталог</p>
          <h1 className="page-title">Точки обслуживания</h1>
          <p className="page-lead">Поиск по активным карточкам и просмотр статусов подтверждения.</p>
        </div>
        <Link className="button" href="/services/new">Создать карточку</Link>
      </div>

      <form className="filter-panel" action="/services" method="get">
        <label className="field field--search">
          <span>Поиск</span>
          <input type="search" name="q" defaultValue={query} placeholder="Название, адрес или телефон" />
        </label>
        <label className="field">
          <span>Категория</span>
          <select name="category" defaultValue={category}>
            <option value="">Все категории</option>
            {Object.entries(CATEGORY_LABELS).map(([value, label]) => (
              <option key={value} value={value}>{label}</option>
            ))}
          </select>
        </label>
        <label className="field">
          <span>Владелец</span>
          <select name="claim" defaultValue={claim}>
            <option value="">Любой статус</option>
            {Object.entries(CLAIM_STATUS_LABELS).map(([value, label]) => (
              <option key={value} value={value}>{label}</option>
            ))}
          </select>
        </label>
        <label className="field">
          <span>Проверка</span>
          <select name="verification" defaultValue={verification}>
            <option value="">Любой статус</option>
            {Object.entries(VERIFICATION_STATUS_LABELS).map(([value, label]) => (
              <option key={value} value={value}>{label}</option>
            ))}
          </select>
        </label>
        <label className="field">
          <span>Дубли</span>
          <select name="duplicates" defaultValue={duplicates}>
            <option value="">Все записи</option>
            <option value="only">Только возможные дубли</option>
            <option value="hide">Скрыть возможные дубли</option>
          </select>
        </label>
        <label className="checkbox-field">
          <input type="checkbox" name="has_phone" value="true" defaultChecked={hasPhone} />
          Только с телефоном
        </label>
        <div className="filter-actions">
          <button className="button" type="submit">Применить</button>
          <Link className="button button--secondary" href="/services">Сбросить</Link>
        </div>
      </form>

      <div className="results-summary" aria-live="polite">
        <strong>{result ? `Показано: ${items.length}` : 'Нет данных'}</strong>
        {result && result.total !== items.length && <span>после локальных фильтров из {result.total}</span>}
      </div>

      {!result ? (
        <section className="error-panel" role="alert">
          <h2>Не удалось загрузить сервисы</h2>
          <p>Проверьте доступность API и повторите запрос.</p>
        </section>
      ) : items.length === 0 ? (
        <section className="empty-state">
          <h2>Ничего не найдено</h2>
          <p>Измените условия поиска или сбросьте фильтры.</p>
        </section>
      ) : (
        <div className="table-wrap">
          <table className="data-table">
            <thead>
              <tr>
                <th>Сервис</th>
                <th>Категория</th>
                <th>Контакты</th>
                <th>Владелец</th>
                <th>Проверка</th>
                <th><span className="visually-hidden">Действие</span></th>
              </tr>
            </thead>
            <tbody>
              {items.map((point) => (
                <tr key={point.id}>
                  <td>
                    <Link className="service-name" href={`/services/${point.id}`}>{displayName(point)}</Link>
                    <span className="table-secondary">{point.address || 'Адрес не указан'}</span>
                    {point.quality_flags.includes('possible_duplicate') && (
                      <span className="quality-label">Возможный дубль</span>
                    )}
                  </td>
                  <td>{CATEGORY_LABELS[point.category]}</td>
                  <td>
                    {point.phone || '—'}
                    <span className="table-secondary">{point.website ? 'Есть сайт' : 'Сайт не указан'}</span>
                  </td>
                  <td><ClaimStatusLabel status={point.claim_status} /></td>
                  <td><VerificationStatusLabel status={point.verification_status} /></td>
                  <td><Link className="row-link" href={`/services/${point.id}`} aria-label={`Открыть ${displayName(point)}`}>→</Link></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  );
}
