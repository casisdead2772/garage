import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import { REFRESH_COOKIE, apiBaseUrl, clearAuthCookies, setAuthCookies, type AuthResponse } from "../../../../lib/auth";

export async function POST() {
  const refresh = (await cookies()).get(REFRESH_COOKIE)?.value;
  if (!refresh) return NextResponse.json({ error: { message: "Сессия не найдена" } }, { status: 401 });
  const upstream = await fetch(`${apiBaseUrl()}/api/v1/auth/refresh`, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ refresh_token: refresh }),
    cache: "no-store",
  });
  if (!upstream.ok) {
    const response = NextResponse.json({ error: { message: "Сессия истекла" } }, { status: 401 });
    clearAuthCookies(response);
    return response;
  }
  const auth = (await upstream.json()) as AuthResponse;
  const response = NextResponse.json({ user: auth.user });
  setAuthCookies(response, auth);
  return response;
}
