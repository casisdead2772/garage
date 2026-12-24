import { fetchWithSession, protectedResponse } from "../../../lib/protected-api";

export async function GET(request: Request) {
  try {
    const { upstream, refreshed } = await fetchWithSession("/api/v1/favorites", {
      method: "GET",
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
