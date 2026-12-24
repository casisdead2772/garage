import { fetchWithSession, protectedResponse } from "@/lib/protected-api";

/** The driver's own bookings and requests. */
async function proxy(request: Request, { params }: { params: Promise<{ path: string[] }> }) {
  const { path } = await params;
  const suffix = path.map(encodeURIComponent).join("/");
  const hasBody = request.method !== "GET" && request.method !== "HEAD";
  try {
    const { upstream, refreshed } = await fetchWithSession(`/api/v1/my/${suffix}${new URL(request.url).search}`, {
      method: request.method,
      headers: hasBody ? { "content-type": "application/json" } : undefined,
      body: hasBody ? await request.text() : undefined,
    });
    return protectedResponse(upstream, refreshed);
  } catch {
    return Response.json({ error: { message: "Не удалось связаться с API" } }, { status: 502 });
  }
}

export { proxy as GET, proxy as POST };
