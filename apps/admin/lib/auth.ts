import { cookies } from 'next/headers';
import { ACCESS_COOKIE, apiBaseUrl, type SessionUser } from './session';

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

export async function currentUser(): Promise<SessionUser | null> {
  const token = await accessToken();
  if (!token) return null;
  try {
    const response = await fetch(`${apiBaseUrl()}/api/v1/auth/me`, {
      headers: { authorization: `Bearer ${token}` },
      cache: 'no-store',
      signal: AbortSignal.timeout(4000),
    });
    if (!response.ok) return null;
    return (await response.json()) as SessionUser;
  } catch {
    return null;
  }
}
