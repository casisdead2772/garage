import { fetchWithSession, protectedResponse } from "@/lib/protected-api";

/** A file of 10 MiB plus the multipart envelope. The API checks the exact limit. */
const MAX_BODY_BYTES = 11 * 1024 * 1024;

async function proxy(request: Request, { params }: { params: Promise<{ path: string[] }> }) {
  const { path } = await params;
  const suffix = path.map(encodeURIComponent).join("/");
  if (Number(request.headers.get("content-length")) > MAX_BODY_BYTES) {
    return Response.json({ error: { message: "Файл больше 10 МБ" } }, { status: 413 });
  }
  const body = request.method === "GET" ? undefined : await request.arrayBuffer();
  try {
    const { upstream, refreshed } = await fetchWithSession(`/api/v1/garage/${suffix}`, {
      method: request.method,
      headers: body?.byteLength ? { "content-type": request.headers.get("content-type") ?? "application/json" } : undefined,
      body: body?.byteLength ? body : undefined,
    });
    return protectedResponse(upstream, refreshed);
  } catch {
    return Response.json({ error: { message: "Не удалось связаться с API" } }, { status: 502 });
  }
}

export { proxy as GET, proxy as POST, proxy as PATCH, proxy as DELETE };
