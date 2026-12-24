import { NextResponse, type NextRequest } from 'next/server';
import {
  ACCESS_COOKIE,
  REFRESH_COOKIE,
  refreshSession,
  setAuthCookies,
} from '@/lib/session';

const REFRESH_SKEW_MS = 30_000;

function accessNeedsRefresh(token: string | undefined): boolean {
  if (!token) return true;
  const parts = token.split('.');
  const payload = parts[1];
  if (parts.length !== 3 || !payload) return true;
  try {
    const claims = JSON.parse(Buffer.from(payload, 'base64url').toString('utf8')) as { exp?: unknown };
    return typeof claims.exp !== 'number'
      || !Number.isFinite(claims.exp)
      || claims.exp * 1000 <= Date.now() + REFRESH_SKEW_MS;
  } catch {
    return true;
  }
}

export async function proxy(request: NextRequest) {
  const refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  if (!refreshToken || !accessNeedsRefresh(request.cookies.get(ACCESS_COOKIE)?.value)) {
    return NextResponse.next();
  }

  const auth = await refreshSession(refreshToken);
  if (!auth) return NextResponse.next();

  request.cookies.set(ACCESS_COOKIE, auth.access_token);
  request.cookies.set(REFRESH_COOKIE, auth.refresh_token);
  const response = NextResponse.next({ request: { headers: request.headers } });
  setAuthCookies(response, auth);
  return response;
}

export const config = {
  matcher: ['/services/:path*', '/tag-requests', '/claims'],
};
