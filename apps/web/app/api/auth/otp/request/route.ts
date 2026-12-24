import { NextResponse } from "next/server";
import { apiBaseUrl } from "../../../../../lib/auth";

export async function POST(request: Request) {
  try {
    const upstream = await fetch(`${apiBaseUrl()}/api/v1/auth/otp/request`, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: await request.text(),
      cache: "no-store",
    });
    return new NextResponse(await upstream.text(), {
      status: upstream.status,
      headers: { "content-type": upstream.headers.get("content-type") ?? "application/json" },
    });
  } catch {
    return NextResponse.json({ error: { message: "Сервис авторизации недоступен" } }, { status: 502 });
  }
}
