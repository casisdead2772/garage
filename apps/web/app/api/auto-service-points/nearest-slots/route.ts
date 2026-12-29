import { proxyPublicApi } from "@/lib/public-api";

export async function GET(request: Request) {
  return proxyPublicApi(request, "/api/v1/auto-service-points/nearest-slots");
}
