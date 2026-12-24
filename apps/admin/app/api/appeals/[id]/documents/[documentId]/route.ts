import { NextResponse } from 'next/server';
import { setAuthCookies } from '@/lib/auth';
import { fetchWithSession } from '@/lib/protected-api';

const FORWARDED = ['content-type', 'content-disposition', 'content-length', 'content-security-policy'];

/** Private document: always a download, never cached. */
export async function GET(_request: Request, { params }: { params: Promise<{ id: string; documentId: string }> }) {
  const { id, documentId } = await params;
  try {
    const path = `/api/v1/admin/appeals/${encodeURIComponent(id)}/documents/${encodeURIComponent(documentId)}`;
    const { upstream, refreshed } = await fetchWithSession(path, { method: 'GET' });
    const headers = new Headers({ 'cache-control': 'private, no-store', 'x-content-type-options': 'nosniff' });
    if (upstream.ok) {
      for (const name of FORWARDED) {
        const value = upstream.headers.get(name);
        if (value) headers.set(name, value);
      }
    } else {
      headers.set('content-type', 'text/plain; charset=utf-8');
    }
    const response = new NextResponse(upstream.ok ? upstream.body : 'Документ недоступен. Обновите очередь или войдите снова.', { status: upstream.status, headers });
    if (refreshed) setAuthCookies(response, refreshed);
    return response;
  } catch {
    return new Response('Не удалось связаться с API', { status: 502 });
  }
}
