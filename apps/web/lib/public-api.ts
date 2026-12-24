import { appConfig } from "../config/app";

export async function proxyPublicApi(request: Request, path: string): Promise<Response> {
  const apiBase = appConfig.api.internalUrl;
  const upstream = new URL(path, apiBase);
  upstream.search = new URL(request.url).search;
  const hasBody = request.method !== "GET" && request.method !== "HEAD";
  const headers = new Headers();

  if (hasBody) headers.set("content-type", "application/json");

  try {
    const response = await fetch(upstream, {
      method: request.method,
      headers,
      body: hasBody ? await request.text() : undefined,
      cache: "no-store",
      signal: request.signal,
    });
    const body = await response.text();
    return new Response(body, {
      status: response.status,
      headers: {
        "content-type": response.headers.get("content-type") ?? "application/json",
      },
    });
  } catch {
    return Response.json(
      { error: { message: "Не удалось связаться с API" } },
      { status: 502 },
    );
  }
}
