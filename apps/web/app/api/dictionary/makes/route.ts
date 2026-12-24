import { proxyPublicApi } from "@/lib/public-api";

export function GET(request: Request) {
  return proxyPublicApi(request, "/api/v1/dictionary/makes");
}
