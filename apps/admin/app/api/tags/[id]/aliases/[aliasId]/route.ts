import { NextResponse } from 'next/server';
import { fetchWithSession, protectedResponse } from '@/lib/protected-api';
import { setAuthCookies } from '@/lib/session';

export async function DELETE(_request: Request, { params }: { params: Promise<{ id: string; aliasId: string }> }) {
  const { id, aliasId } = await params;
  try {
    const { upstream, refreshed } = await fetchWithSession(
      `/api/v1/admin/tags/${encodeURIComponent(id)}/aliases/${encodeURIComponent(aliasId)}`,
      { method: 'DELETE' },
    );
    // A 204 response must not have a body, so protectedResponse does not fit.
    if (upstream.status !== 204) return protectedResponse(upstream, refreshed);
    const response = new NextResponse(null, { status: 204 });
    if (refreshed) setAuthCookies(response, refreshed);
    return response;
  } catch {
    return Response.json({ error: { message: 'Не удалось связаться с API' } }, { status: 502 });
  }
}
