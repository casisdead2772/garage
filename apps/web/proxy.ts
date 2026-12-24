import { NextResponse, type NextRequest } from "next/server";
import {
  ACCESS_COOKIE,
  REFRESH_COOKIE,
  apiBaseUrl,
  setAuthCookies,
  type AuthResponse,
} from "./lib/auth";

export async function proxy(request: NextRequest) {
  const refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  if (!refreshToken) return NextResponse.next();

  try {
    const refreshResponse = await fetch(`${apiBaseUrl()}/api/v1/auth/refresh`, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ refresh_token: refreshToken }),
      cache: "no-store",
    });
    if (!refreshResponse.ok) return NextResponse.next();

    const auth = (await refreshResponse.json()) as AuthResponse;

    // Make the verified refresh result visible to downstream Server Components.
    request.cookies.set(ACCESS_COOKIE, auth.access_token);
    request.cookies.set(REFRESH_COOKIE, auth.refresh_token);
    const response = NextResponse.next({
      request: { headers: request.headers },
    });

    // Return the rotated pair to the browser as well.
    setAuthCookies(response, auth);
    return response;
  } catch {
    return NextResponse.next();
  }
}

export const config = {
  matcher: ["/cabinet"],
};
