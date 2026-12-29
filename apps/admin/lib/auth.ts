import { cookies } from 'next/headers';
import { cache } from 'react';
import { ACCESS_COOKIE, REFRESH_COOKIE, apiBaseUrl, type SessionUser } from './session';

export {
  ACCESS_COOKIE,
  REFRESH_COOKIE,
  apiBaseUrl,
  clearAuthCookies,
  setAuthCookies,
} from './session';
export type { AuthResponse, SessionUser } from './session';

export async function accessToken(): Promise<string | null> {
  return (await cookies()).get(ACCESS_COOKIE)?.value ?? null;
}

type SessionState =
  | { status: 'authenticated'; user: SessionUser; token: string }
  | { status: 'anonymous' }
  | { status: 'unavailable' };

async function apiResponds(): Promise<boolean> {
  try {
    const response = await fetch(`${apiBaseUrl()}/health/ready`, { cache: 'no-store', signal: AbortSignal.timeout(3000) });
    return response.ok;
  } catch {
    return false;
  }
}

/** Separates "not signed in" from "the API cannot tell right now". */
async function currentSession(): Promise<SessionState> {
  const token = await accessToken();
  if (!token) {
    // proxy.ts has already tried to refresh. A leftover refresh cookie means it was rejected or the API is down.
    const refresh = (await cookies()).get(REFRESH_COOKIE)?.value;
    return { status: !refresh || await apiResponds() ? 'anonymous' : 'unavailable' };
  }
  try {
    const response = await fetch(`${apiBaseUrl()}/api/v1/auth/me`, {
      headers: { authorization: `Bearer ${token}` },
      cache: 'no-store',
      signal: AbortSignal.timeout(4000),
    });
    // 403 is a blocked user: signing in with another account is the only way forward.
    if (response.status === 401 || response.status === 403) return { status: 'anonymous' };
    if (!response.ok) return { status: 'unavailable' };
    return { status: 'authenticated', user: (await response.json()) as SessionUser, token };
  } catch {
    return { status: 'unavailable' };
  }
}

export type AdminAccess =
  | { status: 'admin'; token: string }
  | { status: 'forbidden'; phone: string }
  | { status: 'anonymous' }
  | { status: 'unavailable' };

export type DeniedAccess = Exclude<AdminAccess, { status: 'admin' }>;

/** Shared by the layout and the page within one request. */
export const adminAccess = cache(async (): Promise<AdminAccess> => {
  const session = await currentSession();
  if (session.status !== 'authenticated') return session;
  return session.user.roles.includes('admin')
    ? { status: 'admin', token: session.token }
    : { status: 'forbidden', phone: session.user.phone };
});
