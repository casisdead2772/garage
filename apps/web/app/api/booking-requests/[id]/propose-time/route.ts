import { proxyPublicApi } from "@/lib/public-api";

export async function POST(request: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return proxyPublicApi(request, `/api/v1/booking-requests/${encodeURIComponent(id)}/propose-time`);
}
