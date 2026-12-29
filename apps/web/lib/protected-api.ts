import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import {
  REFRESH_COOKIE,
  accessToken,
  apiBaseUrl,
  setAuthCookies,
  type AuthResponse,
} from "./auth";
import { refreshSession } from "./session-refresh";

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
    refreshed = await refreshSession(refresh);
    if (refreshed) {
      token = refreshed.access_token;
      upstream = await call(token);
    }
  }
  return { upstream, refreshed };
}

const FILE_HEADERS = ["content-type", "content-disposition", "content-length", "cache-control", "x-content-type-options"];

/** Private photos and documents are binary and must not pass through text. */
function fileResponse(upstream: Response): NextResponse {
  const response = new NextResponse(upstream.body, { status: upstream.status });
  for (const name of FILE_HEADERS) {
    const value = upstream.headers.get(name);
    if (value) response.headers.set(name, value);
  }
  return response;
}

export async function protectedResponse(upstream: Response, refreshed: AuthResponse | null) {
  const isFile = upstream.ok && /^(image\/|application\/pdf)/.test(upstream.headers.get("content-type") ?? "");
  const response = isFile ? fileResponse(upstream) : new NextResponse(upstream.status === 204 ? null : await upstream.text(), {
    status: upstream.status,
    headers: { "content-type": upstream.headers.get("content-type") ?? "application/json" },
  });
  if (refreshed) setAuthCookies(response, refreshed);
  return response;
}
