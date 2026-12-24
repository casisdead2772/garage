import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import {
  REFRESH_COOKIE,
  accessToken,
  apiBaseUrl,
  setAuthCookies,
  type AuthResponse,
} from "./auth";

export async function fetchWithSession(path: string, init: RequestInit) {
  const store = await cookies();
  let token = await accessToken();
  let refreshed: AuthResponse | null = null;

  async function call(access: string | null) {
    if (!access) return new Response(JSON.stringify({ error: { message: "Authentication required" } }), { status: 401 });
    return fetch(`${apiBaseUrl()}${path}`, {
      ...init,
      headers: { ...init.headers, authorization: `Bearer ${access}` },
      cache: "no-store",
    });
  }

  let upstream = await call(token);
  const refresh = store.get(REFRESH_COOKIE)?.value;
  if (upstream.status === 401 && refresh) {
    const refreshResponse = await fetch(`${apiBaseUrl()}/api/v1/auth/refresh`, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ refresh_token: refresh }),
      cache: "no-store",
    });
    if (refreshResponse.ok) {
      refreshed = (await refreshResponse.json()) as AuthResponse;
      token = refreshed.access_token;
      upstream = await call(token);
    }
  }
  return { upstream, refreshed };
}

export async function protectedResponse(upstream: Response, refreshed: AuthResponse | null) {
  const response = new NextResponse(upstream.status === 204 ? null : await upstream.text(), {
    status: upstream.status,
    headers: { "content-type": upstream.headers.get("content-type") ?? "application/json" },
  });
  if (refreshed) setAuthCookies(response, refreshed);
  return response;
}
