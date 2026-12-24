import type { NextResponse } from 'next/server';
import { appConfig } from '@/config/app';

export const ACCESS_COOKIE = 'garage_access';
export const REFRESH_COOKIE = 'garage_refresh';

export type SessionUser = {
  id: string;
  phone: string;
  display_name: string;
  roles: ('client' | 'service_staff' | 'admin')[];
};

export type AuthResponse = {
  access_token: string;
  refresh_token: string;
  expires_in: number;
  refresh_expires_in: number;
  user: SessionUser;
};

export function apiBaseUrl(): string {
  return appConfig.api.internalUrl.replace(/\/+$/, '');
}

export function setAuthCookies(response: NextResponse, auth: AuthResponse) {
  const options = {
    httpOnly: true,
    secure: process.env.AUTH_COOKIE_SECURE !== 'false',
    sameSite: 'lax' as const,
    path: '/',
  };
  response.cookies.set({ ...options, name: ACCESS_COOKIE, value: auth.access_token, maxAge: auth.expires_in });
  response.cookies.set({ ...options, name: REFRESH_COOKIE, value: auth.refresh_token, maxAge: auth.refresh_expires_in });
}

export function clearAuthCookies(response: NextResponse) {
  response.cookies.set({ name: ACCESS_COOKIE, value: '', httpOnly: true, path: '/', maxAge: 0 });
  response.cookies.set({ name: REFRESH_COOKIE, value: '', httpOnly: true, path: '/', maxAge: 0 });
}

export async function refreshSession(refreshToken: string): Promise<AuthResponse | null> {
  try {
    const response = await fetch(`${apiBaseUrl()}/api/v1/auth/refresh`, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ refresh_token: refreshToken }),
      cache: 'no-store',
      signal: AbortSignal.timeout(4000),
    });
    if (!response.ok) return null;
    return await response.json() as AuthResponse;
  } catch {
    return null;
  }
}
