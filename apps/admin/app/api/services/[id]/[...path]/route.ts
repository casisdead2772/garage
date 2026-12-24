import { fetchWithSession, protectedResponse } from '@/lib/protected-api';

type Context = { params: Promise<{ id: string; path: string[] }> };

/** Parts of a card: photo, phones, tags and services. The API checks the role and the path. */
async function proxy(request: Request, { params }: Context) {
  const { id, path } = await params;
  const contentType = request.headers.get('content-type');
  const target = ['/api/v1/admin/service-points', id, ...path]
    .map((part, index) => index === 0 ? part : encodeURIComponent(part)).join('/');
  try {
    const { upstream, refreshed } = await fetchWithSession(target, {
      method: request.method,
      headers: contentType ? { 'content-type': contentType } : undefined,
      body: request.method === 'GET' ? undefined : await request.arrayBuffer(),
    });
    return protectedResponse(upstream, refreshed);
  } catch {
    return Response.json({ error: { message: 'Не удалось связаться с API' } }, { status: 502 });
  }
}

export { proxy as GET, proxy as POST, proxy as PUT, proxy as PATCH, proxy as DELETE };
