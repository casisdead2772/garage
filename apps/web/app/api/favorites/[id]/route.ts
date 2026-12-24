import { fetchWithSession, protectedResponse } from "../../../../lib/protected-api";

async function proxy(request: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;

  try {
    const { upstream, refreshed } = await fetchWithSession(`/api/v1/favorites/${encodeURIComponent(id)}`, {
      method: request.method,
      signal: request.signal,
    });
    return protectedResponse(upstream, refreshed);
  } catch {
    return Response.json(
      { error: { code: "favorites_unavailable", message: "Не удалось связаться с API" } },
      { status: 502 },
    );
  }
}

export { proxy as PUT, proxy as DELETE };
