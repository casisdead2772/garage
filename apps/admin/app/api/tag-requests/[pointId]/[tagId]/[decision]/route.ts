import { fetchWithSession, protectedResponse } from '@/lib/protected-api';

export async function POST(
  request: Request,
  { params }: { params: Promise<{ pointId: string; tagId: string; decision: string }> },
) {
  const { pointId, tagId, decision } = await params;
  if (decision !== 'approve' && decision !== 'reject') {
    return Response.json({ error: { message: 'Неизвестное решение' } }, { status: 400 });
  }
  try {
    const path = `/api/v1/admin/tag-requests/${encodeURIComponent(pointId)}/${encodeURIComponent(tagId)}/${decision}`;
    const { upstream, refreshed } = await fetchWithSession(path, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: await request.text(),
    });
    return protectedResponse(upstream, refreshed);
  } catch {
    return Response.json({ error: { message: 'Не удалось связаться с API' } }, { status: 502 });
  }
}
