import { NextResponse } from "next/server";
import { apiBaseUrl, setAuthCookies, type AuthResponse } from "../../../../../lib/auth";

export async function POST(request: Request) {
  try {
    const upstream = await fetch(`${apiBaseUrl()}/api/v1/auth/otp/verify`, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: await request.text(),
      cache: "no-store",
    });
    const body = await upstream.text();
    if (!upstream.ok) {
      return new NextResponse(body, { status: upstream.status, headers: { "content-type": "application/json" } });
    }
    const auth = JSON.parse(body) as AuthResponse;
    const response = NextResponse.json({ user: auth.user });
    setAuthCookies(response, auth);
    return response;
  } catch {
    return NextResponse.json({ error: { message: "Сервис авторизации недоступен" } }, { status: 502 });
  }
}
