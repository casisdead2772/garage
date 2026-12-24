import {
  CATEGORY_LABELS,
  CLAIM_STATUS_LABELS,
  VERIFICATION_STATUS_LABELS,
  isPossibleDuplicate,
  type AutoServicePoint,
} from './auto-service-points';

export type SearchParams = Record<string, string | string[] | undefined>;

export interface ServiceFilters {
  q: string;
  category: string;
  claim: string;
  verification: string;
  duplicates: string;
  has_phone: string;
}

function one(value: string | string[] | undefined): string {
  return (Array.isArray(value) ? value[0] : value) ?? '';
}

function known(value: string, options: object): string {
  return Object.hasOwn(options, value) ? value : '';
}

/** Unknown values are dropped, so an outdated link still opens the list. */
export function parseServiceFilters(params: SearchParams): { filters: ServiceFilters; page: number } {
  const page = Number(one(params.page));
  return {
    filters: {
      q: one(params.q).trim().slice(0, 200),
      category: known(one(params.category), CATEGORY_LABELS),
      claim: known(one(params.claim), CLAIM_STATUS_LABELS),
      verification: known(one(params.verification), VERIFICATION_STATUS_LABELS),
      duplicates: known(one(params.duplicates), { only: true, hide: true }),
      has_phone: known(one(params.has_phone), { true: true }),
    },
    page: Number.isInteger(page) && page > 0 ? page : 1,
  };
}

export function servicesHref(filters: ServiceFilters, page = 1): string {
  const params = new URLSearchParams(Object.entries(filters).filter(([, value]) => value));
  if (page > 1) params.set('page', String(page));
  const query = params.toString();
  return query ? `/services?${query}` : '/services';
}

/** Conditions the catalog API does not support. */
export function matchesLocalFilters(point: AutoServicePoint, filters: ServiceFilters): boolean {
  return (!filters.claim || point.claim_status === filters.claim)
    && (!filters.verification || point.verification_status === filters.verification)
    && (filters.duplicates !== 'only' || isPossibleDuplicate(point));
}
