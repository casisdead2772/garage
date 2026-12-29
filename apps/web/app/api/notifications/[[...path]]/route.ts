import { fetchWithSession, protectedResponse } from "@/lib/protected-api";

/** Notifications and settings of the signed-in person. */
async function proxy(request: Request, { params }: { params: Promise<{ path?: string[] }> }) {
  const { path = [] } = await params;
  const suffix = path.map((part) => `/${encodeURIComponent(part)}`).join("");
  const hasBody = request.method !== "GET" && request.method !== "HEAD";
  try {
    const { upstream, refreshed } = await fetchWithSession(`/api/v1/notifications${suffix}${new URL(request.url).search}`, {
      method: request.method,
      headers: hasBody ? { "content-type": "application/json" } : undefined,
      body: hasBody ? await request.text() : undefined,
    });
    return protectedResponse(upstream, refreshed);
  } catch {
    return Response.json({ error: { message: "Не удалось связаться с API" } }, { status: 502 });
  }
}

export { proxy as DELETE, proxy as GET, proxy as POST, proxy as PUT };
