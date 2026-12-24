import { Plus, SearchX, ServerOff } from 'lucide-react';
import type { Metadata } from 'next';
import Form from 'next/form';
import Link from 'next/link';
import { Suspense } from 'react';
import { PageHeader } from '@/components/page-header';
import { RetryButton } from '@/components/retry-button';
import { ServiceList } from '@/components/service-list';
import { CardsSkeleton } from '@/components/skeletons';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Field, Input } from '@/components/ui/field';
import { Select } from '@/components/ui/select';
import { EmptyState } from '@/components/ui/states';
import {
  CATEGORY_LABELS,
  CLAIM_STATUS_LABELS,
  VERIFICATION_STATUS_LABELS,
  listAutoServicePoints,
  type AutoServicePoint,
} from '@/lib/auto-service-points';
import {
  matchesLocalFilters,
  parseServiceFilters,
  servicesHref,
  type SearchParams,
  type ServiceFilters,
} from '@/lib/service-filters';

export const metadata: Metadata = {
  title: 'Сервисы',
};

const DUPLICATE_LABELS = { only: 'Только возможные дубли', hide: 'Без возможных дублей' };

function FilterSelect({ label, name, value, all, options }: {
  label: string;
  name: keyof ServiceFilters;
  value: string;
  all: string;
  options: Record<string, string>;
}) {
  return (
    <Field label={label}>
      <Select name={name} defaultValue={value}
        options={[{ value: '', label: all }, ...Object.entries(options).map(([option, text]) => ({ value: option, label: text }))]} />
    </Field>
  );
}

async function Results({ filters, page }: { filters: ServiceFilters; page: number }) {
  let items: AutoServicePoint[];
  try {
    items = await listAutoServicePoints({
      query: filters.q,
      category: filters.category,
      hasPhone: filters.has_phone === 'true',
      excludeDuplicates: filters.duplicates === 'hide',
    });
  } catch {
    return (
      <EmptyState icon={<ServerOff className="size-6" />} title="Не удалось загрузить сервисы"
        description="Сервер не ответил или вернул ошибку." action={<RetryButton />} />
    );
  }
  const found = items.filter((point) => matchesLocalFilters(point, filters));
  if (found.length === 0) {
    return (
      <EmptyState icon={<SearchX className="size-6" />} title="Ничего не найдено" description="Измените запрос или сбросьте фильтры."
        action={<Button asChild variant="secondary"><Link href="/services" prefetch={false}>Сбросить фильтры</Link></Button>} />
    );
  }
  return <ServiceList points={found} filters={filters} page={page} />;
}

export default async function ServicesPage({ searchParams }: { searchParams: Promise<SearchParams> }) {
  const { filters, page } = parseServiceFilters(await searchParams);
  const filterKey = servicesHref(filters);

  return (
    <>
      <PageHeader
        title="Сервисы"
        action={(
          <div className="flex flex-wrap gap-3">
            <Button asChild variant="secondary"><Link href="/services/hidden" prefetch={false}>Скрытые</Link></Button>
            <Button asChild><Link href="/services/new" prefetch={false}><Plus className="size-4" aria-hidden="true" />Создать карточку</Link></Button>
          </div>
        )}
      />

      <Card className="mb-6">
        {/* The key resets uncontrolled fields when the filters change through a link. */}
        <Form key={filterKey} action="/services" prefetch={false} className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <Field label="Поиск" className="sm:col-span-2 lg:col-span-4">
            <Input type="search" name="q" defaultValue={filters.q} maxLength={200} placeholder="Название, адрес или телефон" />
          </Field>
          <FilterSelect label="Категория" name="category" value={filters.category} all="Все категории" options={CATEGORY_LABELS} />
          <FilterSelect label="Владелец" name="claim" value={filters.claim} all="Любой статус" options={CLAIM_STATUS_LABELS} />
          <FilterSelect label="Проверка" name="verification" value={filters.verification} all="Любой статус" options={VERIFICATION_STATUS_LABELS} />
          <FilterSelect label="Дубли" name="duplicates" value={filters.duplicates} all="Все карточки" options={DUPLICATE_LABELS} />
          <div className="flex flex-wrap items-center justify-between gap-3 sm:col-span-2 lg:col-span-4">
            <label className="inline-flex min-h-11 items-center gap-3 text-sm font-medium">
              <input type="checkbox" name="has_phone" value="true" defaultChecked={filters.has_phone === 'true'} />
              Только с телефоном
            </label>
            <div className="flex flex-wrap gap-3">
              <Button asChild variant="ghost"><Link href="/services" prefetch={false}>Сбросить</Link></Button>
              <Button type="submit">Показать</Button>
            </div>
          </div>
        </Form>
      </Card>

      <Suspense key={servicesHref(filters, page)} fallback={<CardsSkeleton count={5} className="h-24" />}>
        <Results filters={filters} page={page} />
      </Suspense>
    </>
  );
}
