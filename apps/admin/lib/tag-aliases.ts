import { apiBaseUrl } from './session';

export type AliasTagKind = 'specialization' | 'vehicle_make';

export interface TagAlias {
  id: string;
  alias: string;
  locale: string;
}

export interface AliasTag {
  id: string;
  kind: AliasTagKind;
  slug: string;
  name_ru: string;
  work_group: string | null;
  aliases: TagAlias[];
}

export async function loadAliasTags(token: string): Promise<{ status: 'ok'; items: AliasTag[] } | { status: 'anonymous' } | { status: 'unavailable' }> {
  try {
    const response = await fetch(`${apiBaseUrl()}/api/v1/admin/tags`, {
      headers: { authorization: `Bearer ${token}` },
      cache: 'no-store',
      signal: AbortSignal.timeout(5000),
    });
    if (response.status === 401) return { status: 'anonymous' };
    if (!response.ok) return { status: 'unavailable' };
    return { status: 'ok', items: ((await response.json()) as { items: AliasTag[] }).items };
  } catch {
    return { status: 'unavailable' };
  }
}
