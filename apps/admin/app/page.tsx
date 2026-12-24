import Link from 'next/link';
import { SystemStatus } from '@/components/system-status';
import {
  CATEGORY_LABELS,
  listAutoServicePoints,
  type AutoServicePointCategory,
} from '@/lib/auto-service-points';

export default async function DashboardPage() {
  let catalog: Awaited<ReturnType<typeof listAutoServicePoints>> | null = null;
  try {
    catalog = await listAutoServicePoints();
  } catch {
    catalog = null;
  }

  const items = catalog?.items ?? [];
  const withPhone = items.filter((point) => point.phone).length;
  const verified = items.filter((point) => point.verification_status === 'verified').length;
  const claimed = items.filter((point) => point.claim_status === 'claimed').length;
  const duplicates = items.filter((point) => point.quality_flags.includes('possible_duplicate')).length;
  const categories = Object.entries(CATEGORY_LABELS) as [AutoServicePointCategory, string][];

  return (
    <>
      <div className="page-heading">
        <div>
          <p className="eyebrow">Обзор платформы</p>
          <h1 className="page-title">Дашборд</h1>
          <p className="page-lead">Активный каталог города и состояние локального API.</p>
        </div>
        <Link className="button button--secondary" href="/services">Открыть каталог</Link>
      </div>

      {catalog ? (
        <>
          <section className="metrics-grid" aria-label="Показатели каталога">
            <article className="metric-card">
              <span>Всего точек</span>
              <strong>{catalog.total}</strong>
              <small>активные записи каталога</small>
            </article>
            <article className="metric-card">
              <span>С телефоном</span>
              <strong>{withPhone}</strong>
              <small>{catalog.total ? Math.round(withPhone / catalog.total * 100) : 0}% карточек</small>
            </article>
            <article className="metric-card">
              <span>Подтверждено</span>
              <strong>{verified}</strong>
              <small>проверенные карточки</small>
            </article>
            <article className="metric-card">
              <span>С владельцем</span>
              <strong>{claimed}</strong>
              <small>подтверждённое управление</small>
            </article>
          </section>

          <div className="dashboard-grid">
            <section className="panel" aria-labelledby="categories-title">
              <div className="panel__heading">
                <div>
                  <p className="eyebrow">Состав каталога</p>
                  <h2 id="categories-title" className="section-title">По категориям</h2>
                </div>
              </div>
              <ul className="category-stats">
                {categories.map(([category, label]) => {
                  const count = items.filter((point) => point.category === category).length;
                  return (
                    <li key={category}>
                      <Link href={`/services?category=${category}`}>
                        <span>{label}</span>
                        <strong>{count}</strong>
                      </Link>
                    </li>
                  );
                })}
              </ul>
            </section>

            <section className="panel" aria-labelledby="quality-title">
              <p className="eyebrow">Качество данных</p>
              <h2 id="quality-title" className="section-title">Требуют внимания</h2>
              <div className="quality-number">{duplicates}</div>
              <p className="muted">возможных дублей в стартовом наборе</p>
              <Link className="text-link" href="/services?duplicates=only">Показать проблемные карточки</Link>
              <p className="panel-note">Автоматического объединения нет: каждое совпадение требует ручной проверки.</p>
            </section>
          </div>
        </>
      ) : (
        <section className="error-panel" role="alert">
          <h2>Данные каталога недоступны</h2>
          <p>Не удалось получить список точек из API. Состояние системы показано ниже.</p>
          <Link className="text-link" href="/services">Открыть страницу каталога</Link>
        </section>
      )}

      <section aria-labelledby="system-status-title" className="section">
        <h2 id="system-status-title" className="section-title">Состояние системы</h2>
        <SystemStatus />
      </section>
    </>
  );
}
