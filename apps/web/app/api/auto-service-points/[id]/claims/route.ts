import { fetchWithSession, protectedResponse } from "../../../../../lib/protected-api";

export async function POST(request: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  try {
    const { upstream, refreshed } = await fetchWithSession(`/api/v1/auto-service-points/${encodeURIComponent(id)}/claims`, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: await request.text(),
    });
    return protectedResponse(upstream, refreshed);
  } catch {
    return Response.json({ error: { message: "Не удалось связаться с API" } }, { status: 502 });
  }
}
