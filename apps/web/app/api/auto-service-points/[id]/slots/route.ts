import { proxyPublicApi } from "@/lib/public-api";

export async function GET(request: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return proxyPublicApi(request, `/api/v1/auto-service-points/${encodeURIComponent(id)}/slots`);
}
