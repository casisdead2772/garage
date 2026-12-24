import { clientAddressHeaders } from "@/lib/client-address";
import { fetchWithSession, protectedResponse } from "@/lib/protected-api";

async function proxy(request: Request, { params }: { params: Promise<{ path: string[] }> }) {
  const { path } = await params;
  const suffix = path.map(encodeURIComponent).join("/");
  const hasBody = request.method !== "GET" && request.method !== "HEAD";
  const contentType = request.headers.get("content-type");
  const isMultipart = contentType?.toLowerCase().startsWith("multipart/form-data") ?? false;

  try {
    const { upstream, refreshed } = await fetchWithSession(`/api/v1/service/${suffix}${new URL(request.url).search}`, {
      method: request.method,
      headers: {
        ...clientAddressHeaders(request),
        ...(hasBody && { "content-type": isMultipart && contentType ? contentType : "application/json" }),
      },
      body: hasBody
        ? isMultipart ? await request.arrayBuffer() : await request.text()
        : undefined,
    });
    return protectedResponse(upstream, refreshed);
  } catch {
    return Response.json({ error: { message: "Не удалось связаться с API" } }, { status: 502 });
  }
}

export { proxy as GET, proxy as POST, proxy as PUT, proxy as PATCH, proxy as DELETE };
