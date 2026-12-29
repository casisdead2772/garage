import type { OpeningHoursRule } from './opening-hours';
import { apiBaseUrl } from './session';

export const CATEGORY_LABELS = {
  car_repair: 'СТО',
  car_wash: 'Автомойка',
  tyres: 'Шиномонтаж',
  vehicle_inspection: 'Техосмотр',
  car_detailing: 'Детейлинг',
} as const;

export const PRICE_CATEGORY_LABELS = {
  economy: 'Эконом',
  medium: 'Средний',
  premium: 'Премиум',
} as const;

export const BOOKING_MODE_LABELS = {
  none: 'Не настроена',
  slots: 'Слоты',
  request: 'Заявки',
  both: 'Слоты и заявки',
} as const;

export const CLAIM_STATUS_LABELS = {
  unclaimed: 'Нет владельца',
  pending: 'Заявка проверяется',
  claimed: 'Есть владелец',
} as const;

export const VERIFICATION_STATUS_LABELS = {
  unverified: 'Не проверено',
  verified: 'Проверено',
  rejected: 'Отклонено',
} as const;

export type AutoServicePointCategory = keyof typeof CATEGORY_LABELS;
export type ClaimStatus = keyof typeof CLAIM_STATUS_LABELS;
export type VerificationStatus = keyof typeof VERIFICATION_STATUS_LABELS;

export interface AutoServicePoint {
  id: string;
  updated_at: string;
  name: string;
  name_ru: string;
  category: AutoServicePointCategory;
  phone: string;
  address: string;
  city: string;
  latitude: number;
  longitude: number;
  website: string;
  opening_hours: string;
  opening_hours_rules: OpeningHoursRule[];
  description: string;
  brand: string;
  image_url: string;
  time_zone: string;
  price_category: '' | keyof typeof PRICE_CATEGORY_LABELS;
  booking_mode: keyof typeof BOOKING_MODE_LABELS;
  claim_status: ClaimStatus;
  verification_status: VerificationStatus;
  quality_flags: string[];
  source_url: string;
  source_attribution: string;
}

interface AutoServicePointListResponse {
  items: AutoServicePoint[];
  total: number;
  next_cursor: string | null;
}

export interface CatalogFilters {
  query?: string;
  category?: string;
  hasPhone?: boolean;
  excludeDuplicates?: boolean;
}

export function displayName(point: AutoServicePoint): string {
  return point.name_ru || point.name;
}

export function isPossibleDuplicate(point: Pick<AutoServicePoint, 'quality_flags'>): boolean {
  return point.quality_flags.includes('possible_duplicate');
}

/** Follows next_cursor to the end. The timeout covers all pages together. */
export async function listAutoServicePoints(
  filters: CatalogFilters = {},
  timeoutMs = 8000,
): Promise<AutoServicePoint[]> {
  const params = new URLSearchParams({ limit: '1000' });
  if (filters.query) params.set('q', filters.query);
  if (filters.category) params.set('category', filters.category);
  if (filters.hasPhone) params.set('has_phone', 'true');
  if (filters.excludeDuplicates) params.set('exclude_duplicates', 'true');

  const signal = AbortSignal.timeout(timeoutMs);
  const items: AutoServicePoint[] = [];
  let cursor: string | null = null;
  do {
    if (cursor) params.set('cursor', cursor);
    const response = await fetch(`${apiBaseUrl()}/api/v1/auto-service-points?${params}`, { cache: 'no-store', signal });
    if (!response.ok) throw new Error('Catalog request failed');
    const page = (await response.json()) as AutoServicePointListResponse;
    items.push(...page.items);
    cursor = page.next_cursor;
  } while (cursor);
  return items;
}
