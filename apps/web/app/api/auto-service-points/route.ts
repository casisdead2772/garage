import { NextRequest, NextResponse } from "next/server";
import { appConfig } from "../../../config/app";

export async function GET(request: NextRequest) {
  const apiBase = appConfig.api.internalUrl;
  const upstream = new URL("/api/v1/auto-service-points", apiBase);
  upstream.search = request.nextUrl.search;

  try {
    const response = await fetch(upstream, {
      cache: "no-store",
      signal: request.signal,
    });
    const body = await response.text();
    return new NextResponse(body, {
      status: response.status,
      headers: {
        "content-type": response.headers.get("content-type") ?? "application/json",
      },
    });
  } catch {
    return NextResponse.json(
      { error: { code: "catalog_unavailable", message: "Каталог временно недоступен" } },
      { status: 502 },
    );
  }
}
