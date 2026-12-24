import { cookies } from 'next/headers';
import { NextResponse } from 'next/server';
import {
  ACCESS_COOKIE,
  REFRESH_COOKIE,
  apiBaseUrl,
  setAuthCookies,
  type AuthResponse,
} from './auth';
import { refreshSession } from './session-refresh';

export async function fetchWithSession(path: string, init: RequestInit) {
  const store = await cookies();
  let token = store.get(ACCESS_COOKIE)?.value ?? null;
  let refreshed: AuthResponse | null = null;

  async function call(access: string | null) {
    if (!access) return new Response(JSON.stringify({ error: { message: 'Authentication required' } }), { status: 401 });
    return fetch(`${apiBaseUrl()}${path}`, {
      ...init,
      headers: { ...init.headers, authorization: `Bearer ${access}` },
      cache: 'no-store',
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

export async function protectedResponse(upstream: Response, refreshed: AuthResponse | null) {
  const response = new NextResponse(upstream.status === 204 ? null : await upstream.text(), {
    status: upstream.status,
    headers: { 'content-type': upstream.headers.get('content-type') ?? 'application/json' },
  });
  if (refreshed) setAuthCookies(response, refreshed);
  return response;
}
