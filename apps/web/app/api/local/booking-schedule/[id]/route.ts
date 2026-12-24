import { proxyPublicApi } from "@/lib/public-api";

function upstreamPath(id: string): string {
  return `/api/v1/local/service-points/${encodeURIComponent(id)}/booking-schedule`;
}

export async function GET(request: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return proxyPublicApi(request, upstreamPath(id));
}

export async function PUT(request: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return proxyPublicApi(request, upstreamPath(id));
}
