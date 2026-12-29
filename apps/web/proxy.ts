import { NextResponse, type NextRequest } from "next/server";
import { ACCESS_COOKIE, REFRESH_COOKIE, setAuthCookies } from "@/lib/auth";
import { accessNeedsRefresh, refreshSession } from "@/lib/session-refresh";

export async function proxy(request: NextRequest) {
  const refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  if (!refreshToken || !accessNeedsRefresh(request.cookies.get(ACCESS_COOKIE)?.value)) return NextResponse.next();

  const auth = await refreshSession(refreshToken);
  if (!auth) return NextResponse.next();

  // Make the new session visible to Server Components and store it in the browser.
  request.cookies.set(ACCESS_COOKIE, auth.access_token);
  request.cookies.set(REFRESH_COOKIE, auth.refresh_token);
  const response = NextResponse.next({ request: { headers: request.headers } });
  setAuthCookies(response, auth);
  return response;
}

// Pages only: route handlers refresh through fetchWithSession, and prefetches must not rotate tokens.
export const config = {
  matcher: [
    {
      source: "/((?!api/|_next/|.*\\..*).*)",
      missing: [
        { type: "header", key: "next-router-prefetch" },
        { type: "header", key: "purpose", value: "prefetch" },
      ],
    },
  ],
};
