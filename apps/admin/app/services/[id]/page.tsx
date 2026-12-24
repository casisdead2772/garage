import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { OpeningHoursReadonly } from '@/components/opening-hours-readonly';
import { ServicePointForm } from '@/components/service-point-form';
import { ClaimStatusLabel, VerificationStatusLabel } from '@/components/status-labels';
import {
  CATEGORY_LABELS,
  PRICE_CATEGORY_LABELS,
  displayName,
  getAutoServicePoint,
} from '@/lib/auto-service-points';
import { currentUser } from '@/lib/auth';

export const metadata: Metadata = {
  title: 'Карточка сервиса',
};

const BOOKING_MODE_LABELS = {
  none: 'Не настроена',
  slots: 'Слоты',
  request: 'Заявки',
  both: 'Слоты и заявки',
} as const;

function externalUrl(value: string): string | null {
  try {
    const url = new URL(value);
    return url.protocol === 'http:' || url.protocol === 'https:' ? url.href : null;
  } catch {
    return null;
  }
}

export default async function ServiceDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const [point, user] = await Promise.all([getAutoServicePoint(id), currentUser()]);
  if (!point) notFound();
  const canEdit = user?.roles.includes('admin') ?? false;

  const website = externalUrl(point.website);
  const source = externalUrl(point.source_url);

  return (
    <>
      <nav className="breadcrumbs" aria-label="Хлебные крошки">
        <Link href="/services">Сервисы</Link>
        <span aria-hidden="true">/</span>
        <span>{displayName(point)}</span>
      </nav>

      <div className="page-heading">
        <div>
          <p className="eyebrow">{CATEGORY_LABELS[point.category]} · {point.city}</p>
          <h1 className="page-title">{displayName(point)}</h1>
          <p className="record-id">ID: {point.id}</p>
        </div>
        <div className="status-group">
          <ClaimStatusLabel status={point.claim_status} />
          <VerificationStatusLabel status={point.verification_status} />
          <span className="read-only-label">{canEdit ? 'Роль admin' : 'Только чтение'}</span>
        </div>
      </div>

      {point.quality_flags.includes('possible_duplicate') && (
        <section className="warning-panel">
          <strong>Возможный дубль</strong>
          <p>Не объединяйте карточку автоматически. Сначала проверьте адрес, телефон и источники.</p>
        </section>
      )}

      {canEdit ? (
        <ServicePointForm key={point.updated_at} point={point} />
      ) : (
        <div className="detail-grid">
          <section className="panel">
            <div className="panel__heading">
              <h2 className="section-title">Данные карточки</h2>
              <span className="read-only-label">Только чтение</span>
            </div>
            <dl className="detail-list">
              <div><dt>Название в источнике</dt><dd>{point.name}</dd></div>
              <div><dt>Название на русском</dt><dd>{point.name_ru || '—'}</dd></div>
              <div><dt>Категория</dt><dd>{CATEGORY_LABELS[point.category]}</dd></div>
              <div><dt>Бренд</dt><dd>{point.brand || '—'}</dd></div>
              <div><dt>Адрес</dt><dd>{point.address || '—'}</dd></div>
              <div><dt>Координаты</dt><dd>{point.latitude.toFixed(6)}, {point.longitude.toFixed(6)}</dd></div>
              <div><dt>Часовой пояс</dt><dd>{point.time_zone}</dd></div>
              <div><dt>Описание</dt><dd>{point.description || '—'}</dd></div>
            </dl>
          </section>

          <section className="panel">
            <h2 className="section-title">Контакты и запись</h2>
            <dl className="detail-list">
              <div>
                <dt>Телефон</dt>
                <dd>{point.phone ? <a href={`tel:${point.phone.replace(/[^+\d]/g, '')}`}>{point.phone}</a> : '—'}</dd>
              </div>
              <div>
                <dt>Сайт</dt>
                <dd>{website ? <a href={website} target="_blank" rel="noreferrer">Открыть сайт</a> : '—'}</dd>
              </div>
              <div>
                <dt>Часы работы</dt>
                <dd><OpeningHoursReadonly rules={point.opening_hours_rules} raw={point.opening_hours} /></dd>
              </div>
              <div><dt>Онлайн-запись</dt><dd>{BOOKING_MODE_LABELS[point.booking_mode]}</dd></div>
              <div><dt>Ценовая категория</dt><dd>{point.price_category ? PRICE_CATEGORY_LABELS[point.price_category] : '—'}</dd></div>
            </dl>
          </section>
        </div>
      )}

      <section className="panel source-panel">
        <div>
          <h2 className="section-title">Источник данных</h2>
          <p>{point.source_attribution || 'Не указан'}</p>
          {source && <a className="text-link" href={source} target="_blank" rel="noreferrer">Открыть исходную запись</a>}
        </div>
        <p className="panel-note">
          {canEdit
            ? 'Источник, координаты, онлайн-запись и статусы владения и проверки не редактируются в этой форме.'
            : 'Для редактирования основных данных требуется роль admin.'}
        </p>
      </section>
    </>
  );
}
