import { NextResponse, type NextRequest } from "next/server";
import { ACCESS_COOKIE, REFRESH_COOKIE, apiBaseUrl, setAuthCookies, type AuthResponse, type SessionUser } from "@/lib/session";
import { accessNeedsRefresh, refreshSession } from "@/lib/session-refresh";

const LOGIN_PATH = "/login";

async function checkAdmin(token: string): Promise<"admin" | "denied" | "unavailable"> {
  try {
    const response = await fetch(`${apiBaseUrl()}/api/v1/auth/me`, {
      headers: { authorization: `Bearer ${token}` },
      cache: "no-store",
      signal: AbortSignal.timeout(4000),
    });
    if (response.status === 401 || response.status === 403) return "denied";
    if (!response.ok) return "unavailable";
    return ((await response.json()) as SessionUser).roles.includes("admin") ? "admin" : "denied";
  } catch {
    return "unavailable";
  }
}

function toLogin(request: NextRequest): NextResponse {
  const url = request.nextUrl.clone();
  const next = `${url.pathname}${url.search}`;
  url.pathname = LOGIN_PATH;
  url.search = "";
  if (next !== "/") url.searchParams.set("next", next);
  return NextResponse.redirect(url);
}

/** Every page except the login one is for administrators only. The API checks the role again on each admin request. */
export async function proxy(request: NextRequest) {
  // Prefetches are checked too, but must not rotate tokens.
  const isPrefetch = request.headers.has("next-router-prefetch") || request.headers.get("purpose") === "prefetch";
  const refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  let refreshed: AuthResponse | null = null;
  if (!isPrefetch && refreshToken && accessNeedsRefresh(request.cookies.get(ACCESS_COOKIE)?.value)) {
    refreshed = await refreshSession(refreshToken);
    if (refreshed) {
      // Make the new session visible to Server Components.
      request.cookies.set(ACCESS_COOKIE, refreshed.access_token);
      request.cookies.set(REFRESH_COOKIE, refreshed.refresh_token);
    }
  }

  let response = NextResponse.next({ request: { headers: request.headers } });
  if (request.nextUrl.pathname !== LOGIN_PATH) {
    const token = request.cookies.get(ACCESS_COOKIE)?.value;
    const access = token ? await checkAdmin(token) : "denied";
    if (access === "denied") response = toLogin(request);
    if (access === "unavailable") {
      response = new NextResponse("Сервер сейчас не отвечает. Обновите страницу через минуту.", {
        status: 503,
        headers: { "content-type": "text/plain; charset=utf-8", "retry-after": "60" },
      });
    }
  }
  if (refreshed) setAuthCookies(response, refreshed);
  return response;
}

// Pages only: route handlers refresh through fetchWithSession and rely on the API checks.
export const config = { matcher: ["/((?!api/|_next/|.*\\..*).*)"] };
