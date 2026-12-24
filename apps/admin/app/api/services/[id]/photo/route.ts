import { fetchWithSession, protectedResponse } from '@/lib/protected-api';

export async function POST(request: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const contentType = request.headers.get('content-type');

  try {
    const { upstream, refreshed } = await fetchWithSession(`/api/v1/admin/service-points/${encodeURIComponent(id)}/photo`, {
      method: 'POST',
      headers: contentType ? { 'content-type': contentType } : undefined,
      body: await request.arrayBuffer(),
    });
    return protectedResponse(upstream, refreshed);
  } catch {
    return Response.json({ error: { message: 'Не удалось связаться с API' } }, { status: 502 });
  }
}
