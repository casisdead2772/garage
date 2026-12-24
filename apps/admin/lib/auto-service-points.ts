import type { OpeningHoursRule } from './opening-hours';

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
  booking_mode: 'none' | 'slots' | 'request' | 'both';
  claim_status: ClaimStatus;
  verification_status: VerificationStatus;
  quality_flags: string[];
  source_url: string;
  source_attribution: string;
}

export interface AutoServicePointListResponse {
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

import { appConfig } from '@/config/app';

const API_TIMEOUT_MS = 5000;

function apiBaseUrl(): string {
  return appConfig.api.internalUrl.replace(/\/+$/, '');
}

export function displayName(point: AutoServicePoint): string {
  return point.name_ru || point.name;
}

export async function listAutoServicePoints(
  filters: CatalogFilters = {},
): Promise<AutoServicePointListResponse> {
  const params = new URLSearchParams({ limit: '1000' });
  if (filters.query) params.set('q', filters.query);
  if (filters.category) params.set('category', filters.category);
  if (filters.hasPhone) params.set('has_phone', 'true');
  if (filters.excludeDuplicates) params.set('exclude_duplicates', 'true');

  const response = await fetch(`${apiBaseUrl()}/api/v1/auto-service-points?${params}`, {
    cache: 'no-store',
    signal: AbortSignal.timeout(API_TIMEOUT_MS),
  });
  if (!response.ok) throw new Error('Catalog request failed');
  return (await response.json()) as AutoServicePointListResponse;
}

export async function getAutoServicePoint(id: string): Promise<AutoServicePoint | null> {
  const response = await fetch(`${apiBaseUrl()}/api/v1/auto-service-points/${encodeURIComponent(id)}`, {
    cache: 'no-store',
    signal: AbortSignal.timeout(API_TIMEOUT_MS),
  });
  if (response.status === 404) return null;
  if (!response.ok) throw new Error('Auto service point request failed');
  return (await response.json()) as AutoServicePoint;
}
