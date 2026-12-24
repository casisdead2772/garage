import {
  fromResponse,
  type AdminPoint,
  type AdminPointPage,
  type AdminPointResponse,
  type DictionaryTag,
  type PointMember,
  type PointPhone,
  type PointSource,
  type PointTag,
} from './admin-point';
import type { ServiceOffer } from './service-offers';
import { apiBaseUrl } from './session';

type List<T> = { items: T[] };

async function read<T>(path: string, token: string): Promise<T | null> {
  const response = await fetch(`${apiBaseUrl()}/api/v1${path}`, {
    headers: { authorization: `Bearer ${token}` },
    cache: 'no-store',
    signal: AbortSignal.timeout(8000),
  });
  if (response.status === 404) return null;
  if (!response.ok) throw new Error(`Admin request failed: ${response.status}`);
  return (await response.json()) as T;
}

/** Reads through the admin API, because the public catalog does not return hidden cards. */
export async function loadAdminPoint(id: string, token: string): Promise<AdminPointPage | null> {
  const path = `/admin/service-points/${encodeURIComponent(id)}`;
  const [card, tags, phones, offers, makes, works] = await Promise.all([
    read<AdminPointResponse & { sources: PointSource[]; members: PointMember[]; open_appeals: number }>(path, token),
    read<List<PointTag>>(`${path}/tags`, token),
    read<List<PointPhone>>(`${path}/phones`, token),
    read<List<ServiceOffer>>(`${path}/services`, token),
    read<List<DictionaryTag>>('/dictionary/makes', token),
    read<List<DictionaryTag>>('/dictionary/works', token),
  ]);
  if (!card) return null;
  const { sources, members, open_appeals: openAppeals, ...point } = card;
  return {
    point: fromResponse(point),
    sources, members, openAppeals,
    tags: tags?.items ?? [],
    phones: phones?.items ?? [],
    offers: offers?.items ?? [],
    makes: makes?.items ?? [],
    works: works?.items ?? [],
  };
}

export async function listHiddenPoints(token: string): Promise<AdminPoint[]> {
  const list = await read<List<AdminPointResponse>>('/admin/service-points/hidden', token);
  return (list?.items ?? []).map(fromResponse);
}
