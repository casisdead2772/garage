import { proxyPublicApi } from "@/lib/public-api";

export async function POST(request: Request) {
  return proxyPublicApi(request, "/api/v1/booking-requests");
}
