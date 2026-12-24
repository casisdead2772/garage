import { apiBaseUrl } from "../../../../lib/auth";
import { isSafeGeneratedImageFilename } from "../../../../lib/service-point-image";

export async function GET(
  request: Request,
  { params }: { params: Promise<{ filename: string }> },
) {
  const { filename } = await params;
  if (!isSafeGeneratedImageFilename(filename)) {
    return new Response(null, { status: 404 });
  }

  try {
    const upstream = await fetch(`${apiBaseUrl()}/uploads/${encodeURIComponent(filename)}`, {
      cache: "no-store",
      signal: request.signal,
    });
    if (!upstream.ok) {
      return new Response(null, { status: upstream.status === 404 ? 404 : 502 });
    }

    return new Response(upstream.body, {
      status: 200,
      headers: {
        "content-type": upstream.headers.get("content-type") ?? "application/octet-stream",
        "x-content-type-options": "nosniff",
        "cache-control": "public, max-age=31536000, immutable",
      },
    });
  } catch {
    return new Response(null, { status: 502 });
  }
}
