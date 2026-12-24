import { fetchWithSession, protectedResponse } from "../../../../lib/protected-api";

export async function GET() {
  try {
    const { upstream, refreshed } = await fetchWithSession("/api/v1/my/booking-requests", {});
    return protectedResponse(upstream, refreshed);
  } catch {
    return Response.json({ error: { message: "Не удалось связаться с API" } }, { status: 502 });
  }
}
