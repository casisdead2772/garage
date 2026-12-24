import { fetchWithSession, protectedResponse } from '@/lib/protected-api';

export async function POST(request: Request, { params }: { params: Promise<{ id: string; decision: string }> }) {
  const { id, decision } = await params;
  if (decision !== 'approve' && decision !== 'reject') {
    return Response.json({ error: { message: 'Неизвестное решение' } }, { status: 400 });
  }
  try {
    const { upstream, refreshed } = await fetchWithSession(`/api/v1/admin/claims/${encodeURIComponent(id)}/${decision}`, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: await request.text(),
    });
    return protectedResponse(upstream, refreshed);
  } catch {
    return Response.json({ error: { message: 'Не удалось связаться с API' } }, { status: 502 });
  }
}
